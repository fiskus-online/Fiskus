package app

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Mesačný výkaz preddavkov na verejné zdravotné poistenie zamestnávateľa
// (dávka 514, textový formát podľa metodického usmernenia ÚDZS, štruktúra
// platná od 1. 2. 2015): súbor x514rrmm.nnn v UTF-8, položky oddelené „|“
// (aj za poslednou), desatinná čiarka, čísla bez úvodných núl. Riadky:
// identifikácia dávky, dve vety záhlavia, potom veta za každého zamestnanca
// poisteného v danej poisťovni. Jeden výkaz na poisťovňu, z uzavretého
// mesiaca; sumy sú hotové z výpočtu miezd.

// HealthReportKinds sú charaktery dávky: N – nová, O – opravná (nahrádza celú).
var HealthReportKinds = map[string]bool{"N": true, "O": true}

// zpNum zapíše sumu s desatinnou čiarkou a dvomi miestami.
func zpNum(d money.Dec) string { return strings.Replace(d.RoundCents().String(), ".", ",", 1) }

// zpPhone prevedie telefón na tvar +421XXXXXXXXX (iné nechá bez medzier).
func zpPhone(s string) string {
	d := onlyDigitsOf(s)
	switch {
	case d == "":
		return ""
	case strings.HasPrefix(s, "+"):
		return "+" + d
	case strings.HasPrefix(d, "00"):
		return "+" + d[2:]
	case strings.HasPrefix(d, "0"):
		return "+421" + d[1:]
	}
	return "+" + d
}

// zpLine spojí položky vety; oddeľovač je aj za poslednou.
func zpLine(items ...string) string {
	for i, s := range items {
		items[i] = strings.ReplaceAll(strings.ReplaceAll(s, "|", "/"), "\n", " ")
	}
	return strings.Join(items, "|") + "|"
}

// HealthReportInsurers vráti poisťovne zamestnancov v mesiaci (pre tlačidlá výkazov).
func HealthReportInsurers(v PayrollView) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range v.Rows {
		if !seen[r.Employee.Insurer] {
			seen[r.Employee.Insurer] = true
			out = append(out, r.Employee.Insurer)
		}
	}
	sort.Strings(out)
	return out
}

