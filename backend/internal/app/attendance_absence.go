package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// wholeDayMinutes je dĺžka celodennej neprítomnosti: denný pracovný čas
// zamestnanca (týždenný / 5); bez určeného času 8 hodín.
func wholeDayMinutes(e payroll.Employee) int {
	if min := int(dailyHours(e).Raw() * 60 / 10000); min > 0 {
		return min
	}
	return 8 * 60
}

// withAbsences doplní do dní zamestnanca jeho neprítomnosti; deň, v ktorom
// je iba neprítomnosť, pribudne.
func withAbsences(days []attendance.Day, absences []attendance.Absence, e payroll.Employee) []attendance.Day {
	out := append([]attendance.Day(nil), days...)
	for i := range out {
		out[i].Absences = []attendance.Absence{}
	}
	whole := wholeDayMinutes(e)
	for _, ab := range absences {
		if ab.EmployeeID != e.ID {
			continue
		}
		ab.Length = ab.Minutes
		if ab.WholeDay() {
			ab.Length = whole
		}
		i := sort.Search(len(out), func(i int) bool { return out[i].Date >= ab.Date })
		if i == len(out) || out[i].Date != ab.Date {
			out = append(out, attendance.Day{})
			copy(out[i+1:], out[i:])
			out[i] = attendance.Day{Date: ab.Date, Problems: []string{}, Events: []attendance.Event{}, Absences: []attendance.Absence{}}
		}
		out[i].Absences = append(out[i].Absences, ab)
		out[i].AbsenceMinutes += ab.Length
	}
	for i := range out {
		sort.SliceStable(out[i].Absences, func(a, b int) bool { return out[i].Absences[a].ID < out[i].Absences[b].ID })
	}
	return out
}

// validAbsence skontroluje neprítomnosť; deň musí patriť do mesiaca ym.
func (a *App) validAbsence(ctx context.Context, cid int64, ym string, ab *attendance.Absence) error {
	var f []invoice.FieldError
	if d, err := invoice.ParseDate(ab.Date); err != nil || d.String() != ab.Date {
		f = append(f, invoice.FieldError{Field: "date", Message: "Zadajte deň"})
	} else if !strings.HasPrefix(ab.Date, ym) {
		f = append(f, invoice.FieldError{Field: "date", Message: "Deň nepatrí do tohto mesiaca"})
	}
	if !ab.Kind.Known() {
		f = append(f, invoice.FieldError{Field: "kind", Message: "Vyberte dôvod neprítomnosti"})
	}
	if ab.Minutes < 0 || ab.Minutes > attendance.MaxAbsence {
		f = append(f, invoice.FieldError{Field: "minutes", Message: "Dĺžka je najviac 24 hodín"})
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return err
	}
	if i := indexEmployee(b.List, ab.EmployeeID); i < 0 {
		f = append(f, invoice.FieldError{Field: "employeeId", Message: "Zamestnanec neexistuje"})
	} else if !b.List[i].ActiveIn(ym) {
		f = append(f, invoice.FieldError{Field: "employeeId", Message: "Zamestnanec v tomto mesiaci nepracuje"})
	}
	ab.Note = strings.TrimSpace(ab.Note)
	if len([]rune(ab.Note)) > 200 {
		f = append(f, invoice.FieldError{Field: "note", Message: "Poznámka najviac 200 znakov"})
	}
	ab.Length = 0
	if len(f) > 0 {
		return &invoice.ValidationError{Fields: f}
	}
	return nil
}

func absenceSummary(name string, ab attendance.Absence) string {
	length := "celý deň"
	if !ab.WholeDay() {
		length = attendance.Clock(ab.Minutes) + " h"
	}
	return fmt.Sprintf("%s: %s %s, %s", name, strings.ToLower(ab.Kind.Label()), ab.Date, length)
}

// SaveAttendanceAbsence zapíše neprítomnosť (id 0) alebo upraví neprítomnosť
// id v mesiaci year/month.
func (a *App) SaveAttendanceAbsence(ctx context.Context, cid int64, year, month int, ab attendance.Absence) (AttendanceView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceView{}, err
	}
	ym := ymOf(year, month)
	if err := a.validAbsence(ctx, cid, ym, &ab); err != nil {
		return AttendanceView{}, err
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	m, err := a.attendanceEvents(ctx, cid, ym)
	if err != nil {
		return AttendanceView{}, err
	}
	action := "create"
	var before any
	if ab.ID != 0 {
		i := indexAbsence(m.Absences, ab.ID)
		if i < 0 {
			return AttendanceView{}, vErr("absence", "Neprítomnosť neexistuje")
		}
		if m.Absences[i].EmployeeID != ab.EmployeeID {
			return AttendanceView{}, vErr("employeeId", "Neprítomnosť patrí inému zamestnancovi")
		}
		action, before = "update", m.Absences[i]
		m.Absences[i] = ab
	} else {
		m.Next++
		ab.ID = m.Next
		m.Absences = append(m.Absences, ab)
	}
	if err := a.saveJSON(ctx, attendanceKey(cid, ym), m); err != nil {
		return AttendanceView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, action, "attendance_absence", ab.EmployeeID,
		"Neprítomnosť — "+absenceSummary(a.employeeName(ctx, cid, ab.EmployeeID), ab), before, ab)
	return a.attendanceView(ctx, cid, year, month)
}

// DeleteAttendanceAbsence zmaže neprítomnosť.
func (a *App) DeleteAttendanceAbsence(ctx context.Context, cid int64, year, month int, id int64) (AttendanceView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceView{}, err
	}
	ym := ymOf(year, month)
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	m, err := a.attendanceEvents(ctx, cid, ym)
	if err != nil {
		return AttendanceView{}, err
	}
	i := indexAbsence(m.Absences, id)
	if i < 0 {
		return AttendanceView{}, vErr("absence", "Neprítomnosť neexistuje")
	}
	old := m.Absences[i]
	m.Absences = append(m.Absences[:i], m.Absences[i+1:]...)
	if err := a.saveJSON(ctx, attendanceKey(cid, ym), m); err != nil {
		return AttendanceView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "delete", "attendance_absence", old.EmployeeID,
		"Neprítomnosť zmazaná — "+absenceSummary(a.employeeName(ctx, cid, old.EmployeeID), old), old, nil)
	return a.attendanceView(ctx, cid, year, month)
}

func indexAbsence(list []attendance.Absence, id int64) int {
	for i, ab := range list {
		if ab.ID == id {
			return i
		}
	}
	return -1
}
