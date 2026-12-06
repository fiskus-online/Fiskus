package app

import (
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

func TestCompBalance(t *testing.T) {
	months := []string{"2026-05", "2026-06", "2026-07", "2026-08", "2026-09", "2026-10", "2026-11"}
	d := func(list ...string) []m.Dec {
		out := make([]m.Dec, len(months))
		for i, s := range list {
			out[i] = m.MustParse(s)
		}
		return out
	}
	cases := []struct {
		name                        string
		earned, taken               []m.Dec
		sumE, sumT, left, over, due string
	}{
		{"nič", d(), d(), "0", "0", "0", "0", ""},
		{"nárok v aktuálnom mesiaci", d("0", "0", "0", "0", "0", "0", "6"), d(), "6", "0", "6", "0", "2027-03"},
		{"všetko vyčerpané", d("0", "0", "0", "0", "8", "0", "0"), d("0", "0", "0", "0", "0", "8", "0"), "8", "8", "0", "0", ""},
		// júl + 4 mesiace = november: ešte v lehote
		{"posledný mesiac lehoty", d("0", "0", "8", "0", "0", "0", "0"), d("0", "0", "0", "3", "0", "0", "0"), "8", "3", "5", "0", "2026-11"},
		// jún + 4 = október: v novembri po lehote
		{"po lehote", d("0", "8", "0", "0", "0", "0", "0"), d("0", "0", "0", "3", "0", "0", "0"), "8", "3", "5", "5", ""},
		// čerpanie ide na najstarší nárok: z mája ostane 2 h po lehote, október v lehote
		{"čerpanie od najstaršieho", d("6", "0", "0", "0", "0", "4", "0"), d("0", "0", "0", "0", "4", "0", "0"), "10", "4", "6", "2", "2027-02"},
		{"čerpané viac než nárok", d("0", "0", "0", "0", "4", "0", "0"), d("0", "0", "0", "0", "0", "8", "0"), "4", "8", "0", "0", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := compBalance(months, tc.earned, tc.taken, payroll.CompMonths)
			if !c.Earned.Equal(m.MustParse(tc.sumE)) || !c.Taken.Equal(m.MustParse(tc.sumT)) || !c.Left.Equal(m.MustParse(tc.left)) ||
				!c.Overdue.Equal(m.MustParse(tc.over)) || c.Due != tc.due {
				t.Errorf("%+v, chcem nárok %s, čerpané %s, ostáva %s, po lehote %s, do %q", c, tc.sumE, tc.sumT, tc.left, tc.over, tc.due)
			}
		})
	}
}

