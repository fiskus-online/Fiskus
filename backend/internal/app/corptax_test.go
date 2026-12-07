package app

import (
	"strings"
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

func TestCarryFrom(t *testing.T) {
	d := m.MustParse
	tests := []struct {
		name            string
		prev            dppo.Result
		losses, credits []dppo.Carry
	}{
		{"nič nezostalo", dppo.Result{Base: d("100")}, []dppo.Carry{}, []dppo.Carry{}},
		{"zostatok straty a nová minimálna daň", dppo.Result{Base: d("100"), NewCredit: d("240"),
			LossUsed: []dppo.Used{{Year: 2021, Used: d("10"), Left: d("90"), Last: 2026}, {Year: 2024, Used: d("0"), Left: d("500"), Last: 2029}, {Year: 2023, Left: d("0"), Last: 2028}}},
			[]dppo.Carry{{Year: 2024, Left: d("500")}}, []dppo.Carry{{Year: 2026, Left: d("240")}}},
		{"nová strata a zostatok zápočtu", dppo.Result{Base: d("-3000"), NewCredit: d("960"),
			Credits: []dppo.Used{{Year: 2025, Left: d("100"), Last: 2028}, {Year: 2023, Left: d("50"), Last: 2026}}},
			[]dppo.Carry{{Year: 2026, Left: d("3000")}}, []dppo.Carry{{Year: 2025, Left: d("100")}, {Year: 2026, Left: d("960")}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := carryFrom(tt.prev, 2027)
			if c.Year != 2026 || len(c.Losses) != len(tt.losses) || len(c.Credits) != len(tt.credits) {
				t.Fatalf("%+v", c)
			}
			for i := range tt.losses {
				if c.Losses[i].Year != tt.losses[i].Year || !c.Losses[i].Left.Equal(tt.losses[i].Left) {
					t.Fatalf("straty %+v", c.Losses)
				}
			}
			for i := range tt.credits {
				if c.Credits[i].Year != tt.credits[i].Year || !c.Credits[i].Left.Equal(tt.credits[i].Left) {
					t.Fatalf("zápočty %+v", c.Credits)
				}
			}
		})
	}
}

func TestPostCorpTaxAndPrev(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	post := func(year int, date string, lines []ledger.Line) {
		t.Helper()
		if _, err := a.SaveInternal(ctx, c.ID, year, InternalDoc{Date: invoice.MustDate(date), Text: "Doklad", Lines: lines}); err != nil {
			t.Fatal(err)
		}
	}
	// 2025: strata 2 000 pri výnosoch 1 000 → minimálna daň 340
	post(2025, "2025-06-30", []ledger.Line{{Account: "311", Debit: m.MustParse("1000")}, {Account: "602", Credit: m.MustParse("1000")}})
	post(2025, "2025-06-30", []ledger.Line{{Account: "518", Debit: m.MustParse("3000")}, {Account: "321", Credit: m.MustParse("3000")}})
	// 2026: zisk 20 000
	post(2026, "2026-06-30", []ledger.Line{{Account: "311", Debit: m.MustParse("20000")}, {Account: "602", Credit: m.MustParse("20000")}})

	// minulý rok nie je uložený → žiadny návrh
	if ct, err := a.CorpTaxFor(ctx, c.ID, 2026); err != nil || ct.Prev != nil {
		t.Fatalf("%+v %v", ct.Prev, err)
	}
	if _, err := a.SaveCorpTax(ctx, c.ID, 2025, dppo.Input{}); err != nil {
		t.Fatal(err)
	}
	ct, err := a.CorpTaxFor(ctx, c.ID, 2026)
	if err != nil || ct.Prev == nil || ct.Prev.Year != 2025 || len(ct.Prev.Losses) != 1 || !ct.Prev.Losses[0].Left.Equal(m.MustParse("2000")) ||
		len(ct.Prev.Credits) != 1 || !ct.Prev.Credits[0].Left.Equal(m.MustParse("340")) {
		t.Fatalf("%+v %v", ct.Prev, err)
	}

	// zaúčtovanie 2025: minimálna daň 340 na 591/341
	ct, err = a.PostCorpTax(ctx, c.ID, 2025)
	if err != nil || ct.Posted == "" || !ct.PostedAmount.Equal(m.MustParse("340")) || !ct.TaxPosted.Equal(m.MustParse("340")) || !ct.Input.Result.Equal(m.MustParse("-2000")) {
		t.Fatalf("%+v %v", ct, err)
	}
	book, _ := a.Ledger(ctx, c.ID, 2025)
	bal := map[string]m.Dec{}
	for _, t := range book.Accounts {
		bal[t.Account] = t.Closing
	}
	if !bal["591"].Equal(m.MustParse("340")) || !bal["341"].Equal(m.MustParse("-340")) {
		t.Fatalf("591 %s 341 %s", bal["591"], bal["341"])
	}
	// zmena výpočtu → poznámka; nové zaúčtovanie doklad nahradí
	num := ct.Posted
	if ct, err = a.SaveCorpTax(ctx, c.ID, 2025, dppo.Input{MinTax: dppo.MinTaxHalf}); err != nil || len(ct.Notes) < 2 {
		t.Fatalf("%v %v", ct.Notes, err)
	}
	if ct, err = a.PostCorpTax(ctx, c.ID, 2025); err != nil || ct.Posted != num || !ct.PostedAmount.Equal(m.MustParse("170")) {
		t.Fatalf("%s %s %v", ct.Posted, ct.PostedAmount, err)
	}
	d, _ := a.loadLedger(ctx, c.ID, 2025)
	n := 0
	for _, x := range d.Internal {
		if x.Tax {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("dokladov dane %d", n)
	}
	// nulová daň sa neúčtuje
	if _, err := a.SaveCorpTax(ctx, c.ID, 2025, dppo.Input{MinTax: dppo.MinTaxNone}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.PostCorpTax(ctx, c.ID, 2025); !fieldErr(err, "due") {
		t.Fatalf("chyba %v", err)
	}
}

func TestCorpTaxXML(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.DIC, c.ICO, c.Street, c.City, c.Zip = "2020372640", "36123455", "Hlavná 12", "Zvolen", "960 01"
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	a.Today = func() invoice.Date { return invoice.MustDate("2026-03-20") }
	if _, err := a.SaveInternal(ctx, c.ID, 2025, InternalDoc{Date: invoice.MustDate("2025-06-30"), Text: "Tržby",
		Lines: []ledger.Line{{Account: "311", Debit: m.MustParse("20000")}, {Account: "602", Credit: m.MustParse("20000")}}}); err != nil {
		t.Fatal(err)
	}
	// bez kódu SK NACE sa XML nezostaví
	if _, _, err := a.CorpTaxXML(ctx, c.ID, 2025); !fieldErr(err, "nace") {
		t.Fatalf("chyba %v", err)
	}
	if _, err := a.SaveCorpTax(ctx, c.ID, 2025, dppo.Input{NACE: "620"}); !fieldErr(err, "nace") {
		t.Fatalf("krátky kód: %v", err)
	}
	ct, err := a.SaveCorpTax(ctx, c.ID, 2025, dppo.Input{NACE: " 62.01.0 ", Activity: "Počítačové programovanie", Prepaid: m.MustParse("500")})
	if err != nil || !ct.XML || ct.Input.NACE != "62.01.0" {
		t.Fatalf("%+v %v", ct.Input, err)
	}
	data, name, err := a.CorpTaxXML(ctx, c.ID, 2025)
	if err != nil || name != "dppo-2025.xml" {
		t.Fatalf("%s %v", name, err)
	}
	// 20 000 × 10 % = 2 000, mikrodaňovník, preddavky 500 → 1 500 na úhradu
	for _, want := range []string{"<dic>2020372640</dic>", "<ulica>Hlavná</ulica><cislo>12</cislo><psc>96001</psc>", "<k1>62</k1><k2>01</k2><k3>0</k3>",
		"<mikrodanovnikPar2w>1</mikrodanovnikPar2w>", "<r100>20000.00</r100>", "<r550>10.00</r550>", "<r600>2000.00</r600>", "<r810>340.00</r810>",
		"<r1010>500.00</r1010>", "<r1100>1500.00</r1100>", "<datumVyhlasenia>20.3.2026</datumVyhlasenia>"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("chýba %s", want)
		}
	}
	// rok 2026 ešte nemá tlačivo
	if ct, _ := a.CorpTaxFor(ctx, c.ID, 2026); ct.XML {
		t.Error("2026 nemá ponúkať XML")
	}
	if _, _, err := a.CorpTaxXML(ctx, c.ID, 2026); !fieldErr(err, "year") {
		t.Fatalf("chyba %v", err)
	}
}
