package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/calendar"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
	"github.com/fiskus-online/fiskus/backend/internal/quote"
)

// Dochádzka: udalosti sú uložené po mesiacoch (podľa času udalosti),
// nastavenie terminálu a PIN-y zamestnancov osobitne. Terminál je stránka
// pre tablet, ktorú otvára tajný odkaz (token); zamestnanec sa na nej
// označí menom a PIN-om. Terminál nevidí nič okrem mien a stavu dochádzky.

// attendanceMu chráni čítanie – úpravu – zápis mesiaca dochádzky.
var attendanceMu sync.Mutex

type attendanceMonth struct {
	Next   int64              `json:"next"`
	Events []attendance.Event `json:"events"`
	// Absences sú neprítomnosti (lekár, služobná cesta…); číslujú sa spolu s udalosťami.
	Absences []attendance.Absence `json:"absences,omitempty"`
	// Plan je rozpis zmien: zamestnanec → deň (RRRR-MM-DD) → zmena.
	Plan map[string]map[string]int `json:"plan,omitempty"`
}

type attendanceConfig struct {
	Token     string            `json:"token"` // prázdny = terminál vypnutý
	Salt      string            `json:"salt"`
	AutoBreak bool              `json:"autoBreak"`
	WorkFrom  string            `json:"workFrom,omitempty"`  // pracovná doba od (hh:mm)
	WorkTo    string            `json:"workTo,omitempty"`    // pracovná doba do
	BreakAt   string            `json:"breakAt,omitempty"`   // čas prestávky
	Tolerance int               `json:"tolerance,omitempty"` // tolerancia meškania oproti rozpisu (minúty)
	Pins      map[string]string `json:"pins"`                // zamestnanec → odtlačok PIN-u
	// Shifts sú pomenované zmeny firmy na rozpis; NextShift je posledné pridelené id.
	Shifts    []Shift `json:"shifts,omitempty"`
	NextShift int     `json:"nextShift,omitempty"`
	// Cards sú čipy alebo karty zamestnancov (zamestnanec → odtlačok kódu).
	Cards map[string]string `json:"cards,omitempty"`
	// Work je vlastná pracovná doba zamestnanca (zamestnanec → doba); kto ju
	// nemá, riadi sa pracovnou dobou firmy.
	Work map[string]WorkTime `json:"work,omitempty"`
}

// WorkTime je pracovná doba od – do a čas prestávky (hh:mm).
type WorkTime struct {
	From    string `json:"workFrom"`
	To      string `json:"workTo"`
	BreakAt string `json:"breakAt"`
}

// check skontroluje pracovnú dobu; prázdna je v poriadku.
func (w WorkTime) check() []invoice.FieldError {
	var f []invoice.FieldError
	bad := func(s string) bool {
		_, ok := attendance.MinuteOfDay(s)
		return s != "" && !ok
	}
	switch {
	case bad(w.From):
		f = append(f, invoice.FieldError{Field: "workFrom", Message: "Zadajte čas ako hh:mm"})
	case bad(w.To):
		f = append(f, invoice.FieldError{Field: "workTo", Message: "Zadajte čas ako hh:mm"})
	case w.From == "" && w.To != "":
		f = append(f, invoice.FieldError{Field: "workFrom", Message: "Zadajte aj začiatok pracovnej doby"})
	case w.From != "" && w.To == "":
		f = append(f, invoice.FieldError{Field: "workTo", Message: "Zadajte aj koniec pracovnej doby"})
	case w.From != "" && w.From == w.To:
		f = append(f, invoice.FieldError{Field: "workTo", Message: "Koniec pracovnej doby je rovnaký ako začiatok"})
	}
	if bad(w.BreakAt) {
		f = append(f, invoice.FieldError{Field: "breakAt", Message: "Zadajte čas ako hh:mm"})
	}
	return f
}

func (w WorkTime) empty() bool { return w.From == "" && w.To == "" && w.BreakAt == "" }

// workOf vráti pracovnú dobu zamestnanca: vlastnú, inak firemnú. Vlastný čas
// prestávky bez vlastnej doby sa použije s firemnou dobou a naopak.
func (c attendanceConfig) workOf(emp int64) WorkTime {
	w := WorkTime{From: c.WorkFrom, To: c.WorkTo, BreakAt: c.BreakAt}
	own, ok := c.Work[strconv.FormatInt(emp, 10)]
	if !ok {
		return w
	}
	if own.From != "" {
		w.From, w.To = own.From, own.To
	}
	if own.BreakAt != "" {
		w.BreakAt = own.BreakAt
	}
	return w
}

func attendanceKey(cid int64, ym string) string {
	return "payroll.att." + strconv.FormatInt(cid, 10) + "." + ym
}
func attendanceCfgKey(cid int64) string { return "payroll.attcfg." + strconv.FormatInt(cid, 10) }
func terminalKey(token string) string   { return "attendance.terminal." + token }

// Chyby terminálu.
var (
	ErrTerminalNotFound = errors.New("odkaz na dochádzkový terminál neplatí — vytvorte nový v časti Dochádzka")
	ErrTerminalPIN      = errors.New("nesprávny PIN")
	ErrTerminalLocked   = errors.New("priveľa nesprávnych pokusov — skúste to o 5 minút")
	ErrTerminalCard     = errors.New("neznámy čip — priraďte ho zamestnancovi v časti Dochádzka")
)

// terminalActor je aktér zápisov z terminálu (audit).
var terminalActor = auth.Actor{Name: "Dochádzkový terminál", Channel: auth.ChannelSystem}

// AttendanceSettings je nastavenie dochádzky pre správcu.
type AttendanceSettings struct {
	Terminal  bool   `json:"terminal"`  // terminál zapnutý
	Path      string `json:"path"`      // /terminal/<token>
	AutoBreak bool   `json:"autoBreak"` // automatická prestávka 30 min pri zmene nad 6 h
	WorkFrom  string `json:"workFrom"`  // pracovná doba od – do (hh:mm); prázdne = nenastavená
	WorkTo    string `json:"workTo"`
	BreakAt   string `json:"breakAt"` // čas prestávky; prázdne = polovica zmeny
	// Tolerance: meškanie a skorší odchod oproti rozpisu do toľkoto minút sa nehlási.
	Tolerance int `json:"tolerance"`
	// Work je vlastná pracovná doba zamestnancov, ktorí sa neriadia firemnou.
	Work map[int64]WorkTime `json:"work"`
	// Shifts sú zmeny firmy na rozpis po dňoch.
	Shifts  []Shift        `json:"shifts"`
	HasPIN  map[int64]bool `json:"hasPin"`
	HasCard map[int64]bool `json:"hasCard"` // zamestnanec má čip alebo kartu
}

