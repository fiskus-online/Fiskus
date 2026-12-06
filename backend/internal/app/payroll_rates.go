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

func payrollWageRulesKey(cid int64) string { return fmt.Sprintf("payroll.rules.%d", cid) }

// payrollWageRules načíta pravidlá výpočtu miezd firmy; bez nastavenia predvolené.
func (a *App) payrollWageRules(ctx context.Context, cid int64) (payroll.WageRules, error) {
	var w payroll.WageRules
	if _, err := a.loadJSON(ctx, payrollWageRulesKey(cid), &w); err != nil {
		return payroll.WageRules{}, err
	}
	return w.Normal(), nil
}

// PayrollRulesInput sú sadzby a pravidlá miezd na uloženie; Comp a Rules sa
// menia, iba ak sú zadané.
type PayrollRulesInput struct {
	payroll.Rates
	Comp  *payroll.CompRules `json:"comp"`
	Rules *payroll.WageRules `json:"rules"`
}

// PayrollRatesView sú sadzby firmy so zákonnými hodnotami na porovnanie.
type PayrollRatesView struct {
	Rates   payroll.Rates `json:"rates"`
	Default payroll.Rates `json:"default"` // zákonné sadzby
	Min     payroll.Rates `json:"min"`     // najnižšie, ktoré zákon pripúšťa dohodnúť
	Custom  bool          `json:"custom"`  // líšia sa od zákonných
	// Comp sú pravidlá náhradného voľna za nadčas (lehota je vždy vyplnená).
	Comp payroll.CompRules `json:"comp"`
	// Rules sú pravidlá výpočtu (limity plateného voľna sú vždy vyplnené).
	Rules payroll.WageRules `json:"rules"`
}

func ratesView(r payroll.Rates, c payroll.CompRules, w payroll.WageRules) PayrollRatesView {
	return PayrollRatesView{Rates: r.Normal(), Default: payroll.DefaultRates(), Min: payroll.MinRates(), Custom: r.Custom(), Comp: c.Normal(), Rules: w.Normal()}
}

// SavePayrollRates uloží sadzby mzdových zvýhodnení firmy. Nulová sadzba
// znamená zákonnú. Platia pre otvorené mesiace; uzavreté sa neprepočítajú.
func (a *App) SavePayrollRates(ctx context.Context, cid int64, r payroll.Rates) (PayrollRatesView, error) {
	return a.SavePayrollRules(ctx, cid, PayrollRulesInput{Rates: r})
}

// SavePayrollRules uloží sadzby zvýhodnení a, ak sú zadané, aj pravidlá
// náhradného voľna za nadčas (kedy sa vyplatí mzda a lehota čerpania)
// a pravidlá výpočtu (mzda za hodinu nadčasu, zaokrúhlenie zvýhodnení,
// limity plateného voľna). Všetko sa najprv skontroluje, až potom uloží.
func (a *App) SavePayrollRules(ctx context.Context, cid int64, in PayrollRulesInput) (PayrollRatesView, error) {
	r, comp, rules := in.Rates, in.Comp, in.Rules
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return PayrollRatesView{}, err
	}
	errs := r.Check()
	if comp != nil {
		for k, v := range comp.Check() {
			errs[k] = v
		}
	}
	if rules != nil {
		for k, v := range rules.Check() {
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
	w, err := a.payrollWageRules(ctx, cid)
	if err != nil {
		return PayrollRatesView{}, err
	}
	if rules != nil && rules.Normal() != w {
		old := w
		w = rules.Normal()
		if err := a.saveJSON(ctx, payrollWageRulesKey(cid), w); err != nil {
			return PayrollRatesView{}, err
		}
		fund, round := "fond mesiaca", "nahor"
		if w.OvertimeAvgFund {
			fund = "priemerný fond"
		}
		if w.RoundNearest {
			round = "matematicky"
		}
		a.record(ctx, cid, audit.CatPayroll, "update", "payroll_rules", 0,
			fmt.Sprintf("Pravidlá miezd: mzda za nadčas cez %s, zvýhodnenia %s, lekár %d dní, sprevádzanie %d dní", fund, round, w.DoctorDays, w.EscortDays), old, w)
	}
	return ratesView(r, c, w), nil
}
