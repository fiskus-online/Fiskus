package dppo

import (
	"errors"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
)

func d(s string) m.Dec { return m.MustParse(s) }

func ptr(s string) *m.Dec { v := d(s); return &v }

func TestCompute(t *testing.T) {
	tests := []struct {
		name                        string
		in                          Input
		rate                        int
		micro                       bool
		base, due, balance, newCred string
		lossUsed, credUsed, advance string
		advKind                     string
	}{
		{name: "malá firma 10 %, minimálna daň nižšia",
			in:   Input{Year: 2026, Result: d("12000"), Revenue: d("95000"), Prepaid: d("500")},
			rate: 10, base: "12000", due: "1200", balance: "700", newCred: "0", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "strata: platí sa minimálna daň podľa príjmov",
			in:   Input{Year: 2026, Result: d("-3000"), Revenue: d("120000")},
			rate: 21, base: "-3000", due: "960", balance: "960", newCred: "960", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "nedaňové náklady z rozvrhu a ručné položky",
			in: Input{Year: 2026, Result: d("10000"), Revenue: d("300000"), BooksAdd: []Item{{Text: "513 Reprezentácia", Amount: d("400")}},
				Add: []Item{{Text: "Neuhradené služby", Amount: d("150")}}, Sub: []Item{{Text: "Úhrada vlaňajších služieb", Amount: d("50.004")}}},
			rate: 21, base: "10500", due: "2205", balance: "2205", newCred: "0", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "nedaňové účty z rozvrhu vypnuté",
			in:   Input{Year: 2026, Result: d("10000"), Revenue: d("300000"), BooksAdd: []Item{{Text: "513 Reprezentácia", Amount: d("400")}}, IgnoreBook: true},
			rate: 21, base: "10000", due: "2100", balance: "2100", newCred: "0", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "strata: nie mikrodaňovník najviac polovica základu, od najstaršej",
			in: Input{Year: 2026, Result: d("22000"), Revenue: d("200000"),
				Losses: []Carry{{Year: 2025, Left: d("15000")}, {Year: 2023, Left: d("4000")}, {Year: 2020, Left: d("9000")}}},
			rate: 21, base: "22000", lossUsed: "11000", due: "2310", balance: "2310", newCred: "0", credUsed: "0", advance: "0"},
		{name: "strata: mikrodaňovník do výšky základu",
			in:   Input{Year: 2026, Result: d("8000"), Revenue: d("40000"), Losses: []Carry{{Year: 2024, Left: d("15000")}}},
			rate: 10, micro: true, base: "8000", lossUsed: "8000", due: "340", balance: "340", newCred: "340", credUsed: "0", advance: "0"},
		{name: "strata: mikrodaňovník podľa príjmov, ale daňovník zvolil nie",
			in:   Input{Year: 2026, Result: d("8000"), Revenue: d("40000"), Micro: MicroNo, Losses: []Carry{{Year: 2024, Left: d("15000")}}},
			rate: 10, base: "8000", lossUsed: "4000", due: "400", balance: "400", newCred: "0", credUsed: "0", advance: "0"},
		{name: "strata: odpočítať najviac",
			in:   Input{Year: 2026, Result: d("8000"), Revenue: d("40000"), Losses: []Carry{{Year: 2024, Left: d("15000")}}, LossLimit: ptr("1000")},
			rate: 10, micro: true, base: "8000", lossUsed: "1000", due: "700", balance: "700", newCred: "0", credUsed: "0", advance: "0"},
		{name: "zápočet minimálnej dane na časť nad minimálnu daň",
			in: Input{Year: 2026, Result: d("14285.71"), Revenue: d("400000"),
				Credits: []Carry{{Year: 2025, Left: d("1720")}, {Year: 2022, Left: d("500")}}},
			rate: 21, base: "14285.71", due: "1920", balance: "1920", newCred: "0", lossUsed: "0", credUsed: "1080", advance: "0"},
		{name: "polovičná minimálna daň",
			in:   Input{Year: 2026, Result: d("0"), Revenue: d("600000"), MinTax: MinTaxHalf},
			rate: 21, base: "0", due: "1920", balance: "1920", newCred: "1920", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "minimálna daň sa neplatí",
			in:   Input{Year: 2026, Result: d("-100"), Revenue: d("600000"), MinTax: MinTaxNone, Prepaid: d("300")},
			rate: 21, base: "-100", due: "0", balance: "-300", newCred: "0", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "nad 5 mil. € 24 % a mesačné preddavky",
			in:   Input{Year: 2026, Result: d("100000"), Revenue: d("5000000.01")},
			rate: 24, base: "100000", due: "24000", balance: "24000", newCred: "0", lossUsed: "0", credUsed: "0", advance: "2000", advKind: "month"},
		{name: "presne 5 mil. € ešte 21 %, štvrťročné preddavky, úľava",
			in:   Input{Year: 2026, Result: d("50000"), Revenue: d("5000000"), Reliefs: d("500")},
			rate: 21, base: "50000", due: "10000", balance: "10000", newCred: "0", lossUsed: "0", credUsed: "0", advance: "2500", advKind: "quarter"},
		{name: "zdaniteľné príjmy iné ako výnosy",
			in:   Input{Year: 2026, Result: d("1000"), Revenue: d("120000"), TaxableRevenue: ptr("99000")},
			rate: 10, base: "1000", due: "960", balance: "960", newCred: "860", lossUsed: "0", credUsed: "0", advance: "0"},
		{name: "2025: nad 5 mil. € minimálna daň 3 840",
			in:   Input{Year: 2025, Result: d("-1"), Revenue: d("6000000")},
			rate: 24, base: "-1", due: "3840", balance: "3840", newCred: "3840", lossUsed: "0", credUsed: "0", advance: "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Compute(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			loss, cred := m.Zero, m.Zero
			for _, u := range r.LossUsed {
				loss = loss.Add(u.Used)
			}
			for _, u := range r.Credits {
				cred = cred.Add(u.Used)
			}
			if r.Rate != tt.rate || r.Micro != tt.micro || !r.Base.Equal(d(tt.base)) || !r.Due.Equal(d(tt.due)) || !r.Balance.Equal(d(tt.balance)) ||
				!r.NewCredit.Equal(d(tt.newCred)) || !loss.Equal(d(tt.lossUsed)) || !cred.Equal(d(tt.credUsed)) ||
				!r.Advance.Amount.Equal(d(tt.advance)) || r.Advance.Kind != tt.advKind {
				t.Fatalf("sadzba %d mikro %v základ %s daň %s saldo %s nový zápočet %s strata %s zápočet %s preddavok %s %q",
					r.Rate, r.Micro, r.Base, r.Due, r.Balance, r.NewCredit, loss, cred, r.Advance.Amount, r.Advance.Kind)
			}
			if last := r.Rows[len(r.Rows)-1]; !last.Final || last.Key != "balance" {
				t.Fatalf("posledný riadok %+v", last)
			}
		})
	}
}