func TestPayrollCompTime(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Nina", LastName: "Nadčasová", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1740"), Hours: m.MustParse("40")})
	row := func(v PayrollView) PayrollRow {
		t.Helper()
		for _, r := range v.Rows {
			if r.Employee.ID == emp.ID {
				return r
			}
		}
		t.Fatal("zamestnanec chýba")
		return PayrollRow{}
	}
	v, err := a.Payroll(ctx, cid, 2026, 9)
	if err != nil {
		t.Fatal(err)
	}
	if row(v).Comp != nil {
		t.Fatalf("bez nadčasu nemá byť stav náhradného voľna: %+v", row(v).Comp)
	}
	// viac hodín za náhradné voľno než nadčasu
	if _, err = a.SavePayroll(ctx, cid, 2026, 9, []payroll.Input{{EmployeeID: emp.ID, OvertimeHours: m.MustParse("4"), OvertimeCompHours: m.MustParse("5")}}); err == nil {
		t.Error("náhradné voľno nad hodiny nadčasu prešlo")
	}
	// september: 10 h nadčasu, z toho 8 h za náhradné voľno → mzda a zvýhodnenie iba za 2 h
	// mzda 1 740 / 176 h × 2 = 19,77; zvýhodnenie 2 × 10,0385 × 25 % = 5,02 (nahor)
	v, err = a.SavePayroll(ctx, cid, 2026, 9, []payroll.Input{{EmployeeID: emp.ID, OvertimeHours: m.MustParse("10"), OvertimeCompHours: m.MustParse("8")}})
	if err != nil {
		t.Fatal(err)
	}
	r := row(v)
	if !r.Result.OvertimeWage.Equal(m.MustParse("19.77")) || !r.Result.OvertimePay.Equal(m.MustParse("5.02")) {
		t.Errorf("mzda za nadčas %s, zvýhodnenie %s", r.Result.OvertimeWage, r.Result.OvertimePay)
	}
	if r.Comp == nil || !r.Comp.Left.Equal(m.MustParse("8")) || r.Comp.Due != "2027-01" || !r.Comp.Overdue.IsZero() {
		t.Fatalf("september: %+v", r.Comp)
	}
	// október: čerpaný jeden deň bez 2 hodín (6 h) náhradného voľna
	if _, err = a.SaveAttendanceAbsence(ctx, cid, 2026, 10, attendance.Absence{EmployeeID: emp.ID, Date: "2026-10-05", Kind: attendance.CompTime, Minutes: 360}); err != nil {
		t.Fatal(err)
	}
	v, _ = a.Payroll(ctx, cid, 2026, 10)
	if c := row(v).Comp; c == nil || !c.Earned.Equal(m.MustParse("8")) || !c.Taken.Equal(m.MustParse("6")) || !c.Left.Equal(m.MustParse("2")) || c.Due != "2027-01" {
		t.Errorf("október: %+v", c)
	}
	// január 2027 je posledný mesiac lehoty, vo februári sú 2 h po lehote
	v, _ = a.Payroll(ctx, cid, 2027, 1)
	if c := row(v).Comp; c == nil || !c.Overdue.IsZero() || c.Due != "2027-01" {
		t.Errorf("január: %+v", c)
	}
	v, _ = a.Payroll(ctx, cid, 2027, 2)
	if c := row(v).Comp; c == nil || !c.Overdue.Equal(m.MustParse("2")) || c.Due != "" {
		t.Errorf("február: %+v", c)
	}

	// pravidlá firmy: lehota 6 mesiacov → vo februári ešte nie je po lehote
	if _, err = a.SavePayrollRules(ctx, cid, PayrollRulesInput{Comp: &payroll.CompRules{Months: 40}}); err == nil {
		t.Error("lehota 40 mesiacov prešla")
	}
	rv, err := a.SavePayrollRules(ctx, cid, PayrollRulesInput{Comp: &payroll.CompRules{Months: 6, PayNow: true}})
	if err != nil || rv.Comp != (payroll.CompRules{Months: 6, PayNow: true}) {
		t.Fatalf("uloženie pravidiel: %v, %+v", err, rv.Comp)
	}
	v, _ = a.Payroll(ctx, cid, 2027, 2)
	if c := row(v).Comp; c == nil || !c.Overdue.IsZero() || c.Due != "2027-03" || c.Months != 6 || !v.Rates.Comp.PayNow {
		t.Errorf("február pri lehote 6 mesiacov: %+v", c)
	}
	// mzda hneď: v septembri mzda za všetkých 10 h (1 740 / 176 × 10 = 98,86), zvýhodnenie stále za 2 h
	v, _ = a.Payroll(ctx, cid, 2026, 9)
	if r := row(v).Result; !r.OvertimeWage.Equal(m.MustParse("98.86")) || !r.OvertimePay.Equal(m.MustParse("5.02")) {
		t.Errorf("mzda hneď: mzda %s, zvýhodnenie %s", r.OvertimeWage, r.OvertimePay)
	}
	// v októbri sa čerpaných 6 h prevezme z dochádzky a kráti mzdu: 1 740 × (176 − 6) / 176 = 1 680,68
	v, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 10)
	if err != nil {
		t.Fatal(err)
	}
	if r := row(v); !r.Input.CompTakenHours.Equal(m.MustParse("6")) || !r.Result.BaseWage.Equal(m.MustParse("1680.68")) {
		t.Errorf("október pri mzde hneď: čerpané %s, základná mzda %s", r.Input.CompTakenHours, r.Result.BaseWage)
	}
	// späť na zákonné pravidlo: mzda sa nekráti, hoci čerpanie ostalo zapísané
	if _, err = a.SavePayrollRules(ctx, cid, PayrollRulesInput{Comp: &payroll.CompRules{}}); err != nil {
		t.Fatal(err)
	}
	v, _ = a.Payroll(ctx, cid, 2026, 10)
	if r := row(v); !r.Result.BaseWage.Equal(m.MustParse("1740")) || v.Rates.Comp.Months != payroll.CompMonths {
		t.Errorf("zákonné pravidlo: základná mzda %s, lehota %d", r.Result.BaseWage, v.Rates.Comp.Months)
	}
}
