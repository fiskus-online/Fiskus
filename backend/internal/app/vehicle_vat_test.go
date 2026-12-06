package app

import (
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/asset"
	"github.com/fiskus-online/fiskus/backend/internal/cash"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/logbook"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/purchase"
	"github.com/fiskus-online/fiskus/backend/internal/vat"
)

func TestVehicleVATAdjustmentInReturn(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	a.Today = func() invoice.Date { return invoice.MustDate("2027-01-10") }
	car, err := a.SaveAsset(ctx, c.ID, asset.Asset{Name: "Škoda Octavia", Group: 1, Acquired: invoice.MustDate("2026-02-01"), Cost: m.MustParse("30000"),
		Disposed: invoice.MustDate("2026-11-15"), DisposalKind: asset.DisposalSale})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveVehicle(ctx, c.ID, logbook.Vehicle{Name: "Škoda Octavia", Plate: "BB123AB", Consumption: m.MustParse("5"), Category: "M1",
		AssetID: car.ID, AcquiredVAT: m.MustParse("6900")}); err != nil {
		t.Fatal(err)
	}
	list, err := a.VehicleVATAdjustments(ctx, c.ID, 0)
	if err != nil || len(list) != 1 || list[0].Year != 2026 || !list[0].Tax.Equal(m.MustParse("3450")) || list[0].Years != 5 {
		t.Fatalf("úpravy: %+v %v", list, err)
	}
	// posledné obdobie roka: dodatočný odpočet v r. 19
	r, _, err := a.VATReturn(ctx, c.ID, "2026-12", m.Zero)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Rows["r19"].Equal(m.MustParse("3450")) || len(r.Adjustments) != 1 || !r.Deduction.Equal(m.MustParse("3450")) {
		t.Fatalf("priznanie december: %+v %+v", r.Rows, r.Adjustments)
	}
	// iné obdobie bez úpravy
	r, _, err = a.VATReturn(ctx, c.ID, "2026-11", m.Zero)
	if err != nil || !r.Rows["r19"].IsZero() || len(r.Adjustments) != 0 {
		t.Fatalf("priznanie november: %+v %v", r.Rows, err)
	}
}

