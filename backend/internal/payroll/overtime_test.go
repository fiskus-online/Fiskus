package payroll

import (
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestOvertime(t *testing.T) {
	m := money.MustParse
	p, err := ParamsFor(2026)
	if err != nil {
		t.Fatal(err)
	}
	monthly := Employee{ID: 1, Contract: TPP, Insurer: "25", Wage: m("1600"), Hours: m("40")}
	hourly := Employee{ID: 2, Contract: TPP, Insurer: "25", Hourly: true, Wage: m("8"), Hours: m("40")}
	tests := []struct {
		name             string
		e                Employee
		in               Input
		wage, pay, gross string
		avg              string
		errPart          string
	}{
		{name: "bez nadčasu", e: monthly,
			in:   Input{Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			wage: "0", pay: "0", gross: "1600", avg: "0"},
		// mzda 1 600 / 160 h × 10 h = 100; zvýhodnenie 10 h × 10 € × 25 % = 25
		{name: "mesačná mzda", e: monthly,
			in:   Input{OvertimeHours: m("10"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			wage: "100", pay: "25", gross: "1725", avg: "10"},
		// 1 600 / 168 × 6,25 = 59,5238 → 59,52; 6,25 × 9,1954 × 25 % = 14,3678 → 14,37
		{name: "zaokrúhlenie na centy", e: monthly,
			in:   Input{OvertimeHours: m("6.25"), Abs: Absence{FundHours: m("168"), AvgHourly: m("9.1954")}},
			wage: "59.52", pay: "14.37", gross: "1673.89", avg: "9.1954"},
		{name: "ručne zadaný priemer má prednosť", e: monthly,
			in:   Input{OvertimeHours: m("10"), AvgHourly: m("12"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			wage: "100", pay: "30", gross: "1730", avg: "12"},
		// iná základná mzda 800: 800 / 160 × 8 = 40; 8 × 10 × 25 % = 20
		{name: "iná základná mzda", e: monthly,
			in:   Input{Base: m("800"), OvertimeHours: m("8"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			wage: "40", pay: "20", gross: "860", avg: "10"},
		// hodinová mzda: 170 h × 8 € = 1 360 (nadčas je v hodinách), zvýhodnenie 10 × 8,40 × 25 % = 21
		{name: "hodinová mzda: iba zvýhodnenie", e: hourly,
			in:   Input{Hours: m("170"), OvertimeHours: m("10"), Abs: Absence{AvgHourly: m("8.4")}},
			wage: "0", pay: "21", gross: "1381", avg: "8.4"},
		// s dovolenkou: základ 1 600 × 144/160 = 1 440, náhrada 16 × 10 = 160, nadčas 50 + 12,50
		{name: "s dovolenkou v tom istom mesiaci", e: monthly,
			in:   Input{LeaveHours: m("16"), OvertimeHours: m("5"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			wage: "50", pay: "12.5", gross: "1662.5", avg: "10"},
		// 10 h nadčasu, z toho 4 h za náhradné voľno: mzda 1 600 / 160 × 6 = 60, zvýhodnenie 6 × 10 × 25 % = 15
		{name: "časť za náhradné voľno", e: monthly,
			in:   Input{OvertimeHours: m("10"), OvertimeCompHours: m("4"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			wage: "60", pay: "15", gross: "1675", avg: "10"},
		// celý nadčas za náhradné voľno: nič navyše, priemerný zárobok netreba
		{name: "celý nadčas za náhradné voľno", e: monthly,
			in:   Input{OvertimeHours: m("10"), OvertimeCompHours: m("10"), Abs: Absence{FundHours: m("160")}},
			wage: "0", pay: "0", gross: "1600", avg: "0"},
		// hodinová mzda: hodiny sú v odpracovaných, zvýhodnenie iba za 6 h: 6 × 8,4 × 25 % = 12,60
		{name: "hodinová mzda, časť za náhradné voľno", e: hourly,
			in:   Input{Hours: m("170"), OvertimeHours: m("10"), OvertimeCompHours: m("4"), Abs: Absence{AvgHourly: m("8.4")}},
			wage: "0", pay: "12.6", gross: "1372.6", avg: "8.4"},
		{name: "náhradné voľno nad hodiny nadčasu", e: monthly,
			in:      Input{OvertimeHours: m("4"), OvertimeCompHours: m("5"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			errPart: "nemôžu byť vyššie"},
		{name: "chýba priemerný zárobok", e: monthly,
			in:      Input{OvertimeHours: m("10"), Abs: Absence{FundHours: m("160")}},
			errPart: "priemerný hodinový zárobok"},
		{name: "chýba pracovný čas", e: Employee{ID: 3, Contract: TPP, Insurer: "25", Wage: m("1600")},
			in:      Input{OvertimeHours: m("10"), AvgHourly: m("10")},
			errPart: "týždenný pracovný čas"},
		{name: "dohoda nadčas nemá", e: Employee{ID: 4, Contract: DoBPS, Insurer: "25", Hourly: true, Wage: m("7")},
			in:      Input{Hours: m("20"), OvertimeHours: m("2"), AvgHourly: m("7")},
			errPart: "pri dohode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Compute(tt.e, tt.in, p, 3)
			if tt.errPart != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errPart) {
					t.Fatalf("chyba = %v, chcem %q", err, tt.errPart)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for name, pair := range map[string][2]money.Dec{
				"mzda za nadčas": {r.OvertimeWage, m(tt.wage)}, "zvýhodnenie": {r.OvertimePay, m(tt.pay)},
				"hrubá mzda": {r.Gross, m(tt.gross)}, "priemer": {r.AvgHourly, m(tt.avg)},
			} {
				if !pair[0].Equal(pair[1]) {
					t.Errorf("%s = %s, chcem %s", name, pair[0], pair[1])
				}
			}
		})
	}
}

func TestOvertimeCompRules(t *testing.T) {
	p, _ := ParamsFor(2026)
	monthly := Employee{ID: 1, Contract: TPP, Insurer: "25", Wage: m("1600"), Hours: m("40")}
	hourly := Employee{ID: 2, Contract: TPP, Insurer: "25", Hourly: true, Wage: m("8"), Hours: m("40")}
	tests := []struct {
		name            string
		e               Employee
		rules           CompRules
		in              Input
		base, wage, pay string
		paidHours, note string
	}{
		// zákonné pravidlo: za 4 h voľna sa teraz nevyplatí nič
		{"mzda pri čerpaní voľna", monthly, CompRules{},
			Input{OvertimeHours: m("10"), OvertimeCompHours: m("4"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			"1600", "60", "15", "6", "do 4 mesiacov"},
		// mzda hneď: 1 600 / 160 × 10 = 100, zvýhodnenie iba za 6 h
		{"mzda hneď", monthly, CompRules{PayNow: true, Months: 6},
			Input{OvertimeHours: m("10"), OvertimeCompHours: m("4"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10")}},
			"1600", "100", "15", "10", "do 6 mesiacov"},
		// mzda hneď, celý nadčas za voľno: mzda 100, zvýhodnenie 0, priemer netreba
		{"mzda hneď, všetko za voľno", monthly, CompRules{PayNow: true},
			Input{OvertimeHours: m("10"), OvertimeCompHours: m("10"), Abs: Absence{FundHours: m("160")}},
			"1600", "100", "0", "10", "vyplatená teraz"},
		// čerpané voľno bez mzdy: 1 600 × 152 / 160 = 1 520
		{"čerpané voľno kráti mzdu", monthly, CompRules{PayNow: true},
			Input{CompTakenHours: m("8"), Abs: Absence{FundHours: m("160"), CompOffHours: m("8")}},
			"1520", "0", "0", "0", ""},
		// bez pravidla sa mzda nekráti, aj keď je čerpanie zapísané
		{"čerpané voľno mzdu nekráti", monthly, CompRules{},
			Input{CompTakenHours: m("8"), Abs: Absence{FundHours: m("160")}},
			"1600", "0", "0", "0", ""},
		// hodinová mzda: pravidlo nič nemení
		{"hodinová mzda", hourly, CompRules{PayNow: true},
			Input{Hours: m("170"), OvertimeHours: m("10"), OvertimeCompHours: m("4"), Abs: Absence{AvgHourly: m("8.4")}},
			"1360", "0", "12.6", "10", "v odpracovaných hodinách"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p.Comp = tt.rules
			r, err := Compute(tt.e, tt.in, p, 3)
			if err != nil {
				t.Fatal(err)
			}
			for name, pair := range map[string][2]money.Dec{
				"základná mzda": {r.BaseWage, m(tt.base)}, "mzda za nadčas": {r.OvertimeWage, m(tt.wage)},
				"zvýhodnenie": {r.OvertimePay, m(tt.pay)}, "hodiny so mzdou": {r.OvertimePaidHours, m(tt.paidHours)},
			} {
				if !pair[0].Equal(pair[1]) {
					t.Errorf("%s = %s, chcem %s", name, pair[0], pair[1])
				}
			}
			if tt.note != "" && !strings.Contains(strings.Join(r.Notes, " "), tt.note) {
				t.Errorf("v poznámkach chýba %q: %v", tt.note, r.Notes)
			}
		})
	}
	for _, c := range []struct {
		r   CompRules
		bad bool
	}{{CompRules{}, false}, {CompRules{Months: 1}, false}, {CompRules{Months: 36}, false}, {CompRules{Months: 37}, true}, {CompRules{Months: -1}, true}} {
		if got := len(c.r.Check()) > 0; got != c.bad {
			t.Errorf("Check(%+v) chyba = %v", c.r, got)
		}
	}
	if (CompRules{}).Normal().Months != CompMonths || (CompRules{Months: 6}).Normal().Months != 6 {
		t.Error("Normal má doplniť zákonnú lehotu a nechať zadanú")
	}
}
