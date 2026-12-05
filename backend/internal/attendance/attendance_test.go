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
