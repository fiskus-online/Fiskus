package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/calendar"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Dovolenka a PN: priemerný zárobok z predchádzajúceho štvrťroka a DVZ
// z predchádzajúceho roka z uzavretých miezd.
func TestPayrollAbsence(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	jana, err := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Jana", LastName: "Stála", Contract: payroll.TPP, Insurer: "25",
		Start: "2025-01-01", Wage: m.MustParse("1600"), Hours: m.MustParse("40")})
	if err != nil {
		t.Fatal(err)
	}
	for _, ym := range [][2]int{{2025, 1}, {2025, 2}, {2025, 3}, {2025, 4}, {2025, 5}, {2025, 6}, {2025, 7}, {2025, 8}, {2025, 9}, {2025, 10}, {2025, 11}, {2025, 12}, {2026, 1}, {2026, 2}, {2026, 3}} {
		if _, err := a.ClosePayroll(ctx, cid, ym[0], ym[1]); err != nil {
			t.Fatal(ym, err)
		}
	}
	peter, err := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Peter", LastName: "Nový", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-02-02", Wage: m.MustParse("1600"), Hours: m.MustParse("40")})
	if err != nil {
		t.Fatal(err)
	}
	v, err := a.SavePayroll(ctx, cid, 2026, 4, []payroll.Input{
		{EmployeeID: jana.ID, LeaveHours: m.MustParse("16"), Sick: []payroll.SickSpell{{Start: "2026-04-20", End: "2026-04-30"}}},
		{EmployeeID: peter.ID, Sick: []payroll.SickSpell{{Start: "2026-04-01", End: "2026-04-03"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	res := map[int64]payroll.Result{}
	for _, r := range v.Rows {
		res[r.Employee.ID] = r.Result
	}
	// fond 1. štvrťroka podľa sviatkov v legislatíve
	days := calendar.NewDays(a.legalParams().Holidays)
	q1 := m.Zero
	for mo := 1; mo <= 3; mo++ {
		q1 = q1.Add(fundHours(jana, 2026, mo, days, true))
	}
	avg := payroll.AvgHourly(m.MustParse("4800"), q1)
	april := fundHours(jana, 2026, 4, days, false)
	// PN 20. – 30. 4.: 9 pracovných dní × 8 h
	base := m.MustParse("1600").MulRatio(april.Sub(m.MustParse("88")), april).RoundCents()
	rj := res[jana.ID]
	tests := []struct {
		name      string
		got, want m.Dec
	}{
		{"priemerný zárobok z 1. štvrťroka", rj.AvgHourly, avg},
		{"náhrada mzdy 16 h", rj.LeavePay, avg.Mul(m.MustParse("16")).RoundCents()},
		{"základná mzda bez dovolenky a PN", rj.BaseWage, base},
		// 19 200 / 365 = 52,6027; 3 × 25 % + 8 × 55 % → 270,903… nahor
		{"DVZ z roku 2025", rj.DVZ, m.MustParse("52.6027")},
		{"náhrada príjmu 11 dní", rj.SickPay, m.MustParse("270.91")},
		// poistenie 58 dní: pravdepodobný DVZ 1 600 / 30 = 53,3333; 3 × 25 % = 39,999975 → 40,00
		{"nový zamestnanec: pravdepodobný DVZ", res[peter.ID].DVZ, m.MustParse("53.3333")},
		{"nový zamestnanec: náhrada 3 dni", res[peter.ID].SickPay, m.MustParse("40")},
	}
	for _, tt := range tests {
		if !tt.got.Equal(tt.want) {
			t.Errorf("%s: %s, chcem %s", tt.name, tt.got, tt.want)
		}
	}
	if rj.SickDays != 11 || !strings.Contains(strings.Join(rj.Notes, " "), "1. štvrťroka 2026") {
		t.Errorf("dni PN a poznámky: %d %v", rj.SickDays, rj.Notes)
	}

	// PN pokračuje v máji: náhrada iba za 12. – 14. deň (1. – 3. 5.)
	v, err = a.SavePayroll(ctx, cid, 2026, 5, []payroll.Input{{EmployeeID: jana.ID, Sick: []payroll.SickSpell{{Start: "2026-04-20", End: "2026-05-10"}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range v.Rows {
		if r.Employee.ID == jana.ID && (r.Result.SickDays != 3 || !r.Result.SickPay.Equal(payroll.SickPayAmount(m.MustParse("52.6027"), 0, 3))) {
			t.Errorf("máj: %d dní, %s", r.Result.SickDays, r.Result.SickPay)
		}
	}

	// ručný DVZ a chyby vstupov
	v, err = a.SavePayroll(ctx, cid, 2026, 6, []payroll.Input{{EmployeeID: jana.ID, DVZ: m.MustParse("40"), Sick: []payroll.SickSpell{{Start: "2026-06-01", End: "2026-06-03"}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range v.Rows {
		if r.Employee.ID == jana.ID && !r.Result.SickPay.Equal(m.MustParse("30")) {
			t.Errorf("ručný DVZ: %s", r.Result.SickPay)
		}
	}
	var ve *invoice.ValidationError
	_, err = a.SavePayroll(ctx, cid, 2026, 7, []payroll.Input{{EmployeeID: jana.ID, LeaveHours: m.MustParse("-1"),
		Sick: []payroll.SickSpell{{Start: "2026-07-10", End: "2026-07-01"}, {Start: ""}}}})
	if !errors.As(err, &ve) || len(ve.Fields) != 3 {
		t.Errorf("chyby vstupov: %v", err)
	}
	dohoda, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivan", LastName: "Dohodár", Contract: payroll.DoVP, Insurer: "25",
		Start: "2026-08-01", Wage: m.MustParse("200")})
	if _, err = a.SavePayroll(ctx, cid, 2026, 8, []payroll.Input{{EmployeeID: dohoda.ID, Sick: []payroll.SickSpell{{Start: "2026-08-03"}}}}); err == nil ||
		!strings.Contains(err.Error(), "nemocensky poistený") {
		t.Errorf("dohoda bez nemocenského: %v", err)
	}
}