// AttendanceRow je dochádzka zamestnanca za mesiac.
type AttendanceRow struct {
	Employee    payroll.Employee `json:"employee"`
	Days        []attendance.Day `json:"days"`
	Minutes     int              `json:"minutes"`     // odpracované spolu
	WorkedDays  int              `json:"workedDays"`  // dni s odpracovaným časom
	FundMinutes int              `json:"fundMinutes"` // fond pracovného času (0 = neurčený)
	// Podklad na mzdové zvýhodnenia: práca v noci, v sobotu, v nedeľu, vo
	// sviatok a čas nad fond (o nadčase rozhoduje zamestnávateľ).
	NightMinutes    int `json:"nightMinutes"`
	SaturdayMinutes int `json:"saturdayMinutes"`
	SundayMinutes   int `json:"sundayMinutes"`
	HolidayMinutes  int `json:"holidayMinutes"`
	OverMinutes     int `json:"overMinutes"`
	OutsideMinutes  int `json:"outsideMinutes"` // mimo nastavenej pracovnej doby
	// Neprítomnosti: ospravedlnené spolu (rátajú sa k odpracovanému času pri
	// porovnaní s fondom), neospravedlnené a rozpis podľa dôvodu.
	AbsenceMinutes   int            `json:"absenceMinutes"`
	UnexcusedMinutes int            `json:"unexcusedMinutes"`
	AbsenceByKind    map[string]int `json:"absenceByKind"`
	// Limits je čerpanie ročného limitu plateného voľna na lekára a na
	// sprevádzanie (iba pri pracovnom pomere a ak je v mesiaci také voľno).
	Limits []AbsenceLimit `json:"limits,omitempty"`
	// Plan je rozpis zmien zamestnanca: deň → zmena (AttendanceSettings.Shifts).
	Plan map[string]int `json:"plan"`
	// Kontrola rozpisu: meškania a skoršie odchody (minúty spolu a počet dní)
	// a zmeny, na ktoré zamestnanec neprišiel.
	LateMinutes  int              `json:"lateMinutes"`
	LateDays     int              `json:"lateDays"`
	EarlyMinutes int              `json:"earlyMinutes"`
	EarlyDays    int              `json:"earlyDays"`
	MissedDays   int              `json:"missedDays"`
	Problems     int              `json:"problems"`
	State        attendance.State `json:"state"`
	Since        string           `json:"since"`
}

// AttendanceView je dochádzka firmy za mesiac.
type AttendanceView struct {
	Year     int                `json:"year"`
	Month    int                `json:"month"`
	Rows     []AttendanceRow    `json:"rows"`
	Settings AttendanceSettings `json:"settings"`
}

func (a *App) attendanceCfg(ctx context.Context, cid int64) (attendanceConfig, error) {
	var c attendanceConfig
	_, err := a.loadJSON(ctx, attendanceCfgKey(cid), &c)
	if c.Pins == nil {
		c.Pins = map[string]string{}
	}
	return c, err
}

func (c attendanceConfig) view() AttendanceSettings {
	s := AttendanceSettings{Terminal: c.Token != "", AutoBreak: c.AutoBreak, WorkFrom: c.WorkFrom, WorkTo: c.WorkTo, BreakAt: c.BreakAt, Tolerance: c.Tolerance,
		HasPIN: map[int64]bool{}, HasCard: map[int64]bool{}, Work: map[int64]WorkTime{}, Shifts: append([]Shift{}, c.Shifts...)}
	for k := range c.Cards {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil {
			s.HasCard[id] = true
		}
	}
	for k, w := range c.Work {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil {
			s.Work[id] = w
		}
	}
	if c.Token != "" {
		s.Path = "/terminal/" + c.Token
	}
	for k := range c.Pins {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil {
			s.HasPIN[id] = true
		}
	}
	return s
}

// cardHash je odtlačok kódu čipu; bez zamestnanca, aby sa čip dal vyhľadať.
func cardHash(salt, code string) string {
	h := sha256.Sum256([]byte(salt + ":card:" + code))
	return hex.EncodeToString(h[:])
}

func pinHash(salt string, emp int64, pin string) string {
	h := sha256.Sum256([]byte(salt + ":" + strconv.FormatInt(emp, 10) + ":" + pin))
	return hex.EncodeToString(h[:])
}

func (a *App) attendanceEvents(ctx context.Context, cid int64, ym string) (attendanceMonth, error) {
	var m attendanceMonth
	_, err := a.loadJSON(ctx, attendanceKey(cid, ym), &m)
	return m, err
}

func ymOf(year, month int) string { return fmt.Sprintf("%04d-%02d", year, month) }

func prevYM(ym string) string { return shiftYM(ym, -1) }
func nextYM(ym string) string { return shiftYM(ym, 1) }

func shiftYM(ym string, months int) string {
	t, err := time.Parse("2006-01", ym)
	if err != nil {
		return ym
	}
	return t.AddDate(0, months, 0).Format("2006-01")
}

// attendanceNow je aktuálny miestny čas v tvare udalosti.
func (a *App) attendanceNow() string { return a.now().Format(attendance.TimeLayout) }

// attendanceResult vypočíta dochádzku zamestnanca v mesiaci ym; udalosti
// susedných mesiacov sú kvôli zmene cez prelom mesiaca (začala sa v minulom
// mesiaci, alebo sa skončila až v nasledujúcom).
func attendanceResult(emp int64, months []attendanceMonth, ym string, o attendance.Options) attendance.Result {
	var ev []attendance.Event
	for _, m := range months {
		for _, e := range m.Events {
			if e.EmployeeID == emp {
				ev = append(ev, e)
			}
		}
	}
	r := attendance.Compute(ev, o)
	days := r.Days[:0]
	for _, d := range r.Days {
		if strings.HasPrefix(d.Date, ym) {
			days = append(days, d)
		}
	}
	r.Days = days
	return r
}

