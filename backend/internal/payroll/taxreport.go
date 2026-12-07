package payroll

import "github.com/fiskus-online/fiskus/backend/internal/money"

// TaxReport sú riadky mesačného Prehľadu o zrazených a odvedených
// preddavkoch na daň (tlačivo PREHLAD) za mzdový mesiac.
type TaxReport struct {
	R00 money.Dec `json:"r00"` // zúčtované a vyplatené zdaniteľné príjmy (do súčtov nejde)
	R01 money.Dec `json:"r01"` // zrazené preddavky na daň
	R02 money.Dec `json:"r02"` // ročné zúčtovanie: + zrazené nedoplatky, − vrátené preplatky
	R04 money.Dec `json:"r04"` // r. 1 + r. 2
	R05 money.Dec `json:"r05"` // daňový bonus: − vyplatený z preddavkov, + vybratý
	R08 money.Dec `json:"r08"` // odvodová povinnosť: r. 4 + r. 5
	// rekapitulácia daňového bonusu na deti (§ 33)
	A money.Dec `json:"a"` // vyplatený spolu
	B money.Dec `json:"b"` // z toho z úhrnu zrazených preddavkov
	C money.Dec `json:"c"` // z toho z prostriedkov zamestnávateľa
	// Refund je suma, o ktorej poukázanie žiada III. časť prehľadu (riadok C,
	// keď je v nastaveniach účet na vrátenie); dopĺňa ju aplikácia.
	Refund money.Dec `json:"refund"`
}

// NewTaxReport zostaví prehľad z výsledkov miezd mesiaca. Daňový bonus
// sa vypláca z úhrnu preddavkov všetkých zamestnancov; čo preddavky
// nepokryjú, platí zamestnávateľ zo svojho (riadok C) a môže si to pýtať
// od správcu dane.
func NewTaxReport(results []Result) TaxReport {
	var t TaxReport
	recovered := money.Zero
	for _, r := range results {
		t.R00 = t.R00.Add(r.Gross)
		t.R01 = t.R01.Add(r.Tax)
		t.R02 = t.R02.Add(r.SettleTax)
		t.A = t.A.Add(r.TaxBonus)
		if r.SettleBonus.Sign() > 0 {
			t.A = t.A.Add(r.SettleBonus)
		} else {
			recovered = recovered.Add(r.SettleBonus.Neg())
		}
	}
	t.R04 = t.R01.Add(t.R02)
	pool := maxDec(money.Zero, t.R04.Add(recovered))
	t.B = t.A
	if t.B.Cmp(pool) > 0 {
		t.B = pool
	}
	t.C = t.A.Sub(t.B)
	t.R05 = recovered.Sub(t.B)
	t.R08 = t.R04.Add(t.R05)
	return t
}

// AnnualReport je I. a III. časť ročného Hlásenia o vyúčtovaní dane
// (tlačivo HLASENIE): súčet mesačných prehľadov roka.
type AnnualReport struct {
	R00 money.Dec `json:"r00"` // zúčtované a vyplatené zdaniteľné príjmy
	R01 money.Dec `json:"r01"` // zrazené preddavky na daň
	R02 money.Dec `json:"r02"` // z ročného zúčtovania: + nedoplatky, − preplatky
	R04 money.Dec `json:"r04"` // daň: r. 1 + r. 2
	R05 money.Dec `json:"r05"` // daňový bonus: − vyplatený, + vybratý
	R08 money.Dec `json:"r08"` // odvodová povinnosť: r. 4 + r. 5
	R09 money.Dec `json:"r09"` // odvedené preddavky za celý rok
	R10 money.Dec `json:"r10"` // preplatok: r. 8 − r. 9 < 0
	R11 money.Dec `json:"r11"` // nedoplatok: r. 8 − r. 9 > 0
	A   money.Dec `json:"a"`   // daňový bonus vyplatený spolu
	B   money.Dec `json:"b"`   // z toho z úhrnu zrazených preddavkov
	C   money.Dec `json:"c"`   // z toho z prostriedkov zamestnávateľa
}

// NewAnnualReport sčíta mesačné prehľady. Odvedené preddavky (r. 9) sú
// podľa prehľadov — súčet mesačných odvodov; paid ich nahradí sumou, ktorú
// zamestnávateľ naozaj odviedol.
func NewAnnualReport(months []TaxReport, paid *money.Dec) AnnualReport {
	var t AnnualReport
	for _, m := range months {
		t.R00, t.R01, t.R02 = t.R00.Add(m.R00), t.R01.Add(m.R01), t.R02.Add(m.R02)
		t.R05, t.R09 = t.R05.Add(m.R05), t.R09.Add(m.R08)
		t.A, t.B, t.C = t.A.Add(m.A), t.B.Add(m.B), t.C.Add(m.C)
	}
	t.R04 = t.R01.Add(t.R02)
	t.R08 = t.R04.Add(t.R05)
	if paid != nil {
		t.R09 = paid.RoundCents()
	}
	if d := t.R08.Sub(t.R09); d.Sign() < 0 {
		t.R10 = d
	} else {
		t.R11 = d
	}
	return t
}
