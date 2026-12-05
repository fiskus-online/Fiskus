package attendance

import (
	"strings"
	"testing"
)

func ev(at string, k Kind) Event { return Event{At: at, Kind: k} }

func TestCompute(t *testing.T) {
	tests := []struct {
		name     string
		events   []Event
		opts     Options
		date     string
		minutes  int
		breaks   int
		auto     int
		first    string
		last     string
		open     bool
		problems string
		state    State
	}{
		{
			name:   "príchod a odchod",
			events: []Event{ev("2026-12-01T07:58", In), ev("2026-12-01T16:03", Out)},
			date:   "2026-12-01", minutes: 485, first: "07:58", last: "16:03", state: Away,
		},
		{
			name: "zaznamenaná prestávka sa odpočíta",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T12:00", BreakStart), ev("2026-12-01T12:30", BreakEnd),
				ev("2026-12-01T16:30", Out)},
			opts: Options{AutoBreak: true},
			date: "2026-12-01", minutes: 480, breaks: 30, first: "08:00", last: "16:30", state: Away,
		},
		{
			name:   "automatická prestávka pri zmene nad 6 hodín",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T16:30", Out)},
			opts:   Options{AutoBreak: true},
			date:   "2026-12-01", minutes: 480, auto: 30, first: "08:00", last: "16:30", state: Away,
		},
		{
			name: "krátka prestávka sa doplní do 30 minút",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T12:00", BreakStart), ev("2026-12-01T12:10", BreakEnd),
				ev("2026-12-01T16:30", Out)},
			opts: Options{AutoBreak: true},
			date: "2026-12-01", minutes: 480, breaks: 10, auto: 20, first: "08:00", last: "16:30", state: Away,
		},
		{
			name:   "zmena do 6 hodín bez automatickej prestávky",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T14:00", Out)},
			opts:   Options{AutoBreak: true},
			date:   "2026-12-01", minutes: 360, first: "08:00", last: "14:00", state: Away,
		},
		{
			name:   "nočná zmena patrí dňu príchodu",
			events: []Event{ev("2026-12-01T22:00", In), ev("2026-12-02T06:00", Out)},
			date:   "2026-12-01", minutes: 480, first: "22:00", last: "2. 12. 06:00", state: Away,
		},
		{
			name: "dve zmeny v jednom dni",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T10:00", Out), ev("2026-12-01T14:00", In),
				ev("2026-12-01T18:00", Out)},
			date: "2026-12-01", minutes: 480, first: "06:00", last: "18:00", state: Away,
		},
		{
			name:   "odchod počas prestávky ukončí aj prestávku",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T11:00", BreakStart), ev("2026-12-01T12:00", Out)},
			date:   "2026-12-01", minutes: 180, breaks: 60, first: "08:00", last: "12:00", state: Away,
		},
		{
			name:   "otvorená zmena dnes",
			events: []Event{ev("2026-12-01T08:00", In)},
			opts:   Options{Now: "2026-12-01T10:00"},
			date:   "2026-12-01", first: "08:00", open: true, state: Working,
		},
		{
			name:   "na prestávke",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T12:00", BreakStart)},
			opts:   Options{Now: "2026-12-01T12:05"},
			date:   "2026-12-01", first: "08:00", open: true, state: OnBreak,
		},
		{
			name:   "zabudnutý odchod",
			events: []Event{ev("2026-12-01T08:00", In)},
			opts:   Options{Now: "2026-12-03T08:00"},
			date:   "2026-12-01", first: "08:00", problems: "Chýba odchod", state: Away,
		},
		{
			name:   "druhý príchod bez odchodu",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T13:00", In), ev("2026-12-01T16:00", Out)},
			date:   "2026-12-01", minutes: 180, first: "08:00", last: "16:00", problems: "Chýba odchod", state: Away,
		},
		{
			name:   "odchod bez príchodu",
			events: []Event{ev("2026-12-01T16:00", Out)},
			date:   "2026-12-01", problems: "Odchod bez príchodu", state: Away,
		},
		{
			name:   "zmena nad 16 hodín",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-02T01:00", Out)},
			date:   "2026-12-01", minutes: 1140, first: "06:00", last: "2. 12. 01:00", problems: "16 hodín", state: Away,
		},
		{
			name:   "udalosti v zlom poradí sa zoradia",
			events: []Event{ev("2026-12-01T16:00", Out), ev("2026-12-01T08:00", In)},
			date:   "2026-12-01", minutes: 480, first: "08:00", last: "16:00", state: Away,
		},
	}
	for _, tt := range tests {
		r := Compute(tt.events, tt.opts)
		if len(r.Days) != 1 {
			t.Errorf("%s: %d dní", tt.name, len(r.Days))
			continue
		}
		d := r.Days[0]
		if d.Date != tt.date || d.Minutes != tt.minutes || d.Breaks != tt.breaks || d.AutoBreak != tt.auto || d.First != tt.first ||
			d.Last != tt.last || d.Open != tt.open || r.State != tt.state || len(d.Events) != len(tt.events) {
			t.Errorf("%s: %+v, stav %s", tt.name, d, r.State)
		}
		if got := strings.Join(d.Problems, "; "); (tt.problems == "") != (got == "") || !strings.Contains(got, tt.problems) {
			t.Errorf("%s: problémy %q, chcem %q", tt.name, got, tt.problems)
		}
	}
}

