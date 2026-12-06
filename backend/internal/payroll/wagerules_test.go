package payroll

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestWageRules(t *testing.T) {
	tests := []struct {
		name string
		w    WageRules
		doc  int
		esc  int
		bad  []string
	}{
		{"predvolené", WageRules{}, 7, 7, nil},
		{"vyšší limit", WageRules{DoctorDays: 10, EscortDays: 14}, 10, 14, nil},
		{"pod zákonom", WageRules{DoctorDays: 5}, 5, 7, []string{"rules.doctorDays"}},
		{"preklep", WageRules{EscortDays: 365}, 7, 365, []string{"rules.escortDays"}},
		{"záporné", WageRules{DoctorDays: -1, EscortDays: -1}, -1, -1, []string{"rules.doctorDays", "rules.escortDays"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if n := tt.w.Normal(); n.DoctorDays != tt.doc || n.EscortDays != tt.esc {
				t.Errorf("Normal = %+v", n)
			}
			errs := tt.w.Check()
			if len(errs) != len(tt.bad) {
				t.Errorf("chyby %v, chcem %v", errs, tt.bad)
			}
			for _, f := range tt.bad {
				if errs[f] == "" {
					t.Errorf("chýba chyba poľa %s", f)
				}
			}
		})
	}
	// 12,6216 → nahor 12,63, matematicky 12,62
	d := money.MustParse("12.6216")
	if got := (WageRules{}).RoundSurcharge(d); !got.Equal(money.MustParse("12.63")) {
		t.Errorf("nahor: %s", got)
	}
	if got := (WageRules{RoundNearest: true}).RoundSurcharge(d); !got.Equal(money.MustParse("12.62")) {
		t.Errorf("matematicky: %s", got)
	}
}

func TestWageRulesInCompute(t *testing.T) {
	monthly := Employee{ID: 1, Contract: TPP, Insurer: "25", Wage: m("1740"), Hours: m("40")}
	tests := []struct {
		name            string
		rules           WageRules
		wage, pay, note string
	}{
		// fond mesiaca 184 h: 1 740 / 184 × 10 = 94,57; zvýhodnenie 10 × 10,0385 × 25 % = 25,09625 → 25,10
		{"fond mesiaca, nahor", WageRules{}, "94.57", "25.1", "fondu pracovného času"},
		// priemerný fond 40 × 52 / 12 = 173,33 h: 1 740 / 173,3333 × 10 = 100,38; matematicky 25,10
		{"priemerný fond", WageRules{OvertimeAvgFund: true}, "100.38", "25.1", "priemerného mesačného fondu"},
		{"matematicky", WageRules{RoundNearest: true}, "94.57", "25.1", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _ := ParamsFor(2026)
			p.Rules = tt.rules
			r, err := Compute(monthly, Input{OvertimeHours: m("10"), Abs: Absence{FundHours: m("184"), AvgHourly: m("10.0385")}}, p, 12)
			if err != nil {
				t.Fatal(err)
			}
			if !r.OvertimeWage.Equal(m(tt.wage)) || !r.OvertimePay.Equal(m(tt.pay)) {
				t.Errorf("mzda %s, zvýhodnenie %s; chcem %s a %s", r.OvertimeWage, r.OvertimePay, tt.wage, tt.pay)
			}
			if tt.note != "" && !containsNote(r.Notes, tt.note) {
				t.Errorf("v poznámkach chýba %q: %v", tt.note, r.Notes)
			}
		})
	}
	// zvýhodnenia: noc 6 × 5,259 × 40 % = 12,6216
	p, _ := ParamsFor(2026)
	h := SurchargeHours{Night: m("6")}
	if s := Surcharges(p, monthly, h, m("10")); !s.Night.Equal(m("12.63")) {
		t.Errorf("nahor: %s", s.Night)
	}
	p.Rules.RoundNearest = true
	if s := Surcharges(p, monthly, h, m("10")); !s.Night.Equal(m("12.62")) {
		t.Errorf("matematicky: %s", s.Night)
	}
}

func containsNote(notes []string, part string) bool {
	for _, n := range notes {
		if len(part) > 0 && len(n) >= len(part) {
			for i := 0; i+len(part) <= len(n); i++ {
				if n[i:i+len(part)] == part {
					return true
				}
			}
		}
	}
	return false
}
