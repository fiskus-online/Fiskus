package app

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/dpfo"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

func TestEmployerIsPerson(t *testing.T) {
	for dic, want := range map[string]bool{"1020304050": true, "2020372640": false, "2120000003": false, "SK1020304050": true, "": false} {
		if got := employerIsPerson(dic); got != want {
			t.Errorf("%q: %v", dic, got)
		}
	}
}

func TestPayrollPrehlad(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.ICO, c.DIC, c.Street, c.City, c.Zip, c.Phone = "36123455", "2020372640", "Hlavná 12", "Zvolen", "960 01", "0900111222"
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	a.Today = func() invoice.Date { return invoice.MustDate("2026-11-20") }
	// Jana: mzda bez detí; Eva: nízka mzda a bonus na dve deti nad preddavok
	if _, err := a.SaveEmployee(ctx, c.ID, payroll.Employee{FirstName: "Jana", LastName: "Nová", Contract: payroll.TPP, Insurer: "25", RC: "8551011007",
		Start: "2026-01-01", Wage: m.MustParse("1500"), Hours: m.MustParse("40"), NCZD: true}); err != nil {
		t.Fatal(err)
	}
	var all [12]bool
	for i := range all {
		all[i] = true
	}
	if _, err := a.SaveEmployee(ctx, c.ID, payroll.Employee{FirstName: "Eva", LastName: "Malá", Contract: payroll.TPP, Insurer: "25", RC: "9053010010",
		Start: "2026-01-01", Wage: m.MustParse("900"), Hours: m.MustParse("40"), NCZD: true, Bonus: true,
		Children: []dpfo.Child{{Name: "Ema Malá", RC: "155620/0008", Months: all}, {Name: "Ján Malý", RC: "180101/0002", Months: all}}}); err != nil {
		t.Fatal(err)
	}
	var me *MVPPError
	if _, _, err := a.PayrollPrehlad(ctx, c.ID, 2026, 10, "R"); !errors.As(err, &me) || len(me.Problems) != 3 {
		t.Fatalf("neuzavretý mesiac a chýbajúce údaje: %v", err)
	}
	if _, _, err := a.PayrollPrehlad(ctx, c.ID, 2025, 10, "R"); !errors.As(err, &me) {
		t.Fatalf("rok pred tlačivom: %v", err)
	}
	if _, _, err := a.PayrollPrehlad(ctx, c.ID, 2026, 10, "X"); !errors.As(err, &me) {
		t.Fatalf("neznámy druh: %v", err)
	}
	if _, err := a.SavePayrollPaySettings(ctx, c.ID, PayrollPaySettings{PayDay: 12, ContactFirst: "Eva", ContactLast: "Mzdová", ContactPhone: "0900 000 000"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ClosePayroll(ctx, c.ID, 2026, 10); err != nil {
		t.Fatal(err)
	}
	rep, err := a.PayrollTaxReport(ctx, c.ID, 2026, 10)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := a.Payroll(ctx, c.ID, 2026, 10)
	var gross, tax, bonus m.Dec
	for _, r := range v.Rows {
		gross, tax, bonus = gross.Add(r.Result.Gross), tax.Add(r.Result.Tax), bonus.Add(r.Result.TaxBonus)
	}
	if !rep.R00.Equal(gross) || !rep.R01.Equal(tax) || !rep.A.Equal(bonus) || bonus.Sign() <= 0 || !rep.R08.Equal(rep.R04.Add(rep.R05)) || rep.R08.Sign() < 0 {
		t.Fatalf("%+v (hrubá %s, preddavky %s, bonus %s)", rep, gross, tax, bonus)
	}

	name, data, err := a.PayrollPrehlad(ctx, c.ID, 2026, 10, "R")
	if err != nil {
		t.Fatal(err)
	}
	if name != "prehlad-2026-10.xml" {
		t.Errorf("názov %s", name)
	}
	// XML musí byť správne utvorené a mať prvky v poradí schémy
	var doc struct {
		Hlavicka struct {
			DIC  string `xml:"dic"`
			Druh struct {
				Riadny  string `xml:"riadny"`
				Opravny string `xml:"opravny"`
			} `xml:"druhPrehladu"`
			Obdobie struct {
				Mesiac string `xml:"mesiac"`
				Rok    string `xml:"rok"`
			} `xml:"zdanovacieObdobie"`
			OP string `xml:"datumZisteniaOP"`
			FO struct {
				Priezvisko string `xml:"priezvisko"`
			} `xml:"fo"`
			PO struct {
				Meno string `xml:"obchodneMeno"`
			} `xml:"po"`
			Sidlo struct {
				Ulica string `xml:"ulica"`
				Cislo string `xml:"cislo"`
				PSC   string `xml:"psc"`
			} `xml:"sidlo"`
		} `xml:"hlavicka"`
		Telo struct {
			C1 struct {
				R00 string `xml:"r00"`
				R01 struct {
					Datum string `xml:"datum"`
					Suma  string `xml:"suma"`
				} `xml:"r01"`
				R04 string `xml:"r04"`
				R05 string `xml:"r05"`
				R08 string `xml:"r08"`
			} `xml:"cast1"`
			C2 struct {
				A string `xml:"rA"`
				B string `xml:"rB"`
				C string `xml:"rC"`
			} `xml:"cast2"`
		} `xml:"telo"`
		Vyhotovil struct {
			Meno  string `xml:"meno"`
			Datum string `xml:"datumVyhotovenia"`
		} `xml:"vyhotovil"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	h, c1 := doc.Hlavicka, doc.Telo.C1
	if h.DIC != "2020372640" || h.Druh.Riadny != "1" || h.Druh.Opravny != "0" || h.Obdobie.Mesiac != "10" || h.Obdobie.Rok != "2026" || h.OP != "" ||
		h.PO.Meno != c.Name || h.FO.Priezvisko != "" || h.Sidlo.Ulica != "Hlavná" || h.Sidlo.Cislo != "12" || h.Sidlo.PSC != "96001" {
		t.Errorf("hlavička %+v", h)
	}
	if c1.R00 != gross.RoundCents().String() || c1.R01.Datum != "12.11.2026" || c1.R01.Suma != tax.RoundCents().String() ||
		c1.R04 != rep.R04.RoundCents().String() || c1.R08 != rep.R08.RoundCents().String() || doc.Telo.C2.A != bonus.RoundCents().String() {
		t.Errorf("telo %+v %+v", c1, doc.Telo.C2)
	}
	if doc.Vyhotovil.Meno != "Eva Mzdová" || doc.Vyhotovil.Datum != "20.11.2026" {
		t.Errorf("vyhotovil %+v", doc.Vyhotovil)
	}
	s := string(data)
	order := []string{"<hlavicka>", "<dic>", "<druhPrehladu>", "<zdanovacieObdobie>", "<datumZisteniaOP>", "<fo>", "<po>", "<sidlo>", "<podava>", "<tel>", "<email>",
		"<telo>", "<cast1>", "<r00>", "<r01>", "<r01a>", "<r01b>", "<r02>", "<r03>", "<r04>", "<r05>", "<r06>", "<r07>", "<r08>", "<r08b>",
		"<cast2>", "<rA>", "<rF>", "<cast3>", "<poukazatBonus>", "<poukazatPremiu>", "<poukazatBonusNaUroky>", "<sposobPlatby>", "<IBAN>", "<vyhotovil>"}
	pos := -1
	for _, el := range order {
		i := strings.Index(s, el)
		if i <= pos {
			t.Fatalf("prvok %s chýba alebo je mimo poradia", el)
		}
		pos = i
	}

	// opravný prehľad: druh a deň zistenia
	name, data, err = a.PayrollPrehlad(ctx, c.ID, 2026, 10, "O")
	if err != nil || name != "prehlad-2026-10-opravny.xml" {
		t.Fatalf("%s %v", name, err)
	}
	if s := string(data); !strings.Contains(s, "<riadny>0</riadny><opravny>1</opravny>") || !strings.Contains(s, "<datumZisteniaOP>20.11.2026</datumZisteniaOP>") {
		t.Errorf("opravný:\n%s", s)
	}

	// zamestnávateľ fyzická osoba: meno a priezvisko namiesto obchodného mena
	c.DIC, c.Name = "1020304050", "Ján Novák – elektroservis"
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, data, err = a.PayrollPrehlad(ctx, c.ID, 2026, 10, "R")
	if err != nil {
		t.Fatal(err)
	}
	if s := string(data); !strings.Contains(s, "<fo><priezvisko>Novák</priezvisko><meno>Ján</meno>") || !strings.Contains(s, "<obchodneMeno></obchodneMeno>") {
		t.Errorf("fyzická osoba:\n%s", s)
	}
}

// III. časť prehľadu: žiadosť o poukázanie bonusu vyplateného z prostriedkov
// zamestnávateľa — iba keď je v nastaveniach účet na vrátenie.
func TestPayrollPrehladRefund(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.ICO, c.DIC, c.Street, c.City, c.Zip = "36123455", "2020372640", "Hlavná 12", "Zvolen", "960 01"
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	a.Today = func() invoice.Date { return invoice.MustDate("2026-11-20") }
	var all [12]bool
	for i := range all {
		all[i] = true
	}
	// október: bonus na dve deti presiahne preddavok; november: bez detí v domácnosti
	var oct [12]bool
	oct[9] = true
	if _, err := a.SaveEmployee(ctx, c.ID, payroll.Employee{FirstName: "Eva", LastName: "Malá", Contract: payroll.TPP, Insurer: "25", RC: "9053010010",
		Start: "2026-01-01", Wage: m.MustParse("1000"), Hours: m.MustParse("40"), NCZD: true, Bonus: true,
		Children: []dpfo.Child{{Name: "Ema Malá", RC: "155620/0008", Months: oct}, {Name: "Ján Malý", RC: "180101/0002", Months: oct}}}); err != nil {
		t.Fatal(err)
	}
	for _, mo := range []int{10, 11} {
		if _, err := a.ClosePayroll(ctx, c.ID, 2026, mo); err != nil {
			t.Fatal(err)
		}
	}
	const iban = "SK3112000000198742637541"
	base := PayrollPaySettings{PayDay: 12, ContactFirst: "Eva", ContactLast: "Mzdová", ContactPhone: "0900 000 000"}
	if _, err := a.SavePayrollPaySettings(ctx, c.ID, PayrollPaySettings{PayDay: 12, RefundIBAN: "SK00"}); !fieldErr(err, "refundIban") {
		t.Fatalf("neplatný IBAN: %v", err)
	}
	rep, err := a.PayrollTaxReport(ctx, c.ID, 2026, 10)
	if err != nil || rep.C.Sign() <= 0 {
		t.Fatalf("október má mať bonus z vlastných prostriedkov: %+v %v", rep, err)
	}
	own := rep.C.RoundCents().String()
	cases := []struct {
		name               string
		iban               string
		month              int
		ask, sum, acc, out string
	}{
		{"bez účtu sa nežiada", "", 10, "0", "", "0", ""},
		{"s účtom sa žiada o riadok C", "SK31 1200 0000 1987 4263 7541", 10, "1", own, "1", iban},
		{"bonus z preddavkov — nič na vrátenie", iban, 11, "0", "", "0", ""},
	}
	for _, tt := range cases {
		s := base
		s.RefundIBAN = tt.iban
		if _, err := a.SavePayrollPaySettings(ctx, c.ID, s); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		rep, _ := a.PayrollTaxReport(ctx, c.ID, 2026, tt.month)
		if (rep.Refund.Sign() > 0) != (tt.ask == "1") {
			t.Errorf("%s: refund %s", tt.name, rep.Refund)
		}
		_, data, err := a.PayrollPrehlad(ctx, c.ID, 2026, tt.month, "R")
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		var doc struct {
			C3 struct {
				Bonus struct {
					Ask string `xml:"ziadam"`
					Sum string `xml:"suma"`
				} `xml:"poukazatBonus"`
				Premia struct {
					Ask string `xml:"ziadam"`
				} `xml:"poukazatPremiu"`
				Acc  string `xml:"sposobPlatby>ucet"`
				Post string `xml:"sposobPlatby>poukazka"`
				IBAN string `xml:"IBAN"`
			} `xml:"telo>cast3"`
		}
		if err := xml.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		c3 := doc.C3
		if c3.Bonus.Ask != tt.ask || c3.Bonus.Sum != tt.sum || c3.Acc != tt.acc || c3.IBAN != tt.out || c3.Premia.Ask != "0" || c3.Post != "0" {
			t.Errorf("%s: %+v", tt.name, c3)
		}
	}
}