func TestStateAndClock(t *testing.T) {
	for _, tt := range []struct {
		s    State
		k    Kind
		want bool
	}{{Away, In, true}, {Away, Out, false}, {Working, Out, true}, {Working, BreakStart, true}, {Working, In, false},
		{OnBreak, BreakEnd, true}, {OnBreak, Out, true}, {OnBreak, BreakStart, false}} {
		if tt.s.Can(tt.k) != tt.want {
			t.Errorf("%s → %s: %v", tt.s, tt.k, !tt.want)
		}
	}
	for min, want := range map[int]string{0: "0:00", 485: "8:05", 59: "0:59", -90: "−1:30", 6000: "100:00"} {
		if got := Clock(min); got != want {
			t.Errorf("%d: %s, chcem %s", min, got, want)
		}
	}
	if Kind("x").Known() || !BreakEnd.Known() || In.Label() != "Príchod" {
		t.Error("druhy udalostí")
	}
}

func TestComputeExtra(t *testing.T) {
	holiday := func(d string) bool { return d == "2026-12-24" || d == "2026-12-26" }
	tests := []struct {
		name                    string
		events                  []Event
		auto                    bool
		minutes                 int
		night, sat, sun, holday int
	}{
		{name: "denná zmena v pracovný deň",
			events: []Event{ev("2026-12-01T08:00", In), ev("2026-12-01T16:00", Out)}, minutes: 480},
		{name: "nočná zmena 22 – 6",
			events: []Event{ev("2026-12-01T22:00", In), ev("2026-12-02T06:00", Out)}, minutes: 480, night: 480},
		{name: "večer zasiahne do noci",
			events: []Event{ev("2026-12-04T18:00", In), ev("2026-12-04T23:30", Out)}, minutes: 330, night: 90},
		{name: "ranná od 5:30 má pol hodiny noci",
			events: []Event{ev("2026-12-01T05:30", In), ev("2026-12-01T13:30", Out)}, minutes: 480, night: 30},
		{name: "z piatka do soboty",
			events: []Event{ev("2026-12-04T20:00", In), ev("2026-12-05T04:00", Out)}, minutes: 480, night: 360, sat: 240},
		{name: "zo soboty do nedele",
			events: []Event{ev("2026-12-05T22:00", In), ev("2026-12-06T06:00", Out)}, minutes: 480, night: 480, sat: 120, sun: 360},
		{name: "nedeľa s prestávkou",
			events: []Event{ev("2026-12-06T08:00", In), ev("2026-12-06T10:00", BreakStart), ev("2026-12-06T10:30", BreakEnd),
				ev("2026-12-06T12:00", Out)}, minutes: 210, sun: 210},
		{name: "sviatok",
			events: []Event{ev("2026-12-24T08:00", In), ev("2026-12-24T16:00", Out)}, minutes: 480, holday: 480},
		{name: "sviatok v sobotu sa počíta do oboch",
			events: []Event{ev("2026-12-26T06:00", In), ev("2026-12-26T14:00", Out)}, minutes: 480, sat: 480, holday: 480},
		{name: "zmena zo sviatku do pracovného dňa",
			events: []Event{ev("2026-12-24T20:00", In), ev("2026-12-25T02:00", Out)}, minutes: 360, night: 240, holday: 240},
		{name: "prestávka v noci sa do nočnej práce neráta",
			events: []Event{ev("2026-12-01T22:00", In), ev("2026-12-02T01:00", BreakStart), ev("2026-12-02T01:30", BreakEnd),
				ev("2026-12-02T06:00", Out)}, minutes: 450, night: 450},
		{name: "automatická prestávka zníži aj nočnú prácu",
			events: []Event{ev("2026-12-01T22:00", In), ev("2026-12-02T06:00", Out)}, auto: true, minutes: 450, night: 450},
		{name: "automatická prestávka je v polovici zmeny",
			events: []Event{ev("2026-12-05T20:00", In), ev("2026-12-06T05:00", Out)}, auto: true, minutes: 510, night: 390, sat: 240, sun: 270},
		{name: "krátka prestávka sa doplní od polovice zmeny",
			events: []Event{ev("2026-12-05T18:00", In), ev("2026-12-05T20:00", BreakStart), ev("2026-12-05T20:10", BreakEnd),
				ev("2026-12-06T02:00", Out)}, auto: true, minutes: 450, night: 220, sat: 330, sun: 120},
		{name: "automatická prestávka mimo noci nočnú prácu nezníži",
			events: []Event{ev("2026-12-01T15:00", In), ev("2026-12-01T23:00", Out)}, auto: true, minutes: 450, night: 60},
		{name: "odchod počas prestávky",
			events:  []Event{ev("2026-12-05T21:00", In), ev("2026-12-05T23:00", BreakStart), ev("2026-12-05T23:30", Out)},
			minutes: 120, night: 60, sat: 120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Compute(tt.events, Options{AutoBreak: tt.auto, Holiday: holiday})
			if len(r.Days) != 1 {
				t.Fatalf("dni = %d, chcem 1", len(r.Days))
			}
			d := r.Days[0]
			if d.Minutes != tt.minutes || d.Night != tt.night || d.Saturday != tt.sat || d.Sunday != tt.sun || d.Holiday != tt.holday {
				t.Errorf("min %d noc %d so %d ne %d sv %d, chcem %d %d %d %d %d",
					d.Minutes, d.Night, d.Saturday, d.Sunday, d.Holiday, tt.minutes, tt.night, tt.sat, tt.sun, tt.holday)
			}
		})
	}
	t.Run("bez funkcie sviatkov", func(t *testing.T) {
		r := Compute([]Event{ev("2026-12-24T08:00", In), ev("2026-12-24T16:00", Out)}, Options{})
		if r.Days[0].Holiday != 0 {
			t.Errorf("sviatok = %d, chcem 0", r.Days[0].Holiday)
		}
	})
}

