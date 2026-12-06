package payroll

import "fmt"

// CompMonths je zákonná lehota na poskytnutie náhradného voľna za nadčas:
// do uplynutia štyroch kalendárnych mesiacov po mesiaci nadčasu, ak sa
// nedohodne iný termín (§ 121 ods. 4 ZP).
const CompMonths = 4

// MaxCompMonths je najdlhšia lehota, ktorú možno nastaviť.
const MaxCompMonths = 36

// CompRules sú pravidlá firmy pre náhradné voľno za nadčas — to, čo zákon
// necháva na dohodu.
type CompRules struct {
	// PayNow: mzda za nadčas kompenzovaný voľnom sa pri mesačnej mzde vyplatí
	// už v mesiaci nadčasu a čerpané voľno je bez mzdy (mzda sa kráti).
	// Bez toho sa v mesiaci nadčasu nevyplatí a pri čerpaní voľna sa mesačná
	// mzda nekráti. Pri hodinovej mzde na tom nezáleží.
	PayNow bool `json:"payNow"`
	// Months je lehota na čerpanie v kalendárnych mesiacoch po mesiaci
	// nadčasu; 0 = zákonná (CompMonths).
	Months int `json:"months"`
}

// Normal doplní zákonnú lehotu namiesto nuly.
func (c CompRules) Normal() CompRules {
	if c.Months == 0 {
		c.Months = CompMonths
	}
	return c
}

// Check vráti chyby podľa poľa (comp.months).
func (c CompRules) Check() map[string]string {
	out := map[string]string{}
	if c.Months < 0 || c.Months > MaxCompMonths {
		out["comp.months"] = fmt.Sprintf("Zadajte 1 až %d mesiacov; prázdne = zákonné %d", MaxCompMonths, CompMonths)
	}
	return out
}
