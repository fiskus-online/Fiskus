package payroll

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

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

func TestNewAnnualReport(t *testing.T) {
	d := money.MustParse
	months := []TaxReport{
		{R00: d("2400"), R01: d("250"), R04: d("250"), R05: d("-100"), R08: d("150"), A: d("100"), B: d("100")},
		{R00: d("900"), R01: d("20"), R02: d("-15"), R04: d("5"), R05: d("-5"), R08: d("0"), A: d("200"), B: d("5"), C: d("195")},
	}
	paid := func(s string) *money.Dec { v := d(s); return &v }
	cases := []struct {
		name          string
		paid          *money.Dec
		r09, r10, r11 string
	}{
		{"odvedené podľa prehľadov", nil, "150.00", "0.00", "0.00"},
		{"odviedol viac — preplatok", paid("180"), "180.00", "-30.00", "0.00"},
		{"odviedol menej — nedoplatok", paid("100.004"), "100.00", "0.00", "50.00"},
	}
	for _, c := range cases {
		r := NewAnnualReport(months, c.paid)
		got := []string{r.R00.String(), r.R01.String(), r.R02.String(), r.R04.String(), r.R05.String(), r.R08.String(), r.A.String(), r.B.String(), r.C.String()}
		want := []string{"3300.00", "270.00", "-15.00", "255.00", "-105.00", "150.00", "300.00", "105.00", "195.00"}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: súčet %d = %s, chcem %s", c.name, i, got[i], want[i])
			}
		}
		if r.R09.RoundCents().String() != c.r09 || r.R10.RoundCents().String() != c.r10 || r.R11.RoundCents().String() != c.r11 {
			t.Errorf("%s: r9 %s r10 %s r11 %s", c.name, r.R09, r.R10, r.R11)
		}
	}
}
