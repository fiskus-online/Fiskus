package dppo

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// XML daňového priznania právnickej osoby podľa schémy dppo2025_v2.xsd
// (tlačivo DPPOv25, zdaňovacie obdobie 2025). Vypĺňa II. časť z výpočtu,
// tabuľku A (nedaňové výdavky), D (odpočet straty) a K (zápočet minimálnej
// dane); ostatné tabuľky ostávajú prázdne a daňovník ich doplní na portáli.

// FormYear je zdaňovacie obdobie, pre ktoré je tlačivo vydané.
const FormYear = 2025

// ErrFormYear: pre rok finančná správa tlačivo (schému) ešte nevydala.
var ErrFormYear = errors.New("XML priznania je zatiaľ len pre zdaňovacie obdobie 2025 (tlačivo DPPOv25)")

// Taxpayer sú údaje do hlavičky priznania.
type Taxpayer struct {
	DIC, ICO, Name, LegalForm string
	Street, Number, Zip, City string
	Phone, Email              string
}

// Rows vráti vyplnené riadky II. časti priznania (kľúč „r100“ …) —
// podklad pre XML aj na kontrolu.
func Rows(in Input, r Result) map[string]money.Dec {
	var booksAdd, booksSub []Item
	if !in.IgnoreBook {
		booksAdd, booksSub = in.BooksAdd, in.BooksSub
	}
	rows := map[string]money.Dec{}
	set := func(k string, v money.Dec) { rows[k] = v.RoundCents() }
	set("r100", in.Result)
	set("r130", sum(booksAdd))
	// vlastné položky podľa riadku; bez riadku ostatné (r. 180, r. 290)
	byRow := func(items []Item, other string) map[string]money.Dec {
		out := map[string]money.Dec{}
		for _, it := range items {
			k := it.Row
			if k == "" {
				k = other
			}
			out[k] = out[k].Add(it.Amount)
		}
		return out
	}
	add, sub := byRow(in.Add, "r180"), byRow(in.Sub, "r290")
	sub["r290"] = sub["r290"].Add(sum(booksSub))
	total := rows["r130"]
	for _, k := range AddRows {
		if v, ok := add[k]; ok {
			set(k, v)
			total = total.Add(v)
		}
	}
	set("r200", total)
	total = money.Zero
	for _, k := range SubRows {
		if v, ok := sub[k]; ok || k == "r290" {
			set(k, v)
			total = total.Add(v)
		}
	}
	set("r300", total)
	set("r301", r.Base)
	set("r310", r.Base)
	set("r400", r.Base)
	lossUsed := money.Zero
	for _, u := range r.LossUsed {
		lossUsed = lossUsed.Add(u.Used)
	}
	set("r410", lossUsed)
	taxable := money.Zero
	if r.Base.Sign() > 0 {
		taxable = r.Base.Sub(lossUsed)
	}
	set("r500", taxable)
	set("r510", taxable)
	set("r550", money.FromInt(int64(r.Rate)))
	revenue := in.Revenue
	if in.TaxableRevenue != nil {
		revenue = *in.TaxableRevenue
	}
	set("r560", revenue)
	tax := pct(taxable, r.Rate)
	set("r600", tax)
	reliefs := minDec(in.Reliefs.RoundCents(), tax)
	set("r610", reliefs)
	after := tax.Sub(reliefs)
	set("r700", after)
	set("r800", after)
	credit := money.Zero
	for _, u := range r.Credits {
		credit = credit.Add(u.Used)
	}
	if in.MinTax != MinTaxNone {
		min := r.Params.MinTaxFor(revenue.RoundCents())
		if in.MinTax == MinTaxHalf {
			min = pct(min, 50)
		}
		set("r810", min)
		if min.Cmp(after) > 0 {
			set("r820", min)
			set("r830", min.Sub(after))
			set("r900", min)
		} else {
			set("r910", after.Sub(min))
		}
		set("r920", credit)
	}
	set("r1000", after.Sub(credit))
	set("r1010", in.Prepaid)
	set("r1040", in.Prepaid)
	set("r1050", r.Due)
	set("r1080", r.Due)
	// nedoplatok do 5 € sa neplatí; preplatok sa uvádza so záporným znamienkom
	switch bal := r.Balance; {
	case bal.Sign() < 0:
		set("r1101", bal)
	case bal.Cmp(money.FromInt(5)) > 0:
		set("r1100", bal)
	default:
		set("r1100", money.Zero)
	}
	set("r1110", after)
	return rows
}

