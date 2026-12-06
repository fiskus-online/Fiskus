package stock

import (
	"errors"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func m(s string) money.Dec { return money.MustParse(s) }

func doc(id int64, k Kind, date string, lines ...Line) Doc {
	d := Doc{ID: id, Number: k.Prefix() + string(rune('0'+id)), Kind: k, Date: invoice.MustDate(date), Warehouse: "HL", Lines: lines}
	if err := d.Validate(); err != nil {
		panic(err)
	}
	return d
}

func ln(q, cost string) Line {
	return Line{ItemID: 1, Name: "Kábel", Unit: "m", Quantity: m(q), UnitCost: m(cost)}
}

func TestValuate(t *testing.T) {
	docs := []Doc{
		doc(1, Receipt, "2026-01-05", ln("100", "1.00")),
		doc(2, Receipt, "2026-01-10", ln("50", "1.30")),
		// výdaj v ten istý deň ako príjem ide po príjme
		doc(3, Issue, "2026-01-10", ln("30", "0")),
		doc(4, Count, "2026-02-01", ln("-2", "0")),
		doc(5, Issue, "2026-02-10", ln("118", "0")), // posledné kusy: celý zostatok
	}
	cards, costed, probs := Valuate(docs, Average)
	c := cards[Key{"HL", 1}]
	if len(probs) != 0 || !c.Quantity.IsZero() || !c.Value.IsZero() {
		t.Fatalf("stav: %+v %v", c, probs)
	}
	byID := map[int64]Doc{}
	for _, d := range costed {
		byID[d.ID] = d
	}
	cases := []struct {
		id         int64
		total, avg string
	}{
		{3, "33.00", "1.10"}, // (100 + 65) / 150 = 1,10
		{4, "2.20", "1.10"},  // manko 2 × 1,10
		{5, "129.80", ""},    // 165 − 33 − 2,20
	}
	for _, tc := range cases {
		l := byID[tc.id].Lines[0]
		if l.Total.String() != tc.total || (tc.avg != "" && l.UnitCost.String() != tc.avg) {
			t.Errorf("doklad %d: %s %s", tc.id, l.Total, l.UnitCost)
		}
	}
	if len(c.Moves) != 5 || c.Moves[2].Balance.String() != "120.00" || c.Moves[2].Value.String() != "132.00" {
		t.Errorf("pohyby: %+v", c.Moves)
	}
	if docs[2].Lines[0].Total.String() != "0.00" {
		t.Error("vstupné doklady sa nemajú meniť")
	}

	// výdaj nad stav a vrátenie priemernou cenou
	ret := doc(7, Receipt, "2026-03-02", ln("5", "9.99"))
	ret.Return = true
	_ = ret.Validate()
	cards, costed, probs = Valuate([]Doc{
		doc(1, Receipt, "2026-03-01", ln("10", "2.00")),
		ret,
		doc(6, Issue, "2026-03-03", ln("20", "0")),
	}, Average)
	if len(probs) != 1 || costed[1].Lines[0].Total.String() != "10.00" || costed[2].Lines[0].Total.String() != "40.00" ||
		cards[Key{"HL", 1}].Quantity.String() != "-5.00" {
		t.Errorf("nad stav: %v %+v %+v", probs, costed, cards[Key{"HL", 1}])
	}
}

func TestValidateAndNumber(t *testing.T) {
	d := Doc{Kind: Issue, Date: invoice.MustDate("2026-01-01"), Warehouse: "HL", Lines: []Line{{ItemID: 1, Quantity: m("-1")}}}
	if err := d.Validate(); err == nil {
		t.Error("záporný výdaj")
	}
	d = Doc{Kind: "x"}
	if err := d.Validate(); err == nil {
		t.Error("neznámy druh")
	}
	docs := []Doc{{Number: "PR2026001"}, {Number: "PR2026007"}, {Number: "VY2026002"}, {Number: "PR2025009"}}
	if n := NextNumber(docs, Receipt, 2026); n != "PR2026008" {
		t.Errorf("číslo: %s", n)
	}
	if n := NextNumber(docs, Count, 2026); n != "IR2026001" {
		t.Errorf("číslo: %s", n)
	}
}

func TestFIFOAndTransfer(t *testing.T) {
	tr := Doc{ID: 9, Number: "PS1", Kind: Transfer, Date: invoice.MustDate("2026-01-20"), Warehouse: "HL", To: "ZV",
		Lines: []Line{{ItemID: 1, Name: "Kábel", Unit: "m", Quantity: m("30")}}}
	if err := tr.Validate(); err != nil {
		t.Fatal(err)
	}
	docs := []Doc{
		doc(1, Receipt, "2026-01-05", ln("100", "1.00")),
		doc(2, Receipt, "2026-01-10", ln("50", "1.30")),
		doc(3, Issue, "2026-01-15", ln("110", "0")), // FIFO: 100 × 1,00 + 10 × 1,30
		tr, // FIFO: 30 × 1,30
	}
	cases := []struct {
		m             Method
		issue, transf string
		hl, zv        string
	}{
		{FIFO, "113.00", "39.00", "13.00", "39.00"},
		{Average, "121.00", "33.00", "11.00", "33.00"},
	}
	for _, tc := range cases {
		cards, costed, probs := Valuate(docs, tc.m)
		by := map[int64]Doc{}
		for _, d := range costed {
			by[d.ID] = d
		}
		hl, zv := cards[Key{"HL", 1}], cards[Key{"ZV", 1}]
		if len(probs) != 0 || by[3].Total.String() != tc.issue || by[9].Total.String() != tc.transf ||
			hl.Quantity.String() != "10.00" || hl.Value.String() != tc.hl || zv.Quantity.String() != "30.00" || zv.Value.String() != tc.zv {
			t.Errorf("%s: výdaj %s presun %s HL %s/%s ZV %s/%s %v", tc.m, by[3].Total, by[9].Total, hl.Quantity, hl.Value, zv.Quantity, zv.Value, probs)
		}
	}
	bad := Doc{Kind: Transfer, Date: invoice.MustDate("2026-01-01"), Warehouse: "HL", To: "HL", Lines: []Line{{ItemID: 1, Quantity: m("1")}}}
	if err := bad.Validate(); err == nil {
		t.Error("presun do toho istého skladu")
	}
}

// Výdaj nad stav a neskorší príjem: obe metódy musia spolu oceniť výdaje
// celou obstarávacou cenou a hodnota karty pri nulovom stave je nula.
func TestShortageThenReceipt(t *testing.T) {
	docs := []Doc{
		doc(1, Issue, "2026-02-01", ln("2", "0")),
		doc(2, Receipt, "2026-02-03", ln("10", "1.00")),
		doc(3, Issue, "2026-02-05", ln("8", "0")),
	}
	for _, meth := range []Method{FIFO, Average} {
		cards, costed, probs := Valuate(docs, meth)
		sum := money.Zero
		for _, d := range costed {
			if d.Kind == Issue {
				sum = sum.Add(d.Total)
			}
		}
		c := cards[Key{"HL", 1}]
		if sum.String() != "10.00" || !c.Quantity.IsZero() || !c.Value.IsZero() || len(probs) != 1 {
			t.Errorf("%s: výdaje %s, stav %s/%s, problémy %v", meth, sum, c.Quantity, c.Value, probs)
		}
	}
}

func TestDocPurchase(t *testing.T) {
	tests := []struct {
		name string
		d    Doc
		want int64
	}{
		{"príjemka k faktúre", Doc{Kind: Receipt, LinkKind: "purchase", LinkID: 7}, 7},
		{"príjemka z objednávky s faktúrou", Doc{Kind: Receipt, LinkKind: "porder", LinkID: 3, PurchaseID: 9}, 9},
		{"príjemka z objednávky bez faktúry", Doc{Kind: Receipt, LinkKind: "porder", LinkID: 3}, 0},
		{"vrátenie", Doc{Kind: Receipt, Return: true, LinkKind: "purchase", LinkID: 7}, 0},
		{"výdajka", Doc{Kind: Issue, LinkKind: "purchase", LinkID: 7}, 0},
		{"bez väzby", Doc{Kind: Receipt, PurchaseID: 4}, 0},
	}
	for _, tt := range tests {
		if got := tt.d.Purchase(); got != tt.want {
			t.Errorf("%s: %d, chcem %d", tt.name, got, tt.want)
		}
	}
}

func TestExtraCosts(t *testing.T) {
	d := func(s string) money.Dec { return money.MustParse(s) }
	line := func(item int64, qty, cost string) Line {
		return Line{ItemID: item, Quantity: d(qty), UnitCost: d(cost)}
	}
	tests := []struct {
		name   string
		doc    Doc
		extras []string // podiely riadkov
		totals []string // hodnota riadkov vrátane podielu
		by     ExtraBy
		field  string // očakávaná chyba poľa
	}{
		{name: "bez vedľajších nákladov",
			doc:    Doc{Kind: Receipt, Lines: []Line{line(1, "10", "5")}},
			extras: []string{"0"}, totals: []string{"50"}},
		// 100 + 300 = 400; clo a doprava 60 → 15 a 45
		{name: "podľa hodnoty",
			doc:    Doc{Kind: Receipt, Extra: d("60"), Lines: []Line{line(1, "10", "10"), line(2, "100", "3")}},
			extras: []string{"15", "45"}, totals: []string{"115", "345"}, by: ExtraByValue},
		// 10 ks a 100 ks → 60 × 10/110 = 5,45 a 54,55
		{name: "podľa množstva",
			doc:    Doc{Kind: Receipt, Extra: d("60"), ExtraBy: ExtraByQuantity, Lines: []Line{line(1, "10", "10"), line(2, "100", "3")}},
			extras: []string{"5.45", "54.55"}, totals: []string{"105.45", "354.55"}, by: ExtraByQuantity},
		// tri rovnaké riadky a 10 €: 3,33 + 3,33 + 3,33 = 9,99; cent navyše dostane prvý
		{name: "zvyšok po zaokrúhlení",
			doc:    Doc{Kind: Receipt, Extra: d("10"), Lines: []Line{line(1, "1", "20"), line(2, "1", "20"), line(3, "1", "20")}},
			extras: []string{"3.34", "3.33", "3.33"}, totals: []string{"23.34", "23.33", "23.33"}, by: ExtraByValue},
		// vzorky zadarmo: hodnota nulová, rozpočíta sa podľa množstva
		{name: "nulová hodnota",
			doc:    Doc{Kind: Receipt, Extra: d("12"), Lines: []Line{line(1, "1", "0"), line(2, "3", "0")}},
			extras: []string{"3", "9"}, totals: []string{"3", "9"}, by: ExtraByValue},
		{name: "výdajka vedľajšie náklady nemá",
			doc:    Doc{Kind: Issue, Extra: d("60"), ExtraBy: ExtraByQuantity, Lines: []Line{line(1, "10", "0")}},
			extras: []string{"0"}, totals: []string{"0"}},
		{name: "vrátenie od odberateľa ich nemá",
			doc:    Doc{Kind: Receipt, Return: true, Extra: d("60"), Lines: []Line{line(1, "10", "0")}},
			extras: []string{"0"}, totals: []string{"0"}},
		{name: "záporné", doc: Doc{Kind: Receipt, Extra: d("-1"), Lines: []Line{line(1, "1", "1")}}, field: "extra"},
		{name: "neznámy kľúč", doc: Doc{Kind: Receipt, Extra: d("5"), ExtraBy: "weight", Lines: []Line{line(1, "1", "1")}}, field: "extraBy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := tt.doc
			doc.Date, doc.Warehouse = invoice.MustDate("2026-03-01"), "HL"
			err := doc.Validate()
			if tt.field != "" {
				var ve *invoice.ValidationError
				if !errors.As(err, &ve) || ve.Fields[0].Field != tt.field {
					t.Fatalf("chyba = %v, chcem pole %s", err, tt.field)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if doc.ExtraBy != tt.by {
				t.Errorf("kľúč %q, chcem %q", doc.ExtraBy, tt.by)
			}
			sum := money.Zero
			for i, l := range doc.Lines {
				if !l.Extra.Equal(d(tt.extras[i])) || !l.Total.Equal(d(tt.totals[i])) {
					t.Errorf("riadok %d: podiel %s, hodnota %s; chcem %s a %s", i, l.Extra, l.Total, tt.extras[i], tt.totals[i])
				}
				sum = sum.Add(l.Extra)
			}
			if !sum.Equal(doc.Extra) {
				t.Errorf("súčet podielov %s ≠ vedľajšie náklady %s", sum, doc.Extra)
			}
		})
	}

	// ocenenie: príjem 10 ks po 10 € + 15 € vedľajších nákladov → priemerná cena 11,50
	rc := Doc{ID: 1, Kind: Receipt, Date: invoice.MustDate("2026-03-01"), Warehouse: "HL", Extra: d("15"), Lines: []Line{line(1, "10", "10")}}
	is := Doc{ID: 2, Kind: Issue, Date: invoice.MustDate("2026-03-02"), Warehouse: "HL", Lines: []Line{line(1, "4", "0")}}
	for _, x := range []*Doc{&rc, &is} {
		if err := x.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	cards, docs, _ := Valuate([]Doc{rc, is}, Average)
	c := cards[Key{"HL", 1}]
	if !c.AvgCost.Equal(d("11.5")) || !c.Value.Equal(d("69")) || !docs[1].Lines[0].Total.Equal(d("46")) || !docs[0].Total.Equal(d("115")) {
		t.Errorf("ocenenie: priemer %s, hodnota %s, výdaj %s, príjemka %s", c.AvgCost, c.Value, docs[1].Lines[0].Total, docs[0].Total)
	}
	// opätovná kontrola dokladu podiely nezdvojí
	if err := rc.Validate(); err != nil || !rc.Lines[0].Total.Equal(d("115")) {
		t.Errorf("druhá kontrola: %v, hodnota %s", err, rc.Lines[0].Total)
	}
}
