package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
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

// Hodiny z dochádzky vo mzdách: prevzatie zamestnancom s hodinovou mzdou.
func TestPayrollHoursFromAttendance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 11, 30, 20, 0, 0, 0, time.Local) }
	hourly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Tomáš", LastName: "Hodinový", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("8"), Hours: m.MustParse("40")})
	monthly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Jana", LastName: "Mesačná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1600"), Hours: m.MustParse("40")})
	bad, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivan", LastName: "Zábudlivý", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7"), Hours: m.MustParse("10")})
	if _, err := a.PayrollHoursFromAttendance(ctx, cid, 2026, 11); err == nil {
		t.Fatal("bez dochádzky prešlo")
	}
	punch := func(emp int64, at string, k attendance.Kind) {
		t.Helper()
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 11, attendance.Event{EmployeeID: emp, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	// 2 zmeny: 8:00 – 16:10 (490 min) a 8:00 – 12:25 (265 min) = 755 min = 12,58 h
	punch(hourly.ID, "2026-11-02T08:00", attendance.In)
	punch(hourly.ID, "2026-11-02T16:10", attendance.Out)
	punch(hourly.ID, "2026-11-03T08:00", attendance.In)
	punch(hourly.ID, "2026-11-03T12:25", attendance.Out)
	punch(monthly.ID, "2026-11-02T08:00", attendance.In)
	punch(monthly.ID, "2026-11-02T16:00", attendance.Out)
	punch(bad.ID, "2026-11-02T08:00", attendance.In) // chýba odchod
	if _, err := a.SavePayroll(ctx, cid, 2026, 11, []payroll.Input{{EmployeeID: monthly.ID, Extra: m.MustParse("50")}}); err != nil {
		t.Fatal(err)
	}

	v, err := a.Payroll(ctx, cid, 2026, 11)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int64]PayrollAttendance{
		hourly.ID:  {Hours: m.MustParse("12.58")},
		monthly.ID: {Hours: m.MustParse("8")},
		bad.ID:     {Problems: 1},
	} {
		if got := v.Attendance[id]; !got.Hours.Equal(want.Hours) || got.Problems != want.Problems || got.Open != want.Open {
			t.Errorf("dochádzka %d: %+v", id, got)
		}
	}
	v, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Skipped) != 1 || !strings.Contains(v.Skipped[0], "Zábudlivý") {
		t.Errorf("vynechaní: %v", v.Skipped)
	}
	for _, r := range v.Rows {
		switch r.Employee.ID {
		case hourly.ID: // 12,58 h × 8 €
			if !r.Input.Hours.Equal(m.MustParse("12.58")) || !r.Result.BaseWage.Equal(m.MustParse("100.64")) {
				t.Errorf("hodinový: %s h, %s €", r.Input.Hours, r.Result.BaseWage)
			}
		case monthly.ID: // mesačná mzda sa nemení, ostatné vstupy ostávajú
			if !r.Input.Hours.IsZero() || !r.Input.Extra.Equal(m.MustParse("50")) || !r.Result.BaseWage.Equal(m.MustParse("1600")) {
				t.Errorf("mesačná: %+v", r.Input)
			}
		case bad.ID:
			if !r.Input.Hours.IsZero() {
				t.Errorf("zamestnanec s chybou dostal hodiny: %s", r.Input.Hours)
			}
		}
	}
	// uzavretý mesiac: dochádzka sa neukazuje a hodiny sa nedajú prevziať
	if v, err = a.ClosePayroll(ctx, cid, 2026, 11); err != nil || len(v.Attendance) != 0 {
		t.Errorf("uzavretie: %v %v", err, v.Attendance)
	}
	if _, err := a.PayrollHoursFromAttendance(ctx, cid, 2026, 11); err == nil {
		t.Error("uzavretý mesiac prešiel")
	}
	for min, want := range map[int]string{0: "0.00", 30: "0.50", 755: "12.58", 480: "8.00", 100: "1.67"} {
		if got := attendanceHours(min).String(); got != want {
			t.Errorf("%d min: %s, chcem %s", min, got, want)
		}
	}
}

func TestAttendanceExtraMinutes(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Nora", LastName: "Nočná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("300"), Hours: m.MustParse("1")})
	// 25. 12. (sviatok, piatok) 20:00 – 26. 12. (sviatok, sobota) 4:00
	for at, k := range map[string]attendance.Kind{"2026-12-25T20:00": attendance.In, "2026-12-26T04:00": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	v, err := a.Attendance(ctx, cid, 2026, 12)
	if err != nil || len(v.Rows) != 1 {
		t.Fatal(v, err)
	}
	r := v.Rows[0]
	if r.Minutes != 480 || r.NightMinutes != 360 || r.SaturdayMinutes != 240 || r.SundayMinutes != 0 || r.HolidayMinutes != 480 {
		t.Errorf("minúty %d noc %d so %d ne %d sviatok %d", r.Minutes, r.NightMinutes, r.SaturdayMinutes, r.SundayMinutes, r.HolidayMinutes)
	}
	if r.FundMinutes == 0 || r.FundMinutes >= 480 || r.OverMinutes != 480-r.FundMinutes {
		t.Errorf("fond %d, nad fond %d", r.FundMinutes, r.OverMinutes)
	}
	if d := r.Days[0]; d.Date != "2026-12-25" || d.Night != 360 || d.Holiday != 480 {
		t.Errorf("deň %+v", d)
	}
}

func TestAttendanceWorkTime(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Oto", LastName: "Skorý", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	p := func(s string) *string { return &s }
	bad := []struct {
		name  string
		in    AttendanceSettingsInput
		field string
	}{
		{"zlý formát", AttendanceSettingsInput{WorkFrom: p("7"), WorkTo: p("15:30")}, "workFrom"},
		{"zlý koniec", AttendanceSettingsInput{WorkFrom: p("07:00"), WorkTo: p("25:00")}, "workTo"},
		{"iba začiatok", AttendanceSettingsInput{WorkFrom: p("07:00")}, "workTo"},
		{"iba koniec", AttendanceSettingsInput{WorkTo: p("15:30")}, "workFrom"},
		{"rovnaké", AttendanceSettingsInput{WorkFrom: p("07:00"), WorkTo: p("07:00")}, "workTo"},
		{"zlá prestávka", AttendanceSettingsInput{BreakAt: p("poludnie")}, "breakAt"},
	}
	for _, tt := range bad {
		_, err := a.SaveAttendanceSettings(ctx, cid, tt.in)
		var ve *invoice.ValidationError
		if !errors.As(err, &ve) || ve.Fields[0].Field != tt.field {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
	s, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{AutoBreak: true, WorkFrom: p(" 07:00 "), WorkTo: p("15:30"), BreakAt: p("11:30")})
	if err != nil || s.WorkFrom != "07:00" || s.WorkTo != "15:30" || s.BreakAt != "11:30" {
		t.Fatal(s, err)
	}
	// uloženie bez pracovnej doby ju nemení
	if s, err = a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{AutoBreak: true}); err != nil || s.WorkFrom != "07:00" || s.BreakAt != "11:30" {
		t.Fatal(s, err)
	}
	for at, k := range map[string]attendance.Kind{"2026-12-01T06:40": attendance.In, "2026-12-01T16:10": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	v, err := a.Attendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	if r := v.Rows[0]; r.Minutes != 540 || r.OutsideMinutes != 60 || r.Days[0].Outside != 60 {
		t.Errorf("minúty %d mimo doby %d", r.Minutes, r.OutsideMinutes)
	}
	// zrušenie pracovnej doby
	if s, err = a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{AutoBreak: true, WorkFrom: p(""), WorkTo: p(""), BreakAt: p("")}); err != nil || s.WorkFrom != "" || s.BreakAt != "" {
		t.Fatal(s, err)
	}
	if v, _ = a.Attendance(ctx, cid, 2026, 12); v.Rows[0].OutsideMinutes != 0 {
		t.Errorf("po zrušení mimo doby %d", v.Rows[0].OutsideMinutes)
	}
}