// rowOrder sú riadky II. časti v poradí schémy.
var rowOrder = strings.Fields(`r100 r110 r130 r140 r150 r170 r180 r200 r210 r220 r230 r240 r250 r260 r270 r280 r290 r300 r301 r302 r303 r304 r305 r306 r307 r308
	r310 r320 r330 r400 r410 r500 r501 r502 r503 r510 r550 r560 r600 r610 r700 r710 r800 r810 r820 r830 r840 r900 r910 r920 r1000 r1010 r1020 r1030 r1040 r1050
	r1060 r1061 r1062 r1070 r1071 r1080 r1090 r1100 r1101 r1110 ddpDatum r1120 r1130 r1140 r1150 r1160 r1170 r1180 r1190 r1191 r1192`)

// always: riadky, ktoré sa uvádzajú aj s nulou.
var always = map[string]bool{"r100": true, "r200": true, "r300": true, "r301": true, "r310": true, "r400": true, "r500": true, "r510": true,
	"r550": true, "r560": true, "r600": true, "r700": true, "r800": true, "r1000": true, "r1050": true, "r1080": true}

type xw struct{ b bytes.Buffer }

func (w *xw) open(n string)  { w.b.WriteString("<" + n + ">") }
func (w *xw) close(n string) { w.b.WriteString("</" + n + ">") }
func (w *xw) el(n, v string) {
	w.open(n)
	_ = xml.EscapeText(&w.b, []byte(v))
	w.close(n)
}

// empty zapíše prázdne prvky.
func (w *xw) empty(names ...string) {
	for _, n := range names {
		w.el(n, "")
	}
}

// seq zapíše prázdne prvky prefix01 … prefixNN (alebo bez núl pri width 1).
func (w *xw) seq(prefix string, from, to, width int) {
	for i := from; i <= to; i++ {
		w.el(fmt.Sprintf("%s%0*d", prefix, width, i), "")
	}
}

func dec(d money.Dec) string { return d.RoundCents().String() }

func optDec(d money.Dec) string {
	if d.RoundCents().IsZero() {
		return ""
	}
	return dec(d)
}

