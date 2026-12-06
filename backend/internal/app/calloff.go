package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/calloff"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/store"
)

// Záznamy o tovare v režime call-off stock (§ 8a, § 11a, § 70 zákona
// o DPH). Dodávateľské záznamy plnia II. časť súhrnného výkazu.

type callOffBook struct {
	NextID int64           `json:"nextId"`
	List   []calloff.Entry `json:"list"`
}

func callOffKey(companyID int64) string { return fmt.Sprintf("calloff.%d", companyID) }

func (a *App) callOffBook(ctx context.Context, companyID int64) (callOffBook, error) {
	var b callOffBook
	_, err := a.loadJSON(ctx, callOffKey(companyID), &b)
	return b, err
}

// CallOffRow je záznam so stavom a lehotou na obrazovku.
type CallOffRow struct {
	calloff.Entry
	Deadline invoice.Date `json:"deadline"`
	Status   string       `json:"status"`
	DaysLeft int          `json:"daysLeft"` // dní do konca lehoty (záporné = po lehote)
}

// CallOffList vráti záznamy od najnovšieho odoslania.
func (a *App) CallOffList(ctx context.Context, companyID int64) ([]CallOffRow, error) {
	if err := a.Require(ctx, companyID, auth.PermVATRead); err != nil {
		return nil, err
	}
	b, err := a.callOffBook(ctx, companyID)
	if err != nil {
		return nil, err
	}
	today := a.Today()
	out := make([]CallOffRow, 0, len(b.List))
	for _, e := range b.List {
		out = append(out, CallOffRow{Entry: e, Deadline: e.Deadline(), Status: e.Status(today), DaysLeft: today.DaysUntil(e.Deadline())})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sent.After(out[j].Sent) })
	return out, nil
}

// SaveCallOff založí (ID 0) alebo upraví záznam.
func (a *App) SaveCallOff(ctx context.Context, companyID int64, e calloff.Entry) (calloff.Entry, error) {
	if err := a.Require(ctx, companyID, auth.PermLedgerWrite); err != nil {
		return e, err
	}
	e, err := calloff.Normalize(e)
	if err != nil {
		return e, err
	}
	b, err := a.callOffBook(ctx, companyID)
	if err != nil {
		return e, err
	}
	action := "update"
	if e.ID == 0 {
		b.NextID++
		e.ID = b.NextID
		b.List = append(b.List, e)
		action = "create"
	} else {
		found := false
		for i := range b.List {
			if b.List[i].ID == e.ID {
				b.List[i], found = e, true
			}
		}
		if !found {
			return e, store.ErrNotFound
		}
	}
	if err := a.saveJSON(ctx, callOffKey(companyID), b); err != nil {
		return e, err
	}
	a.record(ctx, companyID, audit.CatTaxes, action, "call_off", e.ID, fmt.Sprintf("Call-off stock: %s, %s (%s), odoslané %s", e.Goods, e.Partner, e.VATID, e.Sent.Display()), nil, nil)
	return e, nil
}

// DeleteCallOff zmaže záznam.
func (a *App) DeleteCallOff(ctx context.Context, companyID, id int64) error {
	if err := a.Require(ctx, companyID, auth.PermLedgerWrite); err != nil {
		return err
	}
	b, err := a.callOffBook(ctx, companyID)
	if err != nil {
		return err
	}
	for i, e := range b.List {
		if e.ID == id {
			b.List = append(b.List[:i], b.List[i+1:]...)
			if err := a.saveJSON(ctx, callOffKey(companyID), b); err != nil {
				return err
			}
			a.record(ctx, companyID, audit.CatTaxes, "delete", "call_off", id, fmt.Sprintf("Call-off stock: zmazaný záznam %s, %s", e.Goods, e.Partner), nil, nil)
			return nil
		}
	}
	return store.ErrNotFound
}
