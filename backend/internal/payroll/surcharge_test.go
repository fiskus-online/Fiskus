package payroll

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestSurcharges(t *testing.T) {
	d := money.MustParse
	tpp := Employee{Contract: TPP}
	tests := []struct {
		name                              string
		year                              int
		e                                 Employee
		h                                 SurchargeHours
		rates                             Rates
		avg                               string
		night, sat, sun, hol, total, rate string
	}{
		{name: "nič", year: 2026, e: tpp, avg: "9", night: "0", sat: "0", sun: "0", hol: "0", total: "0", rate: "9"},
		// 2026: minimálna hodinová mzda 5,259 €
		{name: "noc 8 h = 8 × 5,259 × 40 %", year: 2026, e: tpp, h: SurchargeHours{Night: d("8")}, avg: "9",
			night: "16.83", sat: "0", sun: "0", hol: "0", total: "16.83", rate: "9"},
		{name: "sobota 8 h = 8 × 5,259 × 50 %", year: 2026, e: tpp, h: SurchargeHours{Saturday: d("8")}, avg: "9",
			night: "0", sat: "21.04", sun: "0", hol: "0", total: "21.04", rate: "9"},
		{name: "nedeľa 6,5 h = 6,5 × 5,259 = 34,1835 → nahor", year: 2026, e: tpp, h: SurchargeHours{Sunday: d("6.5")}, avg: "9",
			night: "0", sat: "0", sun: "34.19", hol: "0", total: "34.19", rate: "9"},
		{name: "sviatok z priemerného zárobku", year: 2026, e: tpp, h: SurchargeHours{Holiday: d("8")}, avg: "9.1954",
			night: "0", sat: "0", sun: "0", hol: "73.57", total: "73.57", rate: "9.1954"},
		{name: "sviatok bez priemeru sa nepočíta", year: 2026, e: tpp, h: SurchargeHours{Holiday: d("8")}, avg: "0",
			night: "0", sat: "0", sun: "0", hol: "0", total: "0", rate: "0"},
		{name: "dohoda: sviatok za minimálnu hodinovú mzdu", year: 2026, e: Employee{Contract: DoBPS}, h: SurchargeHours{Holiday: d("4")}, avg: "7",
			night: "0", sat: "0", sun: "0", hol: "21.04", total: "21.04", rate: "5.259"},
		{name: "nočná zo soboty na nedeľu vo sviatok", year: 2026, e: tpp,
			h: SurchargeHours{Night: d("8"), Saturday: d("2"), Sunday: d("6"), Holiday: d("6")}, avg: "10",
			night: "16.83", sat: "5.26", sun: "31.56", hol: "60", total: "113.65", rate: "10"},
		// 2025: 4,690 €; 2027: 5,586 €
		{name: "rok 2025", year: 2025, e: tpp, h: SurchargeHours{Night: d("10"), Saturday: d("10"), Sunday: d("10")}, avg: "8",
			night: "18.76", sat: "23.45", sun: "46.9", hol: "0", total: "89.11", rate: "8"},
		{name: "rok 2027", year: 2027, e: tpp, h: SurchargeHours{Night: d("10"), Saturday: d("10"), Sunday: d("10")}, avg: "8",
			night: "22.35", sat: "27.93", sun: "55.86", hol: "0", total: "106.14", rate: "8"},
		// sadzby firmy: noc 35 %, sobota 45 %, nedeľa 90 %
		{name: "znížené sadzby", year: 2026, e: tpp, rates: Rates{Night: 35, Saturday: 45, Sunday: 90},
			h: SurchargeHours{Night: d("10"), Saturday: d("10"), Sunday: d("10")}, avg: "8",
			night: "18.41", sat: "23.67", sun: "47.34", hol: "0", total: "89.42", rate: "8"},
		// riziková nočná práca 50 %, ostatné zákonné
		{name: "vyššia nočná sadzba", year: 2026, e: tpp, rates: Rates{Night: 50},
			h: SurchargeHours{Night: d("8"), Saturday: d("8")}, avg: "8",
			night: "21.04", sat: "21.04", sun: "0", hol: "0", total: "42.08", rate: "8"},
		{name: "záporné hodiny sa nerátajú", year: 2026, e: tpp, h: SurchargeHours{Night: d("-3")}, avg: "9",
			night: "0", sat: "0", sun: "0", hol: "0", total: "0", rate: "9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := ParamsFor(tt.year)
			if err != nil {
				t.Fatal(err)
			}
			p.Rates = tt.rates
			s := Surcharges(p, tt.e, tt.h, d(tt.avg))
			for name, pair := range map[string][2]money.Dec{
				"noc": {s.Night, d(tt.night)}, "sobota": {s.Saturday, d(tt.sat)}, "nedeľa": {s.Sunday, d(tt.sun)},
				"sviatok": {s.Holiday, d(tt.hol)}, "spolu": {s.Total, d(tt.total)}, "sadzba sviatku": {s.HolidayRate, d(tt.rate)},
			} {
				if !pair[0].Equal(pair[1]) {
					t.Errorf("%s = %s, chcem %s", name, pair[0], pair[1])
				}
			}
		})
	}
}
