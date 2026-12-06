package payroll

import (
	"fmt"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// OvertimePercent je najnižšie mzdové zvýhodnenie za prácu nadčas v percentách
// priemerného zárobku (§ 121 ods. 1 ZP; pri rizikových prácach 35 %).
const OvertimePercent = 25

// applyOvertime vypočíta mzdu a mzdové zvýhodnenie za prácu nadčas (§ 121
// ods. 1 ZP): zamestnancovi patrí dosiahnutá mzda a zvýhodnenie najmenej 25 %
// priemerného zárobku (sadzba firmy p.Rates.Overtime, zaokrúhlené nahor).
//
// Pri mesačnej mzde je dosiahnutá mzda za hodinu nadčasu mesačná mzda delená
// fondom pracovného času mesiaca. Pri hodinovej mzde sú hodiny nadčasu
// súčasťou odpracovaných hodín, takže pribudne iba zvýhodnenie.
func applyOvertime(e Employee, in Input, p Params, r *Result) error {
	if in.OvertimeHours.Sign() <= 0 {
		return nil
	}
	if e.Contract.Agreement() {
		return fmt.Errorf("pri dohode sa práca nadčas nevykonáva — hodiny zadajte ako odpracované")
	}
	// hodiny, za ktoré sa čerpá náhradné voľno: bez zvýhodnenia (§ 121 ods. 3 ZP)
	comp := in.OvertimeCompHours
	if comp.Sign() < 0 || comp.Cmp(in.OvertimeHours) > 0 {
		return fmt.Errorf("hodiny nadčasu za náhradné voľno nemôžu byť vyššie než hodiny nadčasu")
	}
	rules := p.Comp.Normal()
	if comp.Sign() > 0 {
		how := "mzda za ne je v čase čerpania voľna (mesačná mzda sa vtedy nekráti)"
		switch {
		case e.Hourly:
			how = "mzdu za ne má zamestnanec v odpracovaných hodinách"
		case rules.PayNow:
			how = "mzda za ne je vyplatená teraz a čerpané voľno bude bez mzdy"
		}
		r.Notes = append(r.Notes, fmt.Sprintf("Za %s h nadčasu je dohodnuté náhradné voľno — zvýhodnenie nepatrí, %s. Voľno treba poskytnúť do %d mesiacov, inak zvýhodnenie patrí.",
			comp.Display(), how, rules.Months))
	}
	// zvýhodnenie patrí iba za hodiny bez náhradného voľna
	paid := in.OvertimeHours.Sub(comp)
	if paid.Sign() > 0 {
		avg, note := in.AvgHourly, "zadaný ručne"
		if avg.IsZero() {
			avg, note = in.Abs.AvgHourly, in.Abs.AvgNote
		}
		if avg.Sign() <= 0 {
			return fmt.Errorf("chýba priemerný hodinový zárobok na zvýhodnenie za nadčas — zadajte ho ručne")
		}
		r.AvgHourly = avg
		percent := p.Rates.Normal().Overtime
		r.OvertimePercent = percent
		r.OvertimePay = paid.Mul(avg).MulRatio(money.FromInt(int64(percent)), money.FromInt(100))
		r.OvertimePay = p.Rules.RoundSurcharge(r.OvertimePay)
		r.Notes = append(r.Notes, fmt.Sprintf("Zvýhodnenie za nadčas %s h × %d %% z %s € (priemerný zárobok, %s) = %s €.",
			paid.Display(), percent, Dec4(avg), note, r.OvertimePay.Display()))
	}
	// mzda za nadčas: pri pravidle „vyplatiť hneď“ aj za hodiny za náhradné voľno
	if rules.PayNow {
		paid = in.OvertimeHours
	}
	r.OvertimePaidHours = paid
	if e.Hourly || paid.Sign() <= 0 {
		return nil
	}
	if in.Abs.FundHours.Sign() <= 0 {
		return fmt.Errorf("chýba týždenný pracovný čas zamestnanca na mzdu za nadčas")
	}
	monthly := e.Wage
	if !in.Base.IsZero() {
		monthly = in.Base
	}
	if p.Rules.OvertimeAvgFund {
		// priemerný mesačný fond: týždenný pracovný čas × 52 / 12
		if e.Hours.Sign() <= 0 {
			return fmt.Errorf("chýba týždenný pracovný čas zamestnanca na mzdu za nadčas")
		}
		avgFund := e.Hours.MulRatio(money.FromInt(52), money.FromInt(12))
		r.OvertimeWage = monthly.MulRatio(paid, avgFund).RoundCents()
		r.Notes = append(r.Notes, fmt.Sprintf("Mzda za nadčas %s h: %s € / %s h priemerného mesačného fondu (%s h týždenne × 52 / 12) = %s €.",
			paid.Display(), monthly.Display(), avgFund.RoundCents().Display(), e.Hours.Display(), r.OvertimeWage.Display()))
		return nil
	}
	r.OvertimeWage = monthly.MulRatio(paid, in.Abs.FundHours).RoundCents()
	r.Notes = append(r.Notes, fmt.Sprintf("Mzda za nadčas %s h: %s € / %s h fondu pracovného času = %s €.",
		paid.Display(), monthly.Display(), in.Abs.FundHours.Display(), r.OvertimeWage.Display()))
	return nil
}
