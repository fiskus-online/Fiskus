package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/calendar"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Priemerný zárobok a denný vymeriavací základ z uzavretých miezd.
//
// Priemerný hodinový zárobok (§ 134 Zákonníka práce) je mzda zúčtovaná za
// odpracovaný čas v predchádzajúcom kalendárnom štvrťroku (základná mzda,
// odmeny a príplatky; bez náhrad) delená odpracovanými hodinami; pri
// mesačnej mzde sú hodiny fond pracovného času bez dovolenky a PN. Bez
// uzavretých miezd v štvrťroku sa použije pravdepodobný zárobok zo
// mzdy podľa zmluvy.
//
// Denný vymeriavací základ na náhradu príjmu (§ 8 zákona č. 462/2003 Z. z.,
// § 54 zákona č. 461/2003 Z. z.) je úhrn vymeriavacích základov na
// nemocenské poistenie v rozhodujúcom období delený počtom jeho dní bez
// dní PN: rozhodujúce obdobie je predchádzajúci kalendárny rok, pri
// poistení vzniknutom neskôr obdobie od jeho vzniku do konca mesiaca pred
// PN; pri poistení kratšom ako 90 dní sa DVZ určí zo mzdy v mesiaci, keď
// PN vznikla.

type payHistory struct {
	a     *App
	ctx   context.Context
	cid   int64
	cache map[[2]int]*PayrollMonth
}

func (a *App) payHistory(ctx context.Context, cid int64) *payHistory {
	return &payHistory{a: a, ctx: ctx, cid: cid, cache: map[[2]int]*PayrollMonth{}}
}

// row vráti riadok zamestnanca z uzavretého mesiaca.
func (h *payHistory) row(y, m int, id int64) (payroll.Employee, payroll.Input, payroll.Result, bool, error) {
	k := [2]int{y, m}
	pm, ok := h.cache[k]
	if !ok {
		pm = &PayrollMonth{}
		if _, err := h.a.loadJSON(h.ctx, payrollKey(h.cid, y, m), pm); err != nil {
			return payroll.Employee{}, payroll.Input{}, payroll.Result{}, false, err
		}
		h.cache[k] = pm
	}
	if !pm.Closed {
		return payroll.Employee{}, payroll.Input{}, payroll.Result{}, false, nil
	}
	for i, e := range pm.Employees {
		if e.ID != id || i >= len(pm.Results) {
			continue
		}
		var in payroll.Input
		for _, x := range pm.Inputs {
			if x.EmployeeID == id {
				in = x
			}
		}
		return e, in, pm.Results[i], true, nil
	}
	return payroll.Employee{}, payroll.Input{}, payroll.Result{}, false, nil
}

func monthBounds(y, m int) (invoice.Date, invoice.Date) {
	return invoice.NewDate(y, time.Month(m), 1), invoice.NewDate(y, time.Month(m)+1, 0)
}

// dailyHours je denný pracovný čas (týždenný / 5).
func dailyHours(e payroll.Employee) money.Dec {
	return e.Hours.MulRatio(money.FromInt(1), money.FromInt(5))
}

// fundHours je fond pracovného času v mesiaci: pracovné dni × denný čas;
// employment obmedzí dni na trvanie pracovného vzťahu.
func fundHours(e payroll.Employee, y, m int, days *calendar.Days, employment bool) money.Dec {
	first, last := monthBounds(y, m)
	n := 0
	for d := first; !d.After(last); d = d.AddDays(1) {
		if days.Workday(d) && (!employment || withinEmployment(e, d)) {
			n++
		}
	}
	return dailyHours(e).Mul(money.FromInt(int64(n)))
}

// spellRange je PN orezaná na interval; ok = false, ak doň nezasahuje.
func spellRange(s payroll.SickSpell, from, to invoice.Date) (start, a, b invoice.Date, ok bool) {
	start, err := invoice.ParseDate(s.Start)
	if err != nil {
		return start, a, b, false
	}
	end := to
	if s.End != "" {
		if e, err := invoice.ParseDate(s.End); err == nil && e.Before(end) {
			end = e
		}
	}
	a = from
	if start.After(a) {
		a = start
	}
	return start, a, end, !end.Before(a)
}