func TestLossOrderAndExpiry(t *testing.T) {
	r, err := Compute(Input{Year: 2026, Result: d("22000"), Revenue: d("200000"),
		Losses: []Carry{{Year: 2025, Left: d("15000")}, {Year: 2023, Left: d("4000")}, {Year: 2020, Left: d("9000")}}})
	if err != nil {
		t.Fatal(err)
	}
	// 2020 je po lehote; 2023 celá, zvyšok limitu 7 000 z roku 2025
	if len(r.LossUsed) != 2 || r.LossUsed[0].Year != 2023 || !r.LossUsed[0].Used.Equal(d("4000")) || r.LossUsed[0].Last != 2028 ||
		!r.LossUsed[1].Used.Equal(d("7000")) || !r.LossUsed[1].Left.Equal(d("8000")) {
		t.Fatalf("%+v", r.LossUsed)
	}
	if len(r.Notes) != 1 {
		t.Fatalf("%v", r.Notes)
	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name  string
		in    Input
		field string
	}{
		{"položka bez textu", Input{Year: 2026, Add: []Item{{Text: "", Amount: d("1")}}}, "add.0.text"},
		{"položka so zápornou sumou", Input{Year: 2026, Sub: []Item{{Text: "x", Amount: d("-1")}}}, "sub.0.amount"},
		{"strata z roku priznania", Input{Year: 2026, Losses: []Carry{{Year: 2026, Left: d("1")}}}, "losses.0.year"},
		{"strata dvakrát", Input{Year: 2026, Losses: []Carry{{Year: 2025, Left: d("1")}, {Year: 2025, Left: d("2")}}}, "losses.1.year"},
		{"zápočet bez sumy", Input{Year: 2026, Credits: []Carry{{Year: 2025, Left: d("0")}}}, "credits.0.left"},
		{"neznámy mikrodaňovník", Input{Year: 2026, Micro: "maybe"}, "micro"},
		{"neznáma minimálna daň", Input{Year: 2026, MinTax: "x"}, "minTax"},
		{"záporné preddavky", Input{Year: 2026, Prepaid: d("-1")}, "prepaid"},
		{"záporné príjmy", Input{Year: 2026, TaxableRevenue: ptr("-1")}, "taxableRevenue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ve *invoice.ValidationError
			if err := Check(tt.in); !errors.As(err, &ve) || len(ve.Fields) != 1 || ve.Fields[0].Field != tt.field {
				t.Fatalf("chyba %v", err)
			}
		})
	}
	if _, err := Compute(Input{Year: 2019}); !errors.Is(err, ErrYear) {
		t.Fatalf("rok: %v", err)
	}
}
