package dppo

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
)

func rowsOf(t *testing.T, in Input) (map[string]m.Dec, Result) {
	t.Helper()
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	return Rows(in, r), r
}

func TestRows(t *testing.T) {
	tests := []struct {
		name string
		in   Input
		want map[string]string
	}{
		{"zisk, nedaňové náklady a vlastné úpravy",
			Input{Year: 2025, Result: d("10000"), Revenue: d("300000"), BooksAdd: []Item{{Text: "513 Reprezentácia", Amount: d("400")}},
				Add: []Item{{Text: "Neuhradené služby", Amount: d("150")}}, Sub: []Item{{Text: "Úhrada vlaňajších služieb", Amount: d("50")}}, Prepaid: d("500")},
			map[string]string{"r100": "10000", "r130": "400", "r180": "150", "r200": "550", "r290": "50", "r300": "50", "r301": "10500", "r400": "10500",
				"r410": "0", "r500": "10500", "r510": "10500", "r550": "21", "r560": "300000", "r600": "2205", "r700": "2205", "r800": "2205",
				"r810": "1920", "r910": "285", "r1000": "2205", "r1010": "500", "r1040": "500", "r1050": "2205", "r1080": "2205", "r1100": "1705", "r1110": "2205"}},
		{"strata: minimálna daň a rozdiel na zápočet",
			Input{Year: 2025, Result: d("-3000"), Revenue: d("120000")},
			map[string]string{"r100": "-3000", "r301": "-3000", "r400": "-3000", "r500": "0", "r600": "0", "r800": "0", "r810": "960", "r820": "960", "r830": "960",
				"r900": "960", "r1000": "0", "r1050": "960", "r1100": "960"}},
		{"odpočet straty a zápočet minimálnej dane",
			Input{Year: 2025, Result: d("40000"), Revenue: d("400000"), Losses: []Carry{{Year: 2023, Left: d("6000"), Total: d("9000")}},
				Credits: []Carry{{Year: 2024, Left: d("1500")}}},
			// základ 40 000 − 6 000 = 34 000 × 21 % = 7 140; nad minimálnu daň 1 920 je 5 220 → zápočet 1 500
			map[string]string{"r410": "6000", "r500": "34000", "r600": "7140", "r800": "7140", "r810": "1920", "r910": "5220", "r920": "1500", "r1000": "5640", "r1050": "5640", "r1100": "5640"}},
		{"preplatok so záporným znamienkom",
			Input{Year: 2025, Result: d("1000"), Revenue: d("40000"), Prepaid: d("900")},
			map[string]string{"r600": "100", "r810": "340", "r820": "340", "r830": "240", "r1050": "340", "r1101": "-560"}},
		{"nedoplatok do 5 € sa neplatí",
			Input{Year: 2025, Result: d("1000"), Revenue: d("40000"), Prepaid: d("336")},
			map[string]string{"r1050": "340", "r1100": "0"}},
		{"minimálna daň sa neplatí: riadky 810 – 920 prázdne",
			Input{Year: 2025, Result: d("-100"), Revenue: d("600000"), MinTax: MinTaxNone},
			map[string]string{"r800": "0", "r1050": "0", "r1100": "0"}},
		{"úľava znižuje daň aj základ preddavkov",
			Input{Year: 2025, Result: d("50000"), Revenue: d("5000000"), Reliefs: d("500")},
			map[string]string{"r600": "10500", "r610": "500", "r700": "10000", "r800": "10000", "r1110": "10000"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, _ := rowsOf(t, tt.in)
			for k, want := range tt.want {
				if got, ok := rows[k]; !ok || !got.Equal(d(want)) {
					t.Errorf("%s = %s, chcem %s", k, got, want)
				}
			}
			if tt.in.MinTax == MinTaxNone {
				for _, k := range []string{"r810", "r820", "r830", "r900", "r910", "r920"} {
					if _, ok := rows[k]; ok {
						t.Errorf("%s nemá byť vyplnený", k)
					}
				}
			}
		})
	}
}

