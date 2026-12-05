package payroll

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestAbsenceHelpers(t *testing.T) {
	tests := []struct{ name, got, want string }{
		// 2 × 1 524 × 12 / 365 = 100,20821… → nadol 100,2082
		{"DVZ nadol na 4 miesta", DailyBase(m("12000"), 365, m("100.2082")).String(), "32.8767"},
		{"DVZ strop", DailyBase(m("60000"), 365, m("100.2082")).String(), "100.2082"},
		{"DVZ bez dní", DailyBase(m("1000"), 0, m("100")).String(), "0.00"},
		// 32,8767 × (3 × 25 % + 4 × 55 %) = 96,986… → nahor 96,99
		{"náhrada príjmu 3 + 4 dni", SickPayAmount(m("32.8767"), 3, 4).String(), "96.99"},
		{"náhrada presne na centy", SickPayAmount(m("40"), 3, 0).String(), "30.00"},
		{"náhrada nula", SickPayAmount(m("40"), 0, 0).String(), "0.00"},
		{"priemerný zárobok", AvgHourly(m("4500"), m("520")).String(), "8.6538"},
		{"priemerný zárobok bez hodín", AvgHourly(m("4500"), money.Zero).String(), "0.00"},
		{"zobrazenie 4 miest", Dec4(m("8.65")), "8,6500"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: %s, chcem %s", tt.name, tt.got, tt.want)
		}
	}
	for _, tt := range []struct{ index, max, want int }{{0, 14, 0}, {1, 14, 1}, {3, 14, 1}, {4, 14, 2}, {14, 14, 2}, {15, 14, 0}, {11, 10, 0}} {
		if got := SickDayRates(tt.index, tt.max); got != tt.want {
			t.Errorf("deň %d (do %d): %d, chcem %d", tt.index, tt.max, got, tt.want)
		}
	}
}

func TestComputeAbsence(t *testing.T) {
	p, _ := ParamsFor(2026)
	monthly := Employee{Contract: TPP, Wage: m("1600"), Hours: m("40")}
	tests := []struct {
		name string
		e    Employee
		in   Input
		want map[string]string
		err  bool
	}{
		{
			// fond 160 h, 16 h dovolenky: 1 600 × 144 / 160 = 1 440 + 16 × 10 = 160
			name: "dovolenka krátí mesačnú mzdu",
			e:    monthly,
			in:   Input{LeaveHours: m("16"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			want: map[string]string{"base": "1440.00", "leave": "160.00", "gross": "1600.00"},
		},
		{
			name: "ručný priemer má prednosť",
			e:    monthly,
			in:   Input{LeaveHours: m("8"), AvgHourly: m("12.5"), Leave: m("20"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			want: map[string]string{"base": "1520.00", "leave": "120.00", "gross": "1640.00"},
		},
		{
			name: "PN: mzda za odpracovaný čas a náhrada príjmu",
			e:    monthly,
			in:   Input{Abs: Absence{FundHours: m("160"), SickHours: m("40"), SickPay: m("96.99"), SickDays: 7, DVZ: m("32.8767")}},
			want: map[string]string{"base": "1200.00", "gross": "1200.00", "sick": "96.99", "income": "1296.99"},
		},
		{
			name: "ručne zadaná základná mzda sa nekráti",
			e:    monthly,
			in:   Input{Base: m("800"), LeaveHours: m("8"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			want: map[string]string{"base": "800.00", "leave": "80.00"},
		},
		{
			name: "hodinová mzda: sviatok ako náhrada, bez krátenia",
			e:    Employee{Contract: TPP, Hourly: true, Wage: m("8"), Hours: m("40")},
			in:   Input{Hours: m("152"), LeaveHours: m("8"), Abs: Absence{AvgHourly: m("8.4")}},
			want: map[string]string{"base": "1216.00", "leave": "67.20", "gross": "1283.20"},
		},
		{
			// lekár 4 h: 1 600 × 156 / 160 = 1 560 + 4 × 10 = 40
			name: "prekážka v práci krátí mesačnú mzdu a dáva náhradu",
			e:    monthly,
			in:   Input{ObstacleHours: m("4"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			want: map[string]string{"base": "1560.00", "leave": "40.00", "obstacle": "40.00", "leavePay": "0.00", "gross": "1600.00"},
		},
		{
			// dovolenka 16 h a lekár 4 h: 1 600 × 140 / 160 = 1 400 + 160 + 40
			name: "dovolenka a prekážka v jednom mesiaci",
			e:    monthly,
			in:   Input{LeaveHours: m("16"), ObstacleHours: m("4"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			want: map[string]string{"base": "1400.00", "leave": "200.00", "obstacle": "40.00", "leavePay": "160.00", "gross": "1600.00"},
		},
		{
			// 1,5 h × 9,1954 = 13,7931 → 13,79; mzda 1 600 × 166,5 / 168 = 1 585,71
			name: "prekážka: zaokrúhlenie",
			e:    monthly,
			in:   Input{ObstacleHours: m("1.5"), Abs: Absence{FundHours: m("168"), AvgHourly: m("9.1954")}},
			want: map[string]string{"base": "1585.71", "leave": "13.79", "gross": "1599.50"},
		},
		{
			name: "prekážka: ručný priemer",
			e:    monthly,
			in:   Input{ObstacleHours: m("4"), AvgHourly: m("12"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			want: map[string]string{"base": "1560.00", "leave": "48.00", "gross": "1608.00"},
		},
		{
			name: "hodinová mzda: prekážka je náhrada navyše k odpracovaným hodinám",
			e:    Employee{Contract: TPP, Hourly: true, Wage: m("8"), Hours: m("40")},
			in:   Input{Hours: m("150"), ObstacleHours: m("2"), Abs: Absence{AvgHourly: m("8.4")}},
			want: map[string]string{"base": "1200.00", "leave": "16.80", "gross": "1216.80"},
		},
		{
			name: "prekážka bez priemerného zárobku chyba",
			e:    monthly,
			in:   Input{ObstacleHours: m("2"), Abs: Absence{FundHours: m("160")}},
			err:  true,
		},
		{
			name: "pri dohode náhrada za prekážku nepatrí",
			e:    Employee{Contract: DoBPS, Hourly: true, Wage: m("7")},
			in:   Input{Hours: m("20"), ObstacleHours: m("2"), AvgHourly: m("7")},
			err:  true,
		},
		{
			name: "bez priemerného zárobku chyba",
			e:    monthly,
			in:   Input{LeaveHours: m("8")},
			err:  true,
		},
	}
	for _, tt := range tests {
		r, err := Compute(tt.e, tt.in, p, 5)
		if tt.err {
			if err == nil {
				t.Errorf("%s: chýba chyba", tt.name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		got := map[string]money.Dec{"base": r.BaseWage, "leave": r.Leave, "obstacle": r.ObstaclePay, "leavePay": r.LeavePay, "gross": r.Gross, "sick": r.SickPay, "income": r.Income}
		for k, v := range tt.want {
			if !got[k].Equal(m(v)) {
				t.Errorf("%s: %s = %s, chcem %s", tt.name, k, got[k], v)
			}
		}
	}
}
