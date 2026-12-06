package payroll

import "github.com/fiskus-online/fiskus/backend/internal/money"

// Zákonné mzdové zvýhodnenia podľa Zákonníka práce v percentách
// minimálnej mzdy v eurách za hodinu (Params.MinHourly):
// nočná práca § 123 ods. 1, sobota § 122a ods. 1, nedeľa § 122b ods. 1.
// Práca vo sviatok: zamestnancovi 100 % priemerného zárobku (§ 122 ods. 1),
// pri dohode minimálna mzda za hodinu (§ 223 ods. 2).
const (
	NightPercent    = 40
	SaturdayPercent = 50
	SundayPercent   = 100
)

// SurchargeHours sú hodiny práce, za ktoré patrí mzdové zvýhodnenie.
type SurchargeHours struct {
	Night    money.Dec `json:"night"`
	Saturday money.Dec `json:"saturday"`
	Sunday   money.Dec `json:"sunday"`
	Holiday  money.Dec `json:"holiday"`
}

// Surcharge sú mzdové zvýhodnenia v eurách.
type Surcharge struct {
	Night    money.Dec `json:"night"`
	Saturday money.Dec `json:"saturday"`
	Sunday   money.Dec `json:"sunday"`
	Holiday  money.Dec `json:"holiday"`
	Total    money.Dec `json:"total"`
	// HolidayRate je sadzba za hodinu práce vo sviatok (priemerný zárobok
	// alebo minimálna hodinová mzda pri dohode).
	HolidayRate money.Dec `json:"holidayRate"`
}

// Surcharges vypočíta mzdové zvýhodnenia za hodiny h podľa sadzieb firmy
// (p.Rates; bez nich zákonné). Sumy sa zaokrúhľujú na centy nahor.
// avgHourly je priemerný hodinový zárobok zamestnanca (na sviatok).
func Surcharges(p Params, e Employee, h SurchargeHours, avgHourly money.Dec) Surcharge {
	// zákon určuje najnižšiu sumu, preto sa zaokrúhľuje nahor v prospech zamestnanca
	pct := func(hours money.Dec, percent int) money.Dec {
		if hours.Sign() <= 0 {
			return money.Zero
		}
		return p.Rules.RoundSurcharge(hours.Mul(p.MinHourly).MulRatio(money.FromInt(int64(percent)), money.FromInt(100)))
	}
	rates := p.Rates.Normal()
	s := Surcharge{
		Night:    pct(h.Night, rates.Night),
		Saturday: pct(h.Saturday, rates.Saturday),
		Sunday:   pct(h.Sunday, rates.Sunday),
	}
	s.HolidayRate = avgHourly
	if e.Contract.Agreement() {
		s.HolidayRate = p.MinHourly
	}
	if h.Holiday.Sign() > 0 && s.HolidayRate.Sign() > 0 {
		s.Holiday = p.Rules.RoundSurcharge(h.Holiday.Mul(s.HolidayRate))
	}
	s.Total = s.Night.Add(s.Saturday).Add(s.Sunday).Add(s.Holiday)
	return s
}
