package app

import (
	"errors"
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Dochádzka: terminál s PIN-om, stav zamestnanca, ručné opravy, mesačný súčet.
func TestAttendance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	clock := time.Date(2026, 12, 1, 7, 58, 0, 0, time.Local)
	a.Now = func() time.Time { return clock }
	at := func(day, h, min int) { clock = time.Date(2026, 12, day, h, min, 0, 0, time.Local) }
	jana, err := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Jana", LastName: "Stála", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1600"), Hours: m.MustParse("40")})
	if err != nil {
		t.Fatal(err)
	}
	peter, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Peter", LastName: "Bývalý", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", End: "2026-11-30", Wage: m.MustParse("1600"), Hours: m.MustParse("40")})

	// terminál vypnutý → odkaz neexistuje
	if _, err := a.Terminal(ctx, "x"); !errors.Is(err, ErrTerminalNotFound) {
		t.Fatalf("neplatný token: %v", err)
	}
	s, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{Terminal: true, AutoBreak: true})
	if err != nil || !s.Terminal || len(s.Path) != len("/terminal/")+43 {
		t.Fatalf("nastavenie: %+v %v", s, err)
	}
	token := s.Path[len("/terminal/"):]
	for name, pin := range map[string]string{"krátky": "123", "písmená": "12a4", "dlhý": "123456789"} {
		if _, err := a.SetAttendancePIN(ctx, cid, jana.ID, pin); err == nil {
			t.Errorf("PIN %s prešiel", name)
		}
	}
	if s, err = a.SetAttendancePIN(ctx, cid, jana.ID, "4821"); err != nil || !s.HasPIN[jana.ID] {
		t.Fatalf("PIN: %+v %v", s, err)
	}

	tv, err := a.Terminal(ctx, token)
	if err != nil || len(tv.Employees) != 1 || tv.Employees[0].ID != jana.ID || tv.Employees[0].State != attendance.Away ||
		!tv.Employees[0].HasPIN || tv.Company != c.Name {
		t.Fatalf("terminál (bez zamestnanca po skončení %d): %+v %v", peter.ID, tv, err)
	}

	steps := []struct {
		name        string
		day, h, min int
		pin         string
		kind        attendance.Kind
		err         error
		invalid     bool
		state       attendance.State
		minutes     int
	}{
		{name: "nesprávny PIN", day: 1, h: 7, min: 58, pin: "0000", kind: attendance.In, err: ErrTerminalPIN},
		{name: "odchod bez príchodu", day: 1, h: 7, min: 58, pin: "4821", kind: attendance.Out, invalid: true},
		{name: "príchod", day: 1, h: 7, min: 58, pin: "4821", kind: attendance.In, state: attendance.Working},
		{name: "druhý príchod", day: 1, h: 8, min: 0, pin: "4821", kind: attendance.In, invalid: true},
		{name: "prestávka", day: 1, h: 12, min: 0, pin: "4821", kind: attendance.BreakStart, state: attendance.OnBreak},
		{name: "koniec prestávky", day: 1, h: 12, min: 20, pin: "4821", kind: attendance.BreakEnd, state: attendance.Working},
		// 7:58 – 16:28 = 510 min − 20 zaznamenaných − 10 doplnených do 30
		{name: "odchod", day: 1, h: 16, min: 28, pin: "4821", kind: attendance.Out, state: attendance.Away, minutes: 480},
		{name: "príchod na druhý deň", day: 2, h: 8, min: 0, pin: "4821", kind: attendance.In, state: attendance.Working},
	}
	for _, st := range steps {
		at(st.day, st.h, st.min)
		r, err := a.TerminalPunch(ctx, token, jana.ID, st.pin, st.kind)
		switch {
		case st.err != nil:
			if !errors.Is(err, st.err) {
				t.Errorf("%s: %v", st.name, err)
			}
		case st.invalid:
			if err == nil {
				t.Errorf("%s: prešlo", st.name)
			}
		case err != nil:
			t.Fatalf("%s: %v", st.name, err)
		case r.State != st.state || r.Minutes != st.minutes || r.Name != "Stála Jana" || len(r.View.Employees) != 1:
			t.Errorf("%s: %+v", st.name, r)
		}
	}

	// 2. 12. zabudla odísť; 4. 12. to účtovníčka opraví ručne
	at(4, 9, 0)
	v, err := a.Attendance(ctx, cid, 2026, 12)
	if err != nil || len(v.Rows) != 1 {
		t.Fatal(v, err)
	}
	row := v.Rows[0]
	if row.Minutes != 480 || row.WorkedDays != 1 || row.Problems != 1 || row.State != attendance.Away || len(row.Days) != 2 ||
		row.FundMinutes == 0 {
		t.Errorf("pred opravou: %+v", row)
	}
	v, err = a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: jana.ID, At: "2026-12-02T16:30", Kind: attendance.Out, Note: " zabudla "})
	if err != nil {
		t.Fatal(err)
	}
	row = v.Rows[0]
	if row.Minutes != 960 || row.WorkedDays != 2 || row.Problems != 0 {
		t.Errorf("po oprave: %+v", row)
	}
	var fix attendance.Event
	for _, e := range row.Days[1].Events {
		if e.Kind == attendance.Out {
			fix = e
		}
	}
	if !fix.Manual || fix.Note != "zabudla" || fix.ID == 0 {
		t.Errorf("ručná udalosť: %+v", fix)
	}
	// úprava času a presun do iného mesiaca nie je možný bez platného času
	fix.At = "2026-12-02T15:30"
	if v, err = a.SaveAttendanceEvent(ctx, cid, 2026, 12, fix); err != nil || v.Rows[0].Minutes != 900 {
		t.Errorf("úprava: %v %+v", err, v.Rows)
	}
	for name, e := range map[string]attendance.Event{
		"zlý čas":           {EmployeeID: jana.ID, At: "2026-12-02", Kind: attendance.Out},
		"budúcnosť":         {EmployeeID: jana.ID, At: "2027-03-01T08:00", Kind: attendance.In},
		"zlý druh":          {EmployeeID: jana.ID, At: "2026-12-03T08:00", Kind: "x"},
		"cudzí zamestnanec": {EmployeeID: 999, At: "2026-12-03T08:00", Kind: attendance.In},
	} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, e); err == nil {
			t.Errorf("%s prešlo", name)
		}
	}
	id := v.Rows[0].Days[1].Events[len(v.Rows[0].Days[1].Events)-1].ID
	if v, err = a.DeleteAttendanceEvent(ctx, cid, 2026, 12, id); err != nil || v.Rows[0].Minutes != 480 {
		t.Errorf("zmazanie: %v", err)
	}
	if _, err = a.DeleteAttendanceEvent(ctx, cid, 2026, 12, 999); err == nil {
		t.Error("zmazanie neexistujúcej udalosti prešlo")
	}

	// zámok po 5 nesprávnych PIN-och
	for i := 0; i < 5; i++ {
		if _, err := a.TerminalPunch(ctx, token, jana.ID, "1111", attendance.In); !errors.Is(err, ErrTerminalPIN) {
			t.Fatalf("pokus %d: %v", i, err)
		}
	}
	if _, err := a.TerminalPunch(ctx, token, jana.ID, "4821", attendance.In); !errors.Is(err, ErrTerminalLocked) {
		t.Errorf("zámok: %v", err)
	}
	at(4, 9, 6)
	if _, err := a.TerminalPunch(ctx, token, jana.ID, "4821", attendance.In); err != nil {
		t.Errorf("po 5 minútach: %v", err)
	}

	// nový odkaz zneplatní starý, vypnutie terminálu tiež
	s, err = a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{Terminal: true, NewLink: true})
	if err != nil || s.Path == "/terminal/"+token || !s.HasPIN[jana.ID] {
		t.Fatalf("nový odkaz: %+v %v", s, err)
	}
	if _, err := a.Terminal(ctx, token); !errors.Is(err, ErrTerminalNotFound) {
		t.Errorf("starý odkaz platí: %v", err)
	}
	fresh := s.Path[len("/terminal/"):]
	if _, err := a.Terminal(ctx, fresh); err != nil {
		t.Errorf("nový odkaz: %v", err)
	}
	if s, err = a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{}); err != nil || s.Terminal || s.Path != "" {
		t.Errorf("vypnutie: %+v %v", s, err)
	}
	if _, err := a.Terminal(ctx, fresh); !errors.Is(err, ErrTerminalNotFound) {
		t.Errorf("vypnutý terminál odpovedá: %v", err)
	}
	// zrušený PIN
	if s, err = a.SetAttendancePIN(ctx, cid, jana.ID, ""); err != nil || s.HasPIN[jana.ID] {
		t.Errorf("zrušenie PIN-u: %+v %v", s, err)
	}
}