func TestAttendanceEmployeeWorkTime(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	day, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Dana", LastName: "Denná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	eve, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Peter", LastName: "Popoludňajší", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7"), Hours: m.MustParse("20")})
	p := func(s string) *string { return &s }
	if _, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{AutoBreak: true, WorkFrom: p("07:00"), WorkTo: p("15:30"), BreakAt: p("11:30")}); err != nil {
		t.Fatal(err)
	}
	for _, e := range []attendance.Event{
		{EmployeeID: day.ID, At: "2026-12-01T07:00", Kind: attendance.In}, {EmployeeID: day.ID, At: "2026-12-01T16:00", Kind: attendance.Out},
		{EmployeeID: eve.ID, At: "2026-12-01T13:00", Kind: attendance.In}, {EmployeeID: eve.ID, At: "2026-12-01T20:30", Kind: attendance.Out},
	} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, e); err != nil {
			t.Fatal(err)
		}
	}
	outside := func() map[int64]int {
		t.Helper()
		v, err := a.Attendance(ctx, cid, 2026, 12)
		if err != nil {
			t.Fatal(err)
		}
		out := map[int64]int{}
		for _, r := range v.Rows {
			out[r.Employee.ID] = r.OutsideMinutes
		}
		return out
	}
	// firemná doba 7:00 – 15:30: popoludňajší má mimo doby 15:30 – 20:30
	// (automatická prestávka je od polovice zmeny 16:45 – 17:15, teda mimo doby)
	if o := outside(); o[day.ID] != 30 || o[eve.ID] != 270 {
		t.Errorf("firemná doba: %v", o)
	}
	steps := []struct {
		name  string
		w     WorkTime
		field string
		day   int
		eve   int
	}{
		{name: "neúplná doba", w: WorkTime{From: "13:00"}, field: "workTo"},
		{name: "zlý čas prestávky", w: WorkTime{From: "13:00", To: "20:00", BreakAt: "5"}, field: "breakAt"},
		// 13:00 – 20:00, prestávka 17:00: mimo doby iba 20:00 – 20:30
		{name: "vlastná doba", w: WorkTime{From: " 13:00 ", To: "20:00", BreakAt: "17:00"}, day: 30, eve: 30},
		// iba vlastný čas prestávky, doba firemná: prestávka 19:00 – 19:30 je mimo doby
		{name: "iba prestávka", w: WorkTime{BreakAt: "19:00"}, day: 30, eve: 270},
		{name: "zrušenie", w: WorkTime{}, day: 30, eve: 270},
	}
	for _, st := range steps {
		s, err := a.SetAttendanceWorkTime(ctx, cid, eve.ID, st.w)
		if st.field != "" {
			var ve *invoice.ValidationError
			if !errors.As(err, &ve) || ve.Fields[0].Field != st.field {
				t.Errorf("%s: %v", st.name, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", st.name, err)
		}
		if _, has := s.Work[eve.ID]; has == st.w.empty() {
			t.Errorf("%s: nastavenie %+v", st.name, s.Work)
		}
		if o := outside(); o[day.ID] != st.day || o[eve.ID] != st.eve {
			t.Errorf("%s: mimo doby %v", st.name, o)
		}
	}
	if s, _ := a.SetAttendanceWorkTime(ctx, cid, eve.ID, WorkTime{From: "13:00", To: "20:00"}); s.Work[eve.ID].From != "13:00" {
		t.Errorf("vlastná doba bez prestávky: %+v", s.Work)
	}
	if _, err := a.SetAttendanceWorkTime(ctx, cid, 999, WorkTime{}); err == nil {
		t.Error("neexistujúci zamestnanec prešiel")
	}
}

func TestAttendanceAbsences(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	full, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Eva", LastName: "Celá", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	part, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivo", LastName: "Polovičný", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("600"), Hours: m.MustParse("20")})
	hourly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Hana", LastName: "Hodinová", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7")})
	gone, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ján", LastName: "Bývalý", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", End: "2026-06-30", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})

	bad := []struct {
		name  string
		ab    attendance.Absence
		field string
	}{
		{"bez dňa", attendance.Absence{EmployeeID: full.ID, Kind: attendance.Doctor}, "date"},
		{"neexistujúci deň", attendance.Absence{EmployeeID: full.ID, Date: "2026-12-32", Kind: attendance.Doctor}, "date"},
		{"iný mesiac", attendance.Absence{EmployeeID: full.ID, Date: "2026-11-30", Kind: attendance.Doctor}, "date"},
		{"neznámy dôvod", attendance.Absence{EmployeeID: full.ID, Date: "2026-12-01", Kind: "holiday"}, "kind"},
		{"záporná dĺžka", attendance.Absence{EmployeeID: full.ID, Date: "2026-12-01", Kind: attendance.Doctor, Minutes: -5}, "minutes"},
		{"dlhšia ako deň", attendance.Absence{EmployeeID: full.ID, Date: "2026-12-01", Kind: attendance.Doctor, Minutes: 1441}, "minutes"},
		{"neexistujúci zamestnanec", attendance.Absence{EmployeeID: 999, Date: "2026-12-01", Kind: attendance.Doctor}, "employeeId"},
		{"po skončení pomeru", attendance.Absence{EmployeeID: gone.ID, Date: "2026-12-01", Kind: attendance.Doctor}, "employeeId"},
		{"dlhá poznámka", attendance.Absence{EmployeeID: full.ID, Date: "2026-12-01", Kind: attendance.Doctor, Note: strings.Repeat("x", 201)}, "note"},
	}
	for _, tt := range bad {
		_, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, tt.ab)
		var ve *invoice.ValidationError
		if !errors.As(err, &ve) || ve.Fields[0].Field != tt.field {
			t.Errorf("%s: %v", tt.name, err)
		}
	}

	save := func(ab attendance.Absence) AttendanceView {
		t.Helper()
		v, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, ab)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	rowOf := func(v AttendanceView, id int64) AttendanceRow {
		t.Helper()
		for _, r := range v.Rows {
			if r.Employee.ID == id {
				return r
			}
		}
		t.Fatalf("zamestnanec %d chýba", id)
		return AttendanceRow{}
	}
	// 1. 12. odpracované 6:00 a lekár 2:00; 2. 12. služobná cesta celý deň; 3. 12. neospravedlnená celý deň
	for at, k := range map[string]attendance.Kind{"2026-12-01T08:00": attendance.In, "2026-12-01T14:00": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: full.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	save(attendance.Absence{EmployeeID: full.ID, Date: "2026-12-01", Kind: attendance.Doctor, Minutes: 120, Note: " kontrola "})
	save(attendance.Absence{EmployeeID: full.ID, Date: "2026-12-02", Kind: attendance.Trip})
	save(attendance.Absence{EmployeeID: full.ID, Date: "2026-12-03", Kind: attendance.Unexcused})
	save(attendance.Absence{EmployeeID: part.ID, Date: "2026-12-02", Kind: attendance.Leave})
	v := save(attendance.Absence{EmployeeID: hourly.ID, Date: "2026-12-02", Kind: attendance.Sick})

	r := rowOf(v, full.ID)
	if r.Minutes != 360 || r.WorkedDays != 1 || r.AbsenceMinutes != 600 || r.UnexcusedMinutes != 480 || len(r.Days) != 3 {
		t.Errorf("celý úväzok: odpracované %d, dni %d, neprítomnosť %d, neospravedlnená %d, dní %d",
			r.Minutes, r.WorkedDays, r.AbsenceMinutes, r.UnexcusedMinutes, len(r.Days))
	}
	if r.AbsenceByKind["doctor"] != 120 || r.AbsenceByKind["trip"] != 480 || r.AbsenceByKind["unexcused"] != 480 {
		t.Errorf("podľa dôvodu: %v", r.AbsenceByKind)
	}
	d := r.Days[0]
	if d.Date != "2026-12-01" || d.Minutes != 360 || d.AbsenceMinutes != 120 || len(d.Absences) != 1 || d.Absences[0].Note != "kontrola" || d.Absences[0].Length != 120 {
		t.Errorf("deň s prácou aj lekárom: %+v", d)
	}
	if d := r.Days[1]; d.Date != "2026-12-02" || d.Minutes != 0 || d.AbsenceMinutes != 480 || d.Events == nil || d.Problems == nil {
		t.Errorf("deň iba s neprítomnosťou: %+v", d)
	}
	if got := rowOf(v, part.ID).AbsenceMinutes; got != 240 {
		t.Errorf("polovičný úväzok, celý deň = %d min, chcem 240", got)
	}
	if got := rowOf(v, hourly.ID).AbsenceMinutes; got != 480 {
		t.Errorf("bez pracovného času, celý deň = %d min, chcem 480", got)
	}

	// do miezd: služobná cesta sa ráta ako odpracovaný čas, PN ako hodiny a obdobia
	pv, err := a.Payroll(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	if got := pv.Attendance[hourly.ID]; !got.Hours.IsZero() || !got.SickHours.Equal(m.MustParse("8")) {
		t.Errorf("zamestnanec iba s PN: hodiny %s, PN %s", got.Hours, got.SickHours)
	}
	if got := pv.Attendance[full.ID]; !got.Hours.Equal(m.MustParse("14")) || !got.TripHours.Equal(m.MustParse("8")) || !got.PaidHours.Equal(m.MustParse("2")) {
		t.Errorf("hodiny pre mzdy %s (cesta %s, lekár %s), chcem 14, 8 a 2", got.Hours, got.TripHours, got.PaidHours)
	}
	if got := pv.Attendance[part.ID]; !got.LeaveHours.Equal(m.MustParse("4")) {
		t.Errorf("dovolenka pre mzdy %s, chcem 4", got.LeaveHours)
	}

	// úprava a zmazanie
	ab := r.Days[1].Absences[0]
	ab.Kind, ab.Minutes = attendance.Doctor, 60
	if r = rowOf(save(ab), full.ID); r.AbsenceMinutes != 180 || r.AbsenceByKind["trip"] != 0 || r.AbsenceByKind["doctor"] != 180 {
		t.Errorf("po úprave: %d %v", r.AbsenceMinutes, r.AbsenceByKind)
	}
	ab.EmployeeID = part.ID
	if _, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, ab); err == nil {
		t.Error("neprítomnosť sa dala presunúť inému zamestnancovi")
	}
	if _, err := a.DeleteAttendanceAbsence(ctx, cid, 2026, 12, 9999); err == nil {
		t.Error("zmazanie neexistujúcej prešlo")
	}
	v, err = a.DeleteAttendanceAbsence(ctx, cid, 2026, 12, ab.ID)
	if err != nil {
		t.Fatal(err)
	}
	if r = rowOf(v, full.ID); r.AbsenceMinutes != 120 || len(r.Days) != 2 {
		t.Errorf("po zmazaní: %d min, %d dní", r.AbsenceMinutes, len(r.Days))
	}
}

