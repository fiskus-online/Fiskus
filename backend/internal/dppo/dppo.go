// Package dppo počíta daň z príjmov právnickej osoby: z výsledku
// hospodárenia cez pripočítateľné a odpočítateľné položky na základ dane,
// odpočet daňovej straty (§ 30), sadzbu podľa zdaniteľných príjmov (§ 15),
// minimálnu daň a jej zápočet (§ 46b) a preddavky na ďalšie obdobie (§ 42).
// Všetky sumy sa zaokrúhľujú matematicky na centy (§ 47).
package dppo

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// ErrYear: pre rok nie sú v programe zákonné hodnoty.
var ErrYear = errors.New("Pre tento rok program nemá sadzby dane z príjmov právnickej osoby")

// Tier je pásmo minimálnej dane: príjmy nad Over.
type Tier struct {
	Over money.Dec `json:"over"`
	Tax  money.Dec `json:"tax"`
}

// Params sú zákonné hodnoty roka.
type Params struct {
	Year      int       `json:"year"`
	LowLimit  money.Dec `json:"lowLimit"`  // príjmy do tejto sumy vrátane: LowRate
	HighLimit money.Dec `json:"highLimit"` // príjmy nad túto sumu: HighRate
	LowRate   int       `json:"lowRate"`
	Rate      int       `json:"rate"`
	HighRate  int       `json:"highRate"`
	MinTax    []Tier    `json:"minTax"`
	// MicroLimit: príjmy mikrodaňovníka (§ 2 písm. w) — suma pre
	// registráciu k DPH).
	MicroLimit   money.Dec `json:"microLimit"`
	QuarterOver  money.Dec `json:"quarterOver"`  // daň nad túto sumu: štvrťročné preddavky
	MonthOver    money.Dec `json:"monthOver"`    // daň nad túto sumu: mesačné preddavky
	LossYears    int       `json:"lossYears"`    // koľko rokov možno stratu odpočítavať
	CreditYears  int       `json:"creditYears"`  // koľko rokov možno započítať minimálnu daň
	LossHalfBase bool      `json:"lossHalfBase"` // ostatní daňovníci: najviac polovica základu
}

func eur(s string) money.Dec { return money.MustParse(s) }

var baseTiers = []Tier{{eur("0"), eur("340")}, {eur("50000"), eur("960")}, {eur("250000"), eur("1920")}, {eur("500000"), eur("3840")}}

var params = map[int]Params{
	2025: {Year: 2025, LowLimit: eur("100000"), HighLimit: eur("5000000"), LowRate: 10, Rate: 21, HighRate: 24,
		MinTax: baseTiers, MicroLimit: eur("50000"), QuarterOver: eur("5000"), MonthOver: eur("16600"), LossYears: 5, CreditYears: 3, LossHalfBase: true},
	2026: {Year: 2026, LowLimit: eur("100000"), HighLimit: eur("5000000"), LowRate: 10, Rate: 21, HighRate: 24,
		MinTax:     append(append([]Tier{}, baseTiers...), Tier{eur("5000000"), eur("11520")}),
		MicroLimit: eur("50000"), QuarterOver: eur("5000"), MonthOver: eur("16600"), LossYears: 5, CreditYears: 3, LossHalfBase: true},
}

// Years vráti roky so zákonnými hodnotami.
func Years() []int {
	out := make([]int, 0, len(params))
	for y := range params {
		out = append(out, y)
	}
	sort.Ints(out)
	return out
}

// ParamsFor vráti zákonné hodnoty roka.
func ParamsFor(year int) (Params, bool) { p, ok := params[year]; return p, ok }

// Item je položka upravujúca výsledok hospodárenia.
type Item struct {
	Text   string    `json:"text"`
	Amount money.Dec `json:"amount"`
	// Row je riadok II. časti priznania, do ktorého položka patrí
	// (AddRows, SubRows); prázdne = ostatné (r. 180, r. 290).
	Row string `json:"row,omitempty"`
}

// AddRows sú riadky priznania, do ktorých možno zaradiť vlastnú položku
// zvyšujúcu výsledok hospodárenia; SubRows znižujúcu. Riadok 130 je
// rozpis tabuľky A z nedaňových účtov rozvrhu.
var (
	AddRows = []string{"r110", "r140", "r150", "r170", "r180"}
	SubRows = []string{"r210", "r230", "r240", "r250", "r260", "r270", "r290"}
)

