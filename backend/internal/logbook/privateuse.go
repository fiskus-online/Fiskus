package logbook

import (
	"fmt"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/vat"
)

// Zdanenie súkromného použitia vozidla, pri ktorom platiteľ odpočítal daň
// v plnej výške (§ 9 ods. 2 zákona o DPH): použitie na iný účel ako na
// podnikanie je dodanie služby za protihodnotu. Daň sa uplatní za každé
// zdaňovacie obdobie, v ktorom bolo vozidlo takto použité; základom dane sú
// náklady na službu (§ 22 ods. 5). Do nákladov patria tie, pri ktorých bola
// daň odpočítaná — prevádzka (PHM, servis, pneumatiky, nájom) a pomerná časť
// obstarávacej ceny vozidla rozložená na obdobie úpravy odpočítanej dane
// (5 rokov, § 54d). Náklady bez dane (poistenie, diaľničná známka kúpená
// bez DPH, daň z motorových vozidiel) do základu nepatria.
//
// Pri vozidle s odpočtom obmedzeným na 50 % (§ 85n) sa súkromné použitie
// nezdaňuje — obmedzenie ho nahrádza.

// PrivateAcq je spôsob, akým sa do základu dane zahrnie obstarávacia cena.
type PrivateAcq string

const (
	// AcqFiveYears: 1/60 obstarávacej ceny za každý mesiac počas 5 rokov
	// od prvotného použitia (predvolené).
	AcqFiveYears PrivateAcq = ""
	// AcqNone: obstarávacia cena sa do základu nezahŕňa (daň z kúpy nebola
	// odpočítaná, vozidlo je prenajaté alebo je staršie ako 5 rokov).
	AcqNone PrivateAcq = "none"
)

// AcqMonths je počet mesiacov, na ktoré sa rozkladá obstarávacia cena.
const AcqMonths = 12 * AdjustPeriod

// PrivateUseInput sú údaje jedného vozidla za zdaňovacie obdobie.
type PrivateUseInput struct {
	Vehicle  Vehicle
	From, To invoice.Date // zdaňovacie obdobie (prvý a posledný deň)
	// KmBusiness a KmPrivate sú kilometre z knihy jázd v období.
	KmBusiness, KmPrivate int64
	// Costs sú náklady na prevádzku v období bez DPH, pri ktorých bola daň
	// odpočítaná v plnej výške.
	Costs money.Dec
	// Acquisition je obstarávacia cena bez DPH (daň odpočítaná v plnej
	// výške), FirstUse prvotné použitie vozidla.
	Acquisition money.Dec
	FirstUse    invoice.Date
	Rate        vat.Rate // základná sadzba dane na konci obdobia
}

// PrivateUse je daň zo súkromného použitia vozidla za zdaňovacie obdobie.
type PrivateUse struct {
	VehicleID int64     `json:"vehicleId"`
	Vehicle   string    `json:"vehicle"`
	KmPrivate int64     `json:"kmPrivate"`
	KmTotal   int64     `json:"kmTotal"`
	Share     money.Dec `json:"share"` // podiel súkromných km v %
	Costs     money.Dec `json:"costs"` // náklady na prevádzku v období
	// AcqPart je časť obstarávacej ceny pripadajúca na obdobie, AcqMonths
	// počet mesiacov obdobia v rámci 5 rokov od prvotného použitia.
	AcqPart   money.Dec `json:"acqPart"`
	AcqMonths int       `json:"acqMonths"`
	Base      money.Dec `json:"base"`
	Rate      vat.Rate  `json:"rate"`
	Tax       money.Dec `json:"tax"`
	Note      string    `json:"note"`
}

// acqMonthsIn spočíta mesiace obdobia, ktoré patria do 60 mesiacov od
// mesiaca prvotného použitia.
func acqMonthsIn(first, from, to invoice.Date) int {
	if first.IsZero() {
		return 0
	}
	idx := func(d invoice.Date) int { return d.Year()*12 + d.Month() - 1 }
	a, b := idx(from), idx(to)
	if s := idx(first); s > a {
		a = s
	}
	if e := idx(first) + AcqMonths - 1; e < b {
		b = e
	}
	if b < a {
		return 0
	}
	return b - a + 1
}

// ComputePrivateUse vypočíta daň zo súkromného použitia vozidla za obdobie;
// ok = false, ak v období nie je čo zdaniť.
func ComputePrivateUse(in PrivateUseInput) (PrivateUse, bool) {
	v := in.Vehicle
	label := v.Name
	if v.Plate != "" {
		label += " (" + v.Plate + ")"
	}
	total := in.KmBusiness + in.KmPrivate
	out := PrivateUse{VehicleID: v.ID, Vehicle: label, KmPrivate: in.KmPrivate, KmTotal: total, Rate: in.Rate, Costs: in.Costs.RoundCents()}
	if !v.PrivateVAT || in.KmPrivate <= 0 || total <= 0 {
		return out, false
	}
	out.Share = pct(in.KmPrivate, total)
	if v.PrivateAcq != AcqNone && in.Acquisition.Sign() > 0 {
		out.AcqMonths = acqMonthsIn(in.FirstUse, in.From, in.To)
		out.AcqPart = in.Acquisition.MulRatio(money.FromInt(int64(out.AcqMonths)), money.FromInt(AcqMonths)).RoundCents()
	}
	costs := out.Costs.Add(out.AcqPart)
	if costs.Sign() <= 0 {
		return out, false
	}
	out.Base = costs.MulRatio(money.FromInt(in.KmPrivate), money.FromInt(total)).RoundCents()
	out.Tax = out.Base.MulRatio(money.FromInt(int64(in.Rate)), money.FromInt(100)).RoundCents()
	out.Note = fmt.Sprintf("súkromne %d z %d km (%s %%); náklady %s €", in.KmPrivate, total, out.Share.Display(), out.Costs.Display())
	if out.AcqMonths > 0 {
		out.Note += fmt.Sprintf(" + %d/%d obstarávacej ceny %s €", out.AcqMonths, AcqMonths, out.AcqPart.Display())
	}
	return out, !out.Base.IsZero()
}
