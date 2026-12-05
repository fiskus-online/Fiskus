// Package attendance: evidencia dochádzky (§ 99 Zákonníka práce —
// zamestnávateľ zaznamenáva začiatok a koniec časového úseku, v ktorom
// zamestnanec vykonával prácu). Dochádzka je sled udalostí zamestnanca:
// príchod, odchod, začiatok a koniec prestávky. Z nich sa skladajú zmeny;
// zmena patrí dňu, v ktorom sa začala (aj keď skončí po polnoci).
package attendance

import (
	"fmt"
	"sort"
	"time"
)

// Kind je druh udalosti.
type Kind string

const (
	In         Kind = "in"    // príchod
	Out        Kind = "out"   // odchod
	BreakStart Kind = "break" // začiatok prestávky
	BreakEnd   Kind = "back"  // koniec prestávky
)

// Known: je druh podporovaný?
func (k Kind) Known() bool { return k == In || k == Out || k == BreakStart || k == BreakEnd }

// Label je názov udalosti.
func (k Kind) Label() string {
	switch k {
	case In:
		return "Príchod"
	case Out:
		return "Odchod"
	case BreakStart:
		return "Začiatok prestávky"
	case BreakEnd:
		return "Koniec prestávky"
	}
	return string(k)
}

// TimeLayout je tvar času udalosti (miestny čas, bez pásma).
const TimeLayout = "2006-01-02T15:04"

// Event je udalosť dochádzky.
type Event struct {
	ID         int64  `json:"id"`
	EmployeeID int64  `json:"employeeId"`
	At         string `json:"at"` // RRRR-MM-DDThh:mm
	Kind       Kind   `json:"kind"`
	Manual     bool   `json:"manual"` // zapísaná alebo upravená v programe, nie na termináli
	Note       string `json:"note"`
}

// Time vráti čas udalosti.
func (e Event) Time() (time.Time, error) { return time.Parse(TimeLayout, e.At) }

// State je stav zamestnanca.
type State string

const (
	Away    State = "out"   // mimo práce
	Working State = "in"    // v práci
	OnBreak State = "break" // na prestávke
)

// Allowed vráti udalosti, ktoré môžu v stave nasledovať.
func (s State) Allowed() []Kind {
	switch s {
	case Working:
		return []Kind{BreakStart, Out}
	case OnBreak:
		return []Kind{BreakEnd, Out}
	}
	return []Kind{In}
}

// Can: môže v stave nasledovať udalosť k?
func (s State) Can(k Kind) bool {
	for _, x := range s.Allowed() {
		if x == k {
			return true
		}
	}
	return false
}

// Day je dochádzka zamestnanca za deň (zmeny, ktoré sa v ňom začali).
type Day struct {
	Date      string `json:"date"`
	First     string `json:"first"`     // prvý príchod hh:mm
	Last      string `json:"last"`      // posledný odchod hh:mm (pri odchode na druhý deň s dátumom)
	Minutes   int    `json:"minutes"`   // odpracovaný čas bez prestávok
	Breaks    int    `json:"breaks"`    // zaznamenané prestávky
	AutoBreak int    `json:"autoBreak"` // prestávka odpočítaná automaticky
	Open      bool   `json:"open"`      // zmena ešte trvá
	// Z odpracovaného času: práca v noci (22:00 – 6:00, § 98 ZP), v sobotu,
	// v nedeľu a vo sviatok — podklad na mzdové zvýhodnenia (§ 122 až § 123 ZP).
	// Počíta sa podľa skutočného času, aj keď zmena patrí dňu, v ktorom sa začala;
	// automaticky odpočítaná prestávka sa ráta od času prestávky, inak od polovice zmeny.
	Night    int `json:"night"`
	Saturday int `json:"saturday"`
	Sunday   int `json:"sunday"`
	Holiday  int `json:"holiday"`
	// Outside je práca mimo nastavenej pracovnej doby (Options.WorkFrom – WorkTo).
	Outside int `json:"outside"`
	// Kontrola rozpisu zmien (iba deň s naplánovanou zmenou): Late je meškanie
	// prvého príchodu oproti začiatku zmeny, Early skorší posledný odchod
	// oproti jej koncu (minúty). Missed dopĺňa aplikácia: na naplánovanú
	// zmenu zamestnanec neprišiel a nemá zapísanú neprítomnosť.
	Late     int      `json:"late"`
	Early    int      `json:"early"`
	Missed   bool     `json:"missed"`
	Problems []string `json:"problems"`
	Events   []Event  `json:"events"` // Absences sú neprítomnosti v tomto dni a AbsenceMinutes ich dĺžka spolu
	// (dopĺňa aplikácia; Compute ich nepozná).
	Absences       []Absence `json:"absences"`
	AbsenceMinutes int       `json:"absenceMinutes"`
}