func cut(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func bit(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// XML zostaví priznanie. today je deň vyhlásenia (d.m.rrrr).
func XML(in Input, r Result, tp Taxpayer, today string) ([]byte, error) {
	if in.Year != FormYear {
		return nil, ErrFormYear
	}
	nace := digits(in.NACE)
	if len(nace) != 5 {
		return nil, fieldErr("nace", "Doplňte kód hlavnej činnosti SK NACE (5 číslic) — je v hlavičke priznania")
	}
	if len(digits(tp.DIC)) != 10 {
		return nil, fieldErr("dic", "Doplňte 10-miestne DIČ firmy v nastaveniach")
	}
	rows := Rows(in, r)
	credit := rows["r920"]

	var w xw
	w.b.WriteString(xml.Header)
	w.open("dokument")
	w.open("hlavicka")
	w.el("dic", digits(tp.DIC))
	w.el("ico", digits(tp.ICO))
	w.el("pravnaForma", cut(tp.LegalForm, 3))
	w.open("typDP")
	w.el("rdp", "1")
	w.el("odp", "0")
	w.el("ddp", "0")
	w.close("typDP")
	w.open("zdanovacieObdobie")
	w.el("od", fmt.Sprintf("1.1.%d", in.Year))
	w.el("do", fmt.Sprintf("31.12.%d", in.Year))
	w.close("zdanovacieObdobie")
	w.open("skNace")
	w.el("k1", nace[:2])
	w.el("k2", nace[2:4])
	w.el("k3", nace[4:])
	w.el("cinnost", cut(in.Activity, 60))
	w.close("skNace")
	name := []rune(strings.TrimSpace(tp.Name))
	w.open("obchodneMeno")
	for i := 0; i < 2; i++ {
		line := ""
		if len(name) > i*37 {
			line = string(name[i*37 : min(len(name), (i+1)*37)])
		}
		w.el("riadok", line)
	}
	w.close("obchodneMeno")
	w.open("sidlo")
	w.el("ulica", cut(tp.Street, 28))
	w.el("cislo", cut(tp.Number, 8))
	w.el("psc", digits(tp.Zip))
	w.el("obec", cut(tp.City, 28))
	w.el("stat", "Slovenská republika")
	w.el("tel", cut(tp.Phone, 13))
	w.el("emailFax", cut(tp.Email, 60))
	w.close("sidlo")
	w.el("uplatnujemPar17", "0")
	w.el("ukoncujemUplatnovaniePar17", "0")
	w.el("obmedzenie", "0")
	w.el("prepojenie", "0")
	w.el("uplatnenieOslobodeniaPar13ab", "0")
	w.el("mikrodanovnikPar2w", bit(r.Micro))
	w.el("polovicnaVyskaDanePar46b3", bit(in.MinTax == MinTaxHalf))
	w.el("neplatenieMinDanePar46b7", bit(in.MinTax == MinTaxNone))
	w.el("zapocitanieMinDanePar46b5", bit(credit.Sign() > 0))
	w.open("stalaPrevadzkaren")
	w.empty("ulica", "cislo", "psc", "obec", "pocetSp")
	w.close("stalaPrevadzkaren")
	w.close("hlavicka")

	w.open("telo")
	for _, k := range rowOrder {
		v, ok := rows[k]
		switch {
		case k == "r610":
			w.open(k)
			w.el("text", "")
			w.el("suma", optDec(v))
			w.close(k)
		case k == "r550":
			w.el(k, dec(v))
		case ok && (always[k] || !v.IsZero() || k == "r1100" && r.Balance.Sign() >= 0):
			w.el(k, dec(v))
		default:
			w.el(k, "")
		}
	}

	// tabuľka A: rozpis r. 130 — reprezentácia (účet 513) v r. 6, ostatné v r. 16
	var repre, other money.Dec
	if !in.IgnoreBook {
		for _, it := range in.BooksAdd {
			if strings.HasPrefix(it.Text, "513") {
				repre = repre.Add(it.Amount.RoundCents())
			} else {
				other = other.Add(it.Amount.RoundCents())
			}
		}
	}
	w.open("tabA")
	for i := 1; i <= 17; i++ {
		v := ""
		switch i {
		case 6:
			v = optDec(repre)
		case 16:
			v = optDec(other)
		case 17:
			v = optDec(repre.Add(other))
		}
		w.el(fmt.Sprintf("r%02d", i), v)
	}
	w.close("tabA")
	w.open("tabB")
	w.seq("r", 1, 6, 2)
	w.close("tabB")
	for _, t := range []string{"tabC1", "tabC2"} {
		w.open(t)
		w.seq("r", 1, 6, 2)
		w.close(t)
	}

	// tabuľka D: straty podľa § 30 v stĺpcoch 4 – 8 od najstaršej, stĺpec 9 súčet
	w.open("tabD")
	w.open("tabDs01")
	w.empty("r01", "r02", "r03")
	w.close("tabDs01")
	losses := r.LossUsed
	if len(losses) > 5 {
		losses = losses[len(losses)-5:]
	}
	var sumUsed, sumLeft money.Dec
	for col := 2; col <= 8; col++ {
		n := fmt.Sprintf("tabDs%02d", col)
		w.open(n)
		if i := col - 4; i >= 0 && i < len(losses) {
			u := losses[i]
			w.el("datumOd", fmt.Sprintf("1.1.%d", u.Year))
			w.el("datumDo", fmt.Sprintf("31.12.%d", u.Year))
			w.el("r01", dec(u.Total))
			w.el("r02", optDec(u.Used))
			w.el("r03", optDec(u.Left))
			sumUsed, sumLeft = sumUsed.Add(u.Used), sumLeft.Add(u.Left)
		} else {
			w.empty("datumOd", "datumDo", "r01", "r02", "r03")
		}
		w.close(n)
	}
	w.open("tabDs09")
	w.el("r01", "")
	w.el("r02", optDec(sumUsed))
	w.el("r03", optDec(sumLeft))
	w.close("tabDs09")
	w.close("tabD")

	w.open("tabE")
	w.seq("r", 1, 10, 2)
	w.close("tabE")
	for _, t := range []string{"tabF", "tabG1", "tabG2"} {
		w.open(t)
		w.seq("r", 1, 3, 2)
		w.close(t)
	}
	w.open("tabG3")
	w.seq("r", 1, 4, 2)
	w.close("tabG3")
	w.open("tabH")
	w.el("r01", "")
	for _, t := range []string{"prijmy", "vydavky"} {
		w.open(t)
		w.seq("r", 2, 10, 2)
		w.close(t)
	}
	w.el("r11", "")
	w.close("tabH")
	w.open("tabI")
	for i := 1; i <= 18; i++ {
		n := fmt.Sprintf("r%02d", i)
		w.open(n)
		w.empty("druh", "vplyvNaR100", "nazovZavislejOsoby", "kodStatu")
		w.close(n)
	}
	w.close("tabI")
	w.open("tabJ")
	w.empty("r01", "r02")
	w.close("tabJ")
	w.open("obmedzenaDanovaPovinnost")
	w.empty("datumOd", "datumDo", "TIN")
	w.close("obmedzenaDanovaPovinnost")

	// tabuľka K: zápočet minimálnej dane z minulých období
	w.open("tabK")
	w.open("obdobiaMinimalDane")
	credits := r.Credits
	if len(credits) > 4 {
		credits = credits[len(credits)-4:]
	}
	var kUsed, kLeft money.Dec
	for i := 0; i < 4; i++ {
		n := fmt.Sprintf("obdobie%d", i+1)
		w.open(n)
		if i < len(credits) {
			u := credits[i]
			w.el("datumOd", fmt.Sprintf("1.1.%d", u.Year))
			w.el("datumDo", fmt.Sprintf("31.12.%d", u.Year))
			w.el("vyskaKladnehoRozdielu", dec(u.Total))
			w.el("zapocitanaVPredObdobiach", optDec(u.Before))
			w.el("zapocitanaVDanomObdobi", optDec(u.Used))
			w.el("zostavajucaCast", optDec(u.Left))
			kUsed, kLeft = kUsed.Add(u.Used), kLeft.Add(u.Left)
		} else {
			w.empty("datumOd", "datumDo", "vyskaKladnehoRozdielu", "zapocitanaVPredObdobiach", "zapocitanaVDanomObdobi", "zostavajucaCast")
		}
		w.close(n)
	}
	w.close("obdobiaMinimalDane")
	w.open("spolu")
	w.el("zapocitanaVDanomObdobi", optDec(kUsed))
	w.el("zostavajucaCast", optDec(kLeft))
	w.close("spolu")
	w.close("tabK")

	// osobitné časti priznania Fiškus nevypĺňa
	two := func(n string) {
		w.open(n)
		w.empty("s1", "s2")
		w.close(n)
	}
	w.open("zdaneniePar17f")
	for i := 1; i <= 31; i++ {
		n := fmt.Sprintf("r%02d", i)
		if i <= 6 || (i >= 14 && i <= 19) {
			two(n)
		} else {
			w.el(n, "")
		}
	}
	w.close("zdaneniePar17f")
	w.open("podielyNaZiskuPar51e")
	for i := 1; i <= 9; i++ {
		n := fmt.Sprintf("r%02d", i)
		if i >= 4 && i <= 6 {
			two(n)
		} else {
			w.el(n, "")
		}
	}
	w.close("podielyNaZiskuPar51e")
	w.open("vynosyZoStatnychDlhopisov")
	for i := 1; i <= 14; i++ {
		n := fmt.Sprintf("r%d", i)
		if i == 4 { // pevné sadzby dane
			w.open(n)
			w.el("s1", "16")
			w.el("s2", "13")
			w.close(n)
		} else {
			two(n)
		}
	}
	w.close("vynosyZoStatnychDlhopisov")
	w.el("c7paragraf50", "0")
	w.el("suhlasZasl", "0")
	w.empty("c7r1", "c7r2", "c7r3", "c7r4", "c7r5")
	w.open("c7prijimatel1")
	w.empty("suma", "ico")
	w.open("obchodneMeno")
	w.empty("riadok", "riadok")
	w.close("obchodneMeno")
	w.close("c7prijimatel1")
	w.el("osobitneZaznamy", "")
	w.open("opravnenaOsoba")
	sg := in.Signer.Normalize()
	w.el("priezvisko", cut(sg.Last, 60))
	w.el("meno", cut(sg.First, 60))
	w.el("titul", cut(sg.Title, 10))
	w.el("titulZa", cut(sg.TitleAfter, 10))
	w.el("postavenie", cut(sg.Role, 60))
	w.open("trvalyPobyt")
	w.el("ulica", cut(sg.Street, 60))
	w.el("cislo", cut(sg.Number, 10))
	w.el("psc", sg.Zip)
	w.el("obec", cut(sg.City, 60))
	w.el("stat", cut(sg.Country, 60))
	w.el("tel", cut(sg.Phone, 20))
	w.el("emailFax", cut(sg.Email, 60))
	w.close("trvalyPobyt")
	w.close("opravnenaOsoba")
	w.el("pocetPriloh", "")
	w.el("datumVyhlasenia", today)
	w.open("platenieDanePar17f")
	w.el("ziadam17f", "0")
	for i := 0; i < 5; i++ {
		w.open("splatka")
		w.empty("datumSplat", "suma")
		w.close("splatka")
	}
	w.el("datum", "")
	w.close("platenieDanePar17f")
	w.open("vrateniePreplatku")
	w.el("vratit", "0")
	w.open("sposobPlatby")
	w.el("poukazka", "0")
	w.el("ucet", "0")
	w.close("sposobPlatby")
	w.open("bankovyUcet")
	w.el("IBAN", "")
	w.close("bankovyUcet")
	w.el("datum", "")
	w.close("vrateniePreplatku")
	w.open("prilPar13aA13b")
	w.empty("r01", "cisloPatentuSoftver", "r02", "cisloPatentu", "r03")
	w.close("prilPar13aA13b")
	w.close("telo")
	w.close("dokument")
	return w.b.Bytes(), nil
}
