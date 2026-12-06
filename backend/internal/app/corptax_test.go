package app

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/chart"
	"github.com/fiskus-online/fiskus/backend/internal/dppo"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/ledger"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestCorpTaxBooks(t *testing.T) {
	c := chart.Chart{Accounts: []chart.Account{{Number: "513", NonTax: true}, {Number: "518"}, {Number: "591", NonTax: true}, {Number: "602"}, {Number: "668", NonTax: true}}}
	tests := []struct {
		name                    string
		acc                     []ledger.Turnover
		result, revenue, posted string
		add, sub                int
	}{
		{"zisk, nedaňový náklad na analytickom účte", []ledger.Turnover{
			{Account: "602", Closing: m.MustParse("-10000")}, {Account: "518", Closing: m.MustParse("4000")}, {Account: "513.100", Name: "Reprezentácia", Closing: m.MustParse("300")},
			{Account: "221", Closing: m.MustParse("5700")}}, "5700", "10000", "0", 1, 0},
		{"zaúčtovaná daň sa do výsledku nepočíta", []ledger.Turnover{
			{Account: "602", Closing: m.MustParse("-10000")}, {Account: "591", Closing: m.MustParse("1000")}}, "10000", "10000", "1000", 0, 0},
		{"nedaňový výnos sa odpočíta", []ledger.Turnover{
			{Account: "602", Closing: m.MustParse("-10000")}, {Account: "668", Closing: m.MustParse("-200")}}, "10200", "10200", "0", 0, 1},
		{"strata", []ledger.Turnover{{Account: "518", Closing: m.MustParse("900")}}, "-900", "0", "0", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, rev, posted, add, sub := corpTaxBooks(tt.acc, c)
			if !res.Equal(m.MustParse(tt.result)) || !rev.Equal(m.MustParse(tt.revenue)) || !posted.Equal(m.MustParse(tt.posted)) || len(add) != tt.add || len(sub) != tt.sub {
				t.Fatalf("výsledok %s výnosy %s daň %s +%v -%v", res, rev, posted, add, sub)
			}
		})
	}
}

func TestCorpTax(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	// výnosy 20 000, reprezentácia 500 (nedaňová), služby 4 500
	for _, l := range [][]ledger.Line{
		{{Account: "311", Debit: m.MustParse("20000")}, {Account: "602", Credit: m.MustParse("20000")}},
		{{Account: "513", Debit: m.MustParse("500")}, {Account: "321", Credit: m.MustParse("500")}},
		{{Account: "518", Debit: m.MustParse("4500")}, {Account: "321", Credit: m.MustParse("4500")}},
	} {
		if _, err := a.SaveInternal(ctx, c.ID, 2026, InternalDoc{Date: invoice.MustDate("2026-06-30"), Text: "Doklad", Lines: l}); err != nil {
			t.Fatal(err)
		}
	}
	ct, err := a.CorpTaxFor(ctx, c.ID, 2026)
	if err != nil {
		t.Fatal(err)
	}
	// základ 15 000 + 500, mikrodaňovník, 10 % = 1 550
	if !ct.Input.Result.Equal(m.MustParse("15000")) || len(ct.Input.BooksAdd) != 1 || !ct.Base.Equal(m.MustParse("15500")) || !ct.Due.Equal(m.MustParse("1550")) || !ct.Micro || ct.Rate != 10 {
		t.Fatalf("%+v", ct.Result)
	}
	lim := m.MustParse("3000")
	ct, err = a.SaveCorpTax(ctx, c.ID, 2026, dppo.Input{
		Result: m.MustParse("999999"), Add: []dppo.Item{{Text: "  Neuhradené služby  ", Amount: m.MustParse("100")}},
		Losses: []dppo.Carry{{Year: 2024, Left: m.MustParse("5000")}}, LossLimit: &lim, Prepaid: m.MustParse("200")})
	if err != nil {
		t.Fatal(err)
	}
	// (15 600 − 3 000) × 10 % = 1 260; výsledok z požiadavky sa ignoruje
	if !ct.Due.Equal(m.MustParse("1260")) || !ct.Balance.Equal(m.MustParse("1060")) || ct.Input.Add[0].Text != "Neuhradené služby" {
		t.Fatalf("%+v", ct.Result)
	}
	again, err := a.CorpTaxFor(ctx, c.ID, 2026)
	if err != nil || !again.Due.Equal(ct.Due) || len(again.Input.Losses) != 1 {
		t.Fatalf("%+v %v", again.Input, err)
	}
	if other, _ := a.CorpTaxFor(ctx, c.ID, 2025); len(other.Input.Add) != 0 {
		t.Fatal("úpravy sú pre rok")
	}
	if _, err := a.SaveCorpTax(ctx, c.ID, 2026, dppo.Input{Sub: []dppo.Item{{Text: "", Amount: m.MustParse("1")}}}); !fieldErr(err, "sub.0.text") {
		t.Fatalf("chyba %v", err)
	}
	if _, err := a.CorpTaxFor(ctx, c.ID, 2019); !fieldErr(err, "year") {
		t.Fatalf("rok bez sadzieb: %v", err)
	}
}