// sickHours sú pracovné hodiny všetkých PN v mesiaci (mzda za ne nepatrí).
func sickHours(e payroll.Employee, spells []payroll.SickSpell, y, m int, days *calendar.Days) money.Dec {
	first, last := monthBounds(y, m)
	seen := map[invoice.Date]bool{}
	for _, s := range spells {
		if _, a, b, ok := spellRange(s, first, last); ok {
			for d := a; !d.After(b); d = d.AddDays(1) {
				if days.Workday(d) && withinEmployment(e, d) {
					seen[d] = true
				}
			}
		}
	}
	return dailyHours(e).Mul(money.FromInt(int64(len(seen))))
}

// avgHourly vráti priemerný hodinový zárobok platný v mesiaci y/m.
func (h *payHistory) avgHourly(e payroll.Employee, y, m int, days *calendar.Days) (money.Dec, string, error) {
	q := (m - 1) / 3 // štvrťrok 0 – 3
	py, pq := y, q-1
	if pq < 0 {
		py, pq = y-1, 3
	}
	var wage, hours money.Dec
	for mo := pq*3 + 1; mo <= pq*3+3; mo++ {
		ce, in, r, ok, err := h.row(py, mo, e.ID)
		if err != nil {
			return money.Zero, "", err
		}
		if !ok {
			continue
		}
		wage = wage.Add(r.BaseWage).Add(in.Extra).Add(in.Surcharges).Add(r.OvertimeWage).Add(r.OvertimePay)
		if ce.Hourly {
			hours = hours.Add(in.Hours)
		} else if ce.Hours.Sign() > 0 {
			// nadčas je odpracovaný čas navyše nad fond
			w := fundHours(ce, py, mo, days, true).Sub(in.LeaveHours).Sub(in.ObstacleHours).Sub(in.DowntimeHours).Sub(sickHours(ce, in.Sick, py, mo, days)).Add(in.OvertimeHours)
			if w.Sign() > 0 {
				hours = hours.Add(w)
			}
		}
	}
	if hours.Sign() > 0 && wage.Sign() > 0 {
		return payroll.AvgHourly(wage, hours), fmt.Sprintf("z %d. štvrťroka %d", pq+1, py), nil
	}
	// pravdepodobný zárobok (§ 134 ods. 3 ZP) zo mzdy podľa zmluvy
	switch {
	case e.Hourly:
		return e.Wage, "pravdepodobný — hodinová sadzba", nil
	case e.Hours.Sign() > 0:
		monthHours := e.Hours.MulRatio(money.FromInt(52), money.FromInt(12))
		return payroll.AvgHourly(e.Wage, monthHours), "pravdepodobný — mesačná mzda / (týždenný čas × 52 / 12)", nil
	}
	return money.Zero, "", nil
}

// sickExcluded sú dni PN v uzavretých mesiacoch (vylúčené dni rozhodujúceho obdobia).
func (h *payHistory) sickExcluded(id int64, y, m int) (map[invoice.Date]bool, error) {
	out := map[invoice.Date]bool{}
	_, in, _, ok, err := h.row(y, m, id)
	if err != nil || !ok {
		return out, err
	}
	first, last := monthBounds(y, m)
	for _, s := range in.Sick {
		if _, a, b, ok := spellRange(s, first, last); ok {
			for d := a; !d.After(b); d = d.AddDays(1) {
				out[d] = true
			}
		}
	}
	return out, nil
}

