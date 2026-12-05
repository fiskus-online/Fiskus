package app

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/calendar"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Evidencia dovoleniek: nárok za rok (payroll.LeaveDays), prenos
// nevyčerpanej dovolenky z minulého roka (§ 113 ZP), čerpanie z hodín
// dovolenky vo mzdách a zostatok. Iba pracovný pomer — dohodárom dovolenka
// nepatrí.

// LeaveSetting sú ručné údaje zamestnanca za rok.
type LeaveSetting struct {
	CarrySet bool      `json:"carrySet"` // prenos zadaný ručne
	Carry    money.Dec `json:"carry"`    // dni prenesené z minulého roka
	Note     string    `json:"note"`
	// krátenie podľa § 109 ZP — iba ak sa zamestnávateľ rozhodne krátiť
	Cut           bool      `json:"cut"`           // krátiť za zameškané pracovné dni (ods. 1)
	MissedSet     bool      `json:"missedSet"`     // zameškané dni zadané ručne (inak dni PN z miezd)
	Missed        int       `json:"missed"`        // zameškané pracovné dni
	Unexcused     money.Dec `json:"unexcused"`     // neospravedlnene zameškané zmeny (ods. 3)
	UnexcusedRate int       `json:"unexcusedRate"` // dni krátenia za zmenu: 1 alebo 2
}

// LeaveRow je dovolenka zamestnanca za rok (v dňoch pri päťdňovom týždni).
type LeaveRow struct {
	Employee   payroll.Employee  `json:"employee"`
	Weeks      int               `json:"weeks"`
	Kind       payroll.LeaveKind `json:"kind"`
	Entitled   money.Dec         `json:"entitled"`
	SickDays   int               `json:"sickDays"` // pracovné dni PN z miezd roka
	Missed     int               `json:"missed"`   // zameškané dni použité na krátenie
	Cut        money.Dec         `json:"cut"`      // krátenie podľa § 109 ZP
	Carry      money.Dec         `json:"carry"`
	CarryAuto  bool              `json:"carryAuto"` // prenos vypočítaný zo zostatku minulého roka
	Taken      money.Dec         `json:"taken"`
	TakenHours money.Dec         `json:"takenHours"`
	Remaining  money.Dec         `json:"remaining"`
	ByMonth    []money.Dec       `json:"byMonth"` // čerpané dni po mesiacoch
	Setting    LeaveSetting      `json:"setting"`
}

// LeaveView je evidencia dovoleniek za rok.
type LeaveView struct {
	Year int        `json:"year"`
	List []LeaveRow `json:"list"`
}

func leaveKey(cid int64, year int) string {
	return "payroll.leave." + strconv.FormatInt(cid, 10) + "." + strconv.Itoa(year)
}

type leaveCtx struct {
	a        *App
	ctx      context.Context
	cid      int64
	days     *calendar.Days
	months   map[[2]int]*PayrollMonth
	settings map[int]map[string]LeaveSetting
}

func (l *leaveCtx) month(y, m int) (*PayrollMonth, error) {
	k := [2]int{y, m}
	if pm, ok := l.months[k]; ok {
		return pm, nil
	}
	pm := &PayrollMonth{}
	if _, err := l.a.loadJSON(l.ctx, payrollKey(l.cid, y, m), pm); err != nil {
		return nil, err
	}
	l.months[k] = pm
	return pm, nil
}

func (l *leaveCtx) setting(y int, id int64) (LeaveSetting, error) {
	s, ok := l.settings[y]
	if !ok {
		s = map[string]LeaveSetting{}
		if _, err := l.a.loadJSON(l.ctx, leaveKey(l.cid, y), &s); err != nil {
			return LeaveSetting{}, err
		}
		l.settings[y] = s
	}
	return s[strconv.FormatInt(id, 10)], nil
}