// Attendance vráti dochádzku zamestnancov za mesiac.
func (a *App) Attendance(ctx context.Context, cid int64, year, month int) (AttendanceView, error) {
	v := AttendanceView{Year: year, Month: month, Rows: []AttendanceRow{}}
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerRead); err != nil {
		return v, err
	}
	return a.attendanceView(ctx, cid, year, month)
}

func (a *App) attendanceView(ctx context.Context, cid int64, year, month int) (AttendanceView, error) {
	v := AttendanceView{Year: year, Month: month, Rows: []AttendanceRow{}}
	cfg, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return v, err
	}
	v.Settings = cfg.view()
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return v, err
	}
	ym := ymOf(year, month)
	before := a.absenceBefore(ctx, cid, year, month)
	wageRules, err := a.payrollWageRules(ctx, cid)
	if err != nil {
		return v, err
	}
	limitDays := map[attendance.AbsenceKind]int{attendance.Doctor: wageRules.DoctorDays, attendance.Escort: wageRules.EscortDays}
	cur, err := a.attendanceEvents(ctx, cid, ym)
	if err != nil {
		return v, err
	}
	prev, err := a.attendanceEvents(ctx, cid, prevYM(ym))
	if err != nil {
		return v, err
	}
	next, err := a.attendanceEvents(ctx, cid, nextYM(ym))
	if err != nil {
		return v, err
	}
	days := calendar.NewDays(a.legalParams().Holidays)
	o := attendance.Options{AutoBreak: cfg.AutoBreak, Now: a.attendanceNow(), Tolerance: cfg.Tolerance, Holiday: func(d string) bool {
		day, err := invoice.ParseDate(d)
		return err == nil && days.Holiday(day) != ""
	}}
	for _, e := range b.List {
		if !e.ActiveIn(ym) {
			continue
		}
		w := cfg.workOf(e.ID)
		o.WorkFrom, o.WorkTo, o.BreakAt = w.From, w.To, w.BreakAt
		// rozpis zmien má prednosť pred pracovnou dobou; zmena z konca
		// predchádzajúceho mesiaca sa riadi jeho rozpisom
		plan, planPrev := cfg.planOf(cur, e.ID), cfg.planOf(prev, e.ID)
		o.WorkOf = func(date string) (string, string, string, bool) {
			id, ok := plan[date]
			if !ok {
				id, ok = planPrev[date]
			}
			s, found := cfg.shift(id)
			if !ok || !found {
				return "", "", "", false
			}
			brk := s.BreakAt
			if brk == "" {
				brk = w.BreakAt
			}
			return s.From, s.To, brk, true
		}
		r := attendanceResult(e.ID, []attendanceMonth{prev, cur, next}, ym, o)
		row := AttendanceRow{Employee: e, Days: checkPlan(withAbsences(r.Days, cur.Absences, e), plan, o.Now[:10]), State: r.State, Since: r.Since, AbsenceByKind: map[string]int{}, Plan: plan}
		for _, d := range row.Days {
			for _, ab := range d.Absences {
				row.AbsenceByKind[string(ab.Kind)] += ab.Length
				if ab.Kind.Excused() {
					row.AbsenceMinutes += ab.Length
				} else {
					row.UnexcusedMinutes += ab.Length
				}
			}
			row.Minutes += d.Minutes
			if d.Minutes > 0 {
				row.WorkedDays++
			}
			row.Problems += len(d.Problems)
			row.NightMinutes += d.Night
			row.SaturdayMinutes += d.Saturday
			row.SundayMinutes += d.Sunday
			row.HolidayMinutes += d.Holiday
			row.OutsideMinutes += d.Outside
			if d.Late > 0 {
				row.LateMinutes += d.Late
				row.LateDays++
			}
			if d.Early > 0 {
				row.EarlyMinutes += d.Early
				row.EarlyDays++
			}
			if d.Missed {
				row.MissedDays++
			}
		}
		if !e.Hourly && e.Hours.Sign() > 0 {
			row.FundMinutes = int(fundHours(e, year, month, days, true).Raw() * 60 / 10000)
			if done := row.Minutes + row.AbsenceMinutes; done > row.FundMinutes {
				row.OverMinutes = done - row.FundMinutes
			}
		}
		if !e.Contract.Agreement() {
			for _, k := range limitedKinds {
				mins := row.AbsenceByKind[string(k)]
				if mins == 0 {
					continue
				}
				used, err := before(e, k)
				if err != nil {
					return v, err
				}
				row.Limits = append(row.Limits, absenceLimit(k, limitDays[k], wholeDayMinutes(e), used, mins))
			}
		}
		v.Rows = append(v.Rows, row)
	}
	sort.Slice(v.Rows, func(i, j int) bool { return v.Rows[i].Employee.Name() < v.Rows[j].Employee.Name() })
	return v, nil
}

// validEvent skontroluje udalosť a vráti jej mesiac.
func (a *App) validEvent(ctx context.Context, cid int64, e *attendance.Event) (string, error) {
	var f []invoice.FieldError
	t, err := e.Time()
	if err != nil {
		f = append(f, invoice.FieldError{Field: "at", Message: "Zadajte dátum a čas"})
	} else if t.After(a.now().Add(24 * time.Hour)) {
		f = append(f, invoice.FieldError{Field: "at", Message: "Čas je v budúcnosti"})
	}
	if !e.Kind.Known() {
		f = append(f, invoice.FieldError{Field: "kind", Message: "Vyberte druh udalosti"})
	}
	b, err2 := a.employeeBook(ctx, cid)
	if err2 != nil {
		return "", err2
	}
	if indexEmployee(b.List, e.EmployeeID) < 0 {
		f = append(f, invoice.FieldError{Field: "employeeId", Message: "Zamestnanec neexistuje"})
	}
	e.Note = strings.TrimSpace(e.Note)
	if len([]rune(e.Note)) > 200 {
		f = append(f, invoice.FieldError{Field: "note", Message: "Poznámka najviac 200 znakov"})
	}
	if len(f) > 0 {
		return "", &invoice.ValidationError{Fields: f}
	}
	return e.At[:7], nil
}

