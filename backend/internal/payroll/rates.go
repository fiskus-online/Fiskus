package payroll

import "fmt"

// Rates sú sadzby mzdových zvýhodnení firmy v percentách: nočná práca,
// sobota a nedeľa z minimálnej mzdy za hodinu, nadčas z priemerného zárobku.
// Nula znamená zákonnú sadzbu.
type Rates struct {
	Night    int `json:"night"`
	Saturday int `json:"saturday"`
	Sunday   int `json:"sunday"`
	Overtime int `json:"overtime"`
}

// DefaultRates sú zákonné sadzby: § 123 ods. 1, § 122a ods. 1, § 122b ods. 1
// a § 121 ods. 1 Zákonníka práce.
func DefaultRates() Rates {
	return Rates{Night: NightPercent, Saturday: SaturdayPercent, Sunday: SundayPercent, Overtime: OvertimePercent}
}

// MinRates sú najnižšie sadzby, ktoré zákon pripúšťa dohodnúť pri pravidelnej
// práci v noci, v sobotu a v nedeľu (§ 123 ods. 2, § 122a ods. 2, § 122b
// ods. 2 ZP); pri nadčase nižšia sadzba nie je.
func MinRates() Rates { return Rates{Night: 35, Saturday: 45, Sunday: 90, Overtime: OvertimePercent} }

// MaxRate je najvyššia sadzba, ktorú možno zadať (ochrana pred preklepom).
const MaxRate = 300

// Normal doplní zákonné sadzby namiesto núl.
func (r Rates) Normal() Rates {
	d := DefaultRates()
	if r.Night == 0 {
		r.Night = d.Night
	}
	if r.Saturday == 0 {
		r.Saturday = d.Saturday
	}
	if r.Sunday == 0 {
		r.Sunday = d.Sunday
	}
	if r.Overtime == 0 {
		r.Overtime = d.Overtime
	}
	return r
}

// Custom povie, či sa sadzby líšia od zákonných.
func (r Rates) Custom() bool { return r.Normal() != DefaultRates() }

// Check vráti chyby sadzieb podľa poľa (night, saturday, sunday, overtime).
func (r Rates) Check() map[string]string {
	out := map[string]string{}
	min := MinRates()
	for _, f := range []struct {
		name     string
		val, min int
	}{{"night", r.Night, min.Night}, {"saturday", r.Saturday, min.Saturday}, {"sunday", r.Sunday, min.Sunday}, {"overtime", r.Overtime, min.Overtime}} {
		switch {
		case f.val == 0:
		case f.val < f.min:
			out[f.name] = fmt.Sprintf("Najmenej %d %% — nižšiu sadzbu zákon nepripúšťa", f.min)
		case f.val > MaxRate:
			out[f.name] = fmt.Sprintf("Najviac %d %%", MaxRate)
		}
	}
	return out
}