func TestComputeWorkTime(t *testing.T) {
	tests := []struct {
		name          string
		events        []Event
		from, to, brk string
		auto          bool
		minutes, out  int
		night         int
	}{
		{name: "bez pracovnej doby",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T18:00", Out)}, minutes: 720},
		{name: "v pracovnej dobe",
			events: []Event{ev("2026-12-01T07:00", In), ev("2026-12-01T15:30", Out)}, from: "07:00", to: "15:30", minutes: 510},
		{name: "skorší príchod a neskorší odchod",
			events: []Event{ev("2026-12-01T06:40", In), ev("2026-12-01T16:10", Out)}, from: "07:00", to: "15:30", minutes: 570, out: 60},
		{name: "celá zmena mimo pracovnej doby",
			events: []Event{ev("2026-12-01T16:00", In), ev("2026-12-01T20:00", Out)}, from: "07:00", to: "15:30", minutes: 240, out: 240},
		{name: "prestávka mimo doby sa neráta",
			events: []Event{ev("2026-12-01T07:00", In), ev("2026-12-01T16:00", BreakStart), ev("2026-12-01T16:30", BreakEnd),
				ev("2026-12-01T17:00", Out)}, from: "07:00", to: "15:30", minutes: 570, out: 60},
		{name: "pracovná doba cez polnoc",
			events: []Event{ev("2026-12-01T21:00", In), ev("2026-12-02T07:00", Out)}, from: "22:00", to: "06:00", minutes: 600, out: 120, night: 480},
		{name: "rovnaký začiatok a koniec = nenastavená",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T08:00", Out)}, from: "07:00", to: "07:00", minutes: 120},
		{name: "neplatný čas = nenastavená",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T08:00", Out)}, from: "7:00", to: "25:00", minutes: 120},
		{name: "automatická prestávka v čase prestávky",
			events: []Event{ev("2026-12-01T06:40", In), ev("2026-12-01T16:10", Out)}, from: "07:00", to: "15:30", brk: "11:30", auto: true,
			minutes: 540, out: 60},
		{name: "čas prestávky mimo zmeny: od polovice zmeny",
			events: []Event{ev("2026-12-01T14:00", In), ev("2026-12-01T22:00", Out)}, from: "07:00", to: "15:30", brk: "11:30", auto: true,
			minutes: 450, out: 360},
		{name: "čas prestávky po polnoci pri nočnej zmene",
			events: []Event{ev("2026-12-01T22:00", In), ev("2026-12-02T06:00", Out)}, brk: "05:45", auto: true,
			minutes: 450, night: 450}, // z prestávky sa do zmeny zmestí 15 min, strop je odpracovaný čas
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Compute(tt.events, Options{AutoBreak: tt.auto, WorkFrom: tt.from, WorkTo: tt.to, BreakAt: tt.brk})
			d := r.Days[0]
			if d.Minutes != tt.minutes || d.Outside != tt.out || d.Night != tt.night {
				t.Errorf("min %d mimo %d noc %d, chcem %d %d %d", d.Minutes, d.Outside, d.Night, tt.minutes, tt.out, tt.night)
			}
		})
	}
}

func TestMinuteOfDay(t *testing.T) {
	for s, want := range map[string]int{"00:00": 0, "07:05": 425, "23:59": 1439} {
		if got, ok := MinuteOfDay(s); !ok || got != want {
			t.Errorf("%s = %d %v", s, got, ok)
		}
	}
	for _, s := range []string{"", "7:00", "24:00", "07:60", "0700", "07:00:00"} {
		if _, ok := MinuteOfDay(s); ok {
			t.Errorf("%q prešlo", s)
		}
	}
}

func TestComputeWorkOfDay(t *testing.T) {
	// firemná doba 7:00 – 15:30; 2. 12. je naplánovaná poobedná 14:00 – 22:00 s prestávkou o 18:00,
	// 3. 12. nočná 22:00 – 6:00
	plan := map[string][3]string{"2026-12-02": {"14:00", "22:00", "18:00"}, "2026-12-03": {"22:00", "06:00", ""}}
	o := Options{AutoBreak: true, WorkFrom: "07:00", WorkTo: "15:30", BreakAt: "11:30", WorkOf: func(d string) (string, string, string, bool) {
		w, ok := plan[d]
		return w[0], w[1], w[2], ok
	}}
	tests := []struct {
		name         string
		events       []Event
		minutes, out int
	}{
		{name: "deň bez rozpisu: firemná doba",
			events: []Event{ev("2026-12-01T06:30", In), ev("2026-12-01T15:30", Out)}, minutes: 510, out: 30},
		{name: "poobedná podľa rozpisu",
			events: []Event{ev("2026-12-02T13:50", In), ev("2026-12-02T22:20", Out)}, minutes: 480, out: 30},
		{name: "poobedná odpracovaná ráno je celá mimo doby",
			events: []Event{ev("2026-12-02T06:00", In), ev("2026-12-02T10:00", Out)}, minutes: 240, out: 240},
		{name: "nočná cez polnoc patrí dňu začiatku",
			events: []Event{ev("2026-12-03T21:45", In), ev("2026-12-04T06:15", Out)}, minutes: 480, out: 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Compute(tt.events, o).Days[0]
			if d.Minutes != tt.minutes || d.Outside != tt.out {
				t.Errorf("min %d mimo %d, chcem %d %d", d.Minutes, d.Outside, tt.minutes, tt.out)
			}
		})
	}
}