func (a *App) employeeName(ctx context.Context, cid, id int64) string {
	b, _ := a.employeeBook(ctx, cid)
	if i := indexEmployee(b.List, id); i >= 0 {
		return b.List[i].Name()
	}
	return ""
}

// appendEvent pridá udalosť do jej mesiaca (pod zámkom).
func (a *App) appendEvent(ctx context.Context, cid int64, ym string, e attendance.Event) (attendance.Event, error) {
	m, err := a.attendanceEvents(ctx, cid, ym)
	if err != nil {
		return e, err
	}
	m.Next++
	e.ID = m.Next
	m.Events = append(m.Events, e)
	return e, a.saveJSON(ctx, attendanceKey(cid, ym), m)
}

// removeEvent odoberie udalosť z mesiaca (pod zámkom).
func (a *App) removeEvent(ctx context.Context, cid int64, ym string, id int64) (attendance.Event, error) {
	m, err := a.attendanceEvents(ctx, cid, ym)
	if err != nil {
		return attendance.Event{}, err
	}
	for i, e := range m.Events {
		if e.ID == id {
			m.Events = append(m.Events[:i], m.Events[i+1:]...)
			return e, a.saveJSON(ctx, attendanceKey(cid, ym), m)
		}
	}
	return attendance.Event{}, vErr("event", "Udalosť dochádzky neexistuje")
}

func eventSummary(name string, e attendance.Event) string {
	return fmt.Sprintf("%s: %s %s", name, strings.ToLower(e.Kind.Label()), strings.Replace(e.At, "T", " ", 1))
}

// SaveAttendanceEvent zapíše udalosť ručne (id 0) alebo upraví udalosť
// id z mesiaca year/month; upravená udalosť je označená ako ručná.
func (a *App) SaveAttendanceEvent(ctx context.Context, cid int64, year, month int, e attendance.Event) (AttendanceView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceView{}, err
	}
	ym, err := a.validEvent(ctx, cid, &e)
	if err != nil {
		return AttendanceView{}, err
	}
	e.Manual = true
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	action := "create"
	var before any
	if e.ID != 0 {
		old, err := a.removeEvent(ctx, cid, ymOf(year, month), e.ID)
		if err != nil {
			return AttendanceView{}, err
		}
		if old.EmployeeID != e.EmployeeID {
			return AttendanceView{}, vErr("employeeId", "Udalosť patrí inému zamestnancovi")
		}
		action, before = "update", old
	}
	saved, err := a.appendEvent(ctx, cid, ym, e)
	if err != nil {
		return AttendanceView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, action, "attendance", saved.EmployeeID,
		"Dochádzka ručne — "+eventSummary(a.employeeName(ctx, cid, saved.EmployeeID), saved), before, saved)
	return a.attendanceView(ctx, cid, year, month)
}

// DeleteAttendanceEvent zmaže udalosť dochádzky.
func (a *App) DeleteAttendanceEvent(ctx context.Context, cid int64, year, month int, id int64) (AttendanceView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceView{}, err
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	old, err := a.removeEvent(ctx, cid, ymOf(year, month), id)
	if err != nil {
		return AttendanceView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "delete", "attendance", old.EmployeeID,
		"Dochádzka zmazaná — "+eventSummary(a.employeeName(ctx, cid, old.EmployeeID), old), old, nil)
	return a.attendanceView(ctx, cid, year, month)
}

// AttendanceSettingsInput mení nastavenie dochádzky.
type AttendanceSettingsInput struct {
	Terminal  bool `json:"terminal"`
	AutoBreak bool `json:"autoBreak"`
	NewLink   bool `json:"newLink"` // zneplatniť odkaz a vytvoriť nový
	// Pracovná doba a čas prestávky (hh:mm); nil = nemeniť, prázdne = zrušiť.
	WorkFrom *string `json:"workFrom"`
	WorkTo   *string `json:"workTo"`
	BreakAt  *string `json:"breakAt"`
	// Tolerance je tolerancia meškania oproti rozpisu v minútach (0 až 60); nil = nemeniť.
	Tolerance *int `json:"tolerance"`
}

// MaxTolerance je najdlhšia tolerancia meškania (minúty).
const MaxTolerance = 60

// workTime skontroluje pracovnú dobu a čas prestávky a zapíše ich do nastavenia.
func (in AttendanceSettingsInput) workTime(c *attendanceConfig) error {
	set := func(dst *string, src *string) {
		if src != nil {
			*dst = strings.TrimSpace(*src)
		}
	}
	from, to, brk := c.WorkFrom, c.WorkTo, c.BreakAt
	set(&from, in.WorkFrom)
	set(&to, in.WorkTo)
	set(&brk, in.BreakAt)
	if f := (WorkTime{From: from, To: to, BreakAt: brk}).check(); len(f) > 0 {
		return &invoice.ValidationError{Fields: f}
	}
	c.WorkFrom, c.WorkTo, c.BreakAt = from, to, brk
	return nil
}

// SaveAttendanceSettings zapne alebo vypne terminál a automatickú prestávku
// a nastaví pracovnú dobu.
func (a *App) SaveAttendanceSettings(ctx context.Context, cid int64, in AttendanceSettingsInput) (AttendanceSettings, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceSettings{}, err
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	c.AutoBreak = in.AutoBreak
	if err := in.workTime(&c); err != nil {
		return AttendanceSettings{}, err
	}
	if in.Tolerance != nil {
		if *in.Tolerance < 0 || *in.Tolerance > MaxTolerance {
			return AttendanceSettings{}, vErr("tolerance", fmt.Sprintf("Tolerancia je 0 až %d minút", MaxTolerance))
		}
		c.Tolerance = *in.Tolerance
	}
	if c.Token != "" && (!in.Terminal || in.NewLink) {
		if err := a.Store.SetSetting(ctx, terminalKey(c.Token), ""); err != nil {
			return AttendanceSettings{}, err
		}
		c.Token = ""
	}
	if in.Terminal && c.Token == "" {
		if c.Token, err = quote.NewToken(); err != nil {
			return AttendanceSettings{}, err
		}
		if err := a.Store.SetSetting(ctx, terminalKey(c.Token), strconv.FormatInt(cid, 10)); err != nil {
			return AttendanceSettings{}, err
		}
	}
	if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
		return AttendanceSettings{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "attendance_settings", 0, "Nastavenie dochádzky", nil, in)
	return c.view(), nil
}

