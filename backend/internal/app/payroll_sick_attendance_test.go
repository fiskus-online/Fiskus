package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/calendar"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

func TestSickSpells(t *testing.T) {
	a, _ := newApp(t, edition.Desktop)
	days := calendar.NewDays(a.legalParams().Holidays)
	sp := func(start, end string) payroll.SickSpell { return payroll.SickSpell{Start: start, End: end} }
	// október 2026: 1. 10. je štvrtok; 6. 1. 2026 (utorok) je sviatok
	cases := []struct {
		name string
		sick []string
		y, m int
		want []payroll.SickSpell
	}{
		{"bez PN", nil, 2026, 10, nil},
		{"jeden deň", []string{"2026-10-07"}, 2026, 10, []payroll.SickSpell{sp("2026-10-07", "2026-10-07")}},
		{"pracovný týždeň", []string{"2026-10-05", "2026-10-06", "2026-10-07", "2026-10-08", "2026-10-09"}, 2026, 10,
			[]payroll.SickSpell{sp("2026-10-05", "2026-10-09")}},
		{"víkend PN nepreruší", []string{"2026-10-08", "2026-10-09", "2026-10-12", "2026-10-13"}, 2026, 10,
			[]payroll.SickSpell{sp("2026-10-08", "2026-10-13")}},
		{"pracovný deň medzi PN ju rozdelí", []string{"2026-10-05", "2026-10-06", "2026-10-08"}, 2026, 10,
			[]payroll.SickSpell{sp("2026-10-05", "2026-10-06"), sp("2026-10-08", "2026-10-08")}},
		{"zapísaný aj víkend", []string{"2026-10-09", "2026-10-10", "2026-10-11"}, 2026, 10,
			[]payroll.SickSpell{sp("2026-10-09", "2026-10-11")}},
		{"začiatok v predchádzajúcom mesiaci", []string{"2026-09-29", "2026-09-30", "2026-10-01", "2026-10-02"}, 2026, 10,
			[]payroll.SickSpell{sp("2026-09-29", "2026-10-02")}},
		{"koniec v nasledujúcom mesiaci", []string{"2026-10-29", "2026-10-30", "2026-11-02", "2026-11-03"}, 2026, 10,
			[]payroll.SickSpell{sp("2026-10-29", "2026-11-03")}},
		{"sviatok PN nepreruší", []string{"2026-01-05", "2026-01-07"}, 2026, 1,
			[]payroll.SickSpell{sp("2026-01-05", "2026-01-07")}},
		{"PN iba v inom mesiaci", []string{"2026-09-10"}, 2026, 10, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := map[string]bool{}
			for _, d := range tc.sick {
				set[d] = true
			}
			got, err := sickSpells(tc.y, tc.m, func(d invoice.Date) (bool, error) { return set[d.String()], nil }, days)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("mám %+v, chcem %+v", got, tc.want)
			}
		})
	}
	// PN zapísaná ďaleko dopredu ostane bez konca
	got, _ := sickSpells(2026, 10, func(d invoice.Date) (bool, error) { return !d.Before(invoice.NewDate(2026, 10, 20)), nil }, days)
	if want := []payroll.SickSpell{sp("2026-10-20", "")}; !reflect.DeepEqual(got, want) {
		t.Errorf("dlhá PN: %+v", got)
	}
}

func TestMergeSick(t *testing.T) {
	sp := func(start, end string) payroll.SickSpell { return payroll.SickSpell{Start: start, End: end} }
	cases := []struct {
		name      string
		have, att []payroll.SickSpell
		want      []payroll.SickSpell
		added     int
	}{
		{"prázdne", nil, nil, nil, 0},
		{"nová PN", nil, []payroll.SickSpell{sp("2026-10-05", "2026-10-09")}, []payroll.SickSpell{sp("2026-10-05", "2026-10-09")}, 1},
		{"upravený koniec ostáva", []payroll.SickSpell{sp("2026-10-05", "2026-10-11")}, []payroll.SickSpell{sp("2026-10-05", "2026-10-09")},
			[]payroll.SickSpell{sp("2026-10-05", "2026-10-11")}, 0},
		{"trvajúca PN vo mzdách", []payroll.SickSpell{sp("2026-10-05", "")}, []payroll.SickSpell{sp("2026-10-20", "2026-10-21")},
			[]payroll.SickSpell{sp("2026-10-05", "")}, 0},
		{"druhá PN sa zaradí podľa dátumu", []payroll.SickSpell{sp("2026-10-20", "2026-10-21")}, []payroll.SickSpell{sp("2026-10-05", "2026-10-09")},
			[]payroll.SickSpell{sp("2026-10-05", "2026-10-09"), sp("2026-10-20", "2026-10-21")}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, n := mergeSick(tc.have, tc.att)
			if !reflect.DeepEqual(got, tc.want) || n != tc.added {
				t.Errorf("mám %+v (%d), chcem %+v (%d)", got, n, tc.want, tc.added)
			}
		})
	}
	if got := sickSpellText(sp("2026-10-05", "2026-10-09")); got != "5. 10. 2026 – 9. 10. 2026" {
		t.Errorf("text: %q", got)
	}
	if got := sickSpellText(sp("2026-10-05", "")); got != "od 5. 10. 2026 (trvá)" {
		t.Errorf("text trvajúcej: %q", got)
	}
}

