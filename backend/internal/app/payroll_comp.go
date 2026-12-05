package app

import (
	"context"
	"fmt"

	"github.com/fiskus-online/fiskus/backend/internal/attendance"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// CompDeadlineMonths: náhradné voľno za nadčas treba poskytnúť najneskôr do
// uplynutia štyroch kalendárnych mesiacov po mesiaci nadčasu (§ 121 ods. 4
// ZP), ak sa nedohodne iný termín; inak patrí zvýhodnenie (§ 121 ods. 5).
const CompDeadlineMonths = 4

// compHistoryMonths je, ako ďaleko dozadu sa sleduje náhradné voľno.
const compHistoryMonths = 24

// CompTime je stav náhradného voľna za nadčas zamestnanca ku koncu mesiaca:
// nárok z miezd (hodiny nadčasu za náhradné voľno), čerpanie z dochádzky.
type CompTime struct {
	Earned money.Dec `json:"earned"` // nárok za sledované obdobie
	Taken  money.Dec `json:"taken"`  // čerpané (dochádzka, náhradné voľno)
	Left   money.Dec `json:"left"`   // ostáva vyčerpať
	// Overdue: z toho po lehote 4 mesiacov — patrí za ne zvýhodnenie
	Overdue money.Dec `json:"overdue"`
	// Due je mesiac (RRRR-MM), do konca ktorého treba vyčerpať najstarší
	// nevyčerpaný nárok; prázdne, ak nič neostáva alebo je už po lehote.
	Due string `json:"due,omitempty"`
}

// compBalance spáruje nárok a čerpanie od najstaršieho mesiaca. earned
// a taken sú hodiny po mesiacoch od najstaršieho po aktuálny (posledný
// prvok); čerpanie sa odpočíta od najstaršieho nároku. Nárok starší ako
// CompDeadlineMonths, ktorý ostal nevyčerpaný, je po lehote.
func compBalance(months []string, earned, taken []money.Dec) CompTime {
	var c CompTime
	left := make([]money.Dec, len(earned))
	var pool money.Dec
	for i := range earned {
		c.Earned = c.Earned.Add(earned[i])
		c.Taken = c.Taken.Add(taken[i])
		left[i] = earned[i]
		pool = pool.Add(taken[i])
	}
	for i := range left {
		use := left[i]
		if pool.Cmp(use) < 0 {
			use = pool
		}
		left[i] = left[i].Sub(use)
		pool = pool.Sub(use)
	}
	last := len(left) - 1
	for i, l := range left {
		if l.Sign() <= 0 {
			continue
		}
		c.Left = c.Left.Add(l)
		if last-i > CompDeadlineMonths {
			c.Overdue = c.Overdue.Add(l)
		} else if c.Due == "" && i < len(months) {
			c.Due = shiftYM(months[i], CompDeadlineMonths)
		}
	}
	return c
}

// compTimes vráti funkciu, ktorá zistí stav náhradného voľna zamestnanca ku
// koncu mesiaca; cur sú vstupy práve počítaného mesiaca (ešte neuložené).
// Mesiace miezd a dochádzky načíta iba raz, až keď ich treba.
func (a *App) compTimes(ctx context.Context, cid int64, year, month int) func(e payroll.Employee, cur payroll.Input) (*CompTime, error) {
	type monthData struct {
		earned map[int64]money.Dec
		abs    []attendance.Absence
	}
	var months []string
	var data []monthData
	loaded := false
	load := func() error {
		ym := ymOf(year, month)
		for i := compHistoryMonths; i >= 0; i-- {
			months = append(months, shiftYM(ym, -i))
		}
		for _, mo := range months {
			var y, m int
			if _, err := fmt.Sscanf(mo, "%d-%d", &y, &m); err != nil {
				return err
			}
			d := monthData{earned: map[int64]money.Dec{}}
			if mo != ym {
				var pm PayrollMonth
				if _, err := a.loadJSON(ctx, payrollKey(cid, y, m), &pm); err != nil {
					return err
				}
				for _, in := range pm.Inputs {
					d.earned[in.EmployeeID] = in.OvertimeCompHours
				}
			}
			am, err := a.attendanceEvents(ctx, cid, mo)
			if err != nil {
				return err
			}
			d.abs = am.Absences
			data = append(data, d)
		}
		loaded = true
		return nil
	}
	return func(e payroll.Employee, cur payroll.Input) (*CompTime, error) {
		if !loaded {
			if err := load(); err != nil {
				return nil, err
			}
		}
		whole := wholeDayMinutes(e)
		earned := make([]money.Dec, len(data))
		taken := make([]money.Dec, len(data))
		any := false
		for i, d := range data {
			earned[i] = d.earned[e.ID]
			if i == len(data)-1 {
				earned[i] = cur.OvertimeCompHours
			}
			mins := 0
			for _, ab := range d.abs {
				if ab.EmployeeID != e.ID || ab.Kind != attendance.CompTime {
					continue
				}
				if ab.WholeDay() {
					mins += whole
				} else {
					mins += ab.Minutes
				}
			}
			taken[i] = attendanceHours(mins)
			any = any || earned[i].Sign() > 0 || mins > 0
		}
		if !any {
			return nil, nil
		}
		c := compBalance(months, earned, taken)
		return &c, nil
	}
}