// Súkromné použitie vozidla s plným odpočtom (§ 9 ods. 2 zákona o DPH).
func TestVehiclePrivateUseInReturn(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	van, err := a.SaveAsset(ctx, c.ID, asset.Asset{Name: "Dodávka", Group: 1, Acquired: invoice.MustDate("2026-02-01"), Cost: m.MustParse("24000")})
	if err != nil {
		t.Fatal(err)
	}
	v, err := a.SaveVehicle(ctx, c.ID, logbook.Vehicle{Name: "Dodávka", Plate: "BB100AA", Consumption: m.MustParse("7"), Category: "N1",
		AssetID: van.ID, AcquiredVAT: m.MustParse("5520")})
	if err != nil {
		t.Fatal(err)
	}
	trip := func(date string, kind logbook.TripKind, km int64) {
		t.Helper()
		if _, err := a.SaveTrip(ctx, c.ID, logbook.Trip{VehicleID: v.ID, Date: invoice.MustDate(date), From: "Banská Bystrica", To: "Zvolen",
			Purpose: "montáž", Kind: kind, Km: km}); err != nil {
			t.Fatal(err)
		}
	}
	trip("2026-10-05", logbook.TripBusiness, 800)
	trip("2026-10-10", logbook.TripPrivate, 200)
	// PHM 200 € + 23 % s plným odpočtom, priradené k vozidlu
	fuel := validPurchase()
	fuel.SupplierNumber, fuel.VehicleID = "PHM-10", v.ID
	fuel.Rates = []purchase.RateRow{{Rate: vat.Rate23, Base: m.MustParse("200")}}
	if _, _, err := a.SavePurchase(ctx, c.ID, fuel); err != nil {
		t.Fatal(err)
	}
	// poistenie bez DPH a nákup bez odpočtu do základu nepatria
	ins := validPurchase()
	ins.SupplierNumber, ins.VehicleID = "PZP-10", v.ID
	ins.Rates = []purchase.RateRow{{Rate: vat.Rate0, Base: m.MustParse("300")}}
	if _, _, err := a.SavePurchase(ctx, c.ID, ins); err != nil {
		t.Fatal(err)
	}
	nod := validPurchase()
	nod.SupplierNumber, nod.VehicleID, nod.NoDeduction = "UMY-10", v.ID, true
	nod.Rates = []purchase.RateRow{{Rate: vat.Rate23, Base: m.MustParse("50")}}
	if _, _, err := a.SavePurchase(ctx, c.ID, nod); err != nil {
		t.Fatal(err)
	}

	// zdanenie vypnuté: iba upozornenie
	r, _, err := a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	if err != nil {
		t.Fatal(err)
	}
	warned := false
	for _, w := range r.Warnings {
		warned = warned || (w.Kind == "vehicle" && w.ID == v.ID)
	}
	if !warned || len(r.PrivateUse) != 0 || !r.Rows["r04"].IsZero() {
		t.Fatalf("bez zdanenia: upozornenie %v, %+v", warned, r.PrivateUse)
	}

	// zapnuté: (200 + 24 000 / 60) × 200 / 1 000 km = 120 €, daň 27,60 €
	v.PrivateVAT = true
	if v, err = a.SaveVehicle(ctx, c.ID, v); err != nil {
		t.Fatal(err)
	}
	r, _, err = a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.PrivateUse) != 1 || !r.PrivateUse[0].Base.Equal(m.MustParse("120")) || !r.PrivateUse[0].Tax.Equal(m.MustParse("27.6")) {
		t.Fatalf("súkromné použitie: %+v", r.PrivateUse)
	}
	for row, want := range map[string]string{"r03": "120.00", "r04": "27.60", "r17": "27.60", "r19": "46.00"} {
		if got := r.Rows[row].String(); got != want {
			t.Errorf("%s = %s, chcem %s", row, got, want)
		}
	}
	if !r.KV.D2.Base.Equal(m.MustParse("120")) || !r.KV.D2.VAT.Equal(m.MustParse("27.6")) {
		t.Errorf("KV D.2: %+v", r.KV.D2)
	}
	for _, w := range r.Warnings {
		if w.Kind == "vehicle" {
			t.Errorf("upozornenie pri zapnutom zdanení: %+v", w)
		}
	}

	// bez obstarávacej ceny: 200 × 20 % = 40 €, daň 9,20 €
	v.PrivateAcq = logbook.AcqNone
	if _, err = a.SaveVehicle(ctx, c.ID, v); err != nil {
		t.Fatal(err)
	}
	r, _, _ = a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	if len(r.PrivateUse) != 1 || !r.PrivateUse[0].Tax.Equal(m.MustParse("9.2")) {
		t.Errorf("bez obstarávacej ceny: %+v", r.PrivateUse)
	}
	// obdobie bez súkromných jázd
	r, _, _ = a.VATReturn(ctx, c.ID, "2026-09", m.Zero)
	if len(r.PrivateUse) != 0 {
		t.Errorf("september: %+v", r.PrivateUse)
	}

	// október: tankovanie na blok, ktorý nie je priradený k vozidlu, ale je v knihe jázd —
	// náklad sa ráta: (200 + 100) × 20 % = 60 €, daň 13,80 €
	_, _ = a.CreateCash(ctx, c.ID, cash.Document{Kind: cash.In, Date: invoice.MustDate("2026-10-01"), Amount: m.MustParse("500"), Purpose: "Vklad"})
	blok, err := a.CreateCash(ctx, c.ID, cash.Document{Kind: cash.Out, Date: invoice.MustDate("2026-10-12"), Amount: m.MustParse("123"), Partner: "Slovnaft", Purpose: "PHM",
		Tax: &cash.Tax{SupplierICDPH: "SK2020372640", Rows: []cash.VATRow{{Rate: vat.Rate23, Base: m.MustParse("100"), VAT: m.MustParse("23"), Gross: m.MustParse("123")}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveFuel(ctx, c.ID, logbook.Fuel{VehicleID: v.ID, Date: blok.Date, Quantity: m.MustParse("60"), DocKind: "cash", DocID: blok.ID, Full: true}); err != nil {
		t.Fatal(err)
	}
	r, _, _ = a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	if len(r.PrivateUse) != 1 || !r.PrivateUse[0].Base.Equal(m.MustParse("60")) || !r.PrivateUse[0].Tax.Equal(m.MustParse("13.8")) {
		t.Errorf("s blokom z knihy jázd: %+v", r.PrivateUse)
	}
	// vozidlo bez známej DPH z obstarania: obstarávacia cena sa neráta a priznanie na to upozorní
	v.PrivateAcq, v.AcquiredVAT = logbook.AcqFiveYears, m.Zero
	if _, err = a.SaveVehicle(ctx, c.ID, v); err != nil {
		t.Fatal(err)
	}
	r, _, _ = a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	warned = false
	for _, w := range r.Warnings {
		warned = warned || (w.Kind == "vehicle" && strings.Contains(w.Message, "DPH z obstarania"))
	}
	if !warned || len(r.PrivateUse) != 1 || !r.PrivateUse[0].Base.Equal(m.MustParse("60")) {
		t.Errorf("bez DPH z obstarania: upozornenie %v, %+v", warned, r.PrivateUse)
	}
}