// PayrollHealthReport zostaví výkaz preddavkov pre poisťovňu insurer za uzavretý mesiac.
func (a *App) PayrollHealthReport(ctx context.Context, cid int64, year, month int, insurer, kind string) (string, []byte, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerRead); err != nil {
		return "", nil, err
	}
	if !HealthReportKinds[kind] {
		return "", nil, &MVPPError{[]string{"Charakter výkazu je N (nový) alebo O (opravný)."}}
	}
	name, ok := HealthInsurers[insurer]
	if !ok {
		return "", nil, &MVPPError{[]string{"Neznáma zdravotná poisťovňa."}}
	}
	co, err := a.Store.GetCompany(ctx, cid)
	if err != nil {
		return "", nil, err
	}
	v, err := a.Payroll(ctx, cid, year, month)
	if err != nil {
		return "", nil, err
	}
	p, err := payroll.ParamsFor(year)
	if err != nil {
		return "", nil, err
	}
	s, err := a.payrollPaySettings(ctx, cid)
	if err != nil {
		return "", nil, err
	}
	var probs []string
	if !v.Closed {
		probs = append(probs, fmt.Sprintf("Mzdy za %d/%d najprv uzavrite.", month, year))
	}
	payer := onlyDigitsOf(s.Health[insurer].VS)
	if payer == "" || len(payer) > 10 {
		probs = append(probs, fmt.Sprintf("Doplňte číslo platiteľa (variabilný symbol) pre poisťovňu %s v Platobných údajoch (okno Príkaz na úhradu).", name))
	}
	if s.PayDay <= 0 {
		probs = append(probs, "Doplňte deň výplaty v Platobných údajoch (okno Príkaz na úhradu).")
	}
	ico := onlyDigitsOf(co.ICO)
	if ico == "" {
		probs = append(probs, "Firma nemá IČO.")
	} else if len(ico) < 8 {
		ico = strings.Repeat("0", 8-len(ico)) + ico
	}
	iban := strings.ReplaceAll(co.IBAN, " ", "")
	if iban == "" {
		probs = append(probs, "Doplňte IBAN firmy v nastaveniach firmy.")
	}
	b, err := a.employeeBook(ctx, cid)
	if err != nil {
		return "", nil, err
	}
	rcNow := map[int64]string{}
	for _, e := range b.List {
		rcNow[e.ID] = e.RC
	}

	type sums struct {
		paying, days         int
		income, base, er, ee money.Dec
	}
	var normal, ztp sums
	registered, all := 0, len(v.Rows)
	var body []string
	for _, r := range v.Rows {
		e, res := r.Employee, r.Result
		if e.Insurer != insurer {
			continue
		}
		registered++
		rc := onlyDigitsOf(e.RC)
		if rc == "" {
			rc = onlyDigitsOf(rcNow[e.ID])
		}
		if len(rc) < 9 || len(rc) > 10 {
			probs = append(probs, e.Name()+": chýba rodné číslo.")
		}
		rate, rateER, g := p.Health, p.HealthER, &normal
		if e.ZTP {
			rate, rateER, g = p.HealthZTP, p.HealthZTPER, &ztp
		}
		days := mvppDays(e, year, month)
		adv := res.HealthEmployer.Add(res.HealthEmployee)
		if adv.Sign() > 0 {
			g.paying++
		}
		g.days += days
		g.income, g.base = g.income.Add(res.HealthBase), g.base.Add(res.HealthBase)
		g.er, g.ee = g.er.Add(res.HealthEmployer), g.ee.Add(res.HealthEmployee)
		body = append(body, zpLine(fmt.Sprint(len(body)+1), rc, fmt.Sprint(days), zpNum(rateER), zpNum(rate),
			zpNum(res.HealthBase), zpNum(res.HealthBase), zpNum(res.HealthEmployer), zpNum(res.HealthEmployee), zpNum(adv),
			"0,00", "0,00", "0,00"))
	}
	if registered == 0 {
		probs = append(probs, fmt.Sprintf("V mesiaci %d/%d nie je žiadny zamestnanec poistený v %s.", month, year, name))
	}
	if len(probs) > 0 {
		return "", nil, &MVPPError{probs}
	}
	// právna forma podľa DIČ: 10… fyzická osoba, 20… právnická osoba
	form := ""
	switch dic := onlyDigitsOf(co.DIC); {
	case strings.HasPrefix(dic, "10"):
		form = "FO"
	case strings.HasPrefix(dic, "20"):
		form = "PO"
	}
	next := invoice.NewDate(year, time.Month(month)+1, 1)
	pay := payDate(next.Year(), time.Month(next.Month()), s.PayDay)
	today := a.Today()
	total := normal.er.Add(normal.ee).Add(ztp.er).Add(ztp.ee)
	lines := []string{
		zpLine(kind, "514", ico, payer, insurer+"00", fmt.Sprintf("%04d%02d%02d", today.Year(), today.Month(), today.Day()), "1", fmt.Sprint(len(body)), "1", "1"),
		zpLine(fmt.Sprintf("%04d%02d", year, month), fmt.Sprint(pay.Day()), truncRunes(co.Name, 80), ico, payer, onlyDigitsOf(co.DIC),
			truncRunes(zpPhone(co.Phone), 13), "", truncRunes(co.Email, 75), "", "", "", iban),
		zpLine(fmt.Sprint(registered), zpNum(p.HealthER), zpNum(p.Health), zpNum(p.HealthZTPER), zpNum(p.HealthZTP),
			fmt.Sprint(normal.paying), fmt.Sprint(ztp.paying), fmt.Sprint(normal.days), fmt.Sprint(ztp.days),
			zpNum(normal.income), zpNum(ztp.income), zpNum(normal.base), zpNum(ztp.base),
			zpNum(normal.er), zpNum(normal.ee), zpNum(ztp.er), zpNum(ztp.ee), zpNum(total), form, fmt.Sprint(all)),
	}
	lines = append(lines, body...)
	file := fmt.Sprintf("%s514%02d%02d.001", kind, year%100, month)
	return file, []byte(strings.Join(lines, "\r\n") + "\r\n"), nil
}
