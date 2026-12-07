package app

import (
	"context"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/dpfo"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Hlásenie o vyúčtovaní dane a o úhrne príjmov zo závislej činnosti
// (tlačivo HLASENIEv23, XML podľa schémy rh2023.xsd) za rok. Podáva sa do
// konca apríla nasledujúceho roka. I. a III. časť sú súčtom mesačných
// prehľadov, IV. časť zamestnanci bez ročného zúčtovania, V. časť
// zamestnanci s ročným zúčtovaním.

// HlasenieMinYear je prvý rok tlačiva HLASENIEv23.
const HlasenieMinYear = 2023

// AnnualReportEmployee je zamestnanec v IV. alebo V. časti hlásenia.
type AnnualReportEmployee struct {
	ID     int64     `json:"id"`
	Name   string    `json:"name"`
	Part   string    `json:"part"`   // IV – bez ročného zúčtovania, V – s ročným zúčtovaním
	Income money.Dec `json:"income"` // úhrn príjmov od tohto zamestnávateľa
	Tax    money.Dec `json:"tax"`    // zrazené preddavky
	Bonus  money.Dec `json:"bonus"`  // daňový bonus (IV: vyplatený, V: nárok z ročného zúčtovania)
	Result money.Dec `json:"result"` // V: + nedoplatok, − preplatok z ročného zúčtovania
}

// AnnualReportView je hlásenie za rok na kontrolu pred podaním.
type AnnualReportView struct {
	Year     int                  `json:"year"`
	Deadline string               `json:"deadline"`
	Open     []int                `json:"open"` // mesiace so zamestnancami, ktoré nie sú uzavreté
	Report   payroll.AnnualReport `json:"report"`
	// Paid: odvedené preddavky zadané ručne; prázdne = podľa prehľadov.
	Paid      string                 `json:"paid"`
	SettledOn string                 `json:"settledOn"` // posledný dátum ročného zúčtovania
	PartIV    int                    `json:"partIV"`
	PartV     int                    `json:"partV"`
	Employees []AnnualReportEmployee `json:"employees"`
	rows      []SettlementRow
}

// AnnualReportInput sú údaje hlásenia, ktoré zadáva používateľ.
type AnnualReportInput struct {
	Paid string `json:"paid"` // odvedené preddavky za rok; prázdne = podľa prehľadov
}

func annualReportKey(cid int64, year int) string {
	return fmt.Sprintf("payroll.hlasenie.%d.%d", cid, year)
}

func rowAmt(rows map[string]string, k string) money.Dec {
	d, err := money.Parse(rows[k])
	if err != nil {
		return money.Zero
	}
	return d
}

// PayrollAnnualReport zostaví hlásenie za rok z uzavretých miezd.
func (a *App) PayrollAnnualReport(ctx context.Context, cid int64, year int) (AnnualReportView, error) {
	out := AnnualReportView{Year: year, Deadline: fmt.Sprintf("%d-04-30", year+1), Open: []int{}, Employees: []AnnualReportEmployee{}}
	sv, err := a.Settlements(ctx, cid, year) // overí aj oprávnenie a rok
	if err != nil {
		return out, err
	}
	var in AnnualReportInput
	if _, err := a.loadJSON(ctx, annualReportKey(cid, year), &in); err != nil {
		return out, err
	}
	var months []payroll.TaxReport
	for m := 1; m <= 12; m++ {
		v, err := a.Payroll(ctx, cid, year, m)
		if err != nil {
			return out, err
		}
		if !v.Closed {
			if len(v.Rows) > 0 {
				out.Open = append(out.Open, m)
			}
			continue
		}
		res := make([]payroll.Result, len(v.Rows))
		for i, r := range v.Rows {
			res[i] = r.Result
		}
		months = append(months, payroll.NewTaxReport(res))
	}
	var paid *money.Dec
	if p, err := money.Parse(in.Paid); err == nil && strings.TrimSpace(in.Paid) != "" {
		paid, out.Paid = &p, p.RoundCents().String()
	}
	out.Report = payroll.NewAnnualReport(months, paid)
	out.rows = sv.List
	for _, r := range sv.List {
		e := AnnualReportEmployee{ID: r.Employee.ID, Name: r.Employee.Name(), Part: "IV",
			Income: rowAmt(r.Cert.Rows, "01"), Tax: rowAmt(r.Cert.Rows, "04"),
			Bonus: rowAmt(r.Rows, "10").Sub(r.Request.OtherBonus)}
		if r.Request.Requested {
			e.Part, e.Bonus, e.Result = "V", rowAmt(r.Rows, "09"), r.TaxDiff
			out.PartV++
			if r.Request.Date > out.SettledOn {
				out.SettledOn = r.Request.Date
			}
		} else {
			out.PartIV++
		}
		out.Employees = append(out.Employees, e)
	}
	return out, nil
}

// SaveAnnualReport uloží ručne zadané odvedené preddavky za rok.
func (a *App) SaveAnnualReport(ctx context.Context, cid int64, year int, in AnnualReportInput) error {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerWrite); err != nil {
		return err
	}
	in.Paid = strings.TrimSpace(in.Paid)
	if in.Paid != "" {
		p, err := money.Parse(in.Paid)
		if err != nil || p.Sign() < 0 {
			return vErr("paid", "Odvedené preddavky sú suma 0 alebo viac; prázdne pole = podľa prehľadov.")
		}
		in.Paid = p.RoundCents().String()
	}
	if err := a.saveJSON(ctx, annualReportKey(cid, year), in); err != nil {
		return err
	}
	text := fmt.Sprintf("Hlásenie o vyúčtovaní dane %d: odvedené preddavky podľa prehľadov", year)
	if in.Paid != "" {
		text = fmt.Sprintf("Hlásenie o vyúčtovaní dane %d: odvedené preddavky %s €", year, in.Paid)
	}
	a.record(ctx, cid, audit.CatPayroll, "update", "payroll", int64(year), text, nil, nil)
	return nil
}

