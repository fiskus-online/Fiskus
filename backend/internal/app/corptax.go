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
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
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
	// Posted: číslo interného dokladu, ktorým Fiškus daň zaúčtoval
	// (591/341); PostedAmount je jeho suma.
	Posted       string    `json:"posted,omitempty"`
	PostedAmount money.Dec `json:"postedAmount"`
	// Prev: straty a minimálna daň, ktoré zostali z uloženého výpočtu
	// minulého roka — návrh na prevzatie.
	Prev *CorpTaxCarry `json:"prev,omitempty"`
	// XML: pre tento rok je vydané tlačivo, priznanie sa dá stiahnuť ako XML.
	XML bool `json:"xml"`
	dppo.Result
}

// CorpTaxCarry sú sumy prenášané do ďalšieho roka.
type CorpTaxCarry struct {
	Year    int          `json:"year"`
	Losses  []dppo.Carry `json:"losses"`
	Credits []dppo.Carry `json:"credits"`
}

// carryFrom zostaví prenos do roka year z výpočtu predchádzajúceho roka:
// nepoužité zostatky, ktorým ešte neuplynula lehota, a novú stratu
// a minimálnu daň toho roka.
func carryFrom(prev dppo.Result, year int) CorpTaxCarry {
	out := CorpTaxCarry{Year: year - 1, Losses: []dppo.Carry{}, Credits: []dppo.Carry{}}
	keep := func(us []dppo.Used) (cs []dppo.Carry) {
		for _, u := range us {
			if u.Left.Sign() > 0 && u.Last >= year {
				cs = append(cs, dppo.Carry{Year: u.Year, Left: u.Left, Total: u.Total})
			}
		}
		return cs
	}
	out.Losses = append(out.Losses, keep(prev.LossUsed)...)
	if prev.Base.Sign() < 0 {
		out.Losses = append(out.Losses, dppo.Carry{Year: year - 1, Left: prev.Base.Neg()})
	}
	out.Credits = append(out.Credits, keep(prev.Credits)...)
	if prev.NewCredit.Sign() > 0 {
		out.Credits = append(out.Credits, dppo.Carry{Year: year - 1, Left: prev.NewCredit})
	}
	return out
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
	out := CorpTax{Year: year, Years: dppo.Years(), XML: year == dppo.FormYear}
	in.Year = year
	in.NACE, in.Activity = strings.TrimSpace(in.NACE), strings.TrimSpace(in.Activity)
	in.Signer = in.Signer.Normalize()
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
	d, err := a.loadLedger(ctx, companyID, year)
	if err != nil {
		return out, err
	}
	for _, x := range d.Internal {
		if x.Tax {
			out.Posted, out.PostedAmount = x.Number, x.Amount
		}
	}
	switch {
	case out.Posted != "" && !out.PostedAmount.Equal(out.Due):
		out.Notes = append(out.Notes, fmt.Sprintf("Doklad %s má zaúčtovanú daň %s €, výpočet vychádza na %s € — zaúčtujte daň znova.", out.Posted, out.PostedAmount.Display(), out.Due.Display()))
	case out.Posted == "" && !out.TaxPosted.IsZero():
		out.Notes = append(out.Notes, fmt.Sprintf("Na účtoch 59x je už zaúčtovaná daň %s € — do výsledku pred zdanením sa nepočíta.", out.TaxPosted.Display()))
	}
	return out, nil
}

// corpTaxPrev vráti prenos z uloženého výpočtu minulého roka (nil, ak
// minulý rok nie je uložený alebo z neho nič nezostalo).
func (a *App) corpTaxPrev(ctx context.Context, companyID int64, year int) *CorpTaxCarry {
	in, ok, err := a.corpTaxSaved(ctx, companyID, year-1)
	if err != nil || !ok {
		return nil
	}
	prev, err := a.corpTax(ctx, companyID, year-1, in)
	if err != nil {
		return nil
	}
	c := carryFrom(prev.Result, year)
	if len(c.Losses)+len(c.Credits) == 0 {
		return nil
	}
	return &c
}

func (a *App) corpTaxSaved(ctx context.Context, companyID int64, year int) (dppo.Input, bool, error) {
	var in dppo.Input
	v, err := a.Store.GetSetting(ctx, corpTaxKey(companyID, year))
	if errors.Is(err, store.ErrNotFound) {
		return in, false, nil
	}
	if err != nil {
		return in, false, err
	}
	return in, true, json.Unmarshal([]byte(v), &in)
}