// dailyBase vráti DVZ pre PN, ktorá vznikla dňa start.
func (h *payHistory) dailyBase(e payroll.Employee, start invoice.Date, p payroll.Params) (money.Dec, string, error) {
	var from, to invoice.Date
	begin, _ := invoice.ParseDate(e.Start)
	prevJan := invoice.NewDate(start.Year()-1, 1, 1)
	switch {
	case e.Start == "" || !begin.After(prevJan):
		from, to = prevJan, invoice.NewDate(start.Year()-1, 12, 31)
	case begin.DaysUntil(start) >= 90:
		from, to = begin, invoice.NewDate(start.Year(), time.Month(start.Month()), 0)
	default:
		return h.probableDVZ(e, start, p, "poistenie kratšie ako 90 dní")
	}
	var sum money.Dec
	n := 0
	var missing []string
	for d := invoice.NewDate(from.Year(), time.Month(from.Month()), 1); !d.After(to); d = d.AddMonths(1) {
		y, m := d.Year(), d.Month()
		_, _, r, ok, err := h.row(y, m, e.ID)
		if err != nil {
			return money.Zero, "", err
		}
		if !ok {
			missing = append(missing, fmt.Sprintf("%d/%d", m, y))
			continue
		}
		for _, f := range r.Social {
			if f.Fund == payroll.FundSickness {
				sum = sum.Add(f.Base)
			}
		}
		excl, err := h.sickExcluded(e.ID, y, m)
		if err != nil {
			return money.Zero, "", err
		}
		first, last := monthBounds(y, m)
		for x := first; !x.After(last); x = x.AddDays(1) {
			if !x.Before(from) && !x.After(to) && !excl[x] {
				n++
			}
		}
	}
	if sum.Sign() <= 0 || n == 0 {
		return h.probableDVZ(e, start, p, "bez uzavretých miezd v rozhodujúcom období")
	}
	dvz := payroll.DailyBase(sum, n, p.DVZMax)
	note := fmt.Sprintf("%s € / %d dní od %s do %s", sum.Display(), n, from.Display(), to.Display())
	if dvz.Equal(p.DVZMax) {
		note += ", maximálny DVZ"
	}
	if len(missing) > 0 {
		note += "; chýbajú uzavreté mzdy za " + strings.Join(missing, ", ") + " — ak ich Fiškus nemá, zadajte DVZ ručne"
	}
	return dvz, note, nil
}

// probableDVZ: vymeriavací základ, z ktorého by sa platilo poistné
// v mesiaci vzniku PN, / počet dní mesiaca (§ 8 ods. 6 zákona č. 462/2003 Z. z.).
func (h *payHistory) probableDVZ(e payroll.Employee, start invoice.Date, p payroll.Params, why string) (money.Dec, string, error) {
	vz := e.Wage
	if e.Hourly {
		vz = e.Wage.Mul(e.Hours).MulRatio(money.FromInt(52), money.FromInt(12))
	}
	_, last := monthBounds(start.Year(), start.Month())
	dvz := payroll.DailyBase(vz, last.Day(), p.DVZMax)
	return dvz, fmt.Sprintf("pravdepodobný zo mzdy %s € / %d dní — %s", vz.RoundCents().Display(), last.Day(), why), nil
}

// absence pripraví údaje o dovolenke a PN pre výpočet mzdy v otvorenom mesiaci.
func (h *payHistory) absence(e payroll.Employee, in payroll.Input, y, m int, p payroll.Params, days *calendar.Days) (payroll.Absence, error) {
	var abs payroll.Absence
	if !e.Hourly && e.Hours.Sign() > 0 {
		abs.FundHours = fundHours(e, y, m, days, false)
	}
	if (in.LeaveHours.Sign() > 0 || in.ObstacleHours.Sign() > 0 || in.DowntimeHours.Sign() > 0 || in.OvertimeHours.Cmp(in.OvertimeCompHours) > 0) && in.AvgHourly.IsZero() {
		avg, note, err := h.avgHourly(e, y, m, days)
		if err != nil {
			return abs, err
		}
		abs.AvgHourly, abs.AvgNote = avg, note
	}
	if len(in.Sick) == 0 {
		return abs, nil
	}
	if !payroll.SickInsured(e) {
		return abs, fmt.Errorf("nie je nemocensky poistený — náhrada príjmu pri PN mu nepatrí")
	}
	abs.SickHours = sickHours(e, in.Sick, y, m, days)
	first, last := monthBounds(y, m)
	for i, s := range in.Sick {
		start, a, b, ok := spellRange(s, first, last)
		if !ok {
			continue
		}
		low, high := 0, 0
		for d := a; !d.After(b); d = d.AddDays(1) {
			if !withinEmployment(e, d) {
				continue
			}
			switch payroll.SickDayRates(start.DaysUntil(d)+1, p.SickPayDays) {
			case 1:
				low++
			case 2:
				high++
			}
		}
		if low+high == 0 {
			continue
		}
		dvz, note := in.DVZ, "zadaný ručne"
		if dvz.IsZero() {
			var err error
			if dvz, note, err = h.dailyBase(e, start, p); err != nil {
				return abs, err
			}
		}
		if dvz.Sign() <= 0 {
			return abs, fmt.Errorf("PN od %s: chýba denný vymeriavací základ — zadajte ho ručne", start.Display())
		}
		abs.SickPay = abs.SickPay.Add(payroll.SickPayAmount(dvz, low, high))
		abs.SickDays += low + high
		if i == 0 || abs.DVZ.IsZero() {
			abs.DVZ, abs.DVZNote = dvz, note
		}
	}
	return abs, nil
}

