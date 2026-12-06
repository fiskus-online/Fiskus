package payroll

import (
	"fmt"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// PaidLeaveDays je zákonný ročný limit pracovného voľna s náhradou mzdy na
// vyšetrenie alebo ošetrenie (§ 141 ods. 2 písm. a) ZP) a rovnaký, osobitný
// limit na sprevádzanie rodinného príslušníka (písm. c)).
const PaidLeaveDays = 7

// MaxPaidLeaveDays je najvyšší limit, ktorý možno nastaviť.
const MaxPaidLeaveDays = 60

// WageRules sú pravidlá výpočtu miezd, ktoré zákon neurčuje jednoznačne alebo
// ich firma môže mať dohodnuté výhodnejšie. Nulové hodnoty sú predvolené.
type WageRules struct {
	// OvertimeAvgFund: mzda za hodinu nadčasu pri mesačnej mzde sa počíta
	// z priemerného mesačného fondu (týždenný pracovný čas × 52 / 12)
	// namiesto fondu pracovného času daného mesiaca.
	OvertimeAvgFund bool `json:"overtimeAvgFund"`
	// RoundNearest: mzdové zvýhodnenia sa zaokrúhľujú na centy matematicky
	// namiesto nahor (v prospech zamestnanca).
	RoundNearest bool `json:"roundNearest"`
	// DoctorDays a EscortDays sú ročné limity plateného voľna na lekára a na
	// sprevádzanie v dňoch; 0 = zákonných 7.
	DoctorDays int `json:"doctorDays"`
	EscortDays int `json:"escortDays"`
	// DowntimePercent je náhrada mzdy pri vážnych prevádzkových dôvodoch
	// (§ 142 ods. 4 ZP) v percentách priemerného zárobku podľa dohody so
	// zástupcami zamestnancov; 0 = zákonných najmenej 60 %.
	DowntimePercent int `json:"downtimePercent"`
}

// MinDowntimePercent je najnižšia náhrada mzdy pri vážnych prevádzkových
// dôvodoch (§ 142 ods. 4 ZP).
const MinDowntimePercent = 60

// Normal doplní zákonné limity namiesto núl.
func (w WageRules) Normal() WageRules {
	if w.DoctorDays == 0 {
		w.DoctorDays = PaidLeaveDays
	}
	if w.EscortDays == 0 {
		w.EscortDays = PaidLeaveDays
	}
	if w.DowntimePercent == 0 {
		w.DowntimePercent = MinDowntimePercent
	}
	return w
}

// Check vráti chyby podľa poľa (rules.doctorDays, rules.escortDays).
func (w WageRules) Check() map[string]string {
	out := map[string]string{}
	for name, v := range map[string]int{"rules.doctorDays": w.DoctorDays, "rules.escortDays": w.EscortDays} {
		if v != 0 && (v < PaidLeaveDays || v > MaxPaidLeaveDays) {
			out[name] = fmt.Sprintf("Najmenej %d dní (zákon), najviac %d", PaidLeaveDays, MaxPaidLeaveDays)
		}
	}
	if v := w.DowntimePercent; v != 0 && (v < MinDowntimePercent || v > 100) {
		out["rules.downtimePercent"] = fmt.Sprintf("Najmenej %d %% (zákon), najviac 100 %%", MinDowntimePercent)
	}
	return out
}

// RoundSurcharge zaokrúhli mzdové zvýhodnenie na centy podľa pravidla firmy.
func (w WageRules) RoundSurcharge(d money.Dec) money.Dec {
	if w.RoundNearest {
		return d.RoundCents()
	}
	return d.CeilCents()
}