var tp = Taxpayer{DIC: "2020372640", ICO: "36123455", Name: "Stavmont Zvolen, spoločnosť s ručením obmedzeným, výroba a montáž", LegalForm: "112",
	Street: "Hlavná", Number: "12", Zip: "960 01", City: "Zvolen", Phone: "0900111222"}

func TestXML(t *testing.T) {
	in := Input{Year: 2025, Result: d("40000"), Revenue: d("400000"), NACE: "62.01.0", Activity: "Počítačové programovanie",
		BooksAdd: []Item{{Text: "513 Reprezentácia", Amount: d("400")}, {Text: "545 Pokuty", Amount: d("100")}},
		Losses:   []Carry{{Year: 2023, Left: d("6000"), Total: d("9000")}, {Year: 2021, Left: d("1000")}},
		Credits:  []Carry{{Year: 2024, Left: d("1500"), Total: d("1700")}}, Prepaid: d("2000")}
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	data, err := XML(in, r, tp, "20.3.2026")
	if err != nil {
		t.Fatal(err)
	}
	// správne utvorené XML
	if err := xml.Unmarshal(data, new(struct{ XMLName xml.Name })); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	s := string(data)
	for _, want := range []string{
		"<dic>2020372640</dic><ico>36123455</ico><pravnaForma>112</pravnaForma><typDP><rdp>1</rdp><odp>0</odp><ddp>0</ddp></typDP>",
		"<zdanovacieObdobie><od>1.1.2025</od><do>31.12.2025</do></zdanovacieObdobie>",
		"<skNace><k1>62</k1><k2>01</k2><k3>0</k3><cinnost>Počítačové programovanie</cinnost></skNace>",
		"<psc>96001</psc>", "<mikrodanovnikPar2w>0</mikrodanovnikPar2w>", "<zapocitanieMinDanePar46b5>1</zapocitanieMinDanePar46b5>",
		"<r100>40000.00</r100><r110></r110><r130>500.00</r130>", "<r400>40500.00</r400><r410>7000.00</r410><r500>33500.00</r500>",
		"<r550>21.00</r550><r560>400000.00</r560><r600>7035.00</r600><r610><text></text><suma></suma></r610>",
		"<r810>1920.00</r810><r820></r820><r830></r830><r840></r840><r900></r900><r910>5115.00</r910><r920>1500.00</r920><r1000>5535.00</r1000>",
		"<r1100>3535.00</r1100><r1101></r1101><r1110>7035.00</r1110><ddpDatum></ddpDatum><r1120></r1120>",
		"<tabA><r01></r01>", "<r06>400.00</r06>", "<r16>100.00</r16><r17>500.00</r17></tabA>",
		// straty od najstaršej v stĺpcoch 4 a 5, súčet v stĺpci 9
		"<tabDs04><datumOd>1.1.2021</datumOd><datumDo>31.12.2021</datumDo><r01>1000.00</r01><r02>1000.00</r02><r03></r03></tabDs04>",
		"<tabDs05><datumOd>1.1.2023</datumOd><datumDo>31.12.2023</datumDo><r01>9000.00</r01><r02>6000.00</r02><r03></r03></tabDs05>",
		"<tabDs09><r01></r01><r02>7000.00</r02><r03></r03></tabDs09>",
		"<obdobie1><datumOd>1.1.2024</datumOd><datumDo>31.12.2024</datumDo><vyskaKladnehoRozdielu>1700.00</vyskaKladnehoRozdielu><zapocitanaVPredObdobiach>200.00</zapocitanaVPredObdobiach><zapocitanaVDanomObdobi>1500.00</zapocitanaVDanomObdobi><zostavajucaCast></zostavajucaCast></obdobie1>",
		"<spolu><zapocitanaVDanomObdobi>1500.00</zapocitanaVDanomObdobi><zostavajucaCast></zostavajucaCast></spolu>",
		"<r4><s1>16</s1><s2>13</s2></r4>", "<datumVyhlasenia>20.3.2026</datumVyhlasenia>",
		"<vrateniePreplatku><vratit>0</vratit><sposobPlatby><poukazka>0</poukazka><ucet>0</ucet></sposobPlatby><bankovyUcet><IBAN></IBAN></bankovyUcet><datum></datum></vrateniePreplatku>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("chýba %s", want)
		}
	}
	// názov na dva riadky po 37 znakov, nič sa nestratí
	var doc struct {
		Lines []string `xml:"hlavicka>obchodneMeno>riadok"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil || len(doc.Lines) != 2 || len([]rune(doc.Lines[0])) != 37 ||
		!strings.HasPrefix(tp.Name, doc.Lines[0]+doc.Lines[1]) {
		t.Errorf("názov %q %v", doc.Lines, err)
	}
	// všetky povinné časti schémy v poradí
	order := append([]string{"hlavicka", "telo"}, rowOrder...)
	order = append(order, strings.Fields(`tabA tabB tabC1 tabC2 tabD tabE tabF tabG1 tabG2 tabG3 tabH tabI tabJ obmedzenaDanovaPovinnost tabK zdaneniePar17f
		podielyNaZiskuPar51e vynosyZoStatnychDlhopisov c7paragraf50 suhlasZasl c7r1 c7r2 c7r3 c7r4 c7r5 c7prijimatel1 osobitneZaznamy opravnenaOsoba pocetPriloh
		datumVyhlasenia platenieDanePar17f vrateniePreplatku prilPar13aA13b`)...)
	pos := -1
	for _, el := range order {
		i := strings.Index(s, "<"+el+">")
		if i <= pos {
			t.Fatalf("prvok %s chýba alebo je mimo poradia", el)
		}
		pos = i
	}
	for el, n := range map[string]int{"<splatka>": 5, "<druh>": 18, "<tabDs0": 9} {
		if got := strings.Count(s, el); got != n {
			t.Errorf("%s: %d×, chcem %d×", el, got, n)
		}
	}
}

func TestXMLRefusals(t *testing.T) {
	ok := Input{Year: 2025, Result: d("1"), Revenue: d("1"), NACE: "62010"}
	tests := []struct {
		name  string
		edit  func(*Input, *Taxpayer)
		field string
		err   error
	}{
		{"rok bez tlačiva", func(in *Input, _ *Taxpayer) { in.Year = 2026 }, "", ErrFormYear},
		{"bez SK NACE", func(in *Input, _ *Taxpayer) { in.NACE = "" }, "nace", nil},
		{"bez DIČ", func(_ *Input, tp *Taxpayer) { tp.DIC = "123" }, "dic", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, p := ok, tp
			tt.edit(&in, &p)
			r, err := Compute(in)
			if err != nil {
				t.Fatal(err)
			}
			_, err = XML(in, r, p, "1.1.2026")
			var ve *invoice.ValidationError
			switch {
			case tt.err != nil && !errors.Is(err, tt.err):
				t.Fatalf("%v", err)
			case tt.field != "" && (!errors.As(err, &ve) || ve.Fields[0].Field != tt.field):
				t.Fatalf("%v", err)
			}
		})
	}
	if err := Check(Input{Year: 2025, NACE: "620"}); err == nil {
		t.Error("krátky kód SK NACE")
	}
	if err := Check(Input{Year: 2025, Losses: []Carry{{Year: 2024, Left: d("100"), Total: d("50")}}}); err == nil {
		t.Error("pôvodná suma nižšia ako zostatok")
	}
}

// Vlastné položky v riadkoch II. časti a osoba oprávnená na podanie.
func TestRowsByItemRow(t *testing.T) {
	in := Input{Year: 2025, Result: d("10000"), Revenue: d("300000"),
		BooksAdd: []Item{{Text: "513 Reprezentácia", Amount: d("400")}}, BooksSub: []Item{{Text: "Kurzový zisk", Amount: d("30")}},
		Add: []Item{{Text: "Nezaplatený nájom", Amount: d("150"), Row: "r140"}, {Text: "Odpisy nad daňové", Amount: d("200"), Row: "r150"}, {Text: "Iné", Amount: d("50")}},
		Sub: []Item{{Text: "Vlaňajší nájom zaplatený", Amount: d("120"), Row: "r270"}, {Text: "Oslobodený príjem", Amount: d("80"), Row: "r230"}, {Text: "Iné", Amount: d("10"), Row: "r290"}}}
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	rows := Rows(in, r)
	want := map[string]string{"r130": "400", "r140": "150", "r150": "200", "r180": "50", "r200": "800",
		"r230": "80", "r270": "120", "r290": "40", "r300": "240", "r301": "10560"}
	for k, v := range want {
		if rows[k].String() != d(v).RoundCents().String() {
			t.Errorf("%s = %s, chcem %s", k, rows[k], v)
		}
	}
	for _, k := range []string{"r110", "r170", "r210", "r250"} {
		if _, ok := rows[k]; ok {
			t.Errorf("%s nemá byť vyplnený", k)
		}
	}
	in.NACE = "62010"
	in.Signer = Signer{Last: " Nováková ", First: "Jana", Title: "Ing.", Role: "konateľka", Street: "Lesná", Number: "3", Zip: "974 01", City: "Banská Bystrica", Country: "Slovenská republika"}
	data, err := XML(in, r, tp, "20.3.2026")
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, w := range []string{"<r140>150.00</r140><r150>200.00</r150><r170></r170><r180>50.00</r180><r200>800.00</r200>",
		"<r230>80.00</r230>", "<r270>120.00</r270><r280></r280><r290>40.00</r290><r300>240.00</r300>",
		"<opravnenaOsoba><priezvisko>Nováková</priezvisko><meno>Jana</meno><titul>Ing.</titul><titulZa></titulZa><postavenie>konateľka</postavenie>" +
			"<trvalyPobyt><ulica>Lesná</ulica><cislo>3</cislo><psc>97401</psc><obec>Banská Bystrica</obec><stat>Slovenská republika</stat><tel></tel><emailFax></emailFax></trvalyPobyt></opravnenaOsoba>"} {
		if !strings.Contains(s, w) {
			t.Errorf("chýba %s", w)
		}
	}
}

func TestCheckRowsAndSigner(t *testing.T) {
	ok := Input{Year: 2025}
	tests := []struct {
		name  string
		edit  func(*Input)
		field string
	}{
		{"bez osoby je v poriadku", func(*Input) {}, ""},
		{"riadok 130 nie je pre vlastné položky", func(in *Input) { in.Add = []Item{{Text: "x", Amount: d("1"), Row: "r130"}} }, "add.0.row"},
		{"zvyšujúci riadok medzi znižujúcimi", func(in *Input) { in.Sub = []Item{{Text: "x", Amount: d("1"), Row: "r180"}} }, "sub.0.row"},
		{"znižujúci riadok je v poriadku", func(in *Input) { in.Sub = []Item{{Text: "x", Amount: d("1"), Row: "r250"}} }, ""},
		{"osoba bez priezviska", func(in *Input) { in.Signer = Signer{First: "Jana", Role: "konateľka"} }, "signer.last"},
		{"osoba bez vzťahu", func(in *Input) { in.Signer = Signer{Last: "Nová", First: "Jana"} }, "signer.role"},
		{"zlé PSČ", func(in *Input) { in.Signer = Signer{Last: "Nová", First: "Jana", Role: "konateľka", Zip: "974"} }, "signer.zip"},
		{"medzery sú prázdna osoba", func(in *Input) { in.Signer = Signer{Last: "  "} }, ""},
	}
	for _, tt := range tests {
		in := ok
		tt.edit(&in)
		err := Check(in)
		var ve *invoice.ValidationError
		got := ""
		if errors.As(err, &ve) {
			got = ve.Fields[0].Field
		} else if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if got != tt.field {
			t.Errorf("%s: pole %q, chcem %q", tt.name, got, tt.field)
		}
	}
}
