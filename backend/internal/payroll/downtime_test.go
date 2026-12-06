package payroll

import "testing"

// Náhrada mzdy z vážnych prevádzkových dôvodov (§ 142 ods. 4 ZP).
func TestDowntimePay(t *testing.T) {
	monthly := Employee{ID: 1, Contract: TPP, Insurer: "25", Wage: m("1600"), Hours: m("40")}
	hourly := Employee{ID: 2, Contract: TPP, Insurer: "25", Hourly: true, Wage: m("8"), Hours: m("40")}
	tests := []struct {
		name             string
		e                Employee
		in               Input
		rules            WageRules
		base, pay, gross string
		err              bool
	}{
		// 40 h × 10 € × 60 % = 240; mzda 1 600 × 120 / 160 = 1 200
		{name: "zákonných 60 %", e: monthly, in: Input{DowntimeHours: m("40"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			base: "1200", pay: "240", gross: "1440"},
		{name: "dohodnutých 80 %", e: monthly, in: Input{DowntimeHours: m("40"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			rules: WageRules{DowntimePercent: 80}, base: "1200", pay: "320", gross: "1520"},
		// 7,5 h × 9,1954 × 60 % = 41,3793 → 41,38
		{name: "zaokrúhlenie na centy", e: monthly, in: Input{DowntimeHours: m("7.5"), Abs: Absence{FundHours: m("160"), AvgHourly: m("9.1954")}},
			base: "1525", pay: "41.38", gross: "1566.38"},
		{name: "ručný priemer má prednosť", e: monthly, in: Input{DowntimeHours: m("10"), AvgHourly: m("12"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			base: "1500", pay: "72", gross: "1572"},
		{name: "hodinová mzda: náhrada k odpracovaným hodinám", e: hourly, in: Input{Hours: m("120"), DowntimeHours: m("40"), Abs: Absence{AvgHourly: m("8.5")}},
			base: "960", pay: "204", gross: "1164"},
		// dovolenka 8 h (80) + prestoj 16 h (96): mzda 1 600 × 136 / 160 = 1 360
		{name: "s dovolenkou v jednom mesiaci", e: monthly, in: Input{LeaveHours: m("8"), DowntimeHours: m("16"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			base: "1360", pay: "96", gross: "1536"},
		{name: "bez priemerného zárobku chyba", e: monthly, in: Input{DowntimeHours: m("8"), Abs: Absence{FundHours: m("160")}}, err: true},
		{name: "pri dohode nepatrí", e: Employee{Contract: DoPC, Regular: true, Hourly: true, Wage: m("7")}, in: Input{Hours: m("20"), DowntimeHours: m("4"), AvgHourly: m("7")}, err: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParamsFor(2026)
			p.Rules = tt.rules
			r, err := Compute(tt.e, tt.in, p, 5)
			if tt.err {
				if err == nil {
					t.Fatal("chýba chyba")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !r.BaseWage.Equal(m(tt.base)) || !r.DowntimePay.Equal(m(tt.pay)) || !r.Gross.Equal(m(tt.gross)) {
				t.Fatalf("mzda %s náhrada %s hrubá %s", r.BaseWage, r.DowntimePay, r.Gross)
			}
		})
	}
}

func TestDowntimePercentRule(t *testing.T) {
	tests := []struct {
		pct  int
		want int
		bad  bool
	}{{0, 60, false}, {60, 60, false}, {100, 100, false}, {59, 59, true}, {101, 101, true}, {-5, -5, true}}
	for _, tt := range tests {
		w := WageRules{DowntimePercent: tt.pct}
		if got := w.Normal().DowntimePercent; got != tt.want {
			t.Errorf("%d: Normal %d", tt.pct, got)
		}
		if _, bad := w.Check()["rules.downtimePercent"]; bad != tt.bad {
			t.Errorf("%d: chyba %v", tt.pct, bad)
		}
	}
}
