// Package calloff vedie záznamy o tovare v režime call-off stock (§ 70
// zákona o DPH): dodávateľ, ktorý tovar premiestnil do skladu v inom
// členskom štáte pre vopred známeho odberateľa (§ 8a), a odberateľ, pre
// ktorého je tovar uložený v tuzemsku (§ 11a). Z dodávateľských záznamov
// vzniká II. časť súhrnného výkazu.
package calloff

import (
	"sort"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/party"
)

// Strana záznamu.
const (
	SideOut = "out" // som dodávateľ: tovar je v sklade v inom členskom štáte (§ 8a)
	SideIn  = "in"  // som odberateľ: tovar dodávateľa z EÚ je v sklade v tuzemsku (§ 11a)
)

// Months je lehota, do ktorej musí odberateľ tovar prevziať.
const Months = 12

// SoonDays: koľko dní pred koncom lehoty záznam upozorní.
const SoonDays = 60

// Entry je jedna zásielka v režime call-off stock.
type Entry struct {
	ID      int64  `json:"id"`
	Side    string `json:"side"`
	Partner string `json:"partner"` // odberateľ (out) alebo dodávateľ (in)
	VATID   string `json:"vatId"`   // jeho IČ DPH s kódom štátu
	// Sent je deň odoslania, Arrived deň skončenia prepravy v sklade — od
	// neho plynie lehota 12 mesiacov.
	Sent      invoice.Date `json:"sent"`
	Arrived   invoice.Date `json:"arrived"`
	Warehouse string       `json:"warehouse"` // adresa skladu
	Keeper    string       `json:"keeper"`    // IČ DPH prevádzkovateľa skladu, ak je iný ako odberateľ
	Goods     string       `json:"goods"`     // opis tovaru
	Quantity  string       `json:"quantity"`
	Value     money.Dec    `json:"value"`
	// Nahradenie odberateľa inou zdaniteľnou osobou (§ 8a ods. 5).
	ReplacedOn invoice.Date `json:"replacedOn"`
	NewPartner string       `json:"newPartner"`
	NewVATID   string       `json:"newVatId"`
	// ReturnedOn: tovar sa vrátil dodávateľovi; SuppliedOn: odberateľ
	// prevzal všetok tovar (dodanie / nadobudnutie).
	ReturnedOn invoice.Date `json:"returnedOn"`
	SuppliedOn invoice.Date `json:"suppliedOn"`
	Note       string       `json:"note"`
}

// Deadline je posledný deň lehoty na prevzatie tovaru.
func (e Entry) Deadline() invoice.Date { return e.Arrived.AddMonths(Months) }

// Stavy zásielky.
const (
	StatusOpen     = "open"     // tovar je v sklade, lehota plynie
	StatusSoon     = "soon"     // lehota sa končí do SoonDays dní
	StatusOverdue  = "overdue"  // lehota uplynula — premiestnenie podľa § 8 ods. 4
	StatusSupplied = "supplied" // odberateľ tovar prevzal
	StatusReturned = "returned" // tovar sa vrátil
)

// Status vráti stav zásielky k dňu today.
func (e Entry) Status(today invoice.Date) string {
	switch {
	case !e.SuppliedOn.IsZero():
		return StatusSupplied
	case !e.ReturnedOn.IsZero():
		return StatusReturned
	case today.After(e.Deadline()):
		return StatusOverdue
	case today.DaysUntil(e.Deadline()) <= SoonDays:
		return StatusSoon
	}
	return StatusOpen
}

func fe(field, msg string) error {
	return &invoice.ValidationError{Fields: []invoice.FieldError{{Field: field, Message: msg}}}
}

// euID overí IČ DPH z iného členského štátu a vráti ho bez medzier.
func euID(field, id string) (string, error) {
	id = party.NormalizeID(id)
	c := party.VATCountry(id, "")
	if len(id) < 4 || c == "" || !party.IsEU(c) {
		return "", fe(field, "Zadajte IČ DPH s kódom členského štátu, napr. CZ12345678")
	}
	if c == "SK" {
		return "", fe(field, "IČ DPH musí byť z iného členského štátu")
	}
	return id, nil
}

