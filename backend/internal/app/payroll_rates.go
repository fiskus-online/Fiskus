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

// PayrollRatesView sú sadzby firmy so zákonnými hodnotami na porovnanie.
type PayrollRatesView struct {
	Rates   payroll.Rates `json:"rates"`
	Default payroll.Rates `json:"default"` // zákonné sadzby
	Min     payroll.Rates `json:"min"`     // najnižšie, ktoré zákon pripúšťa dohodnúť
	Custom  bool          `json:"custom"`  // líšia sa od zákonných
}

func ratesView(r payroll.Rates) PayrollRatesView {
	return PayrollRatesView{Rates: r.Normal(), Default: payroll.DefaultRates(), Min: payroll.MinRates(), Custom: r.Custom()}
}

// SavePayrollRates uloží sadzby mzdových zvýhodnení firmy. Nulová sadzba
// znamená zákonnú. Platia pre otvorené mesiace; uzavreté sa neprepočítajú.
func (a *App) SavePayrollRates(ctx context.Context, cid int64, r payroll.Rates) (PayrollRatesView, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return PayrollRatesView{}, err
	}
	if errs := r.Check(); len(errs) > 0 {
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
	return ratesView(r), nil
}
