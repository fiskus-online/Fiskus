package payroll

import "testing"

func TestNewTaxReport(t *testing.T) {
	tests := []struct {
		name                                  string
		rows                                  []Result
		r00, r01, r02, r04, r05, r08, a, b, c string
	}{
		{"bez zamestnancov", nil, "0", "0", "0", "0", "0", "0", "0", "0", "0"},
		{"preddavky bez bonusu", []Result{{Gross: m("1500"), Tax: m("150.10")}, {Gross: m("400"), Tax: m("20")}},
			"1900", "170.10", "0", "170.10", "0", "170.10", "0", "0", "0"},
		{"bonus pokrytý preddavkami všetkých zamestnancov", []Result{{Gross: m("900"), Tax: m("40"), TaxBonus: m("100"), BonusPaid: m("60")}, {Gross: m("2000"), Tax: m("250")}},
			"2900", "290", "0", "290", "-100", "190", "100", "100", "0"},
		{"bonus nad preddavky platí zamestnávateľ", []Result{{Gross: m("800"), Tax: m("30"), TaxBonus: m("200")}},
			"800", "30", "0", "30", "-30", "0", "200", "30", "170"},
		{"ročné zúčtovanie: nedoplatok a preplatok", []Result{{Gross: m("1500"), Tax: m("150"), SettleTax: m("25")}, {Gross: m("1500"), Tax: m("150"), SettleTax: m("-80")}},
			"3000", "300", "-55", "245", "0", "245", "0", "0", "0"},
		{"preplatky nad preddavky: bonus zo svojho", []Result{{Gross: m("600"), Tax: m("20"), SettleTax: m("-50"), TaxBonus: m("40")}},
			"600", "20", "-50", "-30", "0", "-30", "40", "0", "40"},
		{"doplatený bonus z ročného zúčtovania", []Result{{Gross: m("1500"), Tax: m("150"), SettleBonus: m("60")}},
			"1500", "150", "0", "150", "-60", "90", "60", "60", "0"},
		{"vybratý bonus zvyšuje odvod", []Result{{Gross: m("1500"), Tax: m("150"), SettleBonus: m("-45")}},
			"1500", "150", "0", "150", "45", "195", "0", "0", "0"},
		{"vybratý bonus pokryje vyplatený", []Result{{Gross: m("500"), Tax: m("10"), TaxBonus: m("50"), SettleBonus: m("-45")}},
			"500", "10", "0", "10", "-5", "5", "50", "50", "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewTaxReport(tt.rows)
			got := []struct {
				name string
				v    interface{ String() string }
				want string
			}{{"r00", r.R00, tt.r00}, {"r01", r.R01, tt.r01}, {"r02", r.R02, tt.r02}, {"r04", r.R04, tt.r04}, {"r05", r.R05, tt.r05}, {"r08", r.R08, tt.r08}, {"A", r.A, tt.a}, {"B", r.B, tt.b}, {"C", r.C, tt.c}}
			for _, g := range got {
				if !m(g.v.String()).Equal(m(g.want)) {
					t.Errorf("%s = %s, chcem %s", g.name, g.v, g.want)
				}
			}
			if !r.R08.Equal(r.R04.Add(r.R05)) || !r.A.Equal(r.B.Add(r.C)) {
				t.Errorf("súčty nesedia: %+v", r)
			}
		})
	}
}
