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

func TestPayrollHlasenie(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.ICO, c.DIC, c.Street, c.City, c.Zip, c.Phone = "36123455", "2020372640", "Hlavná 12", "Zvolen", "960 01", "0900111222"
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	a.Today = func() invoice.Date { return invoice.MustDate("2026-04-10") }
	emp := func(e payroll.Employee) payroll.Employee {
		e.Contract, e.Insurer, e.Start, e.End, e.Hours, e.NCZD = payroll.TPP, "25", "2025-01-01", "2025-03-31", m.MustParse("40"), true
		e.Street, e.City, e.Zip = "Dlhá 5", "Zvolen", "960 01"
		out, err := a.SaveEmployee(ctx, c.ID, e)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	jana := emp(payroll.Employee{FirstName: "Jana", LastName: "Nová", RC: "8551011007", Wage: m.MustParse("1500")})
	emp(payroll.Employee{FirstName: "Eva", LastName: "Malá", RC: "9053010010", Wage: m.MustParse("900"), Bonus: true,
		Children: []dpfo.Child{{Name: "Ema Malá", RC: "155620/0008"}}})
	emp(payroll.Employee{FirstName: "Peter", LastName: "Starý", RC: "800520/0005", Wage: m.MustParse("1200")})

	var me *MVPPError
	for _, tt := range []struct {
		name, kind string
		year       int
	}{{"neznámy druh", "X", 2025}, {"rok pred tlačivom", "R", 2022}, {"neuzavreté mesiace a chýbajúca osoba", "R", 2025}} {
		if _, _, err := a.PayrollHlasenie(ctx, c.ID, tt.year, tt.kind); !errors.As(err, &me) {
			t.Fatalf("%s: %v", tt.name, err)
		}
	}
	if !strings.Contains(me.Error(), "1, 2, 3/2025") {
		t.Errorf("otvorené mesiace: %s", me.Error())
	}
	if _, err := a.SavePayrollPaySettings(ctx, c.ID, PayrollPaySettings{PayDay: 12, ContactFirst: "Eva", ContactLast: "Mzdová", ContactPhone: "0900 000 000"}); err != nil {
		t.Fatal(err)
	}
	for mo := 1; mo <= 3; mo++ {
		if _, err := a.ClosePayroll(ctx, c.ID, 2025, mo); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.SaveSettlementRequest(ctx, c.ID, 2025, jana.ID, SettlementRequest{Requested: true}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.PayrollHlasenie(ctx, c.ID, 2025, "R"); !errors.As(err, &me) || !strings.Contains(me.Error(), "dátum vykonania") {
		t.Fatalf("ročné zúčtovanie bez dátumu: %v", err)
	}
	if err := a.SaveSettlementRequest(ctx, c.ID, 2025, jana.ID, SettlementRequest{Requested: true, Date: "2026-03-20"}); err != nil {
		t.Fatal(err)
	}

	v, err := a.PayrollAnnualReport(ctx, c.ID, 2025)
	if err != nil {
		t.Fatal(err)
	}
	var gross, tax, due m.Dec
	for mo := 1; mo <= 3; mo++ {
		rep, _ := a.PayrollTaxReport(ctx, c.ID, 2025, mo)
		gross, tax, due = gross.Add(rep.R00), tax.Add(rep.R01), due.Add(rep.R08)
	}
	r := v.Report
	if !r.R00.Equal(gross) || !r.R01.Equal(tax) || !r.R08.Equal(due) || !r.R09.Equal(due) || !r.R10.IsZero() || !r.R11.IsZero() || r.A.Sign() <= 0 {
		t.Fatalf("súčty prehľadov: %+v", r)
	}
	if v.PartIV != 2 || v.PartV != 1 || v.SettledOn != "2026-03-20" || v.Deadline != "2026-04-30" || len(v.Open) != 0 || v.Paid != "" {
		t.Fatalf("%+v", v)
	}

	// odvedené preddavky zadané ručne → nedoplatok
	if err := a.SaveAnnualReport(ctx, c.ID, 2025, AnnualReportInput{Paid: "-1"}); !fieldErr(err, "paid") {
		t.Fatalf("záporná suma: %v", err)
	}
	less := due.Sub(m.MustParse("10"))
	if err := a.SaveAnnualReport(ctx, c.ID, 2025, AnnualReportInput{Paid: less.String()}); err != nil {
		t.Fatal(err)
	}
	if v, _ = a.PayrollAnnualReport(ctx, c.ID, 2025); v.Report.R11.String() != "10.00" || v.Paid != less.String() {
		t.Fatalf("nedoplatok %s, zadané %q", v.Report.R11, v.Paid)
	}

	name, data, err := a.PayrollHlasenie(ctx, c.ID, 2025, "O")
	if err != nil {
		t.Fatal(err)
	}
	if name != "hlasenie-2025-opravne.xml" {
		t.Errorf("názov %s", name)
	}
	type months struct {
		All string `xml:"box00"`
		Jan string `xml:"box01"`
		Apr string `xml:"box04"`
	}
	type kids struct {
		List []struct {
			RC     string `xml:"dietaRodneCislo"`
			Months months `xml:"dietaMesiace"`
		} `xml:"dietaUdaje"`
	}
	var doc struct {
		H struct {
			DIC  string `xml:"dic"`
			Druh struct {
				RH string `xml:"rh"`
				OH string `xml:"oh"`
			} `xml:"druhHlasenia"`
			Rok     string `xml:"zdanovacieObdobie>rok"`
			PO      string `xml:"po>obchodneMeno"`
			Settled string `xml:"datumZuctovania"`
			Pages4  string `xml:"pocetStranC4"`
			Pages5  string `xml:"pocetStranC5"`
			N4      string `xml:"pocetZamC4"`
			N5      string `xml:"pocetZamC5"`
		} `xml:"hlavicka"`
		T struct {
			C1 struct {
				R00 string `xml:"r00"`
				R09 string `xml:"r09"`
				R10 string `xml:"r10"`
				R11 string `xml:"r11"`
			} `xml:"cast1"`
			C4 []struct {
				Page string `xml:"strana>aktualna"`
				S1   struct {
					RC     string `xml:"rodneCislo"`
					Last   string `xml:"priezvisko"`
					Code   string `xml:"kodStatu"`
					R3a    string `xml:"r3a"`
					R4     months `xml:"r4"`
					R7     string `xml:"r7suma"`
					R7deti string `xml:"r7deti"`
					R8     string `xml:"r8ano"`
					Kids   kids   `xml:"detiZoznam"`
				} `xml:"stlpec1"`
				S2 struct {
					Last string `xml:"priezvisko"`
				} `xml:"stlpec2"`
			} `xml:"cast4"`
			C5 []struct {
				S1 struct {
					Last  string `xml:"c5priezvisko"`
					Extra string `xml:"c5doplnUdaj"`
					R3a   string `xml:"c5r3a"`
					R3b   string `xml:"c5r3b"`
					R6    string `xml:"c5r6"`
					R10   string `xml:"c5r10"`
				} `xml:"c5stlpec1"`
				S2 struct {
					Last string `xml:"c5priezvisko"`
					R10  string `xml:"c5r10"`
				} `xml:"c5stlpec2"`
			} `xml:"cast5"`
		} `xml:"telo"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("XML: %v\n%s", err, data)
	}
	h := doc.H
	if h.DIC != "2020372640" || h.Druh.RH != "0" || h.Druh.OH != "1" || h.Rok != "2025" || h.PO == "" || h.Settled != "20.03.2026" ||
		h.Pages4 != "1" || h.Pages5 != "1" || h.N4 != "2" || h.N5 != "1" {
		t.Errorf("hlavička %+v", h)
	}
	if c1 := doc.T.C1; c1.R00 != gross.RoundCents().String() || c1.R09 != less.String() || c1.R10 != "" || c1.R11 != "10.00" {
		t.Errorf("I. časť %+v", c1)
	}
	if len(doc.T.C4) != 1 || len(doc.T.C5) != 1 {
		t.Fatalf("strany: IV %d, V %d", len(doc.T.C4), len(doc.T.C5))
	}
	// IV. časť: Malá Eva (bonus na dieťa, mesiace 1 – 3), Starý Peter
	eva := doc.T.C4[0].S1
	if eva.Last != "Malá" || eva.RC != "9053010010" || eva.Code != "703" || eva.R3a != "2700.00" || eva.R4.All != "0" || eva.R4.Jan != "1" || eva.R4.Apr != "0" ||
		eva.R7 == "" || eva.R7deti != "1" || eva.R8 != "1" || len(eva.Kids.List) != 1 || eva.Kids.List[0].RC != "1556200008" || eva.Kids.List[0].Months.Jan != "1" {
		t.Errorf("IV. časť, 1. stĺpec: %+v", eva)
	}
	if doc.T.C4[0].S2.Last != "Starý" || doc.T.C4[0].Page != "1" {
		t.Errorf("IV. časť, 2. stĺpec: %+v", doc.T.C4[0])
	}
	// V. časť: Nová Jana, druhý stĺpec prázdny
	j := doc.T.C5[0]
	if j.S1.Last != "Nová" || j.S1.Extra != "0" || j.S1.R3a != "4500.00" || j.S1.R3b != "4500.00" || j.S1.R6 == "" || j.S1.R10 == "" || j.S2.Last != "" || j.S2.R10 != "" {
		t.Errorf("V. časť: %+v", j)
	}
	// prvky I. časti v poradí schémy
	prev := -1
	for _, el := range []string{"<r00>", "<r01>", "<r01a>", "<r02>", "<r03>", "<r04>", "<r05>", "<r06>", "<r07>", "<r08>", "<r09>", "<r10>", "<r11>", "<cast2>", "<cast3>", "<cast4>", "<cast5>", "<ziadostVrateniePreplatku>"} {
		i := strings.Index(string(data), el)
		if i <= prev {
			t.Errorf("prvok %s nie je v poradí schémy", el)
		}
		prev = i
	}
}
