package payroll

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestRates(t *testing.T) {
	tests := []struct {
		name   string
		r      Rates
		normal Rates
		custom bool
		bad    []string
	}{
		{"prázdne = zákonné", Rates{}, Rates{40, 50, 100, 25}, false, nil},
		{"zákonné zadané výslovne", Rates{40, 50, 100, 25}, Rates{40, 50, 100, 25}, false, nil},
		{"najnižšie prípustné", Rates{35, 45, 90, 25}, Rates{35, 45, 90, 25}, true, nil},
		{"iba nočná pri rizikovej práci", Rates{Night: 50}, Rates{50, 50, 100, 25}, true, nil},
		{"vyššie dohodnuté", Rates{60, 100, 150, 50}, Rates{60, 100, 150, 50}, true, nil},
		{"pod zákonným minimom", Rates{34, 44, 89, 24}, Rates{34, 44, 89, 24}, true, []string{"night", "saturday", "sunday", "overtime"}},
		{"preklep", Rates{Night: 400}, Rates{400, 50, 100, 25}, true, []string{"night"}},
		{"záporná", Rates{Sunday: -5}, Rates{40, 50, -5, 25}, true, []string{"sunday"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Normal(); got != tt.normal {
				t.Errorf("Normal = %+v, chcem %+v", got, tt.normal)
			}
			if got := tt.r.Custom(); got != tt.custom {
				t.Errorf("Custom = %v", got)
			}
			errs := tt.r.Check()
			if len(errs) != len(tt.bad) {
				t.Errorf("chyby %v, chcem polia %v", errs, tt.bad)
			}
			for _, f := range tt.bad {
				if errs[f] == "" {
					t.Errorf("chýba chyba poľa %s", f)
				}
			}
		})
	}
}

func TestOvertimeRate(t *testing.T) {
	m := money.MustParse
	p, _ := ParamsFor(2026)
	e := Employee{ID: 1, Contract: TPP, Insurer: "25", Wage: m("1600"), Hours: m("40")}
	in := Input{OvertimeHours: m("10"), Abs: Absence{FundHours: m("160"), AvgHourly: m("10.0033")}}
	// zákonná 25 %: 10 × 10,0033 × 25 % = 25,00825 → nahor 25,01
	r, err := Compute(e, in, p, 3)
	if err != nil || !r.OvertimePay.Equal(m("25.01")) {
		t.Errorf("zákonná sadzba: %s, %v", r.OvertimePay, err)
	}
	// riziková práca 35 %: 35,01155 → 35,02
	p.Rates = Rates{Overtime: 35}
	r, err = Compute(e, in, p, 3)
	if err != nil || !r.OvertimePay.Equal(m("35.02")) || !r.OvertimeWage.Equal(m("100")) {
		t.Errorf("sadzba 35 %%: zvýhodnenie %s, mzda %s, %v", r.OvertimePay, r.OvertimeWage, err)
	}
}
