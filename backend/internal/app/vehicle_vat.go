package app

import (
	"context"
	"errors"
	"strconv"

	"github.com/fiskus-online/fiskus/backend/internal/asset"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/cash"
	"github.com/fiskus-online/fiskus/backend/internal/logbook"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/purchase"
	"github.com/fiskus-online/fiskus/backend/internal/store"
	"github.com/fiskus-online/fiskus/backend/internal/vat"
	"github.com/fiskus-online/fiskus/backend/internal/vatreturn"
)

// vehicleAcquisition zistí údaje o nadobudnutí vozidla z registra majetku:
// prvotné použitie (zaradenie), predaj (vyradenie predajom) a daň z prijatej
// faktúry (ak ju vozidlo nemá zadanú ručne).
func (a *App) vehicleAcquisition(ctx context.Context, companyID int64, v logbook.Vehicle) (logbook.Acquisition, error) {
	var acq logbook.Acquisition
	if v.AssetID == 0 {
		return acq, nil
	}
	x, err := a.Store.GetAsset(ctx, companyID, v.AssetID)
	if errors.Is(err, store.ErrNotFound) {
		return acq, nil
	}
	if err != nil {
		return acq, err
	}
	acq.FirstUse, acq.Rate, acq.VAT = x.Acquired, 23, v.AcquiredVAT
	acq.Cost, acq.PurchaseID = x.Cost, x.PurchaseID
	if x.DisposalKind == asset.DisposalSale {
		acq.Sold = x.Disposed
	}
	if x.PurchaseID != 0 {
		p, err := a.Store.GetPurchase(ctx, companyID, x.PurchaseID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return acq, err
		}
		if err == nil {
			t, _ := p.Tax()
			sum, top := money.Zero, money.Zero
			for _, r := range t.Rates {
				sum = sum.Add(r.VAT)
				if r.VAT.Cmp(top) > 0 {
					top, acq.Rate = r.VAT, vat.Rate(r.Rate)
				}
			}
			if acq.VAT.IsZero() && !p.ReverseCharge {
				acq.VAT = sum
			}
		}
	}
	return acq, nil
}

// VehicleVATAdjustments vráti úpravy odpočítanej dane pri osobných
// vozidlách s 50 % odpočtom za rok (year 0 = všetky roky).
func (a *App) VehicleVATAdjustments(ctx context.Context, companyID int64, year int) ([]logbook.VATAdjustment, error) {
	if err := a.Require(ctx, companyID, auth.PermVATRead); err != nil {
		return nil, err
	}
	vs, err := a.Store.ListVehicles(ctx, companyID)
	if err != nil {
		return nil, err
	}
	out := []logbook.VATAdjustment{}
	for _, v := range vs {
		acq, err := a.vehicleAcquisition(ctx, companyID, v)
		if err != nil {
			return nil, err
		}
		for _, x := range v.VATAdjustments(acq) {
			if year == 0 || x.Year == year {
				out = append(out, x)
			}
		}
	}
	return out, nil
}

