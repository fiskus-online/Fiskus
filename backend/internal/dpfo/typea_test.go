package dpfo

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"
)

func TestTypeA(t *testing.T) {
	emp := Input{Year: 2025, EmpIncome: m("20000"), EmpInsurance: m("2680")}
	tests := []struct {
		name string
		edit func(*Input)
		want bool
	}{
		{"len zamestnanie", func(*Input) {}, true},
		{"bez príjmu zo zamestnania", func(in *Input) { in.EmpIncome = m("0") }, false},
		{"príjem z podnikania", func(in *Input) { in.Income = m("1") }, false},
		{"výdavky z podnikania", func(in *Input) { in.Expenses = m("1") }, false},
		{"preddavky z podnikania", func(in *Input) { in.Prepaid = m("1") }, false},
		{"strata z minulých rokov", func(in *Input) { in.Losses = []Loss{{}} }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := emp
			tt.edit(&in)
			if got := TypeA(in); got != tt.want {
				t.Fatalf("%v", got)
			}
			if !tt.want {
				res, _ := Compute(in)
				if _, err := XMLA(in, res); !errors.Is(err, ErrNotTypeA) {
					t.Fatalf("chyba %v", err)
				}
			}
		})
	}
}

func TestRowsA(t *testing.T) {
	all := [12]bool{true, true, true, true, true, true, true, true, true, true, true, true}
	tests := []struct {
		name string
		in   Input
		want map[string]string
	}{
		// základ 17 320, NČZD 5 753,79 → 11 566,21 × 19 % = 2 197,58
		{"zamestnanie s preddavkami", Input{Year: 2025, EmpIncome: m("20000"), EmpInsurance: m("2680"), EmpPrepaid: m("2000")},
			map[string]string{"34": "20000", "36": "2680", "39": "17320", "40": "5753.79", "43": "5753.79", "44": "11566.21", "45": "2197.58",
				"56": "2197.58", "58": "2197.58", "64": "2197.58", "69": "2000", "71": "197.58", "72": ""}},
		{"DDS a preplatok", Input{Year: 2025, EmpIncome: m("20000"), EmpInsurance: m("2680"), EmpPrepaid: m("2500"), DDS: m("250")},
			// 11 566,21 − 180 = 11 386,21 × 19 % = 2 163,38
			map[string]string{"42": "180", "43": "5933.79", "44": "11386.21", "45": "2163.38", "71": "", "72": "336.62"}},
		{"bonus na dieťa vyplatený zamestnávateľom", Input{Year: 2025, EmpIncome: m("20000"), EmpInsurance: m("2680"), EmpPrepaid: m("2000"),
			EmpBonus: m("1200"), Children: []Child{{Name: "Ema Nováková", RC: "155620/0008", Months: all}}},
			map[string]string{"56": "2197.58", "57": "1200", "58": "997.58", "59": "1200", "60": "", "61": "", "64": "997.58", "71": "197.58"}},
		{"podiel dane 2 %", Input{Year: 2025, EmpIncome: m("20000"), EmpInsurance: m("2680"), EmpPrepaid: m("2197.58"), NGOICO: "12345678"},
			map[string]string{"64": "2197.58", "82": "43.95", "71": "", "72": ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Compute(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			rows := RowsA(res)
			for k, want := range tt.want {
				got := rows[k]
				if (want == "" && !got.IsZero()) || (want != "" && !got.Equal(m(want))) {
					t.Errorf("r. %s = %s, chcem %q", k, got, want)
				}
			}
		})
	}
}

func TestXMLA(t *testing.T) {
	all := [12]bool{true, true, true, true, true, true, true, true, true, true, true, true}
	half := [12]bool{}
	for i := 6; i < 12; i++ {
		half[i] = true
	}
	in := Input{Year: 2025, EmpIncome: m("9000"), EmpInsurance: m("1206"), EmpPrepaid: m("300"), EmpBonus: m("600"), Attachments: 2, Date: "20.03.2026",
		RefundIBAN: "sk31 1200 0000 1987 4263 7541", NGOICO: "12345678", NGOName: "Občianske združenie Pomoc deťom a rodinám v núdzi Zvolen",
		Taxpayer: Taxpayer{DIC: "1020304050", Surname: "Nováková", Name: "Jana", Street: "Hlavná", Number: "12", Zip: "960 01", City: "Zvolen", Country: "Slovenská republika"},
		Spouse:   &Spouse{Name: "Novák Peter", RC: "850101/0001", OwnIncome: m("1200"), Months: 12},
		Children: []Child{{Name: "Nováková Ema", RC: "155620/0008", Months: all}, {Name: "Novák Adam", RC: "250701/0011", Months: half}}}
	res, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	data, err := XMLA(in, res)
	if err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(data, new(struct{ XMLName xml.Name })); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	s := string(data)
	rows := RowsA(res)
	for _, want := range []string{
		"<DICaleboRodneCislo>1020304050</DICaleboRodneCislo><datumNarodenia></datumNarodenia><typDP><rdp>1</rdp><odp>0</odp><ddp>0</ddp></typDP><zdanovacieObdobie><rok>2025</rok><datumDDP></datumDDP></zdanovacieObdobie>",
		"<priezvisko>Nováková</priezvisko><meno>Jana</meno>", "<psc>96001</psc>", "<nerezident><nerezident>0</nerezident>",
		"<r29><priezviskoMeno>Novák Peter</priezviskoMeno><rodneCislo>8501010001</rodneCislo></r29>",
		"<r30><uplatnujemNaManzelku>1</uplatnujemNaManzelku><vlastnePrijmy>1200.00</vlastnePrijmy><pocetMesiacov>12</pocetMesiacov></r30>",
		// dieťa celý rok: m00; dieťa od júla: mesiace 7 – 12
		"<dieta><priezviskoMeno>Nováková Ema</priezviskoMeno><rodneCislo>1556200008</rodneCislo><m00>1</m00><m01>0</m01>",
		"<dieta><priezviskoMeno>Novák Adam</priezviskoMeno><rodneCislo>2507010011</rodneCislo><m00>0</m00><m01>0</m01><m02>0</m02><m03>0</m03><m04>0</m04><m05>0</m05><m06>0</m06><m07>1</m07>",
		"<r31a>0</r31a><uplatnujemPar33Ods8>0</uplatnujemPar33Ods8>",
		"<r34>9000.00</r34><r35></r35><r36>1206.00</r36><r37></r37><r38></r38><r39>7794.00</r39>",
		"<r56>" + rows["56"].String() + "</r56><r56a></r56a><r57>" + rows["57"].String() + "</r57>",
		"<r59>600.00</r59>", "<r69>300.00</r69>", "<r86>2</r86><datumVyhlasenia>20.03.2026</datumVyhlasenia>",
		"<bankovyUcet><IBAN>SK3112000000198742637541</IBAN></bankovyUcet><datum>20.03.2026</datum>",
		"<sposobPlatby><poukazka>0</poukazka><ucet>1</ucet><ucetZahranicnyIny>0</ucetZahranicnyIny></sposobPlatby>",
		"<r83><neuplatnujemPar50aa>1</neuplatnujemPar50aa>",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("chýba %s", want)
		}
	}
	if rows["57"].IsZero() || (rows["61"].IsZero() && rows["72"].IsZero()) {
		t.Fatalf("vzorka má mať bonus a preplatok alebo bonus na vyplatenie: %v", rows)
	}
	// poradie prvkov podľa schémy
	order := strings.Fields(`hlavicka DICaleboRodneCislo datumNarodenia typDP zdanovacieObdobie priezvisko adresaTrvPobytu nerezident adresaObvPobytu zastupca
		telo r27 r28 r29 r30 r31 r31a uplatnujemPar33Ods8 r32 r32a r33`)
	for _, k := range bodyRowsA() {
		order = append(order, "r"+k)
	}
	order = append(order, strings.Fields(`r81 r82 r83 osobitneZaznamy r84 r85 r85a r86 datumVyhlasenia danovyPreplatokBonus`)...)
	pos := -1
	for _, el := range order {
		i := strings.Index(s, "<"+el+">")
		if i <= pos {
			t.Fatalf("prvok %s chýba alebo je mimo poradia", el)
		}
		pos = i
	}
	for el, n := range map[string]int{"<dieta>": 4, "<udajeOprijmoch>": 3, "<m00>": 5} {
		if got := strings.Count(s, el); got != n {
			t.Errorf("%s: %d×, chcem %d×", el, got, n)
		}
	}

	// bez podielu dane a bez preplatku: žiadosti prázdne
	plain := Input{Year: 2025, EmpIncome: m("20000"), EmpInsurance: m("2680"), EmpPrepaid: m("2000"), Date: "20.03.2026"}
	res, _ = Compute(plain)
	data, err = XMLA(plain, res)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<r81><neuplatnujemPar50>1</neuplatnujemPar50><ico></ico>", "<r82></r82>", "<r71>197.58</r71><r72></r72>",
		"<vyplatitDanovyBonus>0</vyplatitDanovyBonus>", "<vratitDanPreplatok>0</vratitDanPreplatok>", "<poukazka>0</poukazka><ucet>0</ucet>", "<IBAN></IBAN></bankovyUcet><datum></datum>",
		"<r30><uplatnujemNaManzelku>0</uplatnujemNaManzelku>"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("chýba %s", want)
		}
	}
}