// Signer je osoba oprávnená podať priznanie za právnickú osobu
// (štatutár alebo splnomocnená osoba).
type Signer struct {
	Last       string `json:"last"`
	First      string `json:"first"`
	Title      string `json:"title"`
	TitleAfter string `json:"titleAfter"`
	Role       string `json:"role"` // vzťah k právnickej osobe, napr. konateľ
	// trvalý pobyt
	Street  string `json:"street"`
	Number  string `json:"number"`
	Zip     string `json:"zip"`
	City    string `json:"city"`
	Country string `json:"country"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

// Normalize oreže medzery a z PSČ ponechá číslice.
func (s Signer) Normalize() Signer {
	for _, p := range []*string{&s.Last, &s.First, &s.Title, &s.TitleAfter, &s.Role, &s.Street, &s.Number, &s.City, &s.Country, &s.Phone, &s.Email} {
		*p = strings.TrimSpace(*p)
	}
	s.Zip = digits(s.Zip)
	return s
}

// Empty: osoba nie je zadaná.
func (s Signer) Empty() bool { return s.Normalize() == Signer{} }

// Carry je suma prenášaná z minulého roka: neodpočítaná daňová strata
// alebo nezapočítaná minimálna daň.
type Carry struct {
	Year int       `json:"year"`
	Left money.Dec `json:"left"`
	// Total je pôvodná výška (celá strata alebo celý rozdiel minimálnej
	// dane) — do tabuliek D a K priznania; 0 = rovnaká ako Left.
	Total money.Dec `json:"total"`
}

// Voľby, ktoré zákon viaže na ďalšie podmienky — rozhoduje daňovník.
const (
	MicroAuto = ""    // podľa príjmov
	MicroYes  = "yes" // je mikrodaňovník
	MicroNo   = "no"  // nie je (napr. prepojené osoby)

	MinTaxFull = ""     // plná
	MinTaxHalf = "half" // polovica (najmenej 20 % zamestnancov so zdravotným postihnutím)
	MinTaxNone = "none" // neplatí sa (prvé obdobie novej firmy, likvidácia, konkurz…)
)

// Input sú údaje na výpočet. Result, Revenue a Books dopĺňa účtovníctvo.
type Input struct {
	Year int `json:"year"`
	// z účtovníctva
	Result     money.Dec `json:"result"`     // výsledok hospodárenia pred zdanením
	Revenue    money.Dec `json:"revenue"`    // výnosy spolu
	BooksAdd   []Item    `json:"booksAdd"`   // nedaňové náklady podľa účtového rozvrhu
	BooksSub   []Item    `json:"booksSub"`   // nedaňové výnosy podľa účtového rozvrhu
	IgnoreBook bool      `json:"ignoreBook"` // nedaňové účty z rozvrhu nepoužiť (zadám sám)
	// zadáva daňovník
	Add            []Item     `json:"add"`
	Sub            []Item     `json:"sub"`
	TaxableRevenue *money.Dec `json:"taxableRevenue"` // zdaniteľné príjmy, ak sa líšia od výnosov
	Micro          string     `json:"micro"`
	Losses         []Carry    `json:"losses"`
	LossLimit      *money.Dec `json:"lossLimit"` // odpočítať najviac (inak čo zákon dovolí)
	Reliefs        money.Dec  `json:"reliefs"`   // úľavy a zápočet dane zaplatenej v zahraničí
	MinTax         string     `json:"minTax"`
	Credits        []Carry    `json:"credits"` // minimálna daň z minulých rokov na zápočet
	Prepaid        money.Dec  `json:"prepaid"` // zaplatené preddavky
	// do hlavičky priznania (XML)
	NACE     string `json:"nace"`     // hlavná činnosť SK NACE, 5 číslic
	Activity string `json:"activity"` // názov hlavnej činnosti
	Signer   Signer `json:"signer"`   // osoba oprávnená na podanie
}

// Row je riadok výpočtu na obrazovku a tlač.
type Row struct {
	Key    string    `json:"key"`
	Text   string    `json:"text"`
	Amount money.Dec `json:"amount"`
	Sum    bool      `json:"sum,omitempty"`   // medzisúčet
	Final  bool      `json:"final,omitempty"` // konečná suma
	Detail bool      `json:"detail,omitempty"`
}

// Used je použitie prenesenej sumy v tomto roku.
type Used struct {
	Year int       `json:"year"`
	Used money.Dec `json:"used"`
	Left money.Dec `json:"left"` // zostáva do ďalších rokov
	Last int       `json:"last"` // posledný rok, keď ju možno uplatniť
	// Total je pôvodná výška, Before časť uplatnená v minulých rokoch.
	Total  money.Dec `json:"total"`
	Before money.Dec `json:"before"`
}

// Advance sú preddavky na ďalšie zdaňovacie obdobie.
type Advance struct {
	Kind   string    `json:"kind"` // "", "quarter", "month"
	Amount money.Dec `json:"amount"`
}

// Result je výpočet dane.
type Result struct {
	Params    Params    `json:"params"`
	Rows      []Row     `json:"rows"`
	Rate      int       `json:"rate"`
	Micro     bool      `json:"micro"`
	Base      money.Dec `json:"base"`      // základ dane (záporný = daňová strata)
	LossUsed  []Used    `json:"lossUsed"`  // odpočet strát po rokoch
	Credits   []Used    `json:"credits"`   // zápočet minimálnej dane po rokoch
	NewCredit money.Dec `json:"newCredit"` // minimálna daň na zápočet v ďalších rokoch
	Due       money.Dec `json:"due"`       // daň za rok
	Balance   money.Dec `json:"balance"`   // kladný = doplatok, záporný = preplatok
	Advance   Advance   `json:"advance"`
	Notes     []string  `json:"notes"`
}

func fieldErr(field, msg string) error {
	return &invoice.ValidationError{Fields: []invoice.FieldError{{Field: field, Message: msg}}}
}

func checkItems(field string, items []Item, rows []string) error {
	for i, it := range items {
		if it.Row != "" && !slices.Contains(rows, it.Row) {
			return fieldErr(fmt.Sprintf("%s.%d.row", field, i), "Neznámy riadok priznania")
		}
		if strings.TrimSpace(it.Text) == "" {
			return fieldErr(fmt.Sprintf("%s.%d.text", field, i), "Doplňte, o akú položku ide")
		}
		if it.Amount.Sign() <= 0 {
			return fieldErr(fmt.Sprintf("%s.%d.amount", field, i), "Suma musí byť kladná")
		}
	}
	return nil
}

func checkCarry(field string, year int, cs []Carry) error {
	seen := map[int]bool{}
	for i, c := range cs {
		if c.Year >= year || c.Year < 2000 {
			return fieldErr(fmt.Sprintf("%s.%d.year", field, i), "Rok musí byť pred rokom priznania")
		}
		if seen[c.Year] {
			return fieldErr(fmt.Sprintf("%s.%d.year", field, i), "Rok je uvedený dvakrát")
		}
		seen[c.Year] = true
		if c.Left.Sign() <= 0 {
			return fieldErr(fmt.Sprintf("%s.%d.left", field, i), "Suma musí byť kladná")
		}
		if !c.Total.IsZero() && c.Total.Cmp(c.Left) < 0 {
			return fieldErr(fmt.Sprintf("%s.%d.total", field, i), "Pôvodná suma nemôže byť nižšia ako zostatok")
		}
	}
	return nil
}

// Check overí údaje, ktoré zadáva daňovník.
func Check(in Input) error {
	if _, ok := params[in.Year]; !ok {
		return ErrYear
	}
	if err := checkItems("add", in.Add, AddRows); err != nil {
		return err
	}
	if err := checkItems("sub", in.Sub, SubRows); err != nil {
		return err
	}
	if in.TaxableRevenue != nil && in.TaxableRevenue.Sign() < 0 {
		return fieldErr("taxableRevenue", "Príjmy nemôžu byť záporné")
	}
	switch in.Micro {
	case MicroAuto, MicroYes, MicroNo:
	default:
		return fieldErr("micro", "Neznáma voľba")
	}
	switch in.MinTax {
	case MinTaxFull, MinTaxHalf, MinTaxNone:
	default:
		return fieldErr("minTax", "Neznáma voľba")
	}
	if err := checkCarry("losses", in.Year, in.Losses); err != nil {
		return err
	}
	if err := checkCarry("credits", in.Year, in.Credits); err != nil {
		return err
	}
	if in.LossLimit != nil && in.LossLimit.Sign() < 0 {
		return fieldErr("lossLimit", "Suma nemôže byť záporná")
	}
	if in.Reliefs.Sign() < 0 {
		return fieldErr("reliefs", "Suma nemôže byť záporná")
	}
	if in.Prepaid.Sign() < 0 {
		return fieldErr("prepaid", "Suma nemôže byť záporná")
	}
	if sg := in.Signer.Normalize(); !sg.Empty() {
		switch {
		case sg.Last == "":
			return fieldErr("signer.last", "Doplňte priezvisko osoby oprávnenej na podanie")
		case sg.First == "":
			return fieldErr("signer.first", "Doplňte meno osoby oprávnenej na podanie")
		case sg.Role == "":
			return fieldErr("signer.role", "Doplňte vzťah k firme, napr. konateľ")
		case sg.Zip != "" && len(sg.Zip) != 5:
			return fieldErr("signer.zip", "PSČ má 5 číslic")
		case sg.Email != "" && !strings.Contains(sg.Email, "@"):
			return fieldErr("signer.email", "Neplatný e-mail")
		}
	}
	if n := digits(in.NACE); in.NACE != "" && len(n) != 5 {
		return fieldErr("nace", "Kód SK NACE má 5 číslic (napr. 62010)")
	}
	return nil
}

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

func sum(items []Item) money.Dec {
	s := money.Zero
	for _, it := range items {
		s = s.Add(it.Amount.RoundCents())
	}
	return s
}

func minDec(a, b money.Dec) money.Dec {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

func pct(d money.Dec, p int) money.Dec {
	return d.MulRatio(money.FromInt(int64(p)), money.FromInt(100)).RoundCents()
}

// spend rozdelí sumu limit medzi prenesené sumy od najstaršej; staršie ako
// years rokov sa už nedajú použiť.
func spend(cs []Carry, year, years int, limit money.Dec) (used []Used, total money.Dec, expired []int) {
	sorted := append([]Carry(nil), cs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Year < sorted[j].Year })
	for _, c := range sorted {
		if c.Year < year-years {
			expired = append(expired, c.Year)
			continue
		}
		left := c.Left.RoundCents()
		u := minDec(left, limit)
		limit = limit.Sub(u)
		total = total.Add(u)
		orig := c.Total.RoundCents()
		if orig.IsZero() {
			orig = left
		}
		used = append(used, Used{Year: c.Year, Used: u, Left: left.Sub(u), Last: c.Year + years, Total: orig, Before: orig.Sub(left)})
	}
	return used, total, expired
}

func years(ys []int) string {
	s := make([]string, len(ys))
	for i, y := range ys {
		s[i] = fmt.Sprint(y)
	}
	return strings.Join(s, ", ")
}

// MinTaxFor vráti minimálnu daň podľa zdaniteľných príjmov.
func (p Params) MinTaxFor(revenue money.Dec) money.Dec {
	out := money.Zero
	for i, t := range p.MinTax {
		if i == 0 || revenue.Cmp(t.Over) > 0 {
			out = t.Tax
		}
	}
	return out
}

// RateFor vráti sadzbu dane podľa zdaniteľných príjmov.
func (p Params) RateFor(revenue money.Dec) int {
	switch {
	case revenue.Cmp(p.LowLimit) <= 0:
		return p.LowRate
	case revenue.Cmp(p.HighLimit) > 0:
		return p.HighRate
	}
	return p.Rate
}

// Compute vypočíta daň.
func Compute(in Input) (Result, error) {
	if err := Check(in); err != nil {
		return Result{}, err
	}
	p := params[in.Year]
	out := Result{Params: p, LossUsed: []Used{}, Credits: []Used{}, Notes: []string{}}
	row := func(key, text string, v money.Dec) *Row {
		out.Rows = append(out.Rows, Row{Key: key, Text: text, Amount: v})
		return &out.Rows[len(out.Rows)-1]
	}
	detail := func(key string, items []Item) {
		for i, it := range items {
			row(fmt.Sprintf("%s.%d", key, i), it.Text, it.Amount.RoundCents()).Detail = true
		}
	}

	result := in.Result.RoundCents()
	row("result", "Výsledok hospodárenia pred zdanením", result)
	var add, sub []Item
	if !in.IgnoreBook {
		add, sub = append(add, in.BooksAdd...), append(sub, in.BooksSub...)
	}
	add, sub = append(add, in.Add...), append(sub, in.Sub...)
	row("add", "Položky zvyšujúce výsledok hospodárenia", sum(add))
	detail("add", add)
	row("sub", "Položky znižujúce výsledok hospodárenia", sum(sub))
	detail("sub", sub)
	base := result.Add(sum(add)).Sub(sum(sub))
	out.Base = base
	if base.Sign() < 0 {
		row("base", "Daňová strata", base.Neg()).Sum = true
		out.Notes = append(out.Notes, fmt.Sprintf("Daňovú stratu %s € možno odpočítať od základu dane v rokoch %d až %d.", base.Neg().Display(), in.Year+1, in.Year+p.LossYears))
	} else {
		row("base", "Základ dane", base).Sum = true
	}

	revenue := in.Revenue.RoundCents()
	if in.TaxableRevenue != nil {
		revenue = in.TaxableRevenue.RoundCents()
	}
	out.Micro = in.Micro == MicroYes || (in.Micro == MicroAuto && revenue.Cmp(p.MicroLimit) <= 0)

	// odpočet daňovej straty (§ 30): mikrodaňovník do výšky základu dane,
	// ostatní do polovice
	taxable := money.Zero
	if base.Sign() > 0 {
		limit := base
		if !out.Micro && p.LossHalfBase {
			limit = pct(base, 50)
		}
		if in.LossLimit != nil {
			limit = minDec(limit, in.LossLimit.RoundCents())
		}
		used, total, expired := spend(in.Losses, in.Year, p.LossYears, limit)
		out.LossUsed = used
		if len(expired) > 0 {
			out.Notes = append(out.Notes, fmt.Sprintf("Stratu z roku %s už nemožno odpočítať (lehota %d rokov uplynula).", years(expired), p.LossYears))
		}
		if len(in.Losses) > 0 {
			row("loss", "Odpočet daňovej straty", total)
		}
		taxable = base.Sub(total)
		if len(in.Losses) > 0 {
			row("taxable", "Základ dane po odpočte straty", taxable).Sum = true
		}
	} else if len(in.Losses) > 0 {
		out.LossUsed, _, _ = spend(in.Losses, in.Year, p.LossYears, money.Zero)
	}

	out.Rate = p.RateFor(revenue)
	row("revenue", "Zdaniteľné príjmy (výnosy)", revenue)
	tax := pct(taxable, out.Rate)
	row("tax", fmt.Sprintf("Daň %d %%", out.Rate), tax)
	reliefs := minDec(in.Reliefs.RoundCents(), tax)
	if in.Reliefs.Sign() > 0 {
		row("reliefs", "Úľavy a zápočet dane zaplatenej v zahraničí", reliefs)
	}
	after := tax.Sub(reliefs)

	// minimálna daň (§ 46b) a zápočet minimálnej dane z minulých rokov
	// na časť dane, ktorá ju prevyšuje
	due := after
	if in.MinTax == MinTaxNone {
		if len(in.Credits) > 0 {
			out.Credits, _, _ = spend(in.Credits, in.Year, p.CreditYears, money.Zero)
		}
	} else {
		min := p.MinTaxFor(revenue)
		if in.MinTax == MinTaxHalf {
			min = pct(min, 50)
		}
		row("minTax", "Minimálna daň", min)
		over := after.Sub(min)
		if over.Sign() < 0 {
			due = min
			out.NewCredit = over.Neg()
			over = money.Zero
			out.Notes = append(out.Notes, fmt.Sprintf("Platí sa minimálna daň. Rozdiel %s € možno započítať na daň prevyšujúcu minimálnu daň v rokoch %d až %d.", out.NewCredit.Display(), in.Year+1, in.Year+p.CreditYears))
		}
		used, total, expired := spend(in.Credits, in.Year, p.CreditYears, over)
		out.Credits = used
		if len(expired) > 0 {
			out.Notes = append(out.Notes, fmt.Sprintf("Minimálnu daň z roku %s už nemožno započítať (lehota %d roky uplynula).", years(expired), p.CreditYears))
		}
		if len(in.Credits) > 0 {
			row("credit", "Zápočet minimálnej dane z minulých rokov", total)
		}
		due = due.Sub(total)
	}
	out.Due = due
	row("due", "Daň za rok", due).Sum = true
	prepaid := in.Prepaid.RoundCents()
	row("prepaid", "Zaplatené preddavky", prepaid)
	out.Balance = due.Sub(prepaid)
	if out.Balance.Sign() < 0 {
		row("balance", "Preplatok", out.Balance.Neg()).Final = true
	} else {
		row("balance", "Daň na úhradu", out.Balance).Final = true
	}

	// preddavky na ďalšie obdobie (§ 42) z dane po úľavách
	switch {
	case after.Cmp(p.MonthOver) > 0:
		out.Advance = Advance{Kind: "month", Amount: after.MulRatio(money.FromInt(1), money.FromInt(12)).RoundCents()}
	case after.Cmp(p.QuarterOver) > 0:
		out.Advance = Advance{Kind: "quarter", Amount: after.MulRatio(money.FromInt(1), money.FromInt(4)).RoundCents()}
	}
	return out, nil
}