func TestAttendanceAbsenceFund(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	// týždenne 1 hodina = 12 minút denne; fond decembra je niekoľko hodín
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ota", LastName: "Krátky", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("300"), Hours: m.MustParse("1")})
	v, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp.ID, Date: "2026-12-01", Kind: attendance.Trip, Minutes: 600})
	if err != nil {
		t.Fatal(err)
	}
	if r := v.Rows[0]; r.FundMinutes == 0 || r.OverMinutes != 600-r.FundMinutes {
		t.Errorf("ospravedlnená sa ráta k fondu: fond %d, nad fond %d", r.FundMinutes, r.OverMinutes)
	}
	v, err = a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp.ID, Date: "2026-12-02", Kind: attendance.Unexcused, Minutes: 600})
	if err != nil {
		t.Fatal(err)
	}
	if r := v.Rows[0]; r.OverMinutes != 600-r.FundMinutes || r.UnexcusedMinutes != 600 {
		t.Errorf("neospravedlnená sa k fondu neráta: nad fond %d, neospravedlnená %d", r.OverMinutes, r.UnexcusedMinutes)
	}
}

func TestAttendanceCard(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	now := time.Date(2026, 12, 1, 7, 55, 0, 0, time.Local)
	a.Now = func() time.Time { return now }
	jana, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Jana", LastName: "Čipová", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	ivan, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivan", LastName: "Kartový", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	gone, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ján", LastName: "Bývalý", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", End: "2026-06-30", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	st, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{Terminal: true})
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(st.Path, "/terminal/")

	bad := []struct {
		name string
		emp  int64
		code string
	}{
		{"krátky kód", jana.ID, "12345"},
		{"dlhý kód", jana.ID, strings.Repeat("9", 65)},
		{"medzera v kóde", jana.ID, "0012 345678"},
		{"neexistujúci zamestnanec", 999, "0012345678"},
	}
	for _, tt := range bad {
		if _, err := a.SetAttendanceCard(ctx, cid, tt.emp, tt.code); err == nil {
			t.Errorf("%s: prešlo", tt.name)
		}
	}
	if st, err = a.SetAttendanceCard(ctx, cid, jana.ID, " 0012345678 "); err != nil || !st.HasCard[jana.ID] || st.HasCard[ivan.ID] {
		t.Fatal(st, err)
	}
	if _, err := a.SetAttendanceCard(ctx, cid, ivan.ID, "0012345678"); err == nil {
		t.Error("ten istý čip dostali dvaja zamestnanci")
	}
	if _, err := a.SetAttendanceCard(ctx, cid, jana.ID, "0012345678"); err != nil {
		t.Errorf("opätovné priradenie toho istého čipu: %v", err)
	}
	if _, err := a.SetAttendanceCard(ctx, cid, ivan.ID, "AB-77-C3"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SetAttendanceCard(ctx, cid, gone.ID, "0099887766"); err != nil {
		t.Fatal(err)
	}
	// kód sa neukladá čitateľne
	raw, _ := a.Store.GetSetting(ctx, attendanceCfgKey(cid))
	if strings.Contains(raw, "0012345678") || strings.Contains(raw, "AB-77-C3") {
		t.Error("kód čipu je v nastavení čitateľný")
	}

	v, err := a.Terminal(ctx, token)
	if err != nil || len(v.Employees) != 2 || !v.Employees[0].HasCard || v.Employees[0].HasPIN {
		t.Fatalf("terminál: %+v %v", v, err)
	}
	who, err := a.TerminalCard(ctx, token, "0012345678")
	if err != nil || who.ID != jana.ID || who.State != attendance.Away {
		t.Fatalf("priloženie čipu: %+v %v", who, err)
	}
	fails := []struct {
		name string
		code string
		want error
	}{
		{"neznámy čip", "0000000000", ErrTerminalCard},
		{"prázdny kód", "", ErrTerminalCard},
	}
	for _, tt := range fails {
		if _, err := a.TerminalCard(ctx, token, tt.code); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
	if _, err := a.TerminalCard(ctx, token, "0099887766"); err == nil || errors.Is(err, ErrTerminalCard) {
		t.Errorf("čip bývalého zamestnanca: %v", err)
	}
	if _, err := a.TerminalCard(ctx, "x", "0012345678"); !errors.Is(err, ErrTerminalNotFound) {
		t.Errorf("neplatný odkaz: %v", err)
	}

	steps := []struct {
		name    string
		code    string
		kind    attendance.Kind
		at      time.Time
		invalid bool
		state   attendance.State
		minutes int
	}{
		{name: "odchod bez príchodu", code: "0012345678", kind: attendance.Out, at: now, invalid: true},
		{name: "príchod", code: "0012345678", kind: attendance.In, at: now, state: attendance.Working},
		{name: "druhý príchod", code: "0012345678", kind: attendance.In, at: now.Add(time.Minute), invalid: true},
		{name: "príchod druhého", code: "AB-77-C3", kind: attendance.In, at: now.Add(2 * time.Minute), state: attendance.Working},
		{name: "odchod", code: "0012345678", kind: attendance.Out, at: now.Add(5 * time.Hour), state: attendance.Away, minutes: 300},
	}
	for _, st := range steps {
		now = st.at
		r, err := a.TerminalPunchCard(ctx, token, st.code, st.kind)
		switch {
		case st.invalid:
			if err == nil {
				t.Errorf("%s: prešlo", st.name)
			}
		case err != nil:
			t.Fatalf("%s: %v", st.name, err)
		case r.State != st.state || r.Minutes != st.minutes || r.Kind != st.kind:
			t.Errorf("%s: %+v", st.name, r)
		}
	}
	if _, err := a.TerminalPunchCard(ctx, token, "0000000000", attendance.In); !errors.Is(err, ErrTerminalCard) {
		t.Errorf("zápis neznámym čipom: %v", err)
	}
	// udalosť z čipu nie je ručná
	av, _ := a.Attendance(ctx, cid, 2026, 12)
	for _, r := range av.Rows {
		for _, d := range r.Days {
			for _, e := range d.Events {
				if e.Manual {
					t.Errorf("udalosť z čipu je označená ako ručná: %+v", e)
				}
			}
		}
	}

	// zrušenie čipu
	if st, err = a.SetAttendanceCard(ctx, cid, jana.ID, ""); err != nil || st.HasCard[jana.ID] {
		t.Fatal(st, err)
	}
	if _, err := a.TerminalCard(ctx, token, "0012345678"); !errors.Is(err, ErrTerminalCard) {
		t.Errorf("zrušený čip: %v", err)
	}

	// priveľa neznámych čipov zamkne priloženie čipu na 5 minút
	for i := 0; i < cardMaxFails; i++ {
		a.TerminalCard(ctx, token, fmt.Sprintf("zly-cip-%02d", i))
	}
	if _, err := a.TerminalCard(ctx, token, "AB-77-C3"); !errors.Is(err, ErrTerminalLocked) {
		t.Errorf("po %d neznámych čipoch: %v", cardMaxFails, err)
	}
	now = now.Add(pinWindow + time.Minute)
	if _, err := a.TerminalCard(ctx, token, "AB-77-C3"); err != nil {
		t.Errorf("po uplynutí zámku: %v", err)
	}
}

func TestPayrollSurchargesFromAttendance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	// mesačná mzda 1 740 € pri 40 h týždenne: pravdepodobný priemerný zárobok 1 740 / (40 × 52 / 12) = 10,0385 €/h
	monthly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Nora", LastName: "Nočná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1740"), Hours: m.MustParse("40")})
	student, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Samo", LastName: "Študent", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7"), Hours: m.MustParse("10")})
	day, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Dana", LastName: "Denná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	punch := func(emp int64, in, out string) {
		t.Helper()
		for at, k := range map[string]attendance.Kind{in: attendance.In, out: attendance.Out} {
			if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp, At: at, Kind: k}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Nora: 25. 12. (sviatok, piatok) 20:00 – 26. 12. (sviatok, sobota) 4:00
	//   noc 6 h, sobota 4 h, sviatok 8 h
	punch(monthly.ID, "2026-12-25T20:00", "2026-12-26T04:00")
	// Samo: nedeľa 6. 12. 10:00 – 14:00 a sviatok 24. 12. 9:00 – 12:00
	punch(student.ID, "2026-12-06T10:00", "2026-12-06T14:00")
	punch(student.ID, "2026-12-24T09:00", "2026-12-24T12:00")
	// Dana: bežný pracovný deň, žiadne zvýhodnenie
	punch(day.ID, "2026-12-01T08:00", "2026-12-01T16:00")

	v, err := a.Payroll(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]payroll.Surcharge{
		// noc 6 × 5,259 × 40 % = 12,6216 → 12,63 (nahor); sobota 4 × 5,259 × 50 % = 10,52; sviatok 8 × 10,0385 = 80,31
		monthly.ID: {Night: m.MustParse("12.63"), Saturday: m.MustParse("10.52"), Holiday: m.MustParse("80.31"), Total: m.MustParse("103.46")},
		// nedeľa 4 × 5,259 = 21,04; sviatok pri dohode 3 × 5,259 = 15,78
		student.ID: {Sunday: m.MustParse("21.04"), Holiday: m.MustParse("15.78"), Total: m.MustParse("36.82")},
		day.ID:     {},
	}
	for id, w := range want {
		got := v.Attendance[id].Surcharge
		if !got.Night.Equal(w.Night) || !got.Saturday.Equal(w.Saturday) || !got.Sunday.Equal(w.Sunday) || !got.Holiday.Equal(w.Holiday) || !got.Total.Equal(w.Total) {
			t.Errorf("zamestnanec %d: %+v, chcem %+v", id, got, w)
		}
	}
	if h := v.Attendance[monthly.ID].Extra; !h.Night.Equal(m.MustParse("6")) || !h.Holiday.Equal(m.MustParse("8")) {
		t.Errorf("hodiny: %+v", h)
	}
	gross := func(v PayrollView, id int64) m.Dec {
		t.Helper()
		for _, r := range v.Rows {
			if r.Employee.ID == id {
				return r.Result.Gross
			}
		}
		t.Fatalf("zamestnanec %d chýba", id)
		return m.Zero
	}
	if g := gross(v, monthly.ID); !g.Equal(m.MustParse("1740")) {
		t.Fatalf("pred prevzatím hrubá %s", g)
	}

	v, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	if g := gross(v, monthly.ID); !g.Equal(m.MustParse("1843.46")) {
		t.Errorf("hrubá mzda so zvýhodneniami %s, chcem 1843.46", g)
	}
	// študent: 7 h × 7 € + 36,82
	if g := gross(v, student.ID); !g.Equal(m.MustParse("85.82")) {
		t.Errorf("hrubá odmena študenta %s, chcem 85.82", g)
	}
	if g := gross(v, day.ID); !g.Equal(m.MustParse("1200")) {
		t.Errorf("bez zvýhodnení sa mzda nemení: %s", g)
	}
	for _, r := range v.Rows {
		if r.Employee.ID == monthly.ID && (!r.Input.Surcharges.Equal(m.MustParse("103.46")) || !r.Result.Surcharges.Equal(m.MustParse("103.46")) || !r.Input.Hours.IsZero()) {
			t.Errorf("vstup: zvýhodnenia %s, hodiny %s", r.Input.Surcharges, r.Input.Hours)
		}
	}

	// ručne zadaná suma platí, kým sa znova neprevezme
	in := []payroll.Input{{EmployeeID: monthly.ID, Surcharges: m.MustParse("150")}, {EmployeeID: student.ID, Hours: m.MustParse("7"), Surcharges: m.MustParse("36.82")}}
	if v, err = a.SavePayroll(ctx, cid, 2026, 12, in); err != nil || !gross(v, monthly.ID).Equal(m.MustParse("1890")) {
		t.Fatalf("ručná suma: %v", err)
	}
	if _, err = a.SavePayroll(ctx, cid, 2026, 12, []payroll.Input{{EmployeeID: monthly.ID, Surcharges: m.MustParse("-1")}}); err == nil {
		t.Error("záporné zvýhodnenia prešli")
	}

	// po zmazaní nočnej zmeny sa prevzaté zvýhodnenia vynulujú
	av, _ := a.Attendance(ctx, cid, 2026, 12)
	for _, r := range av.Rows {
		if r.Employee.ID != monthly.ID {
			continue
		}
		for _, d := range r.Days {
			for _, e := range d.Events {
				if _, err := a.DeleteAttendanceEvent(ctx, cid, 2026, 12, e.ID); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	punch(monthly.ID, "2026-12-02T08:00", "2026-12-02T16:00")
	if v, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 12); err != nil || !gross(v, monthly.ID).Equal(m.MustParse("1740")) {
		t.Errorf("po zmazaní nočnej: %v, hrubá %s", err, gross(v, monthly.ID))
	}
}

func TestPayrollLeaveFromAttendance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	monthly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Eva", LastName: "Mesačná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1740"), Hours: m.MustParse("40")})
	hourly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Hana", LastName: "Hodinová", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("8"), Hours: m.MustParse("40")})
	manual, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivo", LastName: "Ručný", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	absent := func(emp int64, date string, k attendance.AbsenceKind, min int) {
		t.Helper()
		if _, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp, Date: date, Kind: k, Minutes: min}); err != nil {
			t.Fatal(err)
		}
	}
	punch := func(emp int64, in, out string) {
		t.Helper()
		for at, k := range map[string]attendance.Kind{in: attendance.In, out: attendance.Out} {
			if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp, At: at, Kind: k}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Eva: dva dni dovolenky (16 h) a pol dňa (4 h)
	absent(monthly.ID, "2026-12-01", attendance.Leave, 0)
	absent(monthly.ID, "2026-12-02", attendance.Leave, 0)
	absent(monthly.ID, "2026-12-03", attendance.Leave, 240)
	// Hana: zmena 8 h, služobná cesta 6 h, dovolenka celý deň
	punch(hourly.ID, "2026-12-01T08:00", "2026-12-01T16:00")
	absent(hourly.ID, "2026-12-02", attendance.Trip, 360)
	absent(hourly.ID, "2026-12-03", attendance.Leave, 0)
	// Ivo: dovolenka zadaná iba vo mzdách, v dochádzke len zmena v sobotu
	punch(manual.ID, "2026-12-05T08:00", "2026-12-05T12:00")
	if _, err := a.SavePayroll(ctx, cid, 2026, 12, []payroll.Input{{EmployeeID: manual.ID, LeaveHours: m.MustParse("8")}}); err != nil {
		t.Fatal(err)
	}

	v, err := a.PayrollHoursFromAttendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64][2]string{ // odpracované hodiny, hodiny dovolenky
		monthly.ID: {"0", "20"},
		hourly.ID:  {"14", "8"},
		manual.ID:  {"0", "8"}, // dochádzka dovolenku nemá — ostáva zadaná vo mzdách
	}
	for _, r := range v.Rows {
		w := want[r.Employee.ID]
		if !r.Input.Hours.Equal(m.MustParse(w[0])) || !r.Input.LeaveHours.Equal(m.MustParse(w[1])) {
			t.Errorf("%s: hodiny %s, dovolenka %s; chcem %s a %s", r.Employee.Name(), r.Input.Hours, r.Input.LeaveHours, w[0], w[1])
		}
		if r.Employee.ID == monthly.ID && r.Result.LeavePay.Sign() <= 0 {
			t.Errorf("náhrada za dovolenku sa nevypočítala: %s", r.Result.LeavePay)
		}
	}

	// iba neprítomnosti, ktoré mzdu nemenia: nie je čo prevziať
	b, c2 := newApp(t, edition.Desktop)
	b.Now = a.Now
	emp, _ := b.SaveEmployee(ctx, c2.ID, payroll.Employee{FirstName: "Oto", LastName: "Voľný", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	if _, err := b.SaveAttendanceAbsence(ctx, c2.ID, 2026, 12, attendance.Absence{EmployeeID: emp.ID, Date: "2026-12-01", Kind: attendance.Unpaid}); err != nil {
		t.Fatal(err)
	}
	if pv, _ := b.Payroll(ctx, c2.ID, 2026, 12); len(pv.Attendance) != 0 {
		t.Errorf("neplatené voľno nie je dochádzka pre mzdy: %+v", pv.Attendance)
	}
	if _, err := b.PayrollHoursFromAttendance(ctx, c2.ID, 2026, 12); err == nil {
		t.Error("prevzatie bez čohokoľvek na prevzatie prešlo")
	}
}

func TestAttendanceShiftsAndPlan(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Rita", LastName: "Striedavá", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	gone, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ján", LastName: "Bývalý", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", End: "2026-06-30", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	p := func(s string) *string { return &s }
	if _, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{AutoBreak: true, WorkFrom: p("07:00"), WorkTo: p("15:30"), BreakAt: p("11:30")}); err != nil {
		t.Fatal(err)
	}
	wt := func(from, to, brk string) WorkTime { return WorkTime{From: from, To: to, BreakAt: brk} }
	bad := []struct {
		name   string
		shifts []Shift
		field  string
	}{
		{"bez názvu", []Shift{{WorkTime: wt("06:00", "14:00", "")}}, "shifts.0.name"},
		{"dlhý názov", []Shift{{Name: strings.Repeat("x", 31), WorkTime: wt("06:00", "14:00", "")}}, "shifts.0.name"},
		{"rovnaký názov", []Shift{{Name: "Ranná", WorkTime: wt("06:00", "14:00", "")}, {Name: " ranná ", WorkTime: wt("07:00", "15:00", "")}}, "shifts.1.name"},
		{"bez času", []Shift{{Name: "Ranná"}}, "shifts.0.workFrom"},
		{"iba začiatok", []Shift{{Name: "Ranná", WorkTime: wt("06:00", "", "")}}, "shifts.0.workTo"},
		{"zlý čas", []Shift{{Name: "Ranná", WorkTime: wt("6", "14:00", "")}}, "shifts.0.workFrom"},
		{"zlá prestávka", []Shift{{Name: "Ranná", WorkTime: wt("06:00", "14:00", "desať")}}, "shifts.0.breakAt"},
	}
	for _, tt := range bad {
		_, err := a.SaveAttendanceShifts(ctx, cid, tt.shifts)
		var ve *invoice.ValidationError
		if !errors.As(err, &ve) || ve.Fields[0].Field != tt.field {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
	many := make([]Shift, MaxShifts+1)
	for i := range many {
		many[i] = Shift{Name: fmt.Sprintf("Zmena %d", i), WorkTime: wt("06:00", "14:00", "")}
	}
	if _, err := a.SaveAttendanceShifts(ctx, cid, many); err == nil {
		t.Error("priveľa zmien prešlo")
	}

	st, err := a.SaveAttendanceShifts(ctx, cid, []Shift{
		{Name: " Ranná ", WorkTime: wt("06:00", "14:00", "10:00")},
		{Name: "Poobedná", WorkTime: wt("14:00", "22:00", "")},
		{Name: "Nočná", WorkTime: wt("22:00", "06:00", "")},
	})
	if err != nil || len(st.Shifts) != 3 || st.Shifts[0].Name != "Ranná" || st.Shifts[0].ID == 0 || st.Shifts[1].ID == st.Shifts[0].ID {
		t.Fatal(st, err)
	}
	morning, afternoon, night := st.Shifts[0].ID, st.Shifts[1].ID, st.Shifts[2].ID

	badPlan := []struct {
		name string
		in   PlanInput
	}{
		{"neexistujúci zamestnanec", PlanInput{EmployeeID: 999, Days: map[string]int{"2026-12-01": morning}}},
		{"bývalý zamestnanec", PlanInput{EmployeeID: gone.ID, Days: map[string]int{"2026-12-01": morning}}},
		{"bez dní", PlanInput{EmployeeID: emp.ID}},
		{"iný mesiac", PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-11-30": morning}}},
		{"neplatný deň", PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-12-32": morning}}},
		{"neexistujúca zmena", PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-12-01": 999}}},
	}
	for _, tt := range badPlan {
		if _, err := a.SaveAttendancePlan(ctx, cid, 2026, 12, tt.in); err == nil {
			t.Errorf("%s: prešlo", tt.name)
		}
	}

	// 1. 12. bez rozpisu (firemná 7:00 – 15:30), 2. 12. poobedná, 3. 12. nočná
	punch := func(in, out string) {
		t.Helper()
		for at, k := range map[string]attendance.Kind{in: attendance.In, out: attendance.Out} {
			if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: at, Kind: k}); err != nil {
				t.Fatal(err)
			}
		}
	}
	punch("2026-12-01T14:00", "2026-12-01T22:00")
	punch("2026-12-02T14:00", "2026-12-02T22:00")
	punch("2026-12-03T22:00", "2026-12-04T06:00")
	v, err := a.SaveAttendancePlan(ctx, cid, 2026, 12, PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-12-02": afternoon, "2026-12-03": night, "2026-12-04": morning}})
	if err != nil {
		t.Fatal(err)
	}
	r := v.Rows[0]
	if len(r.Plan) != 3 || r.Plan["2026-12-02"] != afternoon {
		t.Errorf("rozpis: %v", r.Plan)
	}
	// 1. 12.: 14:00 – 22:00 pri dobe 7:00 – 15:30, automatická prestávka od polovice zmeny (18:00) → mimo doby 6:00
	// 2. 12. a 3. 12. sú celé v naplánovanej zmene
	for i, want := range []int{360, 0, 0} {
		if got := r.Days[i].Outside; got != want {
			t.Errorf("%s mimo doby %d, chcem %d", r.Days[i].Date, got, want)
		}
	}

	// zrušenie rozpisu dňa: platí znova firemná doba (14:00 – 22:00 → 6:00 mimo)
	if v, err = a.SaveAttendancePlan(ctx, cid, 2026, 12, PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-12-02": 0}}); err != nil {
		t.Fatal(err)
	}
	if r = v.Rows[0]; len(r.Plan) != 2 || r.Days[1].Outside != 360 {
		t.Errorf("po zrušení dňa: rozpis %v, mimo doby %d", r.Plan, r.Days[1].Outside)
	}

	// úprava zmeny zachová id a platí aj spätne; zmazaná zmena z rozpisu vypadne
	st, err = a.SaveAttendanceShifts(ctx, cid, []Shift{
		{ID: night, Name: "Nočná", WorkTime: wt("23:00", "06:00", "")},
		{Name: "Sobotná", WorkTime: wt("08:00", "12:00", "")},
	})
	if err != nil || len(st.Shifts) != 2 || st.Shifts[0].ID != night || st.Shifts[1].ID == morning || st.Shifts[1].ID == afternoon {
		t.Fatal(st, err)
	}
	v, _ = a.Attendance(ctx, cid, 2026, 12)
	if r = v.Rows[0]; len(r.Plan) != 1 || r.Plan["2026-12-03"] != night || r.Days[2].Outside != 60 {
		t.Errorf("po úprave zmien: rozpis %v, nočná mimo doby %d (chcem 60)", r.Plan, r.Days[2].Outside)
	}
}

func TestAttendancePlanAcrossMonths(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Noro", LastName: "Nočný", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	p := func(s string) *string { return &s }
	if _, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{WorkFrom: p("07:00"), WorkTo: p("15:30")}); err != nil {
		t.Fatal(err)
	}
	st, err := a.SaveAttendanceShifts(ctx, cid, []Shift{{Name: "Nočná", WorkTime: WorkTime{From: "22:00", To: "06:00"}}})
	if err != nil {
		t.Fatal(err)
	}
	// nočná z 30. 11. na 1. 12. patrí novembru a riadi sa novembrovým rozpisom
	if _, err := a.SaveAttendancePlan(ctx, cid, 2026, 11, PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-11-30": st.Shifts[0].ID}}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 11, attendance.Event{EmployeeID: emp.ID, At: "2026-11-30T22:00", Kind: attendance.In}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: "2026-12-01T06:00", Kind: attendance.Out}); err != nil {
		t.Fatal(err)
	}
	v, err := a.Attendance(ctx, cid, 2026, 11)
	if err != nil {
		t.Fatal(err)
	}
	if d := v.Rows[0].Days[0]; d.Date != "2026-11-30" || d.Minutes != 480 || d.Outside != 0 {
		t.Errorf("nočná cez prelom mesiaca: %s %d min, mimo doby %d", d.Date, d.Minutes, d.Outside)
	}
	if v, _ = a.Attendance(ctx, cid, 2026, 12); len(v.Rows[0].Days) != 0 || len(v.Rows[0].Plan) != 0 {
		t.Errorf("december má mať prázdny výkaz a rozpis: %+v", v.Rows[0])
	}
}

func TestAttendancePlanCheck(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.Local)
	a.Now = func() time.Time { return now }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Rita", LastName: "Striedavá", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	st, err := a.SaveAttendanceShifts(ctx, cid, []Shift{{Name: "Ranná", WorkTime: WorkTime{From: "06:00", To: "14:00"}}})
	if err != nil {
		t.Fatal(err)
	}
	morning := st.Shifts[0].ID
	plan := map[string]int{}
	for _, d := range []string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10"} {
		plan[d] = morning
	}
	if _, err := a.SaveAttendancePlan(ctx, cid, 2026, 12, PlanInput{EmployeeID: emp.ID, Days: plan}); err != nil {
		t.Fatal(err)
	}
	punch := func(in, out string) {
		t.Helper()
		for at, k := range map[string]attendance.Kind{in: attendance.In, out: attendance.Out} {
			if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: at, Kind: k}); err != nil {
				t.Fatal(err)
			}
		}
	}
	punch("2026-12-01T06:00", "2026-12-01T14:00") // presne
	punch("2026-12-02T06:25", "2026-12-02T13:00") // meškanie 25, skorší odchod 60
	punch("2026-12-03T08:00", "2026-12-03T14:00") // meškanie 120, ale ráno bola u lekára
	if _, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp.ID, Date: "2026-12-03", Kind: attendance.Doctor, Minutes: 120}); err != nil {
		t.Fatal(err)
	}
	// 4. 12. neprišla; 7. 12. dovolenka; 8. 12. neprišla; 9. 12. je dnes; 10. 12. je v budúcnosti
	if _, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp.ID, Date: "2026-12-07", Kind: attendance.Leave}); err != nil {
		t.Fatal(err)
	}
	v, err := a.Attendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	r := v.Rows[0]
	type want struct {
		late, early int
		missed      bool
	}
	days := map[string]want{
		"2026-12-01": {}, "2026-12-02": {late: 25, early: 60}, "2026-12-03": {},
		"2026-12-04": {missed: true}, "2026-12-07": {}, "2026-12-08": {missed: true},
	}
	if len(r.Days) != len(days) {
		t.Fatalf("dní %d, chcem %d: %+v", len(r.Days), len(days), r.Days)
	}
	for _, d := range r.Days {
		w, ok := days[d.Date]
		if !ok || d.Late != w.late || d.Early != w.early || d.Missed != w.missed {
			t.Errorf("%s: meškanie %d, skorší odchod %d, zmeškaná %v; chcem %+v", d.Date, d.Late, d.Early, d.Missed, w)
		}
		if d.Events == nil || d.Problems == nil || d.Absences == nil {
			t.Errorf("%s: zoznamy nesmú byť nil", d.Date)
		}
	}
	if r.LateMinutes != 25 || r.LateDays != 1 || r.EarlyMinutes != 60 || r.EarlyDays != 1 || r.MissedDays != 2 || r.Problems != 0 {
		t.Errorf("súčty: meškanie %d (%d×), skorší odchod %d (%d×), zmeškané %d, na kontrolu %d",
			r.LateMinutes, r.LateDays, r.EarlyMinutes, r.EarlyDays, r.MissedDays, r.Problems)
	}
	// zmeškaná zmena nie je odpracovaný deň ani dôvod vynechať zamestnanca pri mzdách
	if r.WorkedDays != 3 {
		t.Errorf("odpracované dni %d, chcem 3", r.WorkedDays)
	}
	pv, _ := a.Payroll(ctx, cid, 2026, 12)
	if at := pv.Attendance[emp.ID]; at.Problems != 0 {
		t.Errorf("zmeškaná zmena blokuje mzdy: %+v", at)
	}

	// na druhý deň je zmeškaná aj včerajšia zmena; po zápise neprítomnosti zmizne
	now = now.AddDate(0, 0, 1)
	v, _ = a.Attendance(ctx, cid, 2026, 12)
	if got := v.Rows[0].MissedDays; got != 3 {
		t.Errorf("o deň neskôr zmeškané %d, chcem 3", got)
	}
	if v, err = a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp.ID, Date: "2026-12-04", Kind: attendance.Sick}); err != nil || v.Rows[0].MissedDays != 2 {
		t.Errorf("po zápise PN: %v, zmeškané %d", err, v.Rows[0].MissedDays)
	}
	// zrušenie rozpisu dňa zruší aj zmeškanú zmenu
	if v, err = a.SaveAttendancePlan(ctx, cid, 2026, 12, PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-12-08": 0}}); err != nil || v.Rows[0].MissedDays != 1 {
		t.Errorf("po zrušení rozpisu: %v, zmeškané %d", err, v.Rows[0].MissedDays)
	}
}

