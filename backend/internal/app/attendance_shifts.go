package app

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
)

// Shift je pomenovaná zmena firmy (ranná, poobedná, nočná) s pracovnou dobou.
type Shift struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	WorkTime
}

// MaxShifts je najviac zmien, ktoré firma môže mať.
const MaxShifts = 12

func (c attendanceConfig) shift(id int) (Shift, bool) {
	for _, s := range c.Shifts {
		if s.ID == id {
			return s, true
		}
	}
	return Shift{}, false
}

// SaveAttendanceShifts uloží zoznam zmien firmy: zmena s id sa upraví, bez id
// pribudne, chýbajúca sa zmaže (rozpis na ňu potom neplatí).
func (a *App) SaveAttendanceShifts(ctx context.Context, cid int64, shifts []Shift) (AttendanceSettings, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceSettings{}, err
	}
	var f []invoice.FieldError
	bad := func(i int, field, msg string) {
		f = append(f, invoice.FieldError{Field: fmt.Sprintf("shifts.%d.%s", i, field), Message: msg})
	}
	if len(shifts) > MaxShifts {
		return AttendanceSettings{}, vErr("shifts", fmt.Sprintf("Najviac %d zmien", MaxShifts))
	}
	names := map[string]bool{}
	for i := range shifts {
		s := &shifts[i]
		s.Name = strings.TrimSpace(s.Name)
		s.From, s.To, s.BreakAt = strings.TrimSpace(s.From), strings.TrimSpace(s.To), strings.TrimSpace(s.BreakAt)
		key := strings.ToLower(s.Name)
		switch {
		case s.Name == "":
			bad(i, "name", "Zadajte názov zmeny")
		case len([]rune(s.Name)) > 30:
			bad(i, "name", "Názov najviac 30 znakov")
		case names[key]:
			bad(i, "name", "Zmena s týmto názvom už je")
		}
		names[key] = true
		if s.From == "" && s.To == "" {
			bad(i, "workFrom", "Zadajte začiatok a koniec zmeny")
		}
		for _, e := range s.WorkTime.check() {
			bad(i, e.Field, e.Message)
		}
	}
	if len(f) > 0 {
		return AttendanceSettings{}, &invoice.ValidationError{Fields: f}
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	for i := range shifts {
		if _, ok := c.shift(shifts[i].ID); !ok || shifts[i].ID <= 0 {
			c.NextShift++
			shifts[i].ID = c.NextShift
		}
	}
	before := c.Shifts
	c.Shifts = shifts
	if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
		return AttendanceSettings{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "attendance_shifts", 0, "Zmeny v dochádzke", before, shifts)
	return c.view(), nil
}

// PlanInput je rozpis zmien zamestnanca: deň (RRRR-MM-DD) → zmena; 0 rozpis dňa zruší.
type PlanInput struct {
	EmployeeID int64          `json:"employeeId"`
	Days       map[string]int `json:"days"`
}

// SaveAttendancePlan zapíše rozpis zmien zamestnanca na dni mesiaca;
// neuvedené dni sa nemenia.
func (a *App) SaveAttendancePlan(ctx context.Context, cid int64, year, month int, in PlanInput) (AttendanceView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceView{}, err
	}
	ym := ymOf(year, month)
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return AttendanceView{}, err
	}
	i := indexEmployee(b.List, in.EmployeeID)
	if i < 0 {
		return AttendanceView{}, vErr("employeeId", "Zamestnanec neexistuje")
	}
	if !b.List[i].ActiveIn(ym) {
		return AttendanceView{}, vErr("employeeId", "Zamestnanec v tomto mesiaci nepracuje")
	}
	if len(in.Days) == 0 {
		return AttendanceView{}, vErr("days", "Vyberte aspoň jeden deň")
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return AttendanceView{}, err
	}
	dates := make([]string, 0, len(in.Days))
	for d, id := range in.Days {
		if day, err := invoice.ParseDate(d); err != nil || day.String() != d || !strings.HasPrefix(d, ym) {
			return AttendanceView{}, vErr("days", "Deň "+d+" nepatrí do tohto mesiaca")
		}
		if _, ok := c.shift(id); id != 0 && !ok {
			return AttendanceView{}, vErr("days", "Zmena neexistuje")
		}
		dates = append(dates, d)
	}
	sort.Strings(dates)
	m, err := a.attendanceEvents(ctx, cid, ym)
	if err != nil {
		return AttendanceView{}, err
	}
	key := strconv.FormatInt(in.EmployeeID, 10)
	if m.Plan == nil {
		m.Plan = map[string]map[string]int{}
	}
	if m.Plan[key] == nil {
		m.Plan[key] = map[string]int{}
	}
	for _, d := range dates {
		if id := in.Days[d]; id == 0 {
			delete(m.Plan[key], d)
		} else {
			m.Plan[key][d] = id
		}
	}
	if len(m.Plan[key]) == 0 {
		delete(m.Plan, key)
	}
	if err := a.saveJSON(ctx, attendanceKey(cid, ym), m); err != nil {
		return AttendanceView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "attendance_plan", in.EmployeeID,
		fmt.Sprintf("Rozpis zmien — %s: %d dní (%s – %s)", b.List[i].Name(), len(dates), dates[0], dates[len(dates)-1]), nil, in)
	return a.attendanceView(ctx, cid, year, month)
}

// planOf vráti platný rozpis zamestnanca v mesiaci (iba existujúce zmeny).
func (c attendanceConfig) planOf(m attendanceMonth, emp int64) map[string]int {
	out := map[string]int{}
	for d, id := range m.Plan[strconv.FormatInt(emp, 10)] {
		if _, ok := c.shift(id); ok {
			out[d] = id
		}
	}
	return out
}

// checkPlan porovná dni zamestnanca s rozpisom zmien: deň s neprítomnosťou
// sa za meškanie ani skorší odchod nepovažuje (neprítomnosť ho vysvetľuje)
// a naplánovaný deň pred dneškom bez dochádzky aj neprítomnosti pribudne
// ako zmeškaná zmena.
func checkPlan(days []attendance.Day, plan map[string]int, today string) []attendance.Day {
	out := append([]attendance.Day(nil), days...)
	seen := map[string]bool{}
	for i := range out {
		seen[out[i].Date] = true
		if len(out[i].Absences) > 0 {
			out[i].Late, out[i].Early = 0, 0
		}
	}
	for d := range plan {
		if d < today && !seen[d] {
			out = append(out, attendance.Day{Date: d, Missed: true, Problems: []string{}, Events: []attendance.Event{}, Absences: []attendance.Absence{}})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}
