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
	r.OvertimePay = in.OvertimeHours.Mul(avg).MulRatio(money.FromInt(int64(percent)), money.FromInt(100)).CeilCents()
	r.Notes = append(r.Notes, fmt.Sprintf("Zvýhodnenie za nadčas %s h × %d %% z %s € (priemerný zárobok, %s) = %s €.",
		in.OvertimeHours.Display(), percent, Dec4(avg), note, r.OvertimePay.Display()))
	if e.Hourly {
		return nil
	}
	if in.Abs.FundHours.Sign() <= 0 {
		return fmt.Errorf("chýba týždenný pracovný čas zamestnanca na mzdu za nadčas")
	}
	monthly := e.Wage
	if !in.Base.IsZero() {
		monthly = in.Base
	}
	r.OvertimeWage = monthly.MulRatio(in.OvertimeHours, in.Abs.FundHours).RoundCents()
	r.Notes = append(r.Notes, fmt.Sprintf("Mzda za nadčas %s h: %s € / %s h fondu pracovného času = %s €.",
		in.OvertimeHours.Display(), monthly.Display(), in.Abs.FundHours.Display(), r.OvertimeWage.Display()))
	return nil
}