// validateAbsence skontroluje hodiny dovolenky a PN vo vstupoch mesiaca.
func validateAbsence(i int, in payroll.Input, y, m int) []invoice.FieldError {
	var f []invoice.FieldError
	add := func(field, msg string) {
		f = append(f, invoice.FieldError{Field: fmt.Sprintf("inputs.%d.%s", i, field), Message: msg})
	}
	for name, d := range map[string]money.Dec{"leaveHours": in.LeaveHours, "obstacleHours": in.ObstacleHours, "downtimeHours": in.DowntimeHours, "overtimeHours": in.OvertimeHours, "overtimeCompHours": in.OvertimeCompHours, "compTakenHours": in.CompTakenHours, "avgHourly": in.AvgHourly, "dvz": in.DVZ} {
		if d.Sign() < 0 {
			add(name, "Hodnota nemôže byť záporná")
		}
	}
	if in.OvertimeCompHours.Cmp(in.OvertimeHours) > 0 {
		add("overtimeCompHours", "Najviac toľko, koľko je hodín nadčasu")
	}
	first, last := monthBounds(y, m)
	// vážne prevádzkové dôvody: obdobie v mesiaci je povinné (ide do výkazu SP)
	if in.DowntimeHours.Sign() > 0 {
		from, errF := invoice.ParseDate(in.DowntimeFrom)
		to, errT := invoice.ParseDate(in.DowntimeTo)
		switch {
		case errF != nil || from.Before(first) || from.After(last):
			add("downtimeFrom", "Zadajte prvý deň obdobia v tomto mesiaci")
		case errT != nil || to.Before(first) || to.After(last):
			add("downtimeTo", "Zadajte posledný deň obdobia v tomto mesiaci")
		case to.Before(from):
			add("downtimeTo", "Koniec obdobia je pred začiatkom")
		}
	} else if in.DowntimeFrom != "" || in.DowntimeTo != "" {
		add("downtimeHours", "Zadajte hodiny, za ktoré patrí náhrada mzdy")
	}
	for j, s := range in.Sick {
		start, err := invoice.ParseDate(s.Start)
		if err != nil {
			add(fmt.Sprintf("sick.%d.start", j), "Zadajte prvý deň PN")
			continue
		}
		if start.After(last) {
			add(fmt.Sprintf("sick.%d.start", j), "PN začína po skončení mesiaca")
		}
		if s.End == "" {
			continue
		}
		end, err := invoice.ParseDate(s.End)
		switch {
		case err != nil:
			add(fmt.Sprintf("sick.%d.end", j), "Neplatný dátum")
		case end.Before(start):
			add(fmt.Sprintf("sick.%d.end", j), "Koniec PN je pred jej začiatkom")
		case end.Before(first):
			add(fmt.Sprintf("sick.%d.end", j), "PN skončila pred týmto mesiacom")
		}
	}
	return f
}