func TestPayrollOvertime(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	// 1 740 € pri 40 h týždenne: pravdepodobný priemerný zárobok 10,0385 €/h
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Nela", LastName: "Nadčasová", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1740"), Hours: m.MustParse("40")})
	v, err := a.SavePayroll(ctx, cid, 2026, 12, []payroll.Input{{EmployeeID: emp.ID, OvertimeHours: m.MustParse("10")}})
	if err != nil {
		t.Fatal(err)
	}
	r := v.Rows[0].Result
	// zvýhodnenie 10 h × 10,0385 × 25 % = 25,10
	if !r.OvertimePay.Equal(m.MustParse("25.1")) {
		t.Errorf("zvýhodnenie za nadčas %s, chcem 25.10", r.OvertimePay)
	}
	// mzda za nadčas = 1 740 × 10 / fond pracovného času decembra (168 alebo 184 h podľa sviatkov)
	if !r.OvertimeWage.Equal(m.MustParse("103.57")) && !r.OvertimeWage.Equal(m.MustParse("94.57")) {
		t.Errorf("mzda za nadčas %s", r.OvertimeWage)
	}
	if want := m.MustParse("1740").Add(r.OvertimeWage).Add(r.OvertimePay); !r.Gross.Equal(want) {
		t.Errorf("hrubá mzda %s, chcem %s", r.Gross, want)
	}
	if _, err := a.SavePayroll(ctx, cid, 2026, 12, []payroll.Input{{EmployeeID: emp.ID, OvertimeHours: m.MustParse("-1")}}); err == nil {
		t.Error("záporné hodiny nadčasu prešli")
	}

	// dochádzka navrhne čas nad fond, ale sama ho do miezd neprenesie
	part, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ota", LastName: "Krátky", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("300"), Hours: m.MustParse("1")})
	for at, k := range map[string]attendance.Kind{"2026-12-01T08:00": attendance.In, "2026-12-01T18:00": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: part.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	v, err = a.Payroll(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	over := v.Attendance[part.ID].OverHours
	if over.Sign() <= 0 || over.Cmp(m.MustParse("10")) >= 0 {
		t.Errorf("čas nad fond %s, čakám medzi 0 a 10 h", over)
	}
	if _, err := a.PayrollHoursFromAttendance(ctx, cid, 2026, 12); err == nil {
		t.Error("čas nad fond sa nemá preberať sám")
	}
	v, _ = a.Payroll(ctx, cid, 2026, 12)
	for _, row := range v.Rows {
		if row.Employee.ID == part.ID && !row.Input.OvertimeHours.IsZero() {
			t.Errorf("nadčas sa prevzal sám: %s", row.Input.OvertimeHours)
		}
	}
}

func TestAttendanceTolerance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Rita", LastName: "Striedavá", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	st, err := a.SaveAttendanceShifts(ctx, cid, []Shift{{Name: "Ranná", WorkTime: WorkTime{From: "06:00", To: "14:00"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveAttendancePlan(ctx, cid, 2026, 12, PlanInput{EmployeeID: emp.ID, Days: map[string]int{"2026-12-01": st.Shifts[0].ID, "2026-12-02": st.Shifts[0].ID}}); err != nil {
		t.Fatal(err)
	}
	for at, k := range map[string]attendance.Kind{"2026-12-01T06:04": attendance.In, "2026-12-01T14:00": attendance.Out, "2026-12-02T06:20": attendance.In, "2026-12-02T13:57": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	n := func(i int) *int { return &i }
	for _, bad := range []int{-1, MaxTolerance + 1} {
		if _, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{Tolerance: n(bad)}); err == nil {
			t.Errorf("tolerancia %d prešla", bad)
		}
	}
	steps := []struct {
		name                string
		tolerance           *int
		want                int
		lateDays, lateMin   int
		earlyDays, earlyMin int
	}{
		{"bez tolerancie", nil, 0, 2, 24, 1, 3},
		{"5 minút", n(5), 5, 1, 20, 0, 0},
		{"uloženie bez tolerancie ju nemení", nil, 5, 1, 20, 0, 0},
		{"30 minút", n(30), 30, 0, 0, 0, 0},
		{"späť na nulu", n(0), 0, 2, 24, 1, 3},
	}
	for _, s := range steps {
		set, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{Tolerance: s.tolerance})
		if err != nil || set.Tolerance != s.want {
			t.Fatalf("%s: tolerancia %d, %v", s.name, set.Tolerance, err)
		}
		v, _ := a.Attendance(ctx, cid, 2026, 12)
		if r := v.Rows[0]; r.LateDays != s.lateDays || r.LateMinutes != s.lateMin || r.EarlyDays != s.earlyDays || r.EarlyMinutes != s.earlyMin {
			t.Errorf("%s: meškanie %d× %d min, skorší odchod %d× %d min", s.name, r.LateDays, r.LateMinutes, r.EarlyDays, r.EarlyMinutes)
		}
	}
}

