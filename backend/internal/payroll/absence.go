package payroll

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// Náhrady pri neprítomnosti: náhrada mzdy za dovolenku (a sviatok pri
// hodinovej mzde) v sume priemerného zárobku (§ 116, § 122, § 134
// Zákonníka práce) a náhrada príjmu pri dočasnej pracovnej neschopnosti
// (zákon č. 462/2003 Z. z.): 1. až 3. deň 25 %, 4. až 14. deň 55 % denného
// vymeriavacieho základu za kalendárne dni.

// SickSpell je dočasná pracovná neschopnosť; Start je prvý deň PN (aj
// v predchádzajúcom mesiaci), End posledný deň (prázdne = trvá ďalej).
type SickSpell struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// Absence dopĺňa aplikácia pred výpočtom (neukladá sa): fond pracovného
// času, hodiny PN, priemerný zárobok a náhrada príjmu za PN v mesiaci.
type Absence struct {
	FundHours money.Dec // fond pracovného času mesiaca (mesačná mzda)
	// CompOffHours je čerpané náhradné voľno bez mzdy (iba pri pravidle
	// „mzda za nadčas hneď“); kráti mesačnú mzdu ako iná neprítomnosť.
	CompOffHours money.Dec
	SickHours    money.Dec // pracovné hodiny PN v mesiaci
	AvgHourly    money.Dec // priemerný hodinový zárobok (§ 134 ZP)
	AvgNote      string
	SickPay      money.Dec // náhrada príjmu za dni PN v mesiaci
	SickDays     int       // dni PN, za ktoré patrí náhrada
	DVZ          money.Dec // denný vymeriavací základ (prvá PN v mesiaci)
	DVZNote      string
}

// AvgHourly je priemerný hodinový zárobok: mzda za odpracovaný čas /
// odpracované hodiny, na 4 desatinné miesta.
func AvgHourly(wage, hours money.Dec) money.Dec {
	if hours.Sign() <= 0 {
		return money.Zero
	}
	return wage.MulRatio(money.FromInt(1), hours)
}

// DailyBase je denný vymeriavací základ: úhrn vymeriavacích základov /
// počet dní, zaokrúhlený na 4 desatinné miesta nadol (§ 8 ods. 8 zákona
// č. 462/2003 Z. z.), najviac max.
func DailyBase(sum money.Dec, days int, max money.Dec) money.Dec {
	if days <= 0 || sum.Sign() <= 0 {
		return money.Zero
	}
	d := money.FromRaw(sum.Raw() / int64(days))
	if max.Sign() > 0 && d.Cmp(max) > 0 {
		return max
	}
	return d
}

// SickPayAmount je náhrada príjmu za low dní s 25 % a high dní s 55 % DVZ,
// zaokrúhlená na eurocenty nahor (§ 10 ods. 2 zákona č. 462/2003 Z. z.).
func SickPayAmount(dvz money.Dec, low, high int) money.Dec {
	pct := int64(25*low + 55*high)
	if pct == 0 || dvz.Sign() <= 0 {
		return money.Zero
	}
	// dvz.Raw() × pct / 100 v jednotkách 0,0001 €, nahor na centy (100 jednotiek)
	n := new(big.Int).Mul(big.NewInt(dvz.Raw()), big.NewInt(pct))
	den := big.NewInt(100 * 100)
	q, r := new(big.Int).QuoRem(n, den, new(big.Int))
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	return money.FromRaw(q.Int64() * 100)
}

// SickDayRates rozdelí deň PN podľa poradia: 1 = 25 %, 2 = 55 %, 0 = bez
// náhrady od zamestnávateľa (od 15. dňa platí nemocenské Sociálna poisťovňa).
func SickDayRates(index, maxDay int) int {
	switch {
	case index < 1:
		return 0
	case index <= 3:
		return 1
	case index <= maxDay:
		return 2
	}
	return 0
}