// ErrNoCorpTax: daň za rok je nulová, nie je čo účtovať.
var ErrNoCorpTax = errors.New("Daň za rok je nulová — nie je čo zaúčtovať")

// PostCorpTax zaúčtuje splatnú daň z príjmov roka ako interný doklad
// k 31. 12. (591/341); predchádzajúci doklad dane toho roka nahradí.
func (a *App) PostCorpTax(ctx context.Context, companyID int64, year int) (CorpTax, error) {
	if err := a.Require(ctx, companyID, auth.PermLedgerWrite); err != nil {
		return CorpTax{}, err
	}
	ct, err := a.CorpTaxFor(ctx, companyID, year)
	if err != nil {
		return ct, err
	}
	if ct.Due.Sign() <= 0 {
		return ct, mfaFieldErr("due", ErrNoCorpTax.Error())
	}
	err = a.editLedger(ctx, companyID, year, func(d *LedgerData, c chart.Chart, _ []chart.Template) (string, error) {
		lines := []ledger.Line{{Account: "591", Debit: ct.Due}, {Account: "341", Credit: ct.Due}}
		if err := ledger.CheckLines(lines, c); err != nil {
			return "", mfaFieldErr("lines", err.Error())
		}
		doc := InternalDoc{Date: invoice.MustDate(fmt.Sprintf("%d-12-31", year)), Text: fmt.Sprintf("Splatná daň z príjmov %d", year),
			Amount: ct.Due, Lines: lines, Tax: true}
		for i, x := range d.Internal {
			if x.Tax {
				doc.ID, doc.Number = x.ID, x.Number
				d.Internal[i] = doc
			}
		}
		if doc.ID == 0 {
			d.NextID++
			doc.ID = d.NextID
			doc.Number = fmt.Sprintf("ID%d%03d", year, doc.ID)
			d.Internal = append(d.Internal, doc)
		}
		return fmt.Sprintf("Splatná daň z príjmov %d: %s € %s", year, ct.Due.Display(), doc.Number), nil
	})
	if err != nil {
		return ct, err
	}
	return a.CorpTaxFor(ctx, companyID, year)
}

// CorpTaxFor vráti výpočet dane z príjmov právnickej osoby za rok.
func (a *App) CorpTaxFor(ctx context.Context, companyID int64, year int) (CorpTax, error) {
	if err := a.Require(ctx, companyID, auth.PermLedgerRead); err != nil {
		return CorpTax{}, err
	}
	in, _, err := a.corpTaxSaved(ctx, companyID, year)
	if err != nil {
		return CorpTax{}, err
	}
	out, err := a.corpTax(ctx, companyID, year, in)
	if err != nil {
		return out, err
	}
	out.Prev = a.corpTaxPrev(ctx, companyID, year)
	return out, nil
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
	out.Prev = a.corpTaxPrev(ctx, companyID, year)
	return out, nil
}

// CorpTaxXML vráti priznanie právnickej osoby ako XML pre portál finančnej
// správy (tlačivo DPPOv25) z uloženého výpočtu.
func (a *App) CorpTaxXML(ctx context.Context, companyID int64, year int) ([]byte, string, error) {
	ct, err := a.CorpTaxFor(ctx, companyID, year)
	if err != nil {
		return nil, "", err
	}
	co, err := a.Store.GetCompany(ctx, companyID)
	if err != nil {
		return nil, "", err
	}
	street, number := splitStreet(co.Street)
	t := a.Today()
	data, err := dppo.XML(ct.Input, ct.Result, dppo.Taxpayer{DIC: co.DIC, ICO: co.ICO, Name: co.Name, Street: street, Number: number,
		Zip: co.Zip, City: co.City, Phone: co.Phone, Email: co.Email}, fmt.Sprintf("%d.%d.%d", t.Day(), int(t.Month()), t.Year()))
	if err != nil {
		if errors.Is(err, dppo.ErrFormYear) {
			return nil, "", mfaFieldErr("year", err.Error())
		}
		return nil, "", err
	}
	a.record(ctx, companyID, audit.CatLedger, "export", "corp_tax", int64(year), fmt.Sprintf("Priznanie k dani z príjmov právnickej osoby za %d — XML", year), nil, nil)
	return data, fmt.Sprintf("dppo-%d.xml", year), nil
}
