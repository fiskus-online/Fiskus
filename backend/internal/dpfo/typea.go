package dpfo

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// Daňové priznanie typ A (tlačivo DPFOAv25, schéma dpfo_a2025.xsd): pre
// daňovníka, ktorý má príjmy len zo závislej činnosti. Výpočet je ten istý
// ako pri type B bez podnikania; líšia sa čísla riadkov a tvar XML.

// ErrNotTypeA: daňovník má aj iné príjmy — podáva typ B.
var ErrNotTypeA = errors.New("Priznanie typ A je len pre príjmy zo zamestnania — pri príjmoch alebo výdavkoch z podnikania, strate či preddavkoch z podnikania podajte typ B")

// TypeA povie, či daňovník môže podať priznanie typ A: má príjem zo
// zamestnania a žiadne podnikanie.
func TypeA(in Input) bool {
	return in.EmpIncome.Sign() > 0 && in.Income.IsZero() && in.Expenses.IsZero() && in.Prepaid.IsZero() && len(in.Losses) == 0
}

// rowsAB priraďuje riadky typu A k riadkom výpočtu typu B.
var rowsAB = [][2]string{
	{"34", "36"}, {"36", "37"}, {"39", "38"}, {"40", "73"}, {"41", "74"}, {"42", "75"}, {"43", "77"}, {"44", "80"}, {"45", "81"},
	{"56", "116"}, {"57", "117"}, {"58", "118"}, {"59", "119"}, {"60", "120"}, {"61", "121"}, {"62", "122"}, {"64", "124"},
	{"69", "131"}, {"71", "135"}, {"72", "136"}, {"82", "152"},
}

// RowsA vráti riadky priznania typ A z výpočtu.
func RowsA(res Result) map[string]money.Dec {
	out := map[string]money.Dec{}
	for _, m := range rowsAB {
		out[m[0]] = res.Rows[m[1]]
	}
	return out
}

// bodyRowsA sú riadky r34 – r80 v poradí schémy.
func bodyRowsA() []string {
	var out []string
	for i := 34; i <= 80; i++ {
		out = append(out, fmt.Sprint(i))
		if i == 56 {
			out = append(out, "56a")
		}
	}
	return out
}

// alwaysA: riadky, ktoré sa uvádzajú aj s nulou.
var alwaysA = map[string]bool{"34": true, "36": true, "39": true, "40": true, "43": true, "44": true, "45": true, "56": true}

type xmlw struct{ b bytes.Buffer }

func (w *xmlw) open(n string)  { w.b.WriteString("<" + n + ">") }
func (w *xmlw) close(n string) { w.b.WriteString("</" + n + ">") }
func (w *xmlw) el(n, v string) {
	w.open(n)
	_ = xml.EscapeText(&w.b, []byte(v))
	w.close(n)
}
func (w *xmlw) empty(names ...string) {
	for _, n := range names {
		w.el(n, "")
	}
}

// months zapíše m00 – m12: celý rok = m00, inak jednotlivé mesiace.
func (w *xmlw) months(m [12]bool, any bool) {
	all := any
	for _, on := range m {
		all = all && on
	}
	w.el("m00", flag(all))
	for i, on := range m {
		w.el(fmt.Sprintf("m%02d", i+1), flag(any && !all && on))
	}
}