func TestComputePlanCheck(t *testing.T) {
	// 1. 12. ranná 06:00 – 14:00, 2. 12. nočná 22:00 – 06:00, 3. 12. bez rozpisu
	plan := map[string][2]string{"2026-12-01": {"06:00", "14:00"}, "2026-12-02": {"22:00", "06:00"}}
	o := Options{WorkFrom: "07:00", WorkTo: "15:30", Now: "2026-12-10T12:00", WorkOf: func(d string) (string, string, string, bool) {
		w, ok := plan[d]
		return w[0], w[1], "", ok
	}}
	tests := []struct {
		name        string
		events      []Event
		late, early int
	}{
		{name: "presne podľa rozpisu",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T14:00", Out)}},
		{name: "skorší príchod a neskorší odchod nie je chyba",
			events: []Event{ev("2026-12-01T05:40", In), ev("2026-12-01T14:25", Out)}},
		{name: "meškanie",
			events: []Event{ev("2026-12-01T06:12", In), ev("2026-12-01T14:00", Out)}, late: 12},
		{name: "skorší odchod",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T13:20", Out)}, early: 40},
		{name: "meškanie aj skorší odchod",
			events: []Event{ev("2026-12-01T07:00", In), ev("2026-12-01T12:00", Out)}, late: 60, early: 120},
		{name: "rozhoduje prvý príchod a posledný odchod",
			events: []Event{ev("2026-12-01T06:05", In), ev("2026-12-01T09:00", Out), ev("2026-12-01T10:00", In), ev("2026-12-01T14:00", Out)}, late: 5},
		{name: "druhý odchod je skorší",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T09:00", Out), ev("2026-12-01T10:00", In), ev("2026-12-01T13:30", Out)}, early: 30},
		{name: "prestávka sa do meškania neráta",
			events: []Event{ev("2026-12-01T06:00", In), ev("2026-12-01T10:00", BreakStart), ev("2026-12-01T10:30", BreakEnd), ev("2026-12-01T14:00", Out)}},
		{name: "nočná cez polnoc: meškanie a skorší odchod ráno",
			events: []Event{ev("2026-12-02T22:20", In), ev("2026-12-03T05:30", Out)}, late: 20, early: 30},
		{name: "nočná presne",
			events: []Event{ev("2026-12-02T21:55", In), ev("2026-12-03T06:00", Out)}},
		{name: "deň bez rozpisu sa nekontroluje",
			events: []Event{ev("2026-12-03T09:00", In), ev("2026-12-03T11:00", Out)}},
		{name: "otvorená zmena má meškanie, odchod ešte nie",
			events: []Event{ev("2026-12-01T06:30", In)}, late: 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oo := o
			if len(tt.events) == 1 {
				oo.Now = "2026-12-01T09:00"
			}
			d := Compute(tt.events, oo).Days[0]
			if d.Late != tt.late || d.Early != tt.early {
				t.Errorf("meškanie %d, skorší odchod %d; chcem %d a %d", d.Late, d.Early, tt.late, tt.early)
			}
		})
	}
	t.Run("bez rozpisu", func(t *testing.T) {
		d := Compute([]Event{ev("2026-12-01T09:00", In), ev("2026-12-01T10:00", Out)}, Options{WorkFrom: "07:00", WorkTo: "15:30"}).Days[0]
		if d.Late != 0 || d.Early != 0 {
			t.Errorf("pracovná doba bez rozpisu sa nekontroluje: %d %d", d.Late, d.Early)
		}
	})
}

func TestComputePlanTolerance(t *testing.T) {
	work := func(string) (string, string, string, bool) { return "06:00", "14:00", "", true }
	tests := []struct {
		name        string
		tolerance   int
		in, out     string
		late, early int
	}{
		{"bez tolerancie sa hlási aj minúta", 0, "06:01", "13:59", 1, 1},
		{"v tolerancii", 5, "06:05", "13:55", 0, 0},
		{"presne na hranici tolerancie", 5, "06:05", "14:00", 0, 0},
		{"nad toleranciu sa hlási celé meškanie", 5, "06:06", "13:54", 6, 6},
		{"tolerancia platí zvlášť pre príchod a odchod", 10, "06:25", "13:52", 25, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Compute([]Event{ev("2026-12-01T"+tt.in, In), ev("2026-12-01T"+tt.out, Out)}, Options{WorkOf: work, Tolerance: tt.tolerance}).Days[0]
			if d.Late != tt.late || d.Early != tt.early {
				t.Errorf("meškanie %d, skorší odchod %d; chcem %d a %d", d.Late, d.Early, tt.late, tt.early)
			}
		})
	}
}