func TestPayrollObstaclesFromAttendance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	// 1 740 € pri 40 h týždenne: pravdepodobný priemerný zárobok 10,0385 €/h
	monthly, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Eva", LastName: "Mesačná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1740"), Hours: m.MustParse("40")})
	student, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Samo", LastName: "Študent", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7"), Hours: m.MustParse("10")})
	absent := func(emp int64, date string, k attendance.AbsenceKind, min int) {
		t.Helper()
		if _, err := a.SaveAttendanceAbsence(ctx, cid, 2026, 12, attendance.Absence{EmployeeID: emp, Date: date, Kind: k, Minutes: min}); err != nil {
			t.Fatal(err)
		}
	}
	// Eva: lekár 2 h a sprevádzanie 1,5 h; Samo (dohoda): lekár 2 h a jedna zmena
	absent(monthly.ID, "2026-12-01", attendance.Doctor, 120)
	absent(monthly.ID, "2026-12-02", attendance.Escort, 90)
	absent(student.ID, "2026-12-01", attendance.Doctor, 120)
	for at, k := range map[string]attendance.Kind{"2026-12-02T13:00": attendance.In, "2026-12-02T17:00": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: student.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	v, err := a.PayrollHoursFromAttendance(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range v.Rows {
		switch r.Employee.ID {
		case monthly.ID:
			// náhrada 3,5 h × 10,0385 = 35,13; mzda sa kráti o 3,5 h fondu, hrubá je mzda − krátenie + náhrada
			if !r.Input.ObstacleHours.Equal(m.MustParse("3.5")) || !r.Result.ObstaclePay.Equal(m.MustParse("35.13")) || !r.Result.Leave.Equal(m.MustParse("35.13")) {
				t.Errorf("mesačná mzda: hodiny %s, náhrada %s, náhrady spolu %s", r.Input.ObstacleHours, r.Result.ObstaclePay, r.Result.Leave)
			}
			if r.Result.BaseWage.Cmp(m.MustParse("1740")) >= 0 || !r.Result.Gross.Equal(r.Result.BaseWage.Add(m.MustParse("35.13"))) {
				t.Errorf("mesačná mzda: základ %s, hrubá %s", r.Result.BaseWage, r.Result.Gross)
			}
			if !r.Input.LeaveHours.IsZero() {
				t.Errorf("lekár sa nesmie rátať ako dovolenka: %s", r.Input.LeaveHours)
			}
		case student.ID:
			// dohoda: hodiny áno, náhrada za lekára nie
			if !r.Input.Hours.Equal(m.MustParse("4")) || !r.Input.ObstacleHours.IsZero() || !r.Result.Gross.Equal(m.MustParse("28")) {
				t.Errorf("dohoda: hodiny %s, prekážky %s, hrubá %s", r.Input.Hours, r.Input.ObstacleHours, r.Result.Gross)
			}
		}
	}
	// lekár nie je čerpanie dovolenky
	lv, err := a.Leaves(ctx, cid, 2026)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range lv.List {
		if row.Employee.ID == monthly.ID && row.Taken.Sign() != 0 {
			t.Errorf("čerpanie dovolenky %s, chcem 0", row.Taken)
		}
	}
	if _, err := a.SavePayroll(ctx, cid, 2026, 12, []payroll.Input{{EmployeeID: monthly.ID, ObstacleHours: m.MustParse("-1")}}); err == nil {
		t.Error("záporné hodiny prekážok prešli")
	}
}

func TestAttendanceQR(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	jana, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Jana", LastName: "Nová", Contract: payroll.TPP, Insurer: "25", Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	ivan, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivan", LastName: "Starý", Contract: payroll.TPP, Insurer: "25", Start: "2026-01-01", Wage: m.MustParse("1200"), Hours: m.MustParse("40")})
	st, err := a.SaveAttendanceSettings(ctx, cid, AttendanceSettingsInput{Terminal: true})
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(st.Path, "/terminal/")
	if _, _, err := a.NewAttendanceQR(ctx, cid, 999999); err == nil {
		t.Error("QR kód pre neexistujúceho zamestnanca prešiel")
	}
	// čip sa nahradí QR kódom
	if _, err := a.SetAttendanceCard(ctx, cid, jana.ID, "0012345678"); err != nil {
		t.Fatal(err)
	}
	code, s, err := a.NewAttendanceQR(ctx, cid, jana.ID)
	if err != nil || !strings.HasPrefix(code, qrCardPrefix) || len(code) != 27 || strings.ContainsAny(code, " =") || !s.HasCard[jana.ID] {
		t.Fatalf("QR kód: %q %v", code, err)
	}
	if who, err := a.TerminalCard(ctx, token, code); err != nil || who.ID != jana.ID {
		t.Errorf("QR kód na termináli: %+v %v", who, err)
	}
	if _, err := a.TerminalCard(ctx, token, "0012345678"); !errors.Is(err, ErrTerminalCard) {
		t.Errorf("starý čip má prestať platiť: %v", err)
	}
	// každý kód je iný a nový ruší predchádzajúci
	code2, _, err := a.NewAttendanceQR(ctx, cid, jana.ID)
	if err != nil || code2 == code {
		t.Fatalf("druhý QR kód: %q %v", code2, err)
	}
	if _, err := a.TerminalCard(ctx, token, code); !errors.Is(err, ErrTerminalCard) {
		t.Errorf("prvý QR kód má prestať platiť: %v", err)
	}
	other, _, _ := a.NewAttendanceQR(ctx, cid, ivan.ID)
	if who, err := a.TerminalCard(ctx, token, other); err != nil || who.ID != ivan.ID {
		t.Errorf("QR kód druhého zamestnanca: %+v %v", who, err)
	}
	// zrušenie
	if s, err = a.SetAttendanceCard(ctx, cid, jana.ID, ""); err != nil || s.HasCard[jana.ID] {
		t.Errorf("zrušenie QR kódu: %v", err)
	}
}
