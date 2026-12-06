package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

func TestAbsenceLimit(t *testing.T) {
	cases := []struct {
		name               string
		day, before, month int
		limit, paid, over  int
	}{
		{"prvé čerpanie", 480, 0, 120, 3360, 120, 0},
		{"presne do limitu", 480, 2880, 480, 3360, 480, 0},
		{"časť nad limit", 480, 3000, 480, 3360, 360, 120},
		{"limit vyčerpaný skôr", 480, 3360, 240, 3360, 0, 240},
		{"limit prekročený už skôr", 480, 4000, 60, 3360, 0, 60},
		{"polovičný úväzok", 240, 1500, 300, 1680, 180, 120},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := absenceLimit(attendance.Doctor, payroll.PaidLeaveDays, tc.day, tc.before, tc.month)
			if l.LimitMinutes != tc.limit || l.PaidMinutes != tc.paid || l.OverMinutes != tc.over || l.BeforeMinutes != tc.before || l.MonthMinutes != tc.month {
				t.Errorf("%+v, chcem limit %d, platené %d, nad limit %d", l, tc.limit, tc.paid, tc.over)
			}
		})
	}
}

func TestAttendanceDoctorLimit(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Lenka", LastName: "Lekárová", Contract: payroll.TPP, Insurer: "25",
		Start: "2025-01-01", Wage: m.MustParse("1500"), Hours: m.MustParse("40")})
	agr, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Samo", LastName: "Študent", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7"), Hours: m.MustParse("10")})
	add := func(id int64, date string, kind attendance.AbsenceKind, minutes int) {
		t.Helper()
		var y, mo int
		if _, err := fmt.Sscanf(date, "%d-%d", &y, &mo); err != nil {
			t.Fatal(err)
		}
		if _, err := a.SaveAttendanceAbsence(ctx, cid, y, mo, attendance.Absence{EmployeeID: id, Date: date, Kind: kind, Minutes: minutes}); err != nil {
			t.Fatal(err)
		}
	}
	// lekár: 6 celých dní v marci a júni (2 880 min), sprevádzanie 1 deň v júni;
	// minuloročný lekár sa neráta
	add(emp.ID, "2025-12-10", attendance.Doctor, 0)
	for _, d := range []string{"2026-03-02", "2026-03-03", "2026-03-04", "2026-06-01", "2026-06-02", "2026-06-03"} {
		add(emp.ID, d, attendance.Doctor, 0)
	}
	add(emp.ID, "2026-06-04", attendance.Escort, 0)
	// december: lekár 1 deň + 2 hodiny (600 min; do limitu ostáva 480), sprevádzanie 3 hodiny
	add(emp.ID, "2026-12-01", attendance.Doctor, 0)
	add(emp.ID, "2026-12-02", attendance.Doctor, 120)
	add(emp.ID, "2026-12-03", attendance.Escort, 180)
	add(agr.ID, "2026-12-01", attendance.Doctor, 120)

	v, err := a.Attendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	want := []AbsenceLimit{
		{Kind: attendance.Doctor, Days: 7, LimitMinutes: 3360, BeforeMinutes: 2880, MonthMinutes: 600, PaidMinutes: 480, OverMinutes: 120},
		{Kind: attendance.Escort, Days: 7, LimitMinutes: 3360, BeforeMinutes: 480, MonthMinutes: 180, PaidMinutes: 180, OverMinutes: 0},
	}
	for _, r := range v.Rows {
		switch r.Employee.ID {
		case emp.ID:
			if len(r.Limits) != 2 || r.Limits[0] != want[0] || r.Limits[1] != want[1] {
				t.Errorf("limity: %+v", r.Limits)
			}
		case agr.ID:
			if len(r.Limits) != 0 {
				t.Errorf("pri dohode sa limit nesleduje: %+v", r.Limits)
			}
		}
	}

	// do miezd ide iba čas v limite: 480 + 180 = 660 min = 11 h; 2 h sú bez náhrady
	pv, err := a.PayrollHoursFromAttendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	at := pv.Attendance[emp.ID]
	if !at.PaidHours.Equal(m.MustParse("11")) || !at.UnpaidHours.Equal(m.MustParse("2")) {
		t.Errorf("platené %s, nad limit %s; chcem 11 a 2", at.PaidHours, at.UnpaidHours)
	}
	for _, r := range pv.Rows {
		if r.Employee.ID == emp.ID && !r.Input.ObstacleHours.Equal(m.MustParse("11")) {
			t.Errorf("prevzaté prekážky %s, chcem 11", r.Input.ObstacleHours)
		}
	}
	// v júni je všetko v limite
	jv, _ := a.Payroll(ctx, cid, 2026, 6)
	if at := jv.Attendance[emp.ID]; !at.PaidHours.Equal(m.MustParse("32")) || !at.UnpaidHours.IsZero() {
		t.Errorf("jún: platené %s, nad limit %s", at.PaidHours, at.UnpaidHours)
	}

	// vyšší limit z nastavenia firmy: lekár 8 dní → v decembri je všetko v limite (3 840 min)
	if _, err = a.SavePayrollRules(ctx, cid, PayrollRulesInput{Rules: &payroll.WageRules{DoctorDays: 3}}); err == nil {
		t.Error("limit pod zákonných 7 dní prešiel")
	}
	rv, err := a.SavePayrollRules(ctx, cid, PayrollRulesInput{Rules: &payroll.WageRules{DoctorDays: 8, OvertimeAvgFund: true}})
	if err != nil || rv.Rules != (payroll.WageRules{DoctorDays: 8, EscortDays: 7, OvertimeAvgFund: true, DowntimePercent: 60}) {
		t.Fatalf("uloženie pravidiel: %v, %+v", err, rv.Rules)
	}
	v, _ = a.Attendance(ctx, cid, 2026, 12)
	for _, r := range v.Rows {
		if r.Employee.ID == emp.ID && (r.Limits[0].Days != 8 || r.Limits[0].LimitMinutes != 3840 || r.Limits[0].OverMinutes != 0 || r.Limits[1].Days != 7) {
			t.Errorf("limity po zmene pravidiel: %+v", r.Limits)
		}
	}
	pv, _ = a.Payroll(ctx, cid, 2026, 12)
	if at := pv.Attendance[emp.ID]; !at.PaidHours.Equal(m.MustParse("13")) || !at.UnpaidHours.IsZero() || !pv.Rates.Rules.OvertimeAvgFund {
		t.Errorf("po zmene pravidiel: platené %s, nad limit %s", at.PaidHours, at.UnpaidHours)
	}
}