func (a *App) saveAttendanceCfg(ctx context.Context, cid int64, c *attendanceConfig) error {
	if c.Salt == "" {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		c.Salt = hex.EncodeToString(b)
	}
	return a.saveJSON(ctx, attendanceCfgKey(cid), c)
}

// SetAttendancePIN nastaví PIN zamestnanca na terminál (4 – 8 číslic);
// prázdny PIN ho zruší.
func (a *App) SetAttendancePIN(ctx context.Context, cid, emp int64, pin string) (AttendanceSettings, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceSettings{}, err
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	i := indexEmployee(b.List, emp)
	if i < 0 {
		return AttendanceSettings{}, vErr("employee", "Zamestnanec neexistuje")
	}
	if pin != "" && (len(pin) < 4 || len(pin) > 8 || onlyDigitsOf(pin) != pin) {
		return AttendanceSettings{}, vErr("pin", "PIN má 4 až 8 číslic")
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	if c.Salt == "" {
		if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
			return AttendanceSettings{}, err
		}
	}
	key := strconv.FormatInt(emp, 10)
	summary := "PIN na dochádzkový terminál nastavený: "
	if pin == "" {
		delete(c.Pins, key)
		summary = "PIN na dochádzkový terminál zrušený: "
	} else {
		c.Pins[key] = pinHash(c.Salt, emp, pin)
	}
	if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
		return AttendanceSettings{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "attendance_pin", emp, summary+b.List[i].Name(), nil, nil)
	return c.view(), nil
}

