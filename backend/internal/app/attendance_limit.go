package app

import (
	"context"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// limitedKinds sú neprítomnosti s ročným limitom plateného voľna; každá má
// vlastný limit.
var limitedKinds = []attendance.AbsenceKind{attendance.Doctor, attendance.Escort}

// AbsenceLimit je čerpanie plateného voľna s ročným limitom v mesiaci.
// Limit je počet dní (zákonných 7 alebo vyšší z nastavenia firmy) denného
// pracovného času zamestnanca; čerpá sa postupne od
// začiatku roka, takže čas nad limit ostane bez náhrady mzdy.
type AbsenceLimit struct {
	Kind          attendance.AbsenceKind `json:"kind"`
	Days          int                    `json:"days"` // limit v dňoch
	LimitMinutes  int                    `json:"limitMinutes"`
	BeforeMinutes int                    `json:"beforeMinutes"` // v roku pred týmto mesiacom
	MonthMinutes  int                    `json:"monthMinutes"`  // v tomto mesiaci
	PaidMinutes   int                    `json:"paidMinutes"`   // z mesiaca s náhradou mzdy
	OverMinutes   int                    `json:"overMinutes"`   // z mesiaca nad limit
}

// absenceLimit rozdelí neprítomnosť mesiaca na časť v limite a nad limit.
func absenceLimit(kind attendance.AbsenceKind, limitDays, dayMinutes, before, month int) AbsenceLimit {
	l := AbsenceLimit{Kind: kind, Days: limitDays, LimitMinutes: limitDays * dayMinutes, BeforeMinutes: before, MonthMinutes: month}
	left := l.LimitMinutes - before
	if left < 0 {
		left = 0
	}
	l.PaidMinutes = month
	if l.PaidMinutes > left {
		l.PaidMinutes = left
	}
	l.OverMinutes = month - l.PaidMinutes
	return l
}

// absenceBefore vráti funkciu, ktorá spočíta minúty neprítomnosti zamestnanca
// daného dôvodu od januára do mesiaca pred month; mesiace načíta iba raz.
func (a *App) absenceBefore(ctx context.Context, cid int64, year, month int) func(e payroll.Employee, kind attendance.AbsenceKind) (int, error) {
	var months []attendanceMonth
	loaded := false
	return func(e payroll.Employee, kind attendance.AbsenceKind) (int, error) {
		if !loaded {
			for mo := 1; mo < month; mo++ {
				am, err := a.attendanceEvents(ctx, cid, ymOf(year, mo))
				if err != nil {
					return 0, err
				}
				months = append(months, am)
			}
			loaded = true
		}
		whole, n := wholeDayMinutes(e), 0
		for _, am := range months {
			for _, ab := range am.Absences {
				if ab.EmployeeID != e.ID || ab.Kind != kind {
					continue
				}
				if ab.WholeDay() {
					n += whole
				} else {
					n += ab.Minutes
				}
			}
		}
		return n, nil
	}
}
