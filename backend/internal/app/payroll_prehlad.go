package app

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/audit"
	"github.com/fiskus-online/fiskus/backend/internal/auth"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Prehľad o zrazených a odvedených preddavkoch na daň z príjmov zo
// závislej činnosti (tlačivo PREHLADv26, XML podľa schémy prehlad2026.xsd)
// za uzavretý mzdový mesiac. Podáva sa do konca nasledujúceho mesiaca.

// PrehladMinYear je prvý rok, pre ktorý platí tlačivo PREHLADv26.
const PrehladMinYear = 2026

// employerIsPerson: zamestnávateľ je fyzická osoba — DIČ fyzických osôb
// sa začína číslicou 1, právnických 2.
func employerIsPerson(dic string) bool {
	return strings.HasPrefix(onlyDigitsOf(dic), "1")
}

type prehladXML struct{ b bytes.Buffer }

func (w *prehladXML) open(name string)  { w.b.WriteString("<" + name + ">") }
func (w *prehladXML) close(name string) { w.b.WriteString("</" + name + ">") }
func (w *prehladXML) el(name, v string) {
	w.open(name)
	_ = xml.EscapeText(&w.b, []byte(v))
	w.close(name)
}

// optAmt: nulová suma ostáva prázdna (riadok sa nevypĺňa).
func optAmt(d money.Dec) string {
	if d.RoundCents().IsZero() {
		return ""
	}
	return amt(d)
}

// PayrollTaxReport vráti riadky prehľadu za mesiac (na kontrolu pred podaním).
func (a *App) PayrollTaxReport(ctx context.Context, cid int64, year, month int) (payroll.TaxReport, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerRead); err != nil {
		return payroll.TaxReport{}, err
	}
	v, err := a.Payroll(ctx, cid, year, month)
	if err != nil {
		return payroll.TaxReport{}, err
	}
	res := make([]payroll.Result, len(v.Rows))
	for i, r := range v.Rows {
		res[i] = r.Result
	}
	t := payroll.NewTaxReport(res)
	s, err := a.payrollPaySettings(ctx, cid)
	if err != nil {
		return t, err
	}
	if s.RefundIBAN != "" {
		t.Refund = t.C
	}
	return t, nil
}

