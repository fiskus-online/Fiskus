package app

import (
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Vylúčená doba (starostlivosť o dieťa) v októbri 2026 podľa poučenia k výkazu.
func TestMVPPExcluded(t *testing.T) {
	tests := []struct {
		name, from, to, want string
	}{
		{"bez starostlivosti", "", "", ""},
		{"začala v mesiaci", "2026-10-12", "", `vylucDobyObdobieOd=12.10.2026`},
		{"začala v mesiaci, skončí neskôr", "2026-10-12", "2027-03-31", `vylucDobyObdobieOd=12.10.2026`},
		{"skončila v mesiaci", "2025-02-01", "2026-10-20", `vylucDobyObdobieDo=20.10.2026`},
		{"začala aj skončila v mesiaci", "2026-10-05", "2026-10-20", `vylucDobyObdobieOd=05.10.2026 vylucDobyObdobieDo=20.10.2026`},
		{"trvá celý mesiac", "2025-02-01", "", `vylucDobyTrva=true`},
		{"trvá, koniec v budúcnosti", "2025-02-01", "2026-11-01", `vylucDobyTrva=true`},
		{"prvý a posledný deň mesiaca", "2026-10-01", "2026-10-31", `vylucDobyObdobieOd=01.10.2026 vylucDobyObdobieDo=31.10.2026`},
		{"skončila pred mesiacom", "2025-02-01", "2026-09-30", ""},
		{"začne po mesiaci", "2026-11-01", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, a := range mvppExcluded(payroll.Employee{CareFrom: tt.from, CareTo: tt.to}, 2026, 10) {
				got = append(got, a.Name.Local+"="+a.Value)
			}
			if s := strings.Join(got, " "); s != tt.want {
				t.Fatalf("%q", s)
			}
		})
	}
}

func TestPayrollMVPPDowntimeAndCare(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.ICO, c.IBAN = "36123455", ibanFirm
	if _, err := a.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	a.Today = func() invoice.Date { return invoice.MustDate("2026-11-05") }
	emp := payroll.Employee{FirstName: "Jana", LastName: "Nová", Contract: payroll.TPP, Insurer: "25", RC: "8551011007",
		Start: "2026-01-01", Wage: m.MustParse("1600"), Hours: m.MustParse("40"), NCZD: true}
	for _, bad := range []struct{ from, to, field string }{
		{"", "2026-10-20", "careFrom"}, {"2026-13-01", "", "careFrom"}, {"2026-10-20", "2026-10-01", "careTo"},
	} {
		e := emp
		e.CareFrom, e.CareTo = bad.from, bad.to
		if _, err := a.SaveEmployee(ctx, c.ID, e); !fieldErr(err, bad.field) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
	emp.CareFrom = "2026-10-26"
	jana, err := a.SaveEmployee(ctx, c.ID, emp)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SavePayrollPaySettings(ctx, c.ID, PayrollPaySettings{SocialVS: "1234567890", PayDay: 12,
		ContactFirst: "Eva", ContactLast: "Mzdová", ContactPhone: "0900 000 000", ContactEmail: "mzdy@example.sk"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SavePayrollRules(ctx, c.ID, PayrollRulesInput{Rates: payroll.DefaultRates(), Rules: &payroll.WageRules{DowntimePercent: 80}}); err != nil {
		t.Fatal(err)
	}

	// vstupy mesiaca: obdobie je povinné a musí byť v mesiaci
	in := payroll.Input{EmployeeID: jana.ID, DowntimeHours: m.MustParse("16"), AvgHourly: m.MustParse("10")}
	for _, bad := range []struct{ from, to, field string }{
		{"", "", "inputs.0.downtimeFrom"}, {"2026-09-30", "2026-10-02", "inputs.0.downtimeFrom"},
		{"2026-10-05", "2026-11-01", "inputs.0.downtimeTo"}, {"2026-10-06", "2026-10-05", "inputs.0.downtimeTo"},
	} {
		x := in
		x.DowntimeFrom, x.DowntimeTo = bad.from, bad.to
		if _, err := a.SavePayroll(ctx, c.ID, 2026, 10, []payroll.Input{x}); !fieldErr(err, bad.field) {
			t.Fatalf("%+v: %v", bad, err)
		}
	}
	if _, err := a.SavePayroll(ctx, c.ID, 2026, 10, []payroll.Input{{EmployeeID: jana.ID, DowntimeFrom: "2026-10-05"}}); !fieldErr(err, "inputs.0.downtimeHours") {
		t.Fatalf("obdobie bez hodín: %v", err)
	}
	in.DowntimeFrom, in.DowntimeTo = "2026-10-05", "2026-10-06"
	v, err := a.SavePayroll(ctx, c.ID, 2026, 10, []payroll.Input{in})
	if err != nil {
		t.Fatal(err)
	}
	// 16 h × 10 € × 80 % = 128
	if got := v.Rows[0].Result.DowntimePay; !got.Equal(m.MustParse("128")) {
		t.Fatalf("náhrada %s", got)
	}
	if _, err := a.ClosePayroll(ctx, c.ID, 2026, 10); err != nil {
		t.Fatal(err)
	}
	_, data, err := a.PayrollMVPP(ctx, c.ID, 2026, 10, "R")
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, w := range []string{`sumaVyplNahradyMzdy="128.00"`, `obdobieVyplNahradyMzdyOd="05.10.2026"`, `obdobieVyplNahradyMzdyDo="06.10.2026"`,
		`vylucDobyObdobieOd="26.10.2026"`} {
		if !strings.Contains(s, w) {
			t.Errorf("chýba %q\n%s", w, s)
		}
	}
	for _, bad := range []string{"vylucDobyObdobieDo", "vylucDobyTrva"} {
		if strings.Contains(s, bad) {
			t.Errorf("nemá byť %q", bad)
		}
	}
	// november: starostlivosť trvá, náhrada mzdy nie je
	if _, err := a.ClosePayroll(ctx, c.ID, 2026, 11); err != nil {
		t.Fatal(err)
	}
	_, data, err = a.PayrollMVPP(ctx, c.ID, 2026, 11, "R")
	if err != nil {
		t.Fatal(err)
	}
	if s := string(data); !strings.Contains(s, `vylucDobyTrva="true"`) || strings.Contains(s, "sumaVyplNahradyMzdy") {
		t.Errorf("november:\n%s", s)
	}
}