// taken vráti čerpanú dovolenku po mesiacoch a či má zamestnanec v roku nejakú mzdu.
func (l *leaveCtx) taken(e payroll.Employee, y int) ([]money.Dec, money.Dec, bool, error) {
	by := make([]money.Dec, 12)
	hours := money.Zero
	has := false
	for m := 1; m <= 12; m++ {
		pm, err := l.month(y, m)
		if err != nil {
			return nil, hours, false, err
		}
		emp := e
		for _, x := range pm.Employees {
			if x.ID == e.ID {
				emp = x
			}
		}
		for _, in := range pm.Inputs {
			if in.EmployeeID != e.ID {
				continue
			}
			has = true
			if in.LeaveHours.Sign() <= 0 {
				continue
			}
			daily := dailyHours(emp)
			if daily.Sign() <= 0 {
				daily = money.FromInt(8)
			}
			by[m-1] = in.LeaveHours.MulRatio(money.FromInt(1), daily)
			hours = hours.Add(in.LeaveHours)
		}
		if pm.Closed {
			for _, x := range pm.Employees {
				if x.ID == e.ID {
					has = true
				}
			}
		}
	}
	return by, hours, has, nil
}

// employment vráti trvanie pracovného pomeru v roku.
func (l *leaveCtx) employment(e payroll.Employee, y int) (whole bool, months, workdays int) {
	from, to := invoice.NewDate(y, 1, 1), invoice.NewDate(y, 12, 31)
	if d, err := invoice.ParseDate(e.Start); err == nil && d.After(from) {
		from = d
	}
	if d, err := invoice.ParseDate(e.End); err == nil && d.Before(to) {
		to = d
	}
	if to.Before(from) {
		return false, 0, 0
	}
	whole = from.Month() == 1 && from.Day() == 1 && to.Month() == 12 && to.Day() == 31
	for m := 1; m <= 12; m++ {
		first, last := monthBounds(y, m)
		if !from.After(first) && !to.Before(last) {
			months++
		}
	}
	for d := from; !d.After(to); d = d.AddDays(1) {
		if l.days.Workday(d) {
			workdays++
		}
	}
	return whole, months, workdays
}

// row vypočíta dovolenku zamestnanca za rok; depth obmedzuje prenos do minulosti.
func (l *leaveCtx) row(e payroll.Employee, y, depth int) (LeaveRow, bool, error) {
	r := LeaveRow{Employee: e, Weeks: payroll.LeaveWeeks(e, y)}
	whole, months, workdays := l.employment(e, y)
	r.Entitled, r.Kind = payroll.LeaveDays(r.Weeks, whole, months, workdays)
	by, hours, has, err := l.taken(e, y)
	if err != nil {
		return r, false, err
	}
	r.ByMonth, r.TakenHours = by, hours
	for _, d := range by {
		r.Taken = r.Taken.Add(d)
	}
	r.Taken = r.Taken.RoundTo(2)
	if r.Setting, err = l.setting(y, e.ID); err != nil {
		return r, false, err
	}
	if r.Setting.CarrySet {
		r.Carry = r.Setting.Carry
	} else if depth > 0 && e.Start < fmt.Sprintf("%04d-01-01", y) {
		prev, ok, err := l.row(e, y-1, depth-1)
		if err != nil {
			return r, false, err
		}
		if ok {
			r.Carry, r.CarryAuto = prev.Remaining, true
		}
	}
	if r.SickDays, err = l.sickDays(e, y); err != nil {
		return r, false, err
	}
	st := r.Setting
	if st.Cut {
		r.Missed = r.SickDays
		if st.MissedSet {
			r.Missed = st.Missed
		}
	}
	r.Cut = payroll.LeaveCut(r.Weeks, r.Entitled, whole, r.Missed, st.Unexcused, st.UnexcusedRate)
	r.Remaining = r.Entitled.Sub(r.Cut).Add(r.Carry).Sub(r.Taken)
	return r, has || st.CarrySet, nil
}

// sickDays spočíta pracovné dni PN zamestnanca v roku zo vstupov miezd.
func (l *leaveCtx) sickDays(e payroll.Employee, y int) (int, error) {
	seen := map[invoice.Date]bool{}
	for m := 1; m <= 12; m++ {
		pm, err := l.month(y, m)
		if err != nil {
			return 0, err
		}
		first, last := monthBounds(y, m)
		for _, in := range pm.Inputs {
			if in.EmployeeID != e.ID {
				continue
			}
			for _, s := range in.Sick {
				if _, a, b, ok := spellRange(s, first, last); ok {
					for d := a; !d.After(b); d = d.AddDays(1) {
						if l.days.Workday(d) && withinEmployment(e, d) {
							seen[d] = true
						}
					}
				}
			}
		}
	}
	return len(seen), nil
}