// Options riadia výpočet.
type Options struct {
	// AutoBreak: pri zmene dlhšej ako 6 hodín odpočítať 30 minút prestávky na
	// odpočinok a jedenie (§ 91 ZP), ak ich zamestnanec nezaznamenal.
	AutoBreak bool
	// Now je aktuálny čas (TimeLayout): otvorená zmena, ktorá sa začala pred
	// menej ako MaxShift, sa nepovažuje za chybu.
	Now string
	// Holiday povie, či je deň (RRRR-MM-DD) sviatok; nil = sviatky sa nepočítajú.
	Holiday func(date string) bool
	// WorkFrom a WorkTo (hh:mm) ohraničujú pracovnú dobu; práca mimo nej sa
	// počíta zvlášť (Day.Outside). Doba cez polnoc má WorkFrom > WorkTo.
	// Prázdne alebo rovnaké = pracovná doba nie je nastavená.
	WorkFrom, WorkTo string
	// BreakAt (hh:mm) je čas prestávky: automaticky odpočítaná prestávka sa
	// ráta od neho, ak padne do zmeny; inak od polovice zmeny.
	BreakAt string
	// WorkOf vráti pracovnú dobu a čas prestávky pre zmenu, ktorá sa začala
	// v deň date (rozpis zmien); ok = false znamená použiť WorkFrom, WorkTo a BreakAt.
	WorkOf func(date string) (from, to, breakAt string, ok bool)
	// Tolerance (minúty): meškanie alebo skorší odchod oproti rozpisu do tejto
	// dĺžky vrátane sa nehlási; dlhšie sa hlási celé.
	Tolerance int
}

// planned vráti začiatok a koniec zmeny naplánovanej na deň date; bez rozpisu ok = false.
func (o Options) planned(date string) (start, end time.Time, ok bool) {
	if o.WorkOf == nil {
		return
	}
	from, to, _, has := o.WorkOf(date)
	f, ok1 := MinuteOfDay(from)
	t, ok2 := MinuteOfDay(to)
	day, err := time.Parse("2006-01-02", date)
	if !has || !ok1 || !ok2 || f == t || err != nil {
		return
	}
	start = day.Add(time.Duration(f) * time.Minute)
	end = day.Add(time.Duration(t) * time.Minute)
	if t <= f {
		end = end.Add(24 * time.Hour)
	}
	return start, end, true
}

// forDay vráti nastavenie s pracovnou dobou platnou pre zmenu zo dňa date.
func (o Options) forDay(date string) Options {
	if o.WorkOf != nil {
		if from, to, brk, ok := o.WorkOf(date); ok {
			o.WorkFrom, o.WorkTo, o.BreakAt = from, to, brk
		}
	}
	return o
}