// Normalize overí záznam a upraví texty a IČ DPH.
func Normalize(e Entry) (Entry, error) {
	for _, p := range []*string{&e.Partner, &e.Warehouse, &e.Goods, &e.Quantity, &e.NewPartner, &e.Note} {
		*p = strings.TrimSpace(*p)
	}
	if e.Side != SideOut && e.Side != SideIn {
		return e, fe("side", "Vyberte, či ste dodávateľ alebo odberateľ")
	}
	if e.Partner == "" {
		return e, fe("partner", "Doplňte názov")
	}
	var err error
	if e.VATID, err = euID("vatId", e.VATID); err != nil {
		return e, err
	}
	if e.Sent.IsZero() {
		return e, fe("sent", "Doplňte deň odoslania")
	}
	if e.Arrived.IsZero() {
		return e, fe("arrived", "Doplňte deň skončenia prepravy")
	}
	if e.Arrived.Before(e.Sent) {
		return e, fe("arrived", "Preprava sa nemôže skončiť pred odoslaním")
	}
	if e.Goods == "" {
		return e, fe("goods", "Doplňte opis tovaru")
	}
	if e.Value.Sign() < 0 {
		return e, fe("value", "Hodnota nemôže byť záporná")
	}
	e.Value = e.Value.RoundCents()
	if e.Keeper = party.NormalizeID(e.Keeper); e.Keeper != "" {
		if e.Keeper, err = keeperID(e); err != nil {
			return e, err
		}
	}
	if e.ReplacedOn.IsZero() {
		e.NewPartner, e.NewVATID = "", ""
	} else {
		if e.Side != SideOut {
			return e, fe("replacedOn", "Nahradenie odberateľa zapisuje dodávateľ")
		}
		if e.ReplacedOn.Before(e.Arrived) || e.ReplacedOn.After(e.Deadline()) {
			return e, fe("replacedOn", "Odberateľa možno nahradiť do 12 mesiacov od skončenia prepravy")
		}
		if e.NewPartner == "" {
			return e, fe("newPartner", "Doplňte názov nového odberateľa")
		}
		if e.NewVATID, err = euID("newVatId", e.NewVATID); err != nil {
			return e, err
		}
		if party.VATCountry(e.NewVATID, "") != party.VATCountry(e.VATID, "") {
			return e, fe("newVatId", "Nový odberateľ musí byť z toho istého členského štátu")
		}
		if e.NewVATID == e.VATID {
			return e, fe("newVatId", "Nový odberateľ má rovnaké IČ DPH")
		}
	}
	for _, d := range []struct {
		field string
		date  invoice.Date
	}{{"returnedOn", e.ReturnedOn}, {"suppliedOn", e.SuppliedOn}} {
		if !d.date.IsZero() && d.date.Before(e.Sent) {
			return e, fe(d.field, "Dátum je pred odoslaním tovaru")
		}
	}
	return e, nil
}

// keeperID: prevádzkovateľ skladu môže byť aj tuzemský (pri § 11a).
func keeperID(e Entry) (string, error) {
	c := party.VATCountry(e.Keeper, "")
	if len(e.Keeper) < 4 || !party.IsEU(c) {
		return "", fe("keeper", "Zadajte IČ DPH s kódom členského štátu")
	}
	return e.Keeper, nil
}

// Buyer vráti odberateľa, pre ktorého je tovar určený k dňu d.
func (e Entry) Buyer(d invoice.Date) (name, vatID string) {
	if !e.ReplacedOn.IsZero() && !d.Before(e.ReplacedOn) {
		return e.NewPartner, e.NewVATID
	}
	return e.Partner, e.VATID
}

// SVLine je riadok II. časti súhrnného výkazu.
type SVLine struct {
	Country string       `json:"country"`
	VATID   string       `json:"vatId"`    // IČ DPH odberateľa bez kódu štátu
	OldID   string       `json:"oldVatId"` // pôvodný odberateľ pri nahradení
	Return  bool         `json:"return"`   // vrátenie tovaru
	Name    string       `json:"name"`
	Date    invoice.Date `json:"date"`
	Goods   string       `json:"goods"`
}

func split(id string) (country, number string) {
	country = party.VATCountry(id, "")
	return country, strings.TrimPrefix(id, country)
}

// SVLines vráti riadky II. časti súhrnného výkazu za obdobie from–to:
// premiestnenie v období odoslania, nahradenie odberateľa a vrátenie tovaru
// v období, keď nastali. Hodnota sa neuvádza.
func SVLines(entries []Entry, from, to invoice.Date) []SVLine {
	in := func(d invoice.Date) bool { return !d.IsZero() && !d.Before(from) && !d.After(to) }
	out := []SVLine{}
	for _, e := range entries {
		if e.Side != SideOut {
			continue
		}
		c, id := split(e.VATID)
		if in(e.Sent) {
			out = append(out, SVLine{Country: c, VATID: id, Name: e.Partner, Date: e.Sent, Goods: e.Goods})
		}
		if in(e.ReplacedOn) {
			_, nid := split(e.NewVATID)
			out = append(out, SVLine{Country: c, VATID: nid, OldID: id, Name: e.NewPartner, Date: e.ReplacedOn, Goods: e.Goods})
		}
		if in(e.ReturnedOn) {
			name, vid := e.Buyer(e.ReturnedOn)
			_, rid := split(vid)
			out = append(out, SVLine{Country: c, VATID: rid, Return: true, Name: name, Date: e.ReturnedOn, Goods: e.Goods})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}