// SetAttendanceWorkTime nastaví vlastnú pracovnú dobu zamestnanca; prázdna
// ju zruší a zamestnanec sa riadi pracovnou dobou firmy.
func (a *App) SetAttendanceWorkTime(ctx context.Context, cid, emp int64, w WorkTime) (AttendanceSettings, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceSettings{}, err
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	i := indexEmployee(b.List, emp)
	if i < 0 {
		return AttendanceSettings{}, vErr("employee", "Zamestnanec neexistuje")
	}
	w = WorkTime{From: strings.TrimSpace(w.From), To: strings.TrimSpace(w.To), BreakAt: strings.TrimSpace(w.BreakAt)}
	if f := w.check(); len(f) > 0 {
		return AttendanceSettings{}, &invoice.ValidationError{Fields: f}
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	key := strconv.FormatInt(emp, 10)
	summary := "Pracovná doba zamestnanca nastavená: "
	if w.empty() {
		delete(c.Work, key)
		summary = "Pracovná doba zamestnanca zrušená: "
	} else {
		if c.Work == nil {
			c.Work = map[string]WorkTime{}
		}
		c.Work[key] = w
	}
	if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
		return AttendanceSettings{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "attendance_worktime", emp, summary+b.List[i].Name(), nil, w)
	return c.view(), nil
}

// Čip alebo karta: kód má 6 až 64 znakov bez medzier.
const (
	cardMinLen = 6
	cardMaxLen = 64
)

// SetAttendanceCard priradí zamestnancovi čip alebo kartu na terminál;
// prázdny kód priradenie zruší. Kód sa neukladá čitateľne.
func (a *App) SetAttendanceCard(ctx context.Context, cid, emp int64, code string) (AttendanceSettings, error) {
	return a.setAttendanceCard(ctx, cid, emp, code, "Čip")
}

// qrCardPrefix odlišuje kód vygenerovaný pre QR kód zamestnanca.
const qrCardPrefix = "FQ-"

// NewAttendanceQR vygeneruje zamestnancovi náhodný kód na QR kód, ktorým sa
// preukáže kamere terminálu, a priradí mu ho namiesto doterajšieho čipu
// alebo QR kódu. Kód sa vracia iba raz — ukladá sa len jeho odtlačok.
func (a *App) NewAttendanceQR(ctx context.Context, cid, emp int64) (string, AttendanceSettings, error) {
	raw := make([]byte, 15)
	if _, err := rand.Read(raw); err != nil {
		return "", AttendanceSettings{}, err
	}
	code := qrCardPrefix + base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	s, err := a.setAttendanceCard(ctx, cid, emp, code, "QR kód")
	if err != nil {
		return "", s, err
	}
	return code, s, nil
}

// setAttendanceCard priradí alebo zruší kód zamestnanca; what je názov do
// auditu („Čip“, „QR kód“).
func (a *App) setAttendanceCard(ctx context.Context, cid, emp int64, code, what string) (AttendanceSettings, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return AttendanceSettings{}, err
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	i := indexEmployee(b.List, emp)
	if i < 0 {
		return AttendanceSettings{}, vErr("employee", "Zamestnanec neexistuje")
	}
	code = strings.TrimSpace(code)
	if n := len([]rune(code)); code != "" && (n < cardMinLen || n > cardMaxLen || strings.ContainsAny(code, " \t\r\n")) {
		return AttendanceSettings{}, vErr("code", "Kód čipu má 6 až 64 znakov bez medzier")
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil {
		return AttendanceSettings{}, err
	}
	if c.Salt == "" {
		if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
			return AttendanceSettings{}, err
		}
	}
	key := strconv.FormatInt(emp, 10)
	summary := what + " na dochádzkový terminál priradený: "
	if code == "" {
		delete(c.Cards, key)
		summary = "Čip alebo QR kód na dochádzkový terminál zrušený: "
	} else {
		h := cardHash(c.Salt, code)
		for k, other := range c.Cards {
			if k != key && other == h {
				return AttendanceSettings{}, vErr("code", "Tento čip už má iný zamestnanec")
			}
		}
		if c.Cards == nil {
			c.Cards = map[string]string{}
		}
		c.Cards[key] = h
	}
	if err := a.saveAttendanceCfg(ctx, cid, &c); err != nil {
		return AttendanceSettings{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "attendance_card", emp, summary+b.List[i].Name(), nil, nil)
	return c.view(), nil
}

// ---- terminál ----

// TerminalEmployee je zamestnanec na termináli.
type TerminalEmployee struct {
	ID     int64            `json:"id"`
	Name   string           `json:"name"`
	State  attendance.State `json:"state"`
	Since  string           `json:"since"`
	HasPIN bool             `json:"hasPin"`
	// HasCard: zamestnanec sa hlási čipom (meno bez PIN-u sa potom nedá ťuknúť).
	HasCard bool `json:"hasCard"`
}

// TerminalView je obsah terminálu.
type TerminalView struct {
	Company   string             `json:"company"`
	Now       string             `json:"now"`
	Employees []TerminalEmployee `json:"employees"`
}

// TerminalResult potvrdzuje zápis z terminálu.
type TerminalResult struct {
	Name    string           `json:"name"`
	Kind    attendance.Kind  `json:"kind"`
	At      string           `json:"at"`
	State   attendance.State `json:"state"`
	Minutes int              `json:"minutes"` // odpracované dnes (uzavreté zmeny)
	View    TerminalView     `json:"view"`
}

// terminalCompany nájde firmu podľa tokenu terminálu.
func (a *App) terminalCompany(ctx context.Context, token string) (int64, attendanceConfig, error) {
	if !quote.ValidToken(token) {
		return 0, attendanceConfig{}, ErrTerminalNotFound
	}
	v, err := a.Store.GetSetting(ctx, terminalKey(token))
	if err != nil {
		return 0, attendanceConfig{}, ErrTerminalNotFound
	}
	cid, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, attendanceConfig{}, ErrTerminalNotFound
	}
	c, err := a.attendanceCfg(ctx, cid)
	if err != nil || subtle.ConstantTimeCompare([]byte(c.Token), []byte(token)) != 1 {
		return 0, attendanceConfig{}, ErrTerminalNotFound
	}
	return cid, c, nil
}

func (a *App) terminalView(ctx context.Context, cid int64, cfg attendanceConfig) (TerminalView, error) {
	now := a.now()
	v := TerminalView{Now: now.Format(attendance.TimeLayout), Employees: []TerminalEmployee{}}
	co, err := a.Store.GetCompany(ctx, cid)
	if err != nil {
		return v, err
	}
	v.Company = co.Name
	av, err := a.attendanceView(ctx, cid, now.Year(), int(now.Month()))
	if err != nil {
		return v, err
	}
	today := now.Format("2006-01-02")
	for _, r := range av.Rows {
		e := r.Employee
		if (e.Start != "" && e.Start > today) || (e.End != "" && e.End < today) {
			continue
		}
		v.Employees = append(v.Employees, TerminalEmployee{ID: e.ID, Name: e.Name(), State: r.State, Since: r.Since,
			HasPIN: cfg.Pins[strconv.FormatInt(e.ID, 10)] != "", HasCard: cfg.Cards[strconv.FormatInt(e.ID, 10)] != ""})
	}
	return v, nil
}

// Terminal vráti zamestnancov a ich stav pre dochádzkový terminál.
func (a *App) Terminal(ctx context.Context, token string) (TerminalView, error) {
	cid, cfg, err := a.terminalCompany(ctx, token)
	if err != nil {
		return TerminalView{}, err
	}
	return a.terminalView(ctx, cid, cfg)
}

// zámok po nesprávnych PIN-och: 5 pokusov, potom 5 minút; neznáme čipy
// majú spoločný zámok firmy s vyšším stropom (zlé načítanie nie je útok)
var pinGuard = struct {
	sync.Mutex
	fails map[string][]time.Time
}{fails: map[string][]time.Time{}}

const (
	pinMaxFails  = 5
	cardMaxFails = 20
	pinWindow    = 5 * time.Minute
)

func pinBlocked(key string, now time.Time, fail bool) bool {
	return guardBlocked(key, now, fail, pinMaxFails)
}

func guardBlocked(key string, now time.Time, fail bool, max int) bool {
	pinGuard.Lock()
	defer pinGuard.Unlock()
	recent := pinGuard.fails[key][:0]
	for _, t := range pinGuard.fails[key] {
		if now.Sub(t) < pinWindow {
			recent = append(recent, t)
		}
	}
	if fail {
		recent = append(recent, now)
	}
	pinGuard.fails[key] = recent
	return len(recent) >= max && !fail
}

func pinReset(key string) {
	pinGuard.Lock()
	delete(pinGuard.fails, key)
	pinGuard.Unlock()
}

// TerminalPunch zapíše udalosť z terminálu: overí PIN zamestnanca a či
// udalosť nadväzuje na jeho stav (príchod → prestávka → odchod).
func (a *App) TerminalPunch(ctx context.Context, token string, emp int64, pin string, kind attendance.Kind) (TerminalResult, error) {
	cid, cfg, err := a.terminalCompany(ctx, token)
	if err != nil {
		return TerminalResult{}, err
	}
	ctx = auth.WithActor(ctx, terminalActor)
	now := a.now()
	guard := fmt.Sprintf("%d:%d", cid, emp)
	if pinBlocked(guard, now, false) {
		return TerminalResult{}, ErrTerminalLocked
	}
	want := cfg.Pins[strconv.FormatInt(emp, 10)]
	if want == "" || subtle.ConstantTimeCompare([]byte(want), []byte(pinHash(cfg.Salt, emp, pin))) != 1 {
		pinBlocked(guard, now, true)
		return TerminalResult{}, ErrTerminalPIN
	}
	pinReset(guard)
	return a.terminalWrite(ctx, cid, cfg, emp, kind)
}

// cardEmployee nájde zamestnanca podľa kódu čipu.
func (a *App) cardEmployee(cid int64, cfg attendanceConfig, code string) (int64, error) {
	now := a.now()
	guard := fmt.Sprintf("%d:card", cid)
	if guardBlocked(guard, now, false, cardMaxFails) {
		return 0, ErrTerminalLocked
	}
	code = strings.TrimSpace(code)
	if code != "" {
		want := cardHash(cfg.Salt, code)
		for k, h := range cfg.Cards {
			if subtle.ConstantTimeCompare([]byte(h), []byte(want)) == 1 {
				if id, err := strconv.ParseInt(k, 10, 64); err == nil {
					return id, nil
				}
			}
		}
	}
	guardBlocked(guard, now, true, cardMaxFails)
	return 0, ErrTerminalCard
}

// TerminalCard zistí, komu patrí priložený čip: vráti zamestnanca a jeho stav.
func (a *App) TerminalCard(ctx context.Context, token, code string) (TerminalEmployee, error) {
	cid, cfg, err := a.terminalCompany(ctx, token)
	if err != nil {
		return TerminalEmployee{}, err
	}
	emp, err := a.cardEmployee(cid, cfg, code)
	if err != nil {
		return TerminalEmployee{}, err
	}
	v, err := a.terminalView(ctx, cid, cfg)
	if err != nil {
		return TerminalEmployee{}, err
	}
	for _, e := range v.Employees {
		if e.ID == emp {
			return e, nil
		}
	}
	return TerminalEmployee{}, vErr("employee", "Zamestnanec nie je v evidencii")
}

// TerminalPunchCard zapíše udalosť z terminálu po priložení čipu (bez PIN-u).
func (a *App) TerminalPunchCard(ctx context.Context, token, code string, kind attendance.Kind) (TerminalResult, error) {
	cid, cfg, err := a.terminalCompany(ctx, token)
	if err != nil {
		return TerminalResult{}, err
	}
	emp, err := a.cardEmployee(cid, cfg, code)
	if err != nil {
		return TerminalResult{}, err
	}
	return a.terminalWrite(auth.WithActor(ctx, terminalActor), cid, cfg, emp, kind)
}

// terminalWrite zapíše udalosť overeného zamestnanca, ak nadväzuje na jeho stav.
func (a *App) terminalWrite(ctx context.Context, cid int64, cfg attendanceConfig, emp int64, kind attendance.Kind) (TerminalResult, error) {
	now := a.now()
	if !kind.Known() {
		return TerminalResult{}, vErr("kind", "Neznáma udalosť")
	}
	attendanceMu.Lock()
	defer attendanceMu.Unlock()
	v, err := a.terminalView(ctx, cid, cfg)
	if err != nil {
		return TerminalResult{}, err
	}
	var who *TerminalEmployee
	for i := range v.Employees {
		if v.Employees[i].ID == emp {
			who = &v.Employees[i]
		}
	}
	if who == nil {
		return TerminalResult{}, vErr("employee", "Zamestnanec nie je v evidencii")
	}
	if !who.State.Can(kind) {
		msg := map[attendance.State]string{
			attendance.Away:    "Najprv zapíšte príchod",
			attendance.Working: "Príchod už máte zapísaný",
			attendance.OnBreak: "Ste na prestávke — zapíšte jej koniec alebo odchod",
		}[who.State]
		return TerminalResult{}, vErr("kind", msg)
	}
	e := attendance.Event{EmployeeID: emp, At: now.Format(attendance.TimeLayout), Kind: kind}
	if e, err = a.appendEvent(ctx, cid, e.At[:7], e); err != nil {
		return TerminalResult{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "create", "attendance", emp, "Dochádzka — "+eventSummary(who.Name, e), nil, e)
	res := TerminalResult{Name: who.Name, Kind: kind, At: e.At}
	av, err := a.attendanceView(ctx, cid, now.Year(), int(now.Month()))
	if err != nil {
		return res, err
	}
	today := now.Format("2006-01-02")
	for _, r := range av.Rows {
		if r.Employee.ID != emp {
			continue
		}
		res.State = r.State
		for _, d := range r.Days {
			if d.Date == today {
				res.Minutes = d.Minutes
			}
		}
	}
	res.View, err = a.terminalView(ctx, cid, cfg)
	return res, err
}

// ---- dochádzka vo mzdách ----

// PayrollAttendance je dochádzka zamestnanca za mzdový mesiac.
type PayrollAttendance struct {
	// Hours sú odpracované hodiny (uzavreté zmeny) vrátane služobných ciest, na 2 miesta
	Hours money.Dec `json:"hours"`
	// TripHours: z toho služobné cesty (rátajú sa ako odpracovaný čas)
	TripHours money.Dec `json:"tripHours"`
	// LeaveHours je dovolenka zapísaná v dochádzke (prevezme sa do hodín dovolenky)
	LeaveHours money.Dec `json:"leaveHours"`
	// CompHours je náhradné voľno čerpané v mesiaci (prevezme sa do miezd pri
	// mesačnej mzde, ak firma vypláca mzdu za nadčas hneď a voľno je bez mzdy)
	CompHours money.Dec `json:"compHours"`
	// UnpaidHours: lekár a sprevádzanie nad ročný limit 7 dní — náhrada mzdy
	// za ne nepatrí, preto nie sú v PaidHours
	UnpaidHours money.Dec `json:"unpaidHours"`
	// SickHours sú hodiny PN zapísané v dochádzke a Sick obdobia PN zložené
	// z celodenných PN (prvý deň aj z predchádzajúcich mesiacov) — prevezmú
	// sa do PN vo mzdách, ak je zamestnanec nemocensky poistený. PaidHours:
	// prekážky v práci s náhradou mzdy (lekár, sprevádzanie) — prevezmú sa do
	// hodín prekážok, okrem dohôd (tam náhrada nepatrí)
	SickHours money.Dec           `json:"sickHours"`
	Sick      []payroll.SickSpell `json:"sick,omitempty"`
	PaidHours money.Dec           `json:"paidHours"`
	// OverHours je čas nad fond pracovného času (mesačná mzda) — návrh hodín
	// nadčasu; či ide o prácu nadčas, rozhoduje zamestnávateľ, preto sa
	// neprenáša sám
	OverHours money.Dec `json:"overHours"`
	Problems  int       `json:"problems"` // dni na kontrolu
	Open      bool      `json:"open"`     // zmena práve trvá (nie je započítaná)
	// Extra sú hodiny práce v noci, v sobotu, v nedeľu a vo sviatok a Surcharge
	// najnižšie zákonné mzdové zvýhodnenia za ne (dopĺňa Payroll).
	Extra     payroll.SurchargeHours `json:"extra"`
	Surcharge payroll.Surcharge      `json:"surcharge"`
}

// attendanceHours prevedie minúty na hodiny na dve desatinné miesta.
func attendanceHours(minutes int) money.Dec {
	return money.FromRaw(int64(minutes) * 10000 / 60).RoundCents()
}

// payrollAttendance vráti dochádzku zamestnancov, ktorí majú v mesiaci záznam.
func (a *App) payrollAttendance(ctx context.Context, cid int64, year, month int) (map[int64]PayrollAttendance, error) {
	out := map[int64]PayrollAttendance{}
	av, err := a.attendanceView(ctx, cid, year, month)
	if err != nil {
		return out, err
	}
	sick := a.sickLookup(ctx, cid)
	days := calendar.NewDays(a.legalParams().Holidays)
	for _, r := range av.Rows {
		// pre mzdy je dochádzka: odpracovaný čas, služobná cesta, dovolenka, PN
		// a prekážky s náhradou mzdy; iné neprítomnosti mzdu nemenia
		by := func(kinds ...attendance.AbsenceKind) int {
			n := 0
			for _, k := range kinds {
				n += r.AbsenceByKind[string(k)]
			}
			return n
		}
		trip := by(attendance.Trip)
		worked := trip+by(attendance.Leave, attendance.Sick, attendance.Doctor, attendance.Escort) > 0
		pa := PayrollAttendance{Hours: attendanceHours(r.Minutes + trip), TripHours: attendanceHours(trip),
			LeaveHours: attendanceHours(by(attendance.Leave)), SickHours: attendanceHours(by(attendance.Sick)),
			PaidHours: attendanceHours(by(attendance.Doctor, attendance.Escort)), OverHours: attendanceHours(r.OverMinutes), Problems: r.Problems, Extra: payroll.SurchargeHours{
				Night: attendanceHours(r.NightMinutes), Saturday: attendanceHours(r.SaturdayMinutes),
				Sunday: attendanceHours(r.SundayMinutes), Holiday: attendanceHours(r.HolidayMinutes)}}
		for _, d := range r.Days {
			pa.Open = pa.Open || d.Open
			worked = worked || len(d.Events) > 0
		}
		pa.CompHours = attendanceHours(by(attendance.CompTime))
		worked = worked || pa.CompHours.Sign() > 0
		if !worked {
			continue
		}
		over := 0
		for _, l := range r.Limits {
			over += l.OverMinutes
		}
		if over > 0 {
			pa.PaidHours = attendanceHours(by(attendance.Doctor, attendance.Escort) - over)
			pa.UnpaidHours = attendanceHours(over)
		}
		if pa.SickHours.Sign() > 0 && payroll.SickInsured(r.Employee) {
			if pa.Sick, err = sickSpells(year, month, sick(r.Employee.ID), days); err != nil {
				return out, err
			}
		}
		out[r.Employee.ID] = pa
	}
	return out, nil
}

// PayrollHoursFromAttendance prevezme z dochádzky do vstupov miezd odpracované
// hodiny zamestnancov s hodinovou mzdou (vrátane služobných ciest), hodiny
// dovolenky a mzdové zvýhodnenia za prácu v noci, v sobotu, v nedeľu a vo sviatok. Zamestnanca s dňami na kontrolu alebo
// s práve trvajúcou zmenou vynechá — údaje by neboli úplné.
func (a *App) PayrollHoursFromAttendance(ctx context.Context, cid int64, year, month int) (PayrollView, error) {
	v, err := a.Payroll(ctx, cid, year, month)
	if err != nil {
		return v, err
	}
	if err := a.Require(ctx, cid, auth.PermLedgerWrite); err != nil {
		return v, err
	}
	if v.Closed {
		return v, vErr("month", fmt.Sprintf("Mzdy za %d/%d sú uzavreté — najprv ich otvorte", month, year))
	}
	inputs := make([]payroll.Input, 0, len(v.Rows))
	var skipped []string
	n := 0
	for _, r := range v.Rows {
		in := r.Input
		// prevziať je čo: hodiny pri hodinovej mzde, zvýhodnenia z dochádzky,
		// alebo vynulovať zvýhodnenia prevzaté skôr
		at, ok := v.Attendance[r.Employee.ID]
		sickAll, sickNew := mergeSick(in.Sick, at.Sick)
		// čerpané náhradné voľno kráti mesačnú mzdu iba pri pravidle „mzda za nadčas hneď“
		compOff := v.Rates.Comp.PayNow && !r.Employee.Hourly && !r.Employee.Contract.Agreement() && at.CompHours.Sign() > 0
		if ok && (sickNew > 0 || compOff || (r.Employee.Hourly && (at.Hours.Sign() > 0 || at.Problems > 0 || at.Open)) || !at.Surcharge.Total.IsZero() || !in.Surcharges.IsZero() || at.LeaveHours.Sign() > 0 ||
			(at.PaidHours.Sign() > 0 && !r.Employee.Contract.Agreement())) {
			switch {
			case at.Problems > 0:
				skipped = append(skipped, r.Employee.Name()+" (dochádzka na kontrolu)")
			case at.Open:
				skipped = append(skipped, r.Employee.Name()+" (zmena ešte trvá)")
			default:
				// bez odpracovaného času v dochádzke ostávajú hodiny zadané vo mzdách
				if r.Employee.Hourly && at.Hours.Sign() > 0 {
					in.Hours = at.Hours
				}
				in.Surcharges = at.Surcharge.Total
				// dovolenku zapísanú v dochádzke prevezme; bez nej nechá, čo je vo mzdách
				if at.LeaveHours.Sign() > 0 {
					in.LeaveHours = at.LeaveHours
				}
				// lekár a sprevádzanie: náhrada mzdy patrí v pracovnom pomere, pri dohode nie
				if at.PaidHours.Sign() > 0 && !r.Employee.Contract.Agreement() {
					in.ObstacleHours = at.PaidHours
				}
				// PN z dochádzky pribudnú k tým, čo sú vo mzdách; zadané ostávajú
				in.Sick = sickAll
				if compOff {
					in.CompTakenHours = at.CompHours
				}
				n++
			}
		}
		inputs = append(inputs, in)
	}
	if n == 0 {
		msg := "V tomto mesiaci nie je z dochádzky čo prevziať — hodiny sa preberajú pri hodinovej mzde, dovolenka, lekár a PN, ak sú v dochádzke zapísané, a zvýhodnenia za prácu v noci, cez víkend a vo sviatok"
		if len(skipped) > 0 {
			msg = "Z dochádzky sa nedalo prevziať: " + strings.Join(skipped, ", ")
		}
		return v, vErr("attendance", msg)
	}
	out, err := a.SavePayroll(ctx, cid, year, month, inputs)
	if err != nil {
		return out, err
	}
	out.Skipped = skipped
	return out, nil
}