// MinuteOfDay prevedie „hh:mm“ na minúty od polnoci.
func MinuteOfDay(s string) (int, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil || len(s) != 5 {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

// window je pracovná doba v minútach od polnoci.
type window struct {
	from, to int
	set      bool
}

func (o Options) window() window {
	f, ok1 := MinuteOfDay(o.WorkFrom)
	t, ok2 := MinuteOfDay(o.WorkTo)
	return window{from: f, to: t, set: ok1 && ok2 && f != t}
}

func (w window) outside(t time.Time) bool {
	if !w.set {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	if w.from < w.to {
		return m < w.from || m >= w.to
	}
	return m >= w.to && m < w.from
}

// breakStart vráti čas, od ktorého sa ráta automatická prestávka.
func (o Options) breakStart(start, end time.Time) time.Time {
	if m, ok := MinuteOfDay(o.BreakAt); ok {
		at := time.Date(start.Year(), start.Month(), start.Day(), m/60, m%60, 0, 0, start.Location())
		if at.Before(start) {
			at = at.Add(24 * time.Hour)
		}
		if at.Before(end) {
			return at
		}
	}
	return start.Add(end.Sub(start) / 2)
}

// MaxShift: dlhšia zmena je takmer isto zabudnutý odchod.
const MaxShift = 16 * time.Hour

const (
	breakAfter = 6 * time.Hour
	breakLen   = 30
)

// Result je výsledok výpočtu za zamestnanca.
type Result struct {
	Days  []Day  `json:"days"`
	State State  `json:"state"`
	Since string `json:"since"` // čas poslednej udalosti, ktorá stav určila
}

type shift struct {
	date       string
	start      time.Time
	breakStart time.Time
	breaks     time.Duration
	segStart   time.Time      // začiatok práve odpracúvaného úseku
	segs       [][2]time.Time // odpracované úseky bez zaznamenaných prestávok
}

// nightFrom a nightTo ohraničujú nočnú prácu (§ 98 ods. 1 ZP).
const (
	nightFrom = 22
	nightTo   = 6
)

// cutSegs vynechá z úsekov daný počet minút počnúc časom from (ak za ním
// nie je dosť odpracovaného času, zvyšok ostane — strop je odpracovaný čas).
func cutSegs(segs [][2]time.Time, from time.Time, minutes int) [][2]time.Time {
	left := time.Duration(minutes) * time.Minute
	out := make([][2]time.Time, 0, len(segs)+1)
	for _, sg := range segs {
		if left <= 0 || !sg[1].After(from) {
			out = append(out, sg)
			continue
		}
		start := sg[0]
		if start.Before(from) {
			out = append(out, [2]time.Time{start, from})
			start = from
		}
		cut := sg[1].Sub(start)
		if cut > left {
			cut = left
		}
		left -= cut
		if rest := start.Add(cut); rest.Before(sg[1]) {
			out = append(out, [2]time.Time{rest, sg[1]})
		}
	}
	return out
}

// extra spočíta minúty úsekov v noci, v sobotu, v nedeľu, vo sviatok a mimo
// pracovnej doby.
func extra(segs [][2]time.Time, holiday func(string) bool, w window) (night, sat, sun, hol, out int) {
	known := map[string]bool{}
	for _, sg := range segs {
		for t := sg[0]; t.Before(sg[1]); t = t.Add(time.Minute) {
			if h := t.Hour(); h >= nightFrom || h < nightTo {
				night++
			}
			if w.outside(t) {
				out++
			}
			switch t.Weekday() {
			case time.Saturday:
				sat++
			case time.Sunday:
				sun++
			}
			if holiday != nil {
				d := t.Format("2006-01-02")
				is, ok := known[d]
				if !ok {
					is = holiday(d)
					known[d] = is
				}
				if is {
					hol++
				}
			}
		}
	}
	return
}

// Compute zloží z udalostí jedného zamestnanca dni a aktuálny stav.
func Compute(events []Event, o Options) Result {
	ev := append([]Event(nil), events...)
	sort.SliceStable(ev, func(i, j int) bool {
		if ev[i].At != ev[j].At {
			return ev[i].At < ev[j].At
		}
		return ev[i].ID < ev[j].ID
	})
	days := map[string]*Day{}
	day := func(date string) *Day {
		d, ok := days[date]
		if !ok {
			d = &Day{Date: date, Problems: []string{}, Events: []Event{}}
			days[date] = d
		}
		return d
	}
	problem := func(date, msg string) {
		d := day(date)
		for _, p := range d.Problems {
			if p == msg {
				return
			}
		}
		d.Problems = append(d.Problems, msg)
	}
	res := Result{State: Away}
	var cur *shift
	closeShift := func(end time.Time) {
		d := day(cur.date)
		gross := end.Sub(cur.start)
		if gross > MaxShift {
			problem(cur.date, "Zmena dlhšia ako 16 hodín — skontrolujte odchod")
		}
		br := int(cur.breaks.Minutes())
		auto := 0
		if o.AutoBreak && gross > breakAfter && br < breakLen {
			auto = breakLen - br
		}
		min := int(gross.Minutes()) - br - auto
		if min < 0 {
			min = 0
		}
		d.Minutes += min
		// automatická prestávka nemá zapísaný čas: ráta sa od nastaveného času
		// prestávky, inak od polovice zmeny
		segs := cur.segs
		if auto > 0 {
			segs = cutSegs(segs, o.forDay(cur.date).breakStart(cur.start, end), auto)
		}
		night, sat, sun, hol, out := extra(segs, o.Holiday, o.forDay(cur.date).window())
		d.Outside += minInt(out, min)
		d.Night += minInt(night, min)
		d.Saturday += minInt(sat, min)
		d.Sunday += minInt(sun, min)
		d.Holiday += minInt(hol, min)
		d.Breaks += br
		d.AutoBreak += auto
		// skorší odchod oproti rozpisu: rozhoduje posledný odchod dňa
		d.Early = 0
		if _, planEnd, ok := o.planned(cur.date); ok && end.Before(planEnd) {
			if early := int(planEnd.Sub(end).Minutes()); early > o.Tolerance {
				d.Early = early
			}
		}
		if end.Format("2006-01-02") == cur.date {
			d.Last = end.Format("15:04")
		} else {
			d.Last = end.Format("2. 1. 15:04")
		}
		cur = nil
	}
	for _, e := range ev {
		t, err := e.Time()
		if err != nil {
			continue
		}
		date := t.Format("2006-01-02")
		switch e.Kind {
		case In:
			if cur != nil {
				problem(cur.date, "Chýba odchod")
				cur = nil
			}
			cur = &shift{date: date, start: t, segStart: t}
			d := day(date)
			if d.First == "" {
				d.First = t.Format("15:04")
				if planStart, _, ok := o.planned(date); ok && t.After(planStart) {
					if late := int(t.Sub(planStart).Minutes()); late > o.Tolerance {
						d.Late = late
					}
				}
			}
			res.State = Working
		case Out:
			if cur == nil {
				problem(date, "Odchod bez príchodu")
				day(date).Events = append(day(date).Events, e)
				res.State, res.Since = Away, e.At
				continue
			}
			if !cur.breakStart.IsZero() {
				cur.breaks += t.Sub(cur.breakStart)
			} else {
				cur.segs = append(cur.segs, [2]time.Time{cur.segStart, t})
			}
			date = cur.date
			closeShift(t)
			res.State = Away
		case BreakStart:
			if cur == nil || !cur.breakStart.IsZero() {
				problem(date, "Prestávka bez príchodu")
				day(date).Events = append(day(date).Events, e)
				continue
			}
			date = cur.date
			cur.breakStart = t
			cur.segs = append(cur.segs, [2]time.Time{cur.segStart, t})
			res.State = OnBreak
		case BreakEnd:
			if cur == nil || cur.breakStart.IsZero() {
				problem(date, "Koniec prestávky bez začiatku")
				day(date).Events = append(day(date).Events, e)
				continue
			}
			date = cur.date
			cur.breaks += t.Sub(cur.breakStart)
			cur.breakStart = time.Time{}
			cur.segStart = t
			res.State = Working
		default:
			continue
		}
		day(date).Events = append(day(date).Events, e)
		res.Since = e.At
	}
	if cur != nil {
		now, err := time.Parse(TimeLayout, o.Now)
		if err == nil && now.Sub(cur.start) <= MaxShift {
			day(cur.date).Open = true
		} else {
			problem(cur.date, "Chýba odchod")
			res.State = Away
		}
	}
	res.Days = make([]Day, 0, len(days))
	for _, d := range days {
		res.Days = append(res.Days, *d)
	}
	sort.Slice(res.Days, func(i, j int) bool { return res.Days[i].Date < res.Days[j].Date })
	return res
}

// Clock zapíše minúty ako h:mm.
func Clock(minutes int) string {
	sign := ""
	if minutes < 0 {
		sign, minutes = "−", -minutes
	}
	return fmt.Sprintf("%s%d:%02d", sign, minutes/60, minutes%60)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
