package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/calendar"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// sickLookahead je, koľko dní za koncom mesiaca sa hľadá koniec PN; PN,
// ktorá v dochádzke pokračuje ďalej, ostane bez konca („trvá“).
const sickLookahead = 62

// sickLookback je, ako ďaleko dozadu sa hľadá prvý deň PN (tri roky).
const sickLookback = 3 * 366

// sickSpells zloží z celodenných PN v dochádzke obdobia PN zasahujúce do
// mesiaca. Dni PN, medzi ktorými sú iba dni pracovného pokoja, patria do
// jednej PN (víkend medzi piatkom a pondelkom ju nepreruší). Prvý deň sa
// hľadá aj v predchádzajúcich mesiacoch — od neho sa rátajú dni náhrady
// príjmu. Koniec je posledný deň PN zapísaný v dochádzke.
func sickSpells(y, m int, sick func(invoice.Date) (bool, error), days *calendar.Days) ([]payroll.SickSpell, error) {
	first, last := monthBounds(y, m)
	var out []payroll.SickSpell
	var covered invoice.Date
	have := false
	for d := first; !d.After(last); d = d.AddDays(1) {
		if have && !d.After(covered) {
			continue
		}
		on, err := sick(d)
		if err != nil {
			return nil, err
		}
		if !on {
			continue
		}
		start := d
		for x, n := d.AddDays(-1), 0; n < sickLookback; x, n = x.AddDays(-1), n+1 {
			on, err := sick(x)
			if err != nil {
				return nil, err
			}
			if on {
				start = x
			} else if days.Workday(x) {
				break
			}
		}
		end, open := d, false
		limit := last.AddDays(sickLookahead)
		for x := d.AddDays(1); ; x = x.AddDays(1) {
			if x.After(limit) {
				open = true
				break
			}
			on, err := sick(x)
			if err != nil {
				return nil, err
			}
			if on {
				end = x
			} else if days.Workday(x) {
				break
			}
		}
		s := payroll.SickSpell{Start: start.String()}
		if !open {
			s.End = end.String()
		}
		out = append(out, s)
		covered, have = end, true
		if open {
			break
		}
	}
	return out, nil
}

// sickLookup vráti funkciu, ktorá povie, či má zamestnanec v daný deň
// v dochádzke celodennú PN; mesiace dochádzky načíta, až keď ich treba.
func (a *App) sickLookup(ctx context.Context, cid int64) func(emp int64) func(invoice.Date) (bool, error) {
	months := map[string]map[int64]map[string]bool{}
	return func(emp int64) func(invoice.Date) (bool, error) {
		return func(d invoice.Date) (bool, error) {
			ym := ymOf(d.Year(), int(d.Month()))
			mo, ok := months[ym]
			if !ok {
				am, err := a.attendanceEvents(ctx, cid, ym)
				if err != nil {
					return false, err
				}
				mo = map[int64]map[string]bool{}
				for _, ab := range am.Absences {
					if ab.Kind != attendance.Sick || !ab.WholeDay() {
						continue
					}
					if mo[ab.EmployeeID] == nil {
						mo[ab.EmployeeID] = map[string]bool{}
					}
					mo[ab.EmployeeID][ab.Date] = true
				}
				months[ym] = mo
			}
			return mo[emp][d.String()], nil
		}
	}
}

// spellsOverlap povie, či sa dve PN prekrývajú (PN bez konca trvá).
func spellsOverlap(a, b payroll.SickSpell) bool {
	return (a.End == "" || b.Start <= a.End) && (b.End == "" || a.Start <= b.End)
}

// mergeSick pridá k PN zadaným vo mzdách tie z dochádzky, ktoré tam ešte nie
// sú. PN, ktorá sa s niektorou zadanou prekrýva, sa nepridá — vo mzdách
// mohol používateľ upraviť jej koniec podľa potvrdenia o PN.
func mergeSick(have, att []payroll.SickSpell) (out []payroll.SickSpell, added int) {
	out = append(out, have...)
	for _, s := range att {
		clash := false
		for _, h := range have {
			if spellsOverlap(h, s) {
				clash = true
				break
			}
		}
		if !clash {
			out = append(out, s)
			added++
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out, added
}

// sickSpellText je „7. 12. 2026 – 11. 12. 2026“ alebo „od 7. 12. 2026 (trvá)“.
func sickSpellText(s payroll.SickSpell) string {
	start, err := invoice.ParseDate(s.Start)
	if err != nil {
		return s.Start
	}
	if s.End == "" {
		return fmt.Sprintf("od %s (trvá)", start.Display())
	}
	end, err := invoice.ParseDate(s.End)
	if err != nil || s.End == s.Start {
		return start.Display()
	}
	return start.Display() + " – " + end.Display()
}