func (a *App) leaveCtx(ctx context.Context, cid int64) *leaveCtx {
	return &leaveCtx{a: a, ctx: ctx, cid: cid, days: calendar.NewDays(a.legalParams().Holidays),
		months: map[[2]int]*PayrollMonth{}, settings: map[int]map[string]LeaveSetting{}}
}

// Leaves vráti evidenciu dovoleniek zamestnancov v pracovnom pomere za rok.
func (a *App) Leaves(ctx context.Context, cid int64, year int) (LeaveView, error) {
	v := LeaveView{Year: year, List: []LeaveRow{}}
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerRead); err != nil {
		return v, err
	}
	if year < 2000 || year > time.Now().Year()+1 {
		return v, vErr("year", "Neplatný rok")
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return v, err
	}
	l := a.leaveCtx(ctx, cid)
	for _, e := range b.List {
		if e.Contract != payroll.TPP || !activeInYear(e, year) {
			continue
		}
		r, _, err := l.row(e, year, 10)
		if err != nil {
			return v, err
		}
		v.List = append(v.List, r)
	}
	sort.Slice(v.List, func(i, j int) bool { return v.List[i].Employee.Name() < v.List[j].Employee.Name() })
	return v, nil
}

func activeInYear(e payroll.Employee, y int) bool {
	for m := 1; m <= 12; m++ {
		if e.ActiveIn(fmt.Sprintf("%04d-%02d", y, m)) {
			return true
		}
	}
	return false
}

// SaveLeave uloží ručný prenos dovolenky a poznámku zamestnanca za rok.
func (a *App) SaveLeave(ctx context.Context, cid int64, year int, empID int64, s LeaveSetting) (LeaveView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return LeaveView{}, err
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return LeaveView{}, err
	}
	i := indexEmployee(b.List, empID)
	if i < 0 || b.List[i].Contract != payroll.TPP {
		return LeaveView{}, vErr("employee", "Zamestnanec v pracovnom pomere neexistuje")
	}
	s.Note = strings.TrimSpace(s.Note)
	if !s.CarrySet {
		s.Carry = money.Zero
	}
	if s.Carry.Cmp(money.FromInt(-100)) < 0 || s.Carry.Cmp(money.FromInt(100)) > 0 {
		return LeaveView{}, vErr("carry", "Prenos dovolenky −100 až 100 dní")
	}
	if !s.Cut || !s.MissedSet {
		s.MissedSet, s.Missed = false, 0
	}
	if s.Missed < 0 || s.Missed > 366 {
		return LeaveView{}, vErr("missed", "Zameškané pracovné dni 0 až 366")
	}
	if s.Unexcused.Sign() < 0 || s.Unexcused.Cmp(money.FromInt(366)) > 0 {
		return LeaveView{}, vErr("unexcused", "Neospravedlnené zmeny 0 až 366")
	}
	switch {
	case s.Unexcused.IsZero():
		s.UnexcusedRate = 0
	case s.UnexcusedRate == 0:
		s.UnexcusedRate = 1
	case s.UnexcusedRate != 1 && s.UnexcusedRate != 2:
		return LeaveView{}, vErr("unexcusedRate", "Za neospravedlnenú zmenu možno krátiť o 1 alebo 2 dni")
	}
	all := map[string]LeaveSetting{}
	if _, err := a.loadJSON(ctx, leaveKey(cid, year), &all); err != nil {
		return LeaveView{}, err
	}
	all[strconv.FormatInt(empID, 10)] = s
	if err := a.saveJSON(ctx, leaveKey(cid, year), all); err != nil {
		return LeaveView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "leave", empID, fmt.Sprintf("Dovolenka %d: %s", year, b.List[i].Name()), nil, s)
	return a.Leaves(ctx, cid, year)
}
