package app

import (
	"errors"
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

func TestPayrollRates(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	a.Now = func() time.Time { return time.Date(2026, 12, 31, 20, 0, 0, 0, time.Local) }
	emp, _ := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Nora", LastName: "Nočná", Contract: payroll.TPP, Insurer: "25",
		Start: "2026-01-01", Wage: m.MustParse("1740"), Hours: m.MustParse("40")})
	// 25. 12. (sviatok, piatok) 20:00 – 26. 12. (sviatok, sobota) 4:00: noc 6 h, sobota 4 h, sviatok 8 h
	for at, k := range map[string]attendance.Kind{"2026-12-25T20:00": attendance.In, "2026-12-26T04:00": attendance.Out} {
		if _, err := a.SaveAttendanceEvent(ctx, cid, 2026, 12, attendance.Event{EmployeeID: emp.ID, At: at, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	v, err := a.Payroll(ctx, cid, 2026, 12)
	if err != nil {
		t.Fatal(err)
	}
	if v.Rates.Custom || v.Rates.Rates != payroll.DefaultRates() || v.Rates.Min != payroll.MinRates() {
		t.Fatalf("bez nastavenia majú platiť zákonné sadzby: %+v", v.Rates)
	}

	// neplatné sadzby: pod zákonným minimom a preklep
	for _, bad := range []payroll.Rates{{Night: 34}, {Saturday: 44}, {Sunday: 89}, {Overtime: 24}, {Night: 301}} {
		_, err := a.SavePayrollRates(ctx, cid, bad)
		var ve *invoice.ValidationError
		if !errors.As(err, &ve) || len(ve.Fields) != 1 {
			t.Errorf("%+v: chcem chybu jedného poľa, mám %v", bad, err)
		}
	}

	cases := []struct {
		name                   string
		rates                  payroll.Rates
		night, saturday, total string
		custom                 bool
	}{
		// noc 6 × 5,259 × 35 % = 11,0439 → 11,05; sobota 4 × 5,259 × 45 % = 9,4662 → 9,47; sviatok 80,31
		{"znížené sadzby", payroll.Rates{Night: 35, Saturday: 45, Sunday: 90}, "11.05", "9.47", "100.83", true},
		// noc 6 × 5,259 × 50 % = 15,777 → 15,78; sobota zákonná 10,52
		{"riziková nočná práca", payroll.Rates{Night: 50}, "15.78", "10.52", "106.61", true},
		{"späť na zákonné", payroll.Rates{}, "12.63", "10.52", "103.46", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rv, err := a.SavePayrollRates(ctx, cid, tc.rates)
			if err != nil {
				t.Fatal(err)
			}
			if rv.Custom != tc.custom || rv.Rates != tc.rates.Normal() {
				t.Errorf("uložené: %+v", rv)
			}
			v, err := a.Payroll(ctx, cid, 2026, 12)
			if err != nil {
				t.Fatal(err)
			}
			s := v.Attendance[emp.ID].Surcharge
			if !s.Night.Equal(m.MustParse(tc.night)) || !s.Saturday.Equal(m.MustParse(tc.saturday)) || !s.Total.Equal(m.MustParse(tc.total)) {
				t.Errorf("zvýhodnenia %+v, chcem noc %s, sobota %s, spolu %s", s, tc.night, tc.saturday, tc.total)
			}
			if v.Rates.Custom != tc.custom {
				t.Errorf("príznak vlastných sadzieb: %v", v.Rates.Custom)
			}
		})
	}

	// nadčas 10 h pri 35 %: dosiahnutá mzda + 10 × 10,0385 × 35 % = 35,13475 → 35,14
	if _, err := a.SavePayrollRates(ctx, cid, payroll.Rates{Overtime: 35}); err != nil {
		t.Fatal(err)
	}
	v, err = a.SavePayroll(ctx, cid, 2026, 12, []payroll.Input{{EmployeeID: emp.ID, OvertimeHours: m.MustParse("10")}})
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Rows[0].Result.OvertimePay; !got.Equal(m.MustParse("35.14")) {
		t.Errorf("zvýhodnenie za nadčas %s, chcem 35.14", got)
	}

	// uzavretý mesiac sa zmenou sadzieb neprepočíta
	if _, err := a.ClosePayroll(ctx, cid, 2026, 12); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SavePayrollRates(ctx, cid, payroll.Rates{Overtime: 100}); err != nil {
		t.Fatal(err)
	}
	v, _ = a.Payroll(ctx, cid, 2026, 12)
	if r := v.Rows[0].Result; !r.OvertimePay.Equal(m.MustParse("35.14")) || r.OvertimePercent != 35 {
		t.Errorf("uzavretý mesiac sa prepočítal: %s pri %d %%", r.OvertimePay, r.OvertimePercent)
	}
}