// PayrollPrehlad zostaví XML mesačného prehľadu; kind je R (riadny) alebo
// O (opravný — nahrádza pôvodný).
func (a *App) PayrollPrehlad(ctx context.Context, cid int64, year, month int, kind string) (string, []byte, error) {
	if err := a.requireBusiness(ctx, cid, auth.PermLedgerRead); err != nil {
		return "", nil, err
	}
	if !MVPPKinds[kind] {
		return "", nil, &MVPPError{[]string{"Druh prehľadu je R (riadny) alebo O (opravný)."}}
	}
	if year < PrehladMinYear {
		return "", nil, &MVPPError{[]string{fmt.Sprintf("Prehľad vo formáte PREHLADv26 je pre obdobia od januára %d.", PrehladMinYear)}}
	}
	co, err := a.Store.GetCompany(ctx, cid)
	if err != nil {
		return "", nil, err
	}
	v, err := a.Payroll(ctx, cid, year, month)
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
	dic := onlyDigitsOf(co.DIC)
	if len(dic) != 10 {
		probs = append(probs, "Doplňte 10-miestne DIČ firmy v nastaveniach.")
	}
	if strings.TrimSpace(co.City) == "" {
		probs = append(probs, "Doplňte adresu firmy v nastaveniach.")
	}
	if s.PayDay <= 0 {
		probs = append(probs, "Doplňte deň výplaty v Platobných údajoch (okno Príkaz na úhradu).")
	}
	if s.ContactLast == "" || s.ContactFirst == "" || s.ContactPhone == "" {
		probs = append(probs, "Doplňte osobu, ktorá prehľad zostavila (meno, priezvisko, telefón), v Platobných údajoch (okno Príkaz na úhradu).")
	}
	if len(v.Rows) == 0 && v.Closed {
		probs = append(probs, "V mesiaci nie sú žiadni zamestnanci.")
	}
	if len(probs) > 0 {
		return "", nil, &MVPPError{probs}
	}
	res := make([]payroll.Result, len(v.Rows))
	for i, r := range v.Rows {
		res[i] = r.Result
	}
	t := payroll.NewTaxReport(res)
	if s.RefundIBAN != "" {
		t.Refund = t.C
	}
	next := invoice.NewDate(year, time.Month(month)+1, 1)
	paid := payDate(next.Year(), time.Month(next.Month()), s.PayDay)
	bit := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}

	var w prehladXML
	w.b.WriteString(xml.Header)
	w.open("dokument")
	w.open("hlavicka")
	w.el("dic", dic)
	w.open("druhPrehladu")
	w.el("riadny", bit(kind == "R"))
	w.el("opravny", bit(kind == "O"))
	w.close("druhPrehladu")
	w.open("zdanovacieObdobie")
	w.el("mesiac", fmt.Sprint(month))
	w.el("rok", fmt.Sprint(year))
	w.close("zdanovacieObdobie")
	found := ""
	if kind == "O" { // deň, keď zamestnávateľ zistil dôvod opravy
		found = skDate(a.Today())
	}
	w.el("datumZisteniaOP", found)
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
	w.open("podava")
	for _, n := range []string{"priezvisko", "meno", "titul", "titulZa", "rodneCislo", "datumNarodenia", "dic", "obchodneMeno", "pravnaForma", "ulica", "cislo", "psc", "obec", "stat"} {
		w.el(n, "")
	}
	w.close("podava")
	w.el("tel", truncRunes(co.Phone, 13))
	w.el("email", truncRunes(co.Email, 60))
	w.close("hlavicka")

	w.open("telo")
	w.open("cast1")
	w.el("r00", amt(t.R00))
	w.open("r01")
	w.el("datum", skDate(paid))
	w.el("suma", amt(t.R01))
	w.close("r01")
	w.open("r01a")
	w.el("mesiacRok", "")
	w.el("suma", "")
	w.close("r01a")
	w.el("r01b", "")
	w.el("r02", optAmt(t.R02))
	w.el("r03", "")
	w.el("r04", amt(t.R04))
	w.el("r05", optAmt(t.R05))
	w.el("r06", "")
	w.el("r07", "")
	w.el("r08", amt(t.R08))
	w.el("r08b", "0")
	w.close("cast1")
	w.open("cast2")
	w.el("rA", optAmt(t.A))
	w.el("rB", optAmt(t.B))
	w.el("rC", optAmt(t.C))
	for _, n := range []string{"rD", "rE", "rF"} {
		w.el(n, "")
	}
	w.close("cast2")
	w.open("cast3")
	// žiadosť o poukázanie bonusu vyplateného z prostriedkov zamestnávateľa
	refund := t.Refund.Sign() > 0
	w.open("poukazatBonus")
	w.el("ziadam", bit(refund))
	w.el("suma", optAmt(t.Refund))
	w.close("poukazatBonus")
	for _, n := range []string{"poukazatPremiu", "poukazatBonusNaUroky"} {
		w.open(n)
		w.el("ziadam", "0")
		w.el("suma", "")
		w.close(n)
	}
	w.open("sposobPlatby")
	w.el("poukazka", "0")
	w.el("ucet", bit(refund))
	w.close("sposobPlatby")
	if refund {
		w.el("IBAN", s.RefundIBAN)
	} else {
		w.el("IBAN", "")
	}
	w.close("cast3")
	w.close("telo")
	w.open("vyhotovil")
	w.el("meno", truncRunes(s.ContactFirst+" "+s.ContactLast, 40))
	w.el("tel", truncRunes(s.ContactPhone, 13))
	w.el("datumVyhotovenia", skDate(a.Today()))
	w.close("vyhotovil")
	w.close("dokument")

	a.record(ctx, cid, audit.CatPayroll, "export", "payroll", int64(year*100+month),
		fmt.Sprintf("Prehľad o preddavkoch na daň %d/%d (odvod %s €)", month, year, t.R08.Display()), nil, nil)
	name := fmt.Sprintf("prehlad-%04d-%02d.xml", year, month)
	if kind == "O" {
		name = fmt.Sprintf("prehlad-%04d-%02d-opravny.xml", year, month)
	}
	return name, w.b.Bytes(), nil
}
