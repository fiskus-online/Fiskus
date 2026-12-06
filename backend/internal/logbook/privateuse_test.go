package logbook

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestComputePrivateUse(t *testing.T) {
	d := invoice.MustDate
	m := money.MustParse
	van := Vehicle{ID: 7, Name: "Dodávka", Plate: "BB100AA", PrivateVAT: true}
	tests := []struct {
		name      string
		in        PrivateUseInput
		ok        bool
		share     string
		acq       string
		months    int
		base, tax string
	}{
		// náklady 200 + 24 000 / 60 = 400 → 600 × 200/1000 km = 120; daň 23 % = 27,60
		{name: "mesiac s prevádzkou aj obstarávacou cenou",
			in: PrivateUseInput{Vehicle: van, From: d("2026-10-01"), To: d("2026-10-31"), KmBusiness: 800, KmPrivate: 200,
				Costs: m("200"), Acquisition: m("24000"), FirstUse: d("2026-02-01"), Rate: 23},
			ok: true, share: "20", acq: "400", months: 1, base: "120", tax: "27.6"},
		// štvrťrok: 3/60 obstarávacej ceny = 1 200; (300 + 1 200) × 500/2000 = 375; daň 86,25
		{name: "štvrťrok",
			in: PrivateUseInput{Vehicle: van, From: d("2026-10-01"), To: d("2026-12-31"), KmBusiness: 1500, KmPrivate: 500,
				Costs: m("300"), Acquisition: m("24000"), FirstUse: d("2026-02-01"), Rate: 23},
			ok: true, share: "25", acq: "1200", months: 3, base: "375", tax: "86.25"},
		// prvotné použitie v strede štvrťroka: iba 2 mesiace
		{name: "prvý štvrťrok používania",
			in: PrivateUseInput{Vehicle: van, From: d("2026-01-01"), To: d("2026-03-31"), KmBusiness: 900, KmPrivate: 100,
				Acquisition: m("24000"), FirstUse: d("2026-02-10"), Rate: 23},
			ok: true, share: "10", acq: "800", months: 2, base: "80", tax: "18.4"},
		// po 5 rokoch sa obstarávacia cena neráta: február 2026 + 60 mesiacov = január 2031 posledný
		{name: "posledný mesiac piatich rokov",
			in: PrivateUseInput{Vehicle: van, From: d("2031-01-01"), To: d("2031-01-31"), KmBusiness: 50, KmPrivate: 50,
				Costs: m("100"), Acquisition: m("24000"), FirstUse: d("2026-02-01"), Rate: 23},
			ok: true, share: "50", acq: "400", months: 1, base: "250", tax: "57.5"},
		{name: "po piatich rokoch iba prevádzka",
			in: PrivateUseInput{Vehicle: van, From: d("2031-02-01"), To: d("2031-02-28"), KmBusiness: 50, KmPrivate: 50,
				Costs: m("100"), Acquisition: m("24000"), FirstUse: d("2026-02-01"), Rate: 23},
			ok: true, share: "50", acq: "0", months: 0, base: "50", tax: "11.5"},
		{name: "obstarávacia cena vypnutá",
			in: PrivateUseInput{Vehicle: Vehicle{ID: 7, Name: "Dodávka", PrivateVAT: true, PrivateAcq: AcqNone}, From: d("2026-10-01"), To: d("2026-10-31"),
				KmBusiness: 800, KmPrivate: 200, Costs: m("200"), Acquisition: m("24000"), FirstUse: d("2026-02-01"), Rate: 23},
			ok: true, share: "20", acq: "0", months: 0, base: "40", tax: "9.2"},
		{name: "bez súkromných jázd",
			in: PrivateUseInput{Vehicle: van, From: d("2026-10-01"), To: d("2026-10-31"), KmBusiness: 800, Costs: m("200"), Rate: 23}},
		{name: "zdanenie vypnuté",
			in: PrivateUseInput{Vehicle: Vehicle{ID: 7, Name: "Dodávka"}, From: d("2026-10-01"), To: d("2026-10-31"), KmBusiness: 800, KmPrivate: 200, Costs: m("200"), Rate: 23}},
		{name: "bez nákladov",
			in: PrivateUseInput{Vehicle: van, From: d("2026-10-01"), To: d("2026-10-31"), KmBusiness: 800, KmPrivate: 200, Rate: 23}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, ok := ComputePrivateUse(tt.in)
			if ok != tt.ok {
				t.Fatalf("ok = %v, chcem %v (%+v)", ok, tt.ok, u)
			}
			if !ok {
				return
			}
			if !u.Share.Equal(m(tt.share)) || !u.AcqPart.Equal(m(tt.acq)) || u.AcqMonths != tt.months || !u.Base.Equal(m(tt.base)) || !u.Tax.Equal(m(tt.tax)) {
				t.Errorf("podiel %s, obstaranie %s (%d mes.), základ %s, daň %s; chcem %s, %s (%d), %s, %s",
					u.Share, u.AcqPart, u.AcqMonths, u.Base, u.Tax, tt.share, tt.acq, tt.months, tt.base, tt.tax)
			}
			if u.Note == "" || u.VehicleID != 7 {
				t.Errorf("popis: %+v", u)
			}
		})
	}
}

func TestPrivateVATValidation(t *testing.T) {
	base := Vehicle{Name: "Dodávka", Plate: "BB100AA", Category: "N1", Fuel: Diesel, Consumption: money.MustParse("7"), Ownership: Business, Method: MethodLog}
	tests := []struct {
		name  string
		edit  func(*Vehicle)
		field string
	}{
		{"platné", func(v *Vehicle) { v.PrivateVAT = true }, ""},
		{"bez obstarávacej ceny", func(v *Vehicle) { v.PrivateVAT, v.PrivateAcq = true, AcqNone }, ""},
		{"súkromné vozidlo", func(v *Vehicle) { v.PrivateVAT, v.Ownership = true, Private }, "privateVat"},
		{"paušál na PHM", func(v *Vehicle) { v.PrivateVAT, v.Method = true, MethodFlat }, "privateVat"},
		{"neznáma voľba", func(v *Vehicle) { v.PrivateVAT, v.PrivateAcq = true, "half" }, "privateAcq"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := base
			tt.edit(&v)
			v.Normalize()
			err := v.Validate()
			if tt.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			ve, ok := err.(*invoice.ValidationError)
			if !ok {
				t.Fatalf("chyba = %v", err)
			}
			found := false
			for _, f := range ve.Fields {
				found = found || f.Field == tt.field
			}
			if !found {
				t.Errorf("chýba chyba poľa %s: %+v", tt.field, ve.Fields)
			}
		})
	}
	// bez zdanenia sa voľba obstarávacej ceny vynuluje
	v := base
	v.PrivateAcq = AcqNone
	v.Normalize()
	if err := v.Validate(); err != nil || v.PrivateAcq != AcqFiveYears {
		t.Errorf("voľba bez zdanenia: %v %q", err, v.PrivateAcq)
	}
}