// hlasenieChild je dieťa v riadku daňového bonusu s mesiacmi.
type hlasenieChild struct {
	rc, name string
	months   [12]bool
}

func monthSet(list []int) [12]bool {
	var out [12]bool
	for _, m := range list {
		if m >= 1 && m <= 12 {
			out[m-1] = true
		}
	}
	return out
}

func bit(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// months zapíše políčka mesiacov: box00 = celý rok (1 – 12), inak
// jednotlivé mesiace.
func (w *prehladXML) months(name string, m [12]bool) {
	all := true
	for _, v := range m {
		all = all && v
	}
	w.open(name)
	w.el("box00", bit(all))
	for i, v := range m {
		w.el(fmt.Sprintf("box%02d", i+1), bit(v && !all))
	}
	w.close(name)
}

func (w *prehladXML) children(list []hlasenieChild) {
	w.open("detiZoznam")
	for _, c := range list {
		w.open("dietaUdaje")
		w.el("dietaRodneCislo", onlyDigitsOf(c.rc))
		w.el("dietaMenoPriezv", truncRunes(c.name, 40))
		w.months("dietaMesiace", c.months)
		w.close("dietaUdaje")
	}
	w.close("detiZoznam")
}

// person zapíše rodné číslo, meno a trvalý pobyt; pre je predpona prvkov
// (V. časť má „c5“), extra sa vloží za identifikačný údaj.
func (w *prehladXML) person(pre string, e *payroll.Employee, extra func()) {
	var rc, last, first, street, number, zip, city, state, code string
	if e != nil {
		rc, last, first = onlyDigitsOf(e.RC), e.LastName, e.FirstName
		street, number = splitStreet(e.Street)
		zip, city, state, code = onlyDigitsOf(e.Zip), e.City, "Slovenská republika", "703"
	}
	w.el(pre+"rodneCislo", rc)
	w.el(pre+"ic", "")
	if extra != nil {
		extra()
	}
	w.el(pre+"priezvisko", truncRunes(last, 36))
	w.el(pre+"meno", truncRunes(first, 24))
	w.el(pre+"ulica", truncRunes(street, 28))
	w.el(pre+"cislo", truncRunes(number, 8))
	w.el(pre+"psc", zip)
	w.el(pre+"obec", truncRunes(city, 28))
	w.el(pre+"stat", state)
	w.el(pre+"kodStatu", code)
}

// column4 zapíše stĺpec IV. časti (zamestnanec bez ročného zúčtovania);
// r == nil je prázdny stĺpec na konci nepárnej strany.
func (w *prehladXML) column4(name string, r *SettlementRow) {
	w.open(name)
	if r == nil {
		w.person("", nil, nil)
		for _, n := range []string{"r3a", "r3b"} {
			w.el(n, "")
		}
		w.months("r4", [12]bool{})
		for _, n := range []string{"r5a", "r5b", "r6", "r7suma", "r7deti"} {
			w.el(n, "")
		}
		w.el("r8ano", "0")
		w.close(name)
		return
	}
	w.person("", &r.Employee, nil)
	w.el("r3a", amt(rowAmt(r.Cert.Rows, "01")))
	w.el("r3b", "")
	w.months("r4", monthSet(r.Cert.Months))
	w.el("r5a", amt(rowAmt(r.Cert.Rows, "02a")))
	w.el("r5b", amt(rowAmt(r.Cert.Rows, "02b")))
	w.el("r6", amt(rowAmt(r.Cert.Rows, "04")))
	bonus := rowAmt(r.Rows, "10").Sub(r.Request.OtherBonus)
	var kids []hlasenieChild
	for _, c := range r.Cert.Children {
		kids = append(kids, hlasenieChild{c.RC, c.Name, monthSet(c.Months)})
	}
	w.el("r7suma", optAmt(bonus))
	if len(kids) > 0 {
		w.el("r7deti", fmt.Sprint(len(kids)))
	} else {
		w.el("r7deti", "")
	}
	w.el("r8ano", bit(rowAmt(r.Cert.Rows, "11").Sign() > 0))
	if len(kids) > 0 {
		w.children(kids)
	}
	w.close(name)
}

// column5 zapíše stĺpec V. časti (zamestnanec s ročným zúčtovaním) z riadkov
// ročného zúčtovania: 01, 02a, 02b, 04a, 18, 04b, 04c, 09, 19/20.
func (w *prehladXML) column5(name string, r *SettlementRow, p dpfo.Params) {
	w.open(name)
	if r == nil {
		w.person("c5", nil, func() { w.el("c5doplnUdaj", "0") })
		for _, n := range []string{"c5r3a", "c5r3b", "c5r3c", "c5r4a", "c5r4b", "c5r5", "c5r6", "c5r7suma", "c5r7sumaDds", "c5r8suma", "c5r8deti", "c5r9", "c5r10"} {
			w.el(n, "")
		}
		w.close(name)
		return
	}
	bonus := rowAmt(r.Rows, "09")
	var kids []hlasenieChild
	if r.Employee.Bonus && bonus.Sign() > 0 {
		for _, c := range r.Employee.Children {
			if m, err := dpfo.BonusMonths(c, p); err == nil && m != ([12]bool{}) {
				kids = append(kids, hlasenieChild{c.RC, c.Name, m})
			}
		}
	}
	// od 2025 je bonus aj u rezidenta viazaný na 90 % príjmov zo zdrojov v SR
	w.person("c5", &r.Employee, func() { w.el("c5doplnUdaj", bit(p.Year >= 2025 && bonus.Sign() > 0)) })
	w.el("c5r3a", amt(rowAmt(r.Rows, "01")))
	w.el("c5r3b", amt(rowAmt(r.Cert.Rows, "01")))
	w.el("c5r3c", "")
	w.el("c5r4a", amt(rowAmt(r.Rows, "02a")))
	w.el("c5r4b", amt(rowAmt(r.Rows, "02b")))
	w.el("c5r5", amt(rowAmt(r.Rows, "04a")))
	w.el("c5r6", amt(rowAmt(r.Rows, "18")))
	w.el("c5r7suma", optAmt(rowAmt(r.Rows, "04b")))
	w.el("c5r7sumaDds", optAmt(rowAmt(r.Rows, "04c")))
	w.el("c5r8suma", optAmt(bonus))
	if len(kids) > 0 {
		w.el("c5r8deti", fmt.Sprint(len(kids)))
	} else {
		w.el("c5r8deti", "")
	}
	w.el("c5r9", "")
	w.el("c5r10", amt(r.TaxDiff))
	if len(kids) > 0 {
		w.children(kids)
	}
	w.close(name)
}

// PayrollHlasenie zostaví XML ročného hlásenia; kind je R (riadne) alebo
// O (opravné — nahrádza pôvodné).
func (a *App) PayrollHlasenie(ctx context.Context, cid int64, year int, kind string) (string, []byte, error) {
	if !MVPPKinds[kind] {
		return "", nil, &MVPPError{[]string{"Druh hlásenia je R (riadne) alebo O (opravné)."}}
	}
	if year < HlasenieMinYear {
		return "", nil, &MVPPError{[]string{fmt.Sprintf("Hlásenie vo formáte HLASENIEv23 je pre roky od %d.", HlasenieMinYear)}}
	}
	v, err := a.PayrollAnnualReport(ctx, cid, year)
	if err != nil {
		return "", nil, err
	}
	p, err := dpfo.ParamsFor(year)
	if err != nil {
		return "", nil, vErr("year", err.Error())
	}
	co, err := a.Store.GetCompany(ctx, cid)
	if err != nil {
		return "", nil, err
	}
	s, err := a.payrollPaySettings(ctx, cid)
	if err != nil {
		return "", nil, err
	}
	var probs []string
	if len(v.Open) > 0 {
		list := make([]string, len(v.Open))
		for i, m := range v.Open {
			list[i] = fmt.Sprint(m)
		}
		probs = append(probs, fmt.Sprintf("Najprv uzavrite mzdy za mesiace %s/%d.", strings.Join(list, ", "), year))
	}
	if len(v.rows) == 0 {
		probs = append(probs, fmt.Sprintf("V roku %d nie sú uzavreté mzdy žiadneho zamestnanca.", year))
	}
	dic := onlyDigitsOf(co.DIC)
	if len(dic) != 10 {
		probs = append(probs, "Doplňte 10-miestne DIČ firmy v nastaveniach.")
	}
	if strings.TrimSpace(co.City) == "" {
		probs = append(probs, "Doplňte adresu firmy v nastaveniach.")
	}
	if s.ContactLast == "" || s.ContactFirst == "" || s.ContactPhone == "" {
		probs = append(probs, "Doplňte osobu, ktorá hlásenie zostavila (meno, priezvisko, telefón), v Platobných údajoch (okno Príkaz na úhradu).")
	}
	if v.PartV > 0 && v.SettledOn == "" {
		probs = append(probs, "Doplňte dátum vykonania ročného zúčtovania.")
	}
	var part4, part5 []*SettlementRow
	for i := range v.rows {
		r := &v.rows[i]
		if n := len(onlyDigitsOf(r.Employee.RC)); n != 9 && n != 10 {
			probs = append(probs, fmt.Sprintf("Doplňte rodné číslo zamestnanca %s.", r.Employee.Name()))
		}
		if r.Request.Requested {
			part5 = append(part5, r)
		} else {
			part4 = append(part4, r)
		}
	}
	if len(probs) > 0 {
		return "", nil, &MVPPError{probs}
	}
	t := v.Report
	pages := func(n int) int { return (n + 1) / 2 }
	count := func(n int) string {
		if n == 0 {
			return ""
		}
		return fmt.Sprint(n)
	}
	settled := ""
	if v.SettledOn != "" {
		if d, err := invoice.ParseDate(v.SettledOn); err == nil {
			settled = skDate(d)
		}
	}

	var w prehladXML
	w.b.WriteString(xml.Header)
	w.open("dokument")
	w.open("hlavicka")
	w.el("dic", dic)
	w.open("druhHlasenia")
	w.el("rh", bit(kind == "R"))
	w.el("oh", bit(kind == "O"))
	w.el("dh", "0")
	w.close("druhHlasenia")
	w.open("zdanovacieObdobie")
	w.el("rok", fmt.Sprint(year))
	w.el("datumDDP", "")
	w.close("zdanovacieObdobie")
	person := employerIsPerson(dic)
	first, last := "", ""
	if person {
		first, last = splitPersonName(co.Name)
	}
	w.open("fo")
	w.el("priezvisko", truncRunes(last, 36))
	w.el("meno", truncRunes(first, 24))
	w.el("titul", "")
	w.el("titulZa", "")
	w.close("fo")
	w.open("po")
	if person {
		w.el("obchodneMeno", "")
	} else {
		w.el("obchodneMeno", truncRunes(co.Name, 150))
	}
	w.el("pravnaForma", "")
	w.close("po")
	street, number := splitStreet(co.Street)
	w.open("sidlo")
	w.el("ulica", truncRunes(street, 28))
	w.el("cislo", truncRunes(number, 8))
	w.el("psc", onlyDigitsOf(co.Zip))
	w.el("obec", truncRunes(co.City, 28))
	w.el("stat", "Slovenská republika")
	w.close("sidlo")
	w.open("dedicZastupca")
	for _, n := range []string{"priezvisko", "meno", "titul", "titulZa", "rodneCislo", "datumNarodenia", "dic"} {
		w.el(n, "")
	}
	w.open("obchodneMeno")
	w.el("obchodneMeno", "")
	w.el("pravnaForma", "")
	w.close("obchodneMeno")
	for _, n := range []string{"ulica", "cislo", "psc", "obec", "stat"} {
		w.el(n, "")
	}
	w.close("dedicZastupca")
	w.el("tel", truncRunes(co.Phone, 13))
	w.el("email", truncRunes(co.Email, 60))
	w.el("datumZuctovania", settled)
	w.open("osobitneZaznamy")
	w.el("uvadzam", "0")
	w.el("zaznam", "")
	w.close("osobitneZaznamy")
	w.open("vypracoval")
	w.el("kto", truncRunes(s.ContactFirst+" "+s.ContactLast, 40))
	w.el("dna", skDate(a.Today()))
	w.el("tel", truncRunes(s.ContactPhone, 13))
	w.close("vypracoval")
	w.el("pocetStranC4", count(pages(len(part4))))
	w.el("pocetStranC5", count(pages(len(part5))))
	w.el("pocetZamC4", count(len(part4)))
	w.el("pocetZamC5", count(len(part5)))
	for _, n := range []string{"pocetZamBonus33a", "suma33a", "pocetZamRekreacia", "sumaRekreacia"} {
		w.el(n, "")
	}
	w.el("datumVyhlasenia", skDate(a.Today()))
	w.close("hlavicka")

	w.open("telo")
	w.open("cast1")
	w.el("r00", amt(t.R00))
	w.el("r01", amt(t.R01))
	w.el("r01a", "")
	w.el("r02", optAmt(t.R02))
	w.el("r03", "")
	w.el("r04", amt(t.R04))
	w.el("r05", optAmt(t.R05))
	w.el("r06", "")
	w.el("r07", "")
	w.el("r08", amt(t.R08))
	w.el("r09", amt(t.R09))
	w.el("r10", optAmt(t.R10))
	w.el("r11", optAmt(t.R11))
	w.close("cast1")
	w.open("cast2")
	w.el("r12", "")
	w.el("r13", "")
	w.close("cast2")
	w.open("cast3")
	w.el("rA", optAmt(t.A))
	w.el("rB", optAmt(t.B))
	w.el("rC", optAmt(t.C))
	for _, n := range []string{"rD", "rE", "rF"} {
		w.el(n, "")
	}
	w.close("cast3")
	at := func(list []*SettlementRow, i int) *SettlementRow {
		if i < len(list) {
			return list[i]
		}
		return nil
	}
	for i := 0; i < len(part4); i += 2 {
		w.open("cast4")
		w.open("strana")
		w.el("aktualna", fmt.Sprint(i/2+1))
		w.el("celkovo", fmt.Sprint(pages(len(part4))))
		w.close("strana")
		w.column4("stlpec1", part4[i])
		w.column4("stlpec2", at(part4, i+1))
		w.close("cast4")
	}
	for i := 0; i < len(part5); i += 2 {
		w.open("cast5")
		w.open("c5strana")
		w.el("c5aktualna", fmt.Sprint(i/2+1))
		w.el("c5celkovo", fmt.Sprint(pages(len(part5))))
		w.close("c5strana")
		w.column5("c5stlpec1", part5[i], p)
		w.column5("c5stlpec2", at(part5, i+1), p)
		w.close("cast5")
	}
	w.open("ziadostVrateniePreplatku")
	w.el("ziadam", "0")
	w.el("poukazka", "0")
	w.el("ucet", "0")
	w.el("iban", "")
	w.el("datum", "")
	w.close("ziadostVrateniePreplatku")
	w.close("telo")
	w.close("dokument")

	a.record(ctx, cid, audit.CatPayroll, "export", "payroll", int64(year),
		fmt.Sprintf("Hlásenie o vyúčtovaní dane %d (odvodová povinnosť %s €, zamestnanci: IV. časť %d, V. časť %d)", year, t.R08.Display(), len(part4), len(part5)), nil, nil)
	name := fmt.Sprintf("hlasenie-%04d.xml", year)
	if kind == "O" {
		name = fmt.Sprintf("hlasenie-%04d-opravne.xml", year)
	}
	return name, w.b.Bytes(), nil
}
