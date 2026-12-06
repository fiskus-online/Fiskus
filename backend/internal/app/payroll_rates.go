package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

func payrollRatesKey(cid int64) string { return fmt.Sprintf("payroll.rates.%d", cid) }

// payrollRates načíta sadzby mzdových zvýhodnení firmy; bez nastavenia zákonné.
func (a *App) payrollRates(ctx context.Context, cid int64) (payroll.Rates, error) {
	var r payroll.Rates
	if _, err := a.loadJSON(ctx, payrollRatesKey(cid), &r); err != nil {
		return payroll.Rates{}, err
	}
	return r.Normal(), nil
}

func payrollCompKey(cid int64) string { return fmt.Sprintf("payroll.comp.%d", cid) }

// payrollComp načíta pravidlá firmy pre náhradné voľno za nadčas.
func (a *App) payrollComp(ctx context.Context, cid int64) (payroll.CompRules, error) {
	var c payroll.CompRules
	if _, err := a.loadJSON(ctx, payrollCompKey(cid), &c); err != nil {
		return payroll.CompRules{}, err
	}
	return c.Normal(), nil
}

// PayrollRatesView sú sadzby firmy so zákonnými hodnotami na porovnanie.
type PayrollRatesView struct {
	Rates   payroll.Rates `json:"rates"`
	Default payroll.Rates `json:"default"` // zákonné sadzby
	Min     payroll.Rates `json:"min"`     // najnižšie, ktoré zákon pripúšťa dohodnúť
	Custom  bool          `json:"custom"`  // líšia sa od zákonných
	// Comp sú pravidlá náhradného voľna za nadčas (lehota je vždy vyplnená).
	Comp payroll.CompRules `json:"comp"`
}

func ratesView(r payroll.Rates, c payroll.CompRules) PayrollRatesView {
	return PayrollRatesView{Rates: r.Normal(), Default: payroll.DefaultRates(), Min: payroll.MinRates(), Custom: r.Custom(), Comp: c.Normal()}
}

// SavePayrollRates uloží sadzby mzdových zvýhodnení firmy. Nulová sadzba
// znamená zákonnú. Platia pre otvorené mesiace; uzavreté sa neprepočítajú.
func (a *App) SavePayrollRates(ctx context.Context, cid int64, r payroll.Rates) (PayrollRatesView, error) {
	return a.SavePayrollRules(ctx, cid, r, nil)
}

// SavePayrollRules uloží sadzby zvýhodnení a, ak sú zadané, aj pravidlá
// náhradného voľna za nadčas (kedy sa vyplatí mzda a lehota čerpania).
// Oboje sa najprv skontroluje, až potom uloží.
func (a *App) SavePayrollRules(ctx context.Context, cid int64, r payroll.Rates, comp *payroll.CompRules) (PayrollRatesView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return PayrollRatesView{}, err
	}
	errs := r.Check()
	if comp != nil {
		for k, v := range comp.Check() {
			errs[k] = v
		}
	}
	if len(errs) > 0 {
		f := make([]invoice.FieldError, 0, len(errs))
		for field, msg := range errs {
			f = append(f, invoice.FieldError{Field: field, Message: msg})
		}
		sort.Slice(f, func(i, j int) bool { return f[i].Field < f[j].Field })
		return PayrollRatesView{}, &invoice.ValidationError{Fields: f}
	}
	before, err := a.payrollRates(ctx, cid)
	if err != nil {
		return PayrollRatesView{}, err
	}
	r = r.Normal()
	if err := a.saveJSON(ctx, payrollRatesKey(cid), r); err != nil {
		return PayrollRatesView{}, err
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "payroll_rates", 0,
		fmt.Sprintf("Sadzby mzdových zvýhodnení: noc %d %%, sobota %d %%, nedeľa %d %%, nadčas %d %%", r.Night, r.Saturday, r.Sunday, r.Overtime), before, r)
	c, err := a.payrollComp(ctx, cid)
	if err != nil {
		return PayrollRatesView{}, err
	}
	if comp != nil && comp.Normal() != c {
		old := c
		c = comp.Normal()
		if err := a.saveJSON(ctx, payrollCompKey(cid), c); err != nil {
			return PayrollRatesView{}, err
		}
		when := "pri čerpaní voľna"
		if c.PayNow {
			when = "v mesiaci nadčasu"
		}
		a.record(ctx, cid, audit.CatPayroll, "update", "payroll_comp", 0,
			fmt.Sprintf("Náhradné voľno za nadčas: mzda %s, lehota %d mes.", when, c.Months), old, c)
	}
	return ratesView(r, c), nil
}
