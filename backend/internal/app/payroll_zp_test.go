package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Mesačný výkaz preddavkov pre zdravotnú poisťovňu (dávka 514).
func TestPayrollHealthReport(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.ICO, c.DIC, c.IBAN, c.Phone, c.Email = "36123455", "2020123456", ibanFirm, "0900 123 456", "mzdy@example.sk"
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	a.Today = func() invoice.Date { return invoice.MustDate("2026-11-05") }
	for _, e := range []payroll.Employee{
		{FirstName: "Jana", LastName: "Nová", RC: "8551011007", Contract: payroll.TPP, Insurer: "25", Start: "2026-01-01", Wage: m.MustParse("1500"), Hours: m.MustParse("40")},
		{FirstName: "Eva", LastName: "Pokojná", RC: "6856120007", Contract: payroll.TPP, Insurer: "25", ZTP: true, Start: "2026-10-15",
			Wage: m.MustParse("1000"), Hours: m.MustParse("40")},
		{FirstName: "Peter", LastName: "Mladý", RC: "7551010005", Contract: payroll.DoBPS, Insurer: "24", Start: "2026-09-01",
			Wage: m.MustParse("400"), Hours: m.MustParse("10")},
	} {
		if _, err := a.SaveEmployee(ctx, c.ID, e); err != nil {
			t.Fatal(err)
		}
	}
	var me *MVPPError
	if _, _, err := a.PayrollHealthReport(ctx, c.ID, 2026, 10, "25", "N"); !errors.As(err, &me) || len(me.Problems) != 3 {
		t.Fatalf("otvorený mesiac, VS, deň výplaty: %v", err)
	}
	if _, err := a.ClosePayroll(ctx, c.ID, 2026, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SavePayrollPaySettings(ctx, c.ID, PayrollPaySettings{PayDay: 12, Health: map[string]HealthPay{
		"25": {IBAN: "SK4609000000005000123456", VS: "2512345678"}, "24": {IBAN: "SK7211000000002900111222", VS: "2400001111"}}}); err != nil {
		t.Fatal(err)
	}
	v, _ := a.Payroll(ctx, c.ID, 2026, 10)
	eva := payroll.Result{}
	for _, r := range v.Rows {
		if r.Employee.LastName == "Pokojná" {
			eva = r.Result
		}
	}
	zp := func(d m.Dec) string { return strings.Replace(d.String(), ".", ",", 1) }
	evaTotal := eva.HealthEmployer.Add(eva.HealthEmployee)

	name, data, err := a.PayrollHealthReport(ctx, c.ID, 2026, 10, "25", "N")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\r\n"), "\r\n")
	want := []string{
		"N|514|36123455|2512345678|2500|20261105|1|2|1|1|",
		"202610|12|" + c.Name + "|36123455|2512345678|2020123456|+421900123456||mzdy@example.sk||||" + ibanFirm + "|",
		"2|11,00|5,00|5,50|2,50|1|1|31|17|1500,00|" + zp(eva.HealthBase) + "|1500,00|" + zp(eva.HealthBase) + "|165,00|75,00|" +
			zp(eva.HealthEmployer) + "|" + zp(eva.HealthEmployee) + "|" + zp(m.MustParse("240").Add(evaTotal)) + "|PO|3|",
		"1|8551011007|31|11,00|5,00|1500,00|1500,00|165,00|75,00|240,00|0,00|0,00|0,00|",
		"2|6856120007|17|5,50|2,50|" + zp(eva.HealthBase) + "|" + zp(eva.HealthBase) + "|" + zp(eva.HealthEmployer) + "|" +
			zp(eva.HealthEmployee) + "|" + zp(evaTotal) + "|0,00|0,00|0,00|",
	}
	if name != "N5142610.001" || len(lines) != len(want) {
		t.Fatalf("%s: %d riadkov\n%s", name, len(lines), data)
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("riadok %d:\n %s\nchcem\n %s", i+1, lines[i], w)
		}
	}

	// Dôvera: študent na DoBPŠ, opravný výkaz
	name, data, err = a.PayrollHealthReport(ctx, c.ID, 2026, 10, "24", "O")
	if err != nil || name != "O5142610.001" {
		t.Fatal(name, err)
	}
	if s := string(data); !strings.HasPrefix(s, "O|514|36123455|2400001111|2400|") ||
		!strings.Contains(s, "\r\n1|7551010005|31|11,00|5,00|400,00|400,00|44,00|20,00|64,00|0,00|0,00|0,00|\r\n") {
		t.Errorf("Dôvera:\n%s", s)
	}

	for _, tt := range []struct{ name, insurer, kind string }{
		{"poisťovňa bez zamestnancov", "27", "N"},
		{"neznáma poisťovňa", "99", "N"},
		{"neznámy charakter", "25", "A"},
	} {
		if _, _, err := a.PayrollHealthReport(ctx, c.ID, 2026, 10, tt.insurer, tt.kind); !errors.As(err, &me) {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
	if got := HealthReportInsurers(v); strings.Join(got, ",") != "24,25" {
		t.Errorf("poisťovne: %v", got)
	}
	for in, out := range map[string]string{"0900 123 456": "+421900123456", "+421 2 1234 5678": "+421212345678", "00420123": "+420123", "": ""} {
		if got := zpPhone(in); got != out {
			t.Errorf("telefón %q: %s", in, got)
		}
	}
}