// vehiclePrivateUse pripraví daň zo súkromného použitia vozidiel s plným
// odpočtom za zdaňovacie obdobie (§ 9 ods. 2 zákona o DPH) z knihy jázd,
// nákladov na vozidlo s plne odpočítanou daňou a obstarávacej ceny. Pri
// vozidle, ktoré má v období súkromné jazdy aj plne odpočítané náklady, ale
// zdanenie nemá zapnuté, vráti upozornenie.
func (a *App) vehiclePrivateUse(ctx context.Context, companyID int64, p vatreturn.Period, purs []purchase.Purchase, cashDocs []cash.Document) ([]vatreturn.PrivateUse, []vatreturn.Warning, error) {
	vs, err := a.Store.ListVehicles(ctx, companyID)
	if err != nil || len(vs) == 0 {
		return nil, nil, err
	}
	from, to := p.Start(), p.End()
	rate := vat.Rate(0)
	for _, r := range vat.RatesOn(to.String()) {
		if r > rate {
			rate = r // základná sadzba dane na konci obdobia
		}
	}
	var out []vatreturn.PrivateUse
	var warns []vatreturn.Warning
	for _, v := range vs {
		if v.Ownership == logbook.Private {
			continue
		}
		trips, err := a.Store.ListTrips(ctx, companyID, v.ID, 0)
		if err != nil {
			return nil, nil, err
		}
		in := logbook.PrivateUseInput{Vehicle: v, From: from, To: to, Rate: rate}
		for _, t := range trips {
			if !p.Contains(t.Date) {
				continue
			}
			if t.Kind == logbook.TripPrivate {
				in.KmPrivate += t.Km
			} else {
				in.KmBusiness += t.Km
			}
		}
		if in.KmPrivate == 0 {
			continue
		}
		acq, err := a.vehicleAcquisition(ctx, companyID, v)
		if err != nil {
			return nil, nil, err
		}
		// doklady vozidla: priradené k vozidlu alebo použité pri tankovaní v knihe jázd
		fuels, err := a.Store.ListFuel(ctx, companyID, v.ID, 0)
		if err != nil {
			return nil, nil, err
		}
		fuelDoc := map[string]bool{}
		for _, f := range fuels {
			if f.DocID != 0 {
				fuelDoc[f.DocKind+":"+strconv.FormatInt(f.DocID, 10)] = true
			}
		}
		// náklady na prevádzku s plne odpočítanou daňou (bez faktúry za kúpu vozidla)
		for _, pu := range purs {
			if (pu.VehicleID != v.ID && !fuelDoc["purchase:"+strconv.FormatInt(pu.ID, 10)]) || pu.ID == acq.PurchaseID || pu.NoDeduction {
				continue
			}
			when := pu.ReceivedDate
			if pu.DeliveryDate.After(when) {
				when = pu.DeliveryDate
			}
			tax, ok := pu.Tax()
			if !ok || !p.Contains(when) {
				continue
			}
			for _, r := range tax.Rates {
				if r.Rate != 0 && !r.VAT.IsZero() && pu.DeductOf(r.VAT).Equal(r.VAT) {
					in.Costs = in.Costs.Add(r.Base)
				}
			}
		}
		for _, d := range cashDocs {
			if d.Cancelled || d.Kind != cash.Out || d.Tax == nil || d.Tax.NoDeduction || !p.Contains(d.Date) {
				continue
			}
			if d.Tax.VehicleID != v.ID && !fuelDoc["cash:"+strconv.FormatInt(d.ID, 10)] {
				continue
			}
			for _, r := range d.Tax.Rows {
				if !r.VAT.IsZero() && d.Tax.DeductOf(r.VAT).Equal(r.VAT) {
					in.Costs = in.Costs.Add(r.Base)
				}
			}
		}
		// obstarávacia cena, ak bola daň z kúpy odpočítaná v plnej výške
		if acq.VAT.Sign() > 0 && !acq.FirstUse.IsZero() && v.VATPercent(acq.FirstUse) == 100 {
			in.Acquisition, in.FirstUse = acq.Cost, acq.FirstUse
		} else if v.PrivateVAT && v.PrivateAcq != logbook.AcqNone && v.AssetID != 0 && acq.VAT.IsZero() && acq.Cost.Sign() > 0 {
			// vozidlo je v registri majetku, ale nevieme, či a koľko dane sa z kúpy odpočítalo
			warns = append(warns, vatreturn.Warning{Doc: v.Name, Kind: "vehicle", ID: v.ID,
				Message: "Zdanenie súkromných jázd: nie je známa DPH z obstarania vozidla, preto sa obstarávacia cena do základu neráta. Zadajte ju pri vozidle (DPH z obstarania vozidla) alebo zvoľte „Rátať aj obstarávaciu cenu: nie“"})
		}
		if !v.PrivateVAT {
			if in.Costs.Sign() > 0 {
				warns = append(warns, vatreturn.Warning{Doc: v.Name, Kind: "vehicle", ID: v.ID,
					Message: "Vozidlo má v období súkromné jazdy a náklady s plne odpočítanou DPH. Súkromné použitie sa má zdaniť (§ 9 ods. 2) — zapnite pri vozidle „Zdaňovať súkromné jazdy“, alebo pri nákupoch uplatnite iba pomerný odpočet"})
			}
			continue
		}
		if u, ok := logbook.ComputePrivateUse(in); ok {
			out = append(out, vatreturn.PrivateUse{Label: u.Vehicle, Rate: u.Rate, Base: u.Base, Tax: u.Tax, Note: u.Note})
		}
	}
	return out, warns, nil
}
