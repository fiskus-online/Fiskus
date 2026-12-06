package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/chart"
	"github.com/fiskus-online/fiskus/backend/internal/dppo"
	"github.com/fiskus-online/fiskus/backend/internal/ledger"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/store"
)

// Daň z príjmov právnickej osoby (podvojné účtovníctvo): výsledok
// hospodárenia a nedaňové účty z hlavnej knihy, úpravy základu dane, straty,
// minimálnu daň a preddavky zadá daňovník a uložia sa pre firmu a rok.

// CorpTax je výpočet dane na obrazovku.
type CorpTax struct {
	Year     int          `json:"year"`
	Years    []int        `json:"years"` // roky so zákonnými hodnotami
	Input    dppo.Input   `json:"input"`
	Company  NotesCompany `json:"company"`
	Unposted int          `json:"unposted"` // nezaúčtované doklady — výsledok nie je úplný
	// TaxPosted: daň už zaúčtovaná na účtoch 591 a 595 (do výsledku pred
	// zdanením sa nepočíta).
	TaxPosted money.Dec `json:"taxPosted"`
	dppo.Result
}

func corpTaxKey(companyID int64, year int) string {
	return fmt.Sprintf("dppo.%d.%d", companyID, year)
}

// corpTaxBooks vyberie z obratov hlavnej knihy výsledok hospodárenia pred
// zdanením, výnosy a zostatky nedaňových účtov. Účty 59x (daň z príjmov)
// do výsledku pred zdanením nepatria.
func corpTaxBooks(accounts []ledger.Turnover, c chart.Chart) (result, revenue, taxPosted money.Dec, add, sub []dppo.Item) {
	nonTax := func(t ledger.Turnover) bool {
		if acc, ok := c.Find(t.Account); ok {
			return acc.NonTax
		}
		if len(t.Account) > 3 {
			if acc, ok := c.Find(t.Account[:3]); ok {
				return acc.NonTax
			}
		}
		return false
	}
	sorted := append([]ledger.Turnover(nil), accounts...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Account < sorted[j].Account })
	for _, t := range sorted {
		if len(t.Account) < 2 || t.Closing.IsZero() {
			continue
		}
		name := t.Account + " " + t.Name
		switch {
		case t.Account[:2] == "59":
			taxPosted = taxPosted.Add(t.Closing)
		case t.Account[0] == '5':
			result = result.Sub(t.Closing)
			if nonTax(t) && t.Closing.Sign() > 0 {
				add = append(add, dppo.Item{Text: name, Amount: t.Closing})
			}
		case t.Account[0] == '6':
			result = result.Sub(t.Closing)
			revenue = revenue.Sub(t.Closing)
			if nonTax(t) && t.Closing.Sign() < 0 {
				sub = append(sub, dppo.Item{Text: name, Amount: t.Closing.Neg()})
			}
		}
	}
	return
}

func (a *App) corpTax(ctx context.Context, companyID int64, year int, in dppo.Input) (CorpTax, error) {
	out := CorpTax{Year: year, Years: dppo.Years()}
	in.Year = year
	for _, items := range [][]dppo.Item{in.Add, in.Sub} {
		for i := range items {
			items[i].Text = strings.TrimSpace(items[i].Text)
			if r := []rune(items[i].Text); len(r) > 200 {
				items[i].Text = string(r[:200])
			}
		}
	}
	book, err := a.Ledger(ctx, companyID, year)
	if err != nil {
		return out, err
	}
	cb, err := a.loadChart(ctx, companyID)
	if err != nil {
		return out, err
	}
	in.Result, in.Revenue, out.TaxPosted, in.BooksAdd, in.BooksSub = corpTaxBooks(book.Accounts, chart.Chart{Accounts: cb.Accounts})
	for _, p := range []*[]dppo.Item{&in.BooksAdd, &in.BooksSub, &in.Add, &in.Sub} {
		if *p == nil {
			*p = []dppo.Item{}
		}
	}
	for _, p := range []*[]dppo.Carry{&in.Losses, &in.Credits} {
		if *p == nil {
			*p = []dppo.Carry{}
		}
	}
	out.Input, out.Unposted = in, book.Unposted
	co, err := a.Store.GetCompany(ctx, companyID)
	if err != nil {
		return out, err
	}
	out.Company = NotesCompany{Name: co.Name, ICO: co.ICO, DIC: co.DIC}
	res, err := dppo.Compute(in)
	if err != nil {
		if errors.Is(err, dppo.ErrYear) {
			return out, mfaFieldErr("year", err.Error())
		}
		return out, err
	}
	out.Result = res
	if book.Unposted > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("V účtovnom denníku je %d nezaúčtovaných dokladov — výsledok hospodárenia nie je úplný.", book.Unposted))
	}
	if !out.TaxPosted.IsZero() {
		out.Notes = append(out.Notes, fmt.Sprintf("Na účtoch 59x je už zaúčtovaná daň %s € — do výsledku pred zdanením sa nepočíta.", out.TaxPosted.Display()))
	}
	return out, nil
}

// CorpTaxFor vráti výpočet dane z príjmov právnickej osoby za rok.
func (a *App) CorpTaxFor(ctx context.Context, companyID int64, year int) (CorpTax, error) {
	if err := a.Require(ctx, companyID, auth.PermLedgerRead); err != nil {
		return CorpTax{}, err
	}
	var in dppo.Input
	if v, err := a.Store.GetSetting(ctx, corpTaxKey(companyID, year)); err == nil {
		if err := json.Unmarshal([]byte(v), &in); err != nil {
			return CorpTax{}, err
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return CorpTax{}, err
	}
	return a.corpTax(ctx, companyID, year, in)
}

// SaveCorpTax uloží údaje, ktoré zadáva daňovník (sumy z účtovníctva nie).
func (a *App) SaveCorpTax(ctx context.Context, companyID int64, year int, in dppo.Input) (CorpTax, error) {
	if err := a.Require(ctx, companyID, auth.PermLedgerWrite); err != nil {
		return CorpTax{}, err
	}
	out, err := a.corpTax(ctx, companyID, year, in)
	if err != nil {
		return out, err
	}
	keep := out.Input
	keep.Result, keep.Revenue, keep.BooksAdd, keep.BooksSub = money.Zero, money.Zero, nil, nil
	b, err := json.Marshal(keep)
	if err != nil {
		return out, err
	}
	if err := a.Store.SetSetting(ctx, corpTaxKey(companyID, year), string(b)); err != nil {
		return out, err
	}
	a.record(ctx, companyID, audit.CatLedger, "update", "corp_tax", int64(year), fmt.Sprintf("Daň z príjmov právnickej osoby za %d — úpravy základu dane", year), nil, nil)
	return out, nil
}