// XMLA zostaví priznanie typ A.
func XMLA(in Input, res Result) ([]byte, error) {
	if !TypeA(in) {
		return nil, ErrNotTypeA
	}
	rows := RowsA(res)
	tp := in.Taxpayer
	iban := strings.ReplaceAll(strings.ToUpper(in.RefundIBAN), " ", "")

	var w xmlw
	w.b.WriteString(`<?xml version="1.0" encoding="utf-8"?>` + "\n")
	w.open("dokument")
	w.open("hlavicka")
	w.el("DICaleboRodneCislo", digits(tp.DIC))
	w.el("datumNarodenia", tp.BirthDate)
	w.open("typDP")
	w.el("rdp", "1")
	w.el("odp", "0")
	w.el("ddp", "0")
	w.close("typDP")
	w.open("zdanovacieObdobie")
	w.el("rok", fmt.Sprint(in.Year))
	w.el("datumDDP", "")
	w.close("zdanovacieObdobie")
	w.el("priezvisko", tp.Surname)
	w.el("meno", tp.Name)
	w.el("titul", tp.Title)
	w.el("titulZa", tp.TitleAft)
	w.open("adresaTrvPobytu")
	w.el("ulica", tp.Street)
	w.el("cislo", tp.Number)
	w.el("psc", strings.ReplaceAll(tp.Zip, " ", ""))
	w.el("obec", tp.City)
	w.el("stat", tp.Country)
	w.close("adresaTrvPobytu")
	w.open("nerezident")
	w.el("nerezident", "0")
	w.empty("datumOd", "datumDo", "TIN")
	w.close("nerezident")
	w.open("adresaObvPobytu")
	w.empty("ulica", "cislo", "psc", "obec")
	w.close("adresaObvPobytu")
	w.open("zastupca")
	w.empty("priezvisko", "meno", "titul", "titulZa", "rodneCislo", "ulica", "cislo", "psc", "obec", "stat", "tel", "email")
	w.close("zastupca")
	w.close("hlavicka")

	w.open("telo")
	w.el("r27", "0")
	w.el("r28", "")
	// manžel/ka (r. 29, 30)
	sp := in.Spouse
	named := sp != nil && strings.TrimSpace(sp.Name) != ""
	w.open("r29")
	if named {
		w.el("priezviskoMeno", strings.TrimSpace(sp.Name))
		w.el("rodneCislo", rcDigits(sp.RC))
	} else {
		w.empty("priezviskoMeno", "rodneCislo")
	}
	w.close("r29")
	w.open("r30")
	if named && sp.Months > 0 {
		w.el("uplatnujemNaManzelku", "1")
		w.el("vlastnePrijmy", sp.OwnIncome.RoundCents().String())
		w.el("pocetMesiacov", fmt.Sprint(min(sp.Months, 12)))
	} else {
		w.el("uplatnujemNaManzelku", "0")
		w.empty("vlastnePrijmy", "pocetMesiacov")
	}
	w.close("r30")
	// deti (r. 31): formulár má 4 miesta, ďalšie deti idú do osobitných záznamov
	w.open("r31")
	for i := 0; i < 4; i++ {
		w.open("dieta")
		if i < len(in.Children) {
			ch := in.Children[i]
			w.el("priezviskoMeno", strings.TrimSpace(ch.Name))
			w.el("rodneCislo", rcDigits(ch.RC))
			w.months(ch.Months, true)
		} else {
			w.empty("priezviskoMeno", "rodneCislo")
			w.months([12]bool{}, false)
		}
		w.close("dieta")
	}
	w.close("r31")
	w.el("r31a", flag(len(in.Children) > 4))
	w.el("uplatnujemPar33Ods8", "0")
	w.open("r32")
	w.empty("priezviskoMeno", "rodneCislo")
	w.months([12]bool{}, false)
	w.el("druhaOsobaPodalaDPvSR", "0")
	w.el("dokladRocZuct", "0")
	w.el("dokladVyskaDane", "0")
	w.close("r32")
	w.el("r32a", "")
	w.open("r33")
	w.el("uplatnujemBonusPar33a", "0")
	w.empty("zaplateneUroky", "pocetMesiacov", "datumZacatiaUroceniaUveru", "datumUzavretiaZmluvyOUvere")
	w.close("r33")
	for _, k := range bodyRowsA() {
		v, ok := rows[k]
		if ok && (alwaysA[k] || !v.IsZero()) {
			w.el("r"+k, v.RoundCents().String())
		} else {
			w.el("r"+k, "")
		}
	}
	// podiel zaplatenej dane (§ 50)
	share := in.NGOICO != "" && !rows["82"].IsZero()
	w.open("r81")
	w.el("neuplatnujemPar50", flag(!share))
	first, rest := "", ""
	if share {
		w.el("ico", digits(in.NGOICO))
		first, rest = splitLine(strings.TrimSpace(in.NGOName), 37)
	} else {
		w.el("ico", "")
	}
	w.open("obchodneMeno")
	w.el("riadok", first)
	w.el("riadok", rest)
	w.close("obchodneMeno")
	w.el("splnam3per", flag(share && in.Volunteer))
	w.el("suhlasSoZaslanim", "0")
	w.close("r81")
	if share {
		w.el("r82", amount(rows["82"]))
	} else {
		w.el("r82", "")
	}
	w.open("r83")
	w.el("neuplatnujemPar50aa", "1")
	for _, p := range []string{"rodicA", "rodicB"} {
		w.open(p)
		w.empty("rodneCislo", "priezvisko", "meno")
		w.close(p)
	}
	w.el("bolZverenyDoStarostlivosti", "0")
	w.close("r83")
	w.open("osobitneZaznamy")
	w.el("uvadza", "0")
	for i := 0; i < 3; i++ {
		w.open("udajeOprijmoch")
		w.empty("kodStatu", "prijmy", "vydavky", "zTohoVydavky")
		w.close("udajeOprijmoch")
	}
	w.el("zaznamy", "")
	w.close("osobitneZaznamy")
	w.empty("r84", "r85", "r85a")
	w.el("r86", fmt.Sprint(max(in.Attachments, 0)))
	w.el("datumVyhlasenia", in.Date)
	// žiadosť o vyplatenie bonusu a vrátenie preplatku
	bonus, refund := res.BonusPaid.Sign() > 0, res.Refund.Sign() > 0
	w.open("danovyPreplatokBonus")
	w.el("vyplatitDanovyBonus", flag(bonus))
	w.el("vyplatitZamPremiu", "0")
	w.el("vyplatitDanovyBonusUroky", "0")
	w.el("vratitDanPreplatok", flag(refund))
	w.open("sposobPlatby")
	w.el("poukazka", flag((bonus || refund) && iban == ""))
	w.el("ucet", flag((bonus || refund) && iban != ""))
	w.el("ucetZahranicnyIny", "0")
	w.close("sposobPlatby")
	w.open("bankovyUcet")
	if bonus || refund {
		w.el("IBAN", iban)
	} else {
		w.el("IBAN", "")
	}
	w.close("bankovyUcet")
	if bonus || refund {
		w.el("datum", in.Date)
	} else {
		w.el("datum", "")
	}
	w.close("danovyPreplatokBonus")
	w.close("telo")
	w.close("dokument")
	return w.b.Bytes(), nil
}
