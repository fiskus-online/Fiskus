package calloff

import (
	"errors"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func dt(s string) invoice.Date {
	if s == "" {
		return invoice.Date{}
	}
	return invoice.MustDate(s)
}

func base() Entry {
	return Entry{Side: SideOut, Partner: " Stroje Brno s.r.o. ", VATID: "cz 12345678", Sent: dt("2026-03-10"), Arrived: dt("2026-03-12"),
		Goods: "Ložiská 6204", Value: money.MustParse("1500.555")}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(*Entry)
		field string
	}{
		{"platný záznam", func(e *Entry) {}, ""},
		{"odberateľ v tuzemsku", func(e *Entry) { e.Side = SideIn; e.VATID = "DE811907980" }, ""},
		{"bez strany", func(e *Entry) { e.Side = "" }, "side"},
		{"bez názvu", func(e *Entry) { e.Partner = " " }, "partner"},
		{"IČ DPH bez štátu", func(e *Entry) { e.VATID = "12345678" }, "vatId"},
		{"slovenské IČ DPH", func(e *Entry) { e.VATID = "SK2020123456" }, "vatId"},
		{"štát mimo EÚ", func(e *Entry) { e.VATID = "CH123456789" }, "vatId"},
		{"bez odoslania", func(e *Entry) { e.Sent = dt("") }, "sent"},
		{"príchod pred odoslaním", func(e *Entry) { e.Arrived = dt("2026-03-09") }, "arrived"},
		{"bez tovaru", func(e *Entry) { e.Goods = "" }, "goods"},
		{"záporná hodnota", func(e *Entry) { e.Value = money.MustParse("-1") }, "value"},
		{"nahradenie bez názvu", func(e *Entry) { e.ReplacedOn = dt("2026-05-01"); e.NewVATID = "CZ87654321" }, "newPartner"},
		{"nahradenie v inom štáte", func(e *Entry) { e.ReplacedOn = dt("2026-05-01"); e.NewPartner = "X"; e.NewVATID = "PL1234567890" }, "newVatId"},
		{"nahradenie tým istým", func(e *Entry) { e.ReplacedOn = dt("2026-05-01"); e.NewPartner = "X"; e.NewVATID = "CZ12345678" }, "newVatId"},
		{"nahradenie po lehote", func(e *Entry) { e.ReplacedOn = dt("2027-03-13"); e.NewPartner = "X"; e.NewVATID = "CZ87654321" }, "replacedOn"},
		{"nahradenie v posledný deň", func(e *Entry) { e.ReplacedOn = dt("2027-03-12"); e.NewPartner = "X"; e.NewVATID = "CZ87654321" }, ""},
		{"nahradenie u odberateľa", func(e *Entry) { e.Side = SideIn; e.ReplacedOn = dt("2026-05-01") }, "replacedOn"},
		{"vrátenie pred odoslaním", func(e *Entry) { e.ReturnedOn = dt("2026-03-01") }, "returnedOn"},
		{"skladovateľ bez štátu", func(e *Entry) { e.Keeper = "123" }, "keeper"},
		{"tuzemský skladovateľ", func(e *Entry) { e.Keeper = "sk2020123456" }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := base()
			tt.edit(&e)
			got, err := Normalize(e)
			var ve *invoice.ValidationError
			switch {
			case tt.field == "" && err != nil:
				t.Fatal(err)
			case tt.field != "" && (!errors.As(err, &ve) || ve.Fields[0].Field != tt.field):
				t.Fatalf("chyba %v", err)
			case tt.field == "" && (got.Partner != "Stroje Brno s.r.o." || len(got.VATID) < 10 || got.VATID[2] == ' ' || !got.Value.Equal(money.MustParse("1500.56"))):
				t.Fatalf("%+v", got)
			}
		})
	}
	// bez dátumu nahradenia sa nový odberateľ zahodí
	e := base()
	e.NewPartner, e.NewVATID = "X", "CZ87654321"
	if got, _ := Normalize(e); got.NewPartner != "" || got.NewVATID != "" {
		t.Fatalf("%+v", got)
	}
}

func TestStatus(t *testing.T) {
	tests := []struct {
		name               string
		supplied, returned string
		today, want        string
	}{
		{"v sklade", "", "", "2026-06-01", StatusOpen},
		{"lehota sa blíži", "", "", "2027-01-12", StatusSoon},
		{"posledný deň lehoty", "", "", "2027-03-12", StatusSoon},
		{"po lehote", "", "", "2027-03-13", StatusOverdue},
		{"prevzaté", "2026-09-01", "", "2028-01-01", StatusSupplied},
		{"vrátené", "", "2026-09-01", "2028-01-01", StatusReturned},
		{"časť vrátená, zvyšok prevzatý", "2026-10-01", "2026-09-01", "2028-01-01", StatusSupplied},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := base()
			e.SuppliedOn, e.ReturnedOn = dt(tt.supplied), dt(tt.returned)
			if got := e.Status(dt(tt.today)); got != tt.want {
				t.Fatalf("%s", got)
			}
		})
	}
	if d := base().Deadline(); d.String() != "2027-03-12" {
		t.Fatal(d)
	}
}

func TestSVLines(t *testing.T) {
	a := base()
	a, _ = Normalize(a)
	b := a
	b.ReplacedOn, b.NewPartner, b.NewVATID, b.ReturnedOn = dt("2026-05-05"), "Nástroje Olomouc", "CZ87654321", dt("2026-06-20")
	in := a
	in.Side = SideIn
	tests := []struct {
		name     string
		entries  []Entry
		from, to string
		want     []SVLine
	}{
		{"premiestnenie v období odoslania", []Entry{a}, "2026-03-01", "2026-03-31", []SVLine{{Country: "CZ", VATID: "12345678"}}},
		{"nič mimo obdobia", []Entry{a}, "2026-04-01", "2026-04-30", []SVLine{}},
		{"nahradenie: nový a pôvodný odberateľ", []Entry{b}, "2026-05-01", "2026-05-31", []SVLine{{Country: "CZ", VATID: "87654321", OldID: "12345678"}}},
		{"vrátenie s IČ DPH aktuálneho odberateľa", []Entry{b}, "2026-06-01", "2026-06-30", []SVLine{{Country: "CZ", VATID: "87654321", Return: true}}},
		{"štvrťrok: nahradenie aj vrátenie podľa dátumu", []Entry{b}, "2026-04-01", "2026-06-30",
			[]SVLine{{Country: "CZ", VATID: "87654321", OldID: "12345678"}, {Country: "CZ", VATID: "87654321", Return: true}}},
		{"záznam odberateľa do výkazu nejde", []Entry{in}, "2026-03-01", "2026-03-31", []SVLine{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SVLines(tt.entries, dt(tt.from), dt(tt.to))
			if len(got) != len(tt.want) {
				t.Fatalf("%+v", got)
			}
			for i, w := range tt.want {
				if g := got[i]; g.Country != w.Country || g.VATID != w.VATID || g.OldID != w.OldID || g.Return != w.Return {
					t.Fatalf("riadok %d: %+v", i, g)
				}
			}
		})
	}
}