// applyAbsence upraví základnú mzdu, náhradu mzdy a náhradu príjmu podľa
// hodín dovolenky a PN.
func applyAbsence(e Employee, in Input, rules WageRules, r *Result) (leave money.Dec, err error) {
	leave = in.Leave
	a := in.Abs
	if in.LeaveHours.Sign() > 0 {
		avg := in.AvgHourly
		note := "zadaný ručne"
		if avg.IsZero() {
			avg, note = a.AvgHourly, a.AvgNote
		}
		if avg.Sign() <= 0 {
			return leave, fmt.Errorf("chýba priemerný hodinový zárobok na náhradu mzdy — zadajte ho ručne")
		}
		pay := avg.Mul(in.LeaveHours).RoundCents()
		leave = leave.Add(pay)
		r.AvgHourly, r.LeavePay = avg, pay
		r.Notes = append(r.Notes, fmt.Sprintf("Náhrada mzdy %s h × %s € (priemerný zárobok, %s) = %s €.",
			in.LeaveHours.Display(), Dec4(avg), note, pay.Display()))
	}
	// prekážky v práci s náhradou mzdy (§ 141 ZP): lekár, sprevádzanie
	if in.ObstacleHours.Sign() > 0 {
		if e.Contract.Agreement() {
			return leave, fmt.Errorf("pri dohode náhrada mzdy za prekážky v práci nepatrí")
		}
		avg := in.AvgHourly
		note := "zadaný ručne"
		if avg.IsZero() {
			avg, note = a.AvgHourly, a.AvgNote
		}
		if avg.Sign() <= 0 {
			return leave, fmt.Errorf("chýba priemerný hodinový zárobok na náhradu mzdy — zadajte ho ručne")
		}
		pay := avg.Mul(in.ObstacleHours).RoundCents()
		leave = leave.Add(pay)
		r.AvgHourly, r.ObstaclePay = avg, pay
		r.Notes = append(r.Notes, fmt.Sprintf("Náhrada mzdy za prekážky v práci %s h × %s € (priemerný zárobok, %s) = %s €.",
			in.ObstacleHours.Display(), Dec4(avg), note, pay.Display()))
	}
	// vážne prevádzkové dôvody (§ 142 ods. 4 ZP): náhrada mzdy v dohodnutom
	// percente priemerného zárobku, najmenej 60 %
	if in.DowntimeHours.Sign() > 0 {
		if e.Contract.Agreement() {
			return leave, fmt.Errorf("pri dohode náhrada mzdy z vážnych prevádzkových dôvodov nepatrí")
		}
		avg := in.AvgHourly
		note := "zadaný ručne"
		if avg.IsZero() {
			avg, note = a.AvgHourly, a.AvgNote
		}
		if avg.Sign() <= 0 {
			return leave, fmt.Errorf("chýba priemerný hodinový zárobok na náhradu mzdy — zadajte ho ručne")
		}
		pct := rules.Normal().DowntimePercent
		pay := avg.Mul(in.DowntimeHours).MulRatio(money.FromInt(int64(pct)), money.FromInt(100)).RoundCents()
		leave = leave.Add(pay)
		r.AvgHourly, r.DowntimePay = avg, pay
		r.Notes = append(r.Notes, fmt.Sprintf("Náhrada mzdy z vážnych prevádzkových dôvodov %s h × %s € × %d %% (priemerný zárobok, %s) = %s €.",
			in.DowntimeHours.Display(), Dec4(avg), pct, note, pay.Display()))
	}
	// mesačná mzda patrí len za odpracovaný čas: dovolenka, prekážky v práci a PN ju krátia
	if !e.Hourly && in.Base.IsZero() && a.FundHours.Sign() > 0 {
		off := in.LeaveHours.Add(in.ObstacleHours).Add(in.DowntimeHours).Add(a.SickHours).Add(a.CompOffHours)
		if off.Sign() > 0 {
			worked := maxDec(money.Zero, a.FundHours.Sub(off))
			r.BaseWage = e.Wage.MulRatio(worked, a.FundHours).RoundCents()
			r.Notes = append(r.Notes, fmt.Sprintf("Základná mzda za odpracované %s z %s h fondu pracovného času.",
				worked.Display(), a.FundHours.Display()))
		}
	}
	if a.SickDays > 0 {
		r.SickDays, r.DVZ = a.SickDays, a.DVZ
		r.Notes = append(r.Notes, fmt.Sprintf("Náhrada príjmu pri PN za %s z DVZ %s € (%s) = %s €.",
			daysWord(a.SickDays), Dec4(a.DVZ), a.DVZNote, a.SickPay.Display()))
	}
	return leave, nil
}

// SickInsured: zamestnanec je nemocensky poistený, teda má nárok na náhradu
// príjmu pri PN (§ 2 zákona č. 462/2003 Z. z.).
func SickInsured(e Employee) bool { return applies(FundSickness, e) }

// Dec4 zobrazí sumu so 4 desatinnými miestami (priemerný zárobok, DVZ).
func Dec4(d money.Dec) string {
	s := d.String()
	whole, frac, _ := strings.Cut(s, ".")
	return whole + "," + (frac + "0000")[:4]
}

func daysWord(n int) string {
	switch {
	case n == 1:
		return "1 deň"
	case n >= 2 && n <= 4:
		return fmt.Sprintf("%d dni", n)
	}
	return fmt.Sprintf("%d dní", n)
}