func TestPayrollSickFromAttendance(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 10, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Petra", LastName: "Chorá", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1500"), Hours: m.MustParse("40")})
	// dohoda bez nemocenského poistenia: PN sa neprenáša
	stud, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Samo", LastName: "Študent", Contract: payroll.DoBPS, Insurer: "25",
		Start: "2026-01-01", Hourly: true, Wage: m.MustParse("7"), Hours: m.MustParse("10")})
	sick := func(id int64, y, mo int, dates ...string) {
		t.Helper()
		for _, d := range dates {
			if _, err := a.SaveAttendanceAbsence(ctx, cid, y, mo, attendance.Absence{EmployeeID: id, Date: d, Kind: attendance.Sick}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// PN od utorka 29. 9. do piatka 2. 10. a druhá 20. – 21. 10.
	sick(emp.ID, 2026, 9, "2026-09-29", "2026-09-30")
	sick(emp.ID, 2026, 10, "2026-10-01", "2026-10-02", "2026-10-20", "2026-10-21")
	sick(stud.ID, 2026, 10, "2026-10-06")

	v, err := a.Payroll(ctx, cid, 2026, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []payroll.SickSpell{{Start: "2026-09-29", End: "2026-10-02"}, {Start: "2026-10-20", End: "2026-10-21"}}
	if got := v.Attendance[emp.ID].Sick; !reflect.DeepEqual(got, want) {
		t.Fatalf("PN z dochádzky: %+v", got)
	}
	if got := v.Attendance[stud.ID]; len(got.Sick) != 0 || !got.SickHours.Equal(m.MustParse("2")) {
		t.Errorf("nepoistený: %+v", got)
	}
	row := func(v PayrollView, id int64) PayrollRow {
		t.Helper()
		for _, r := range v.Rows {
			if r.Employee.ID == id {
				return r
			}
		}
		t.Fatalf("zamestnanec %d chýba", id)
		return PayrollRow{}
	}
	if r := row(v, emp.ID); len(r.Input.Sick) != 0 || r.Result.SickDays != 0 {
		t.Fatalf("pred prevzatím: %+v", r.Input.Sick)
	}

	v, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 10)
	if err != nil {
		t.Fatal(err)
	}
	r := row(v, emp.ID)
	if !reflect.DeepEqual(r.Input.Sick, want) {
		t.Fatalf("prevzaté PN: %+v", r.Input.Sick)
	}
	// 1. a 2. 10. sú 3. a 4. deň prvej PN, 20. a 21. 10. prvé dva dni druhej
	if r.Result.SickDays != 4 || r.Result.SickPay.Sign() <= 0 {
		t.Errorf("dni náhrady %d, náhrada %s", r.Result.SickDays, r.Result.SickPay)
	}
	if got := row(v, stud.ID).Input.Sick; len(got) != 0 {
		t.Errorf("nepoistenému sa PN preniesla: %+v", got)
	}

	// koniec upravený podľa potvrdenia o PN ostane aj po ďalšom prevzatí
	in := r.Input
	in.Sick = []payroll.SickSpell{{Start: "2026-09-29", End: "2026-10-04"}, want[1]}
	if _, err = a.SavePayroll(ctx, cid, 2026, 10, []payroll.Input{in}); err != nil {
		t.Fatal(err)
	}
	sick(emp.ID, 2026, 10, "2026-10-28")
	if v, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 10); err != nil {
		t.Fatal(err)
	}
	got := row(v, emp.ID).Input.Sick
	if len(got) != 3 || got[0].End != "2026-10-04" || got[2] != (payroll.SickSpell{Start: "2026-10-28", End: "2026-10-28"}) {
		t.Errorf("po druhom prevzatí: %+v", got)
	}
	// bez novej PN nie je čo prevziať
	if _, err = a.PayrollHoursFromAttendance(ctx, cid, 2026, 10); err == nil {
		t.Error("opakované prevzatie bez zmeny malo oznámiť, že nie je čo prevziať")
	}
}
