package demo

import (
	"context"
	"fmt"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/app"
	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/dpfo"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
	"github.com/fiskus-online/fiskus/backend/internal/store"
)

// seedPayroll pridá zamestnanca s deťmi, dohodárku a študenta na brigáde;
// predchádzajúci mesiac je uzavretý (s dovolenkou), aktuálny otvorený s odmenou a hodinami.
func seedPayroll(ctx context.Context, a *app.App, c store.Company) error {
	today := a.Today()
	if _, err := payroll.ParamsFor(today.Year()); err != nil {
		return nil // mzdy za tento rok Fiškus ešte nepočíta
	}
	start := fmt.Sprintf("%d-01-01", today.Year())
	list := []payroll.Employee{
		{FirstName: "Martin", LastName: "Kováč", Position: "elektrikár", Contract: payroll.TPP, Insurer: "25", Start: "2024-03-01",
			Wage: m.MustParse("1450"), Hours: m.MustParse("40"), NCZD: true, Bonus: true, RC: "880512/0005",
			Children: []dpfo.Child{{Name: "Ema", RC: "130620/0005"}, {Name: "Samuel", RC: "200304/0006"}},
			Street:   "Okružná 14", City: "Žilina", Zip: "01001", IBAN: "SK4609000000005000123456"},
		{FirstName: "Lucia", LastName: "Hronská", Position: "administratíva", Contract: payroll.DoPC, Regular: true, Insurer: "24", Start: start,
			Wage: m.MustParse("420"), Hours: m.MustParse("10"), NCZD: false, City: "Žilina", IBAN: "SK7211000000002900111222", RC: "925612/1006"},
		{FirstName: "Tomáš", LastName: "Bielik", Position: "pomocník na montážach", Contract: payroll.DoBPS, Insurer: "27", Start: start,
			Hourly: true, Wage: m.MustParse("7"), OOP: true, NCZD: true, City: "Bytča", RC: "040315/1001"},
	}
	ids := make([]int64, len(list))
	for i, e := range list {
		s, err := a.SaveEmployee(ctx, c.ID, e)
		if err != nil {
			return fmt.Errorf("%s: %w", e.Name(), err)
		}
		ids[i] = s.ID
	}
	// deň výplaty (termíny v kalendári); účty poisťovní si zadá používateľ
	if _, err := a.SavePayrollPaySettings(ctx, c.ID, app.PayrollPaySettings{PayDay: 12}); err != nil {
		return err
	}
	prev := today.AddMonths(-1)
	if prev.Year() == today.Year() {
		if _, err := a.SavePayroll(ctx, c.ID, prev.Year(), prev.Month(), []payroll.Input{
			{EmployeeID: ids[0], LeaveHours: m.MustParse("16")},
			{EmployeeID: ids[2], Hours: m.MustParse("24")},
		}); err != nil {
			return err
		}
		if _, err := a.ClosePayroll(ctx, c.ID, prev.Year(), prev.Month()); err != nil {
			return err
		}
	}
	// nevyčerpaná dovolenka z minulého roka (evidencia sa začína vo Fiškuse)
	if _, err := a.SaveLeave(ctx, c.ID, today.Year(), ids[0], app.LeaveSetting{CarrySet: true, Carry: m.MustParse("3"),
		Note: fmt.Sprintf("zostatok z roku %d", today.Year()-1)}); err != nil {
		return err
	}
	if _, err := a.SavePayroll(ctx, c.ID, today.Year(), today.Month(), []payroll.Input{
		{EmployeeID: ids[0], Extra: m.MustParse("150"), Note: "odmena za montáž v Martine"},
		{EmployeeID: ids[2], Hours: m.MustParse("36")},
	}); err != nil {
		return err
	}
	return seedAttendance(ctx, a, c, ids)
}

// seedAttendance zapne dochádzkový terminál (PIN všetkých je 1234), nastaví
// pracovnú dobu 7:30 – 16:00 a zapíše
// dochádzku za posledné pracovné dni mesiaca; dnes je prvý zamestnanec v práci.
func seedAttendance(ctx context.Context, a *app.App, c store.Company, ids []int64) error {
	workFrom, workTo, breakAt := "07:30", "16:00", "12:00"
	if _, err := a.SaveAttendanceSettings(ctx, c.ID, app.AttendanceSettingsInput{Terminal: true, AutoBreak: true, WorkFrom: &workFrom, WorkTo: &workTo, BreakAt: &breakAt}); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := a.SetAttendancePIN(ctx, c.ID, id, "1234"); err != nil {
			return err
		}
	}
	// zmeny na rozpis po dňoch
	if _, err := a.SaveAttendanceShifts(ctx, c.ID, []app.Shift{
		{Name: "Ranná", WorkTime: app.WorkTime{From: "06:00", To: "14:00", BreakAt: "10:00"}},
		{Name: "Poobedná", WorkTime: app.WorkTime{From: "14:00", To: "22:00", BreakAt: "18:00"}},
	}); err != nil {
		return err
	}
	// elektrikár sa hlási aj čipom (kód ukážkového čipu 0004821973)
	if _, err := a.SetAttendanceCard(ctx, c.ID, ids[0], "0004821973"); err != nil {
		return err
	}
	// brigádnik chodí popoludní — má vlastnú pracovnú dobu
	if _, err := a.SetAttendanceWorkTime(ctx, c.ID, ids[2], app.WorkTime{From: "13:00", To: "18:00"}); err != nil {
		return err
	}
	today := a.Today()
	now := time.Now()
	punch := func(d invoice.Date, emp int64, hhmm string, k attendance.Kind) error {
		_, err := a.SaveAttendanceEvent(ctx, c.ID, d.Year(), d.Month(), attendance.Event{EmployeeID: emp, At: d.String() + "T" + hhmm, Kind: k})
		return err
	}
	shifts := [][4]string{{"07:58", "12:00", "12:30", "16:32"}, {"08:04", "11:45", "12:15", "16:40"}, {"07:51", "12:10", "12:35", "16:05"}}
	n := 0
	for d := today.AddDays(-1); n < len(shifts) && d.Month() == today.Month(); d = d.AddDays(-1) {
		if wd := d.Weekday(); wd == time.Saturday || wd == time.Sunday || d.String() > now.Format("2006-01-02") {
			continue
		}
		for i, k := range []attendance.Kind{attendance.In, attendance.BreakStart, attendance.BreakEnd, attendance.Out} {
			if err := punch(d, ids[0], shifts[n][i], k); err != nil {
				return err
			}
		}
		// neprítomnosti: elektrikár bol hodinu u lekára, účtovníčka na služobnej ceste
		if n == 0 {
			for _, ab := range []attendance.Absence{
				{EmployeeID: ids[0], Date: d.String(), Kind: attendance.Doctor, Minutes: 60, Note: "preventívna prehliadka"},
				{EmployeeID: ids[1], Date: d.String(), Kind: attendance.Trip, Note: "školenie v Bratislave"},
			} {
				if _, err := a.SaveAttendanceAbsence(ctx, c.ID, d.Year(), d.Month(), ab); err != nil {
					return err
				}
			}
		}
		// študent na brigáde (hodinová mzda) — hodiny sa dajú prevziať do miezd
		if n < 2 {
			if err := punch(d, ids[2], "13:00", attendance.In); err != nil {
				return err
			}
			if err := punch(d, ids[2], []string{"17:30", "18:15"}[n], attendance.Out); err != nil {
				return err
			}
		}
		n++
	}
	if today.String() == now.Format("2006-01-02") && now.Hour() >= 8 {
		return punch(today, ids[0], "07:55", attendance.In)
	}
	return nil
}
