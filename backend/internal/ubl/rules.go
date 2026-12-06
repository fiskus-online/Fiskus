package ubl

// Vlastná kontrola e-faktúry podľa pravidiel EN 16931 (BR-…) a Peppol BIS
// Billing 3.0 (PEPPOL-EN16931-…), aby sa chyba ukázala aj bez poštára.
// Kontroluje povinné údaje, súčty, rozpis DPH a číselníky; nenahrádza úplnú
// schematron validáciu prístupového bodu.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// Finding je porušené pravidlo.
type Finding struct {
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// RuleError: vytvorená e-faktúra nespĺňa pravidlá.
type RuleError struct{ Findings []Finding }

func (e *RuleError) Error() string {
	msgs := make([]string, len(e.Findings))
	for i, f := range e.Findings {
		msgs[i] = f.Rule + ": " + f.Message
	}
	return "e-faktúra nespĺňa pravidlá Peppol: " + strings.Join(msgs, "; ")
}

// node je prvok XML bez menných priestorov.
type node struct {
	name  string
	attrs map[string]string
	text  string
	kids  []*node
}

func parseTree(data []byte) (*node, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var stack []*node
	var root *node
	for {
		tok, err := dec.Token()
		if err != nil {
			if root != nil && len(stack) == 0 {
				return root, nil
			}
			return nil, fmt.Errorf("%w: %v", ErrNotUBL, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: t.Name.Local, attrs: map[string]string{}}
			for _, a := range t.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.kids = append(p.kids, n)
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
}

// all vráti všetky prvky na ceste; nil príjemca nemá nič.
func (n *node) all(path ...string) []*node {
	cur := []*node{}
	if n != nil {
		cur = append(cur, n)
	}
	for _, name := range path {
		var next []*node
		for _, c := range cur {
			for _, k := range c.kids {
				if k.name == name {
					next = append(next, k)
				}
			}
		}
		cur = next
	}
	return cur
}

func (n *node) first(path ...string) *node {
	if a := n.all(path...); len(a) > 0 {
		return a[0]
	}
	return nil
}

func (n *node) val(path ...string) string {
	if f := n.first(path...); f != nil {
		return strings.TrimSpace(f.text)
	}
	return ""
}

func (n *node) has(path ...string) bool { return n.val(path...) != "" }

// dec vráti sumu na ceste (0, ak chýba alebo nie je číslo).
func (n *node) dec(path ...string) money.Dec {
	d, err := money.Parse(n.val(path...))
	if err != nil {
		return money.Zero
	}
	return d
}

var (
	reDate     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reCurrency = regexp.MustCompile(`^[A-Z]{3}$`)
	reCountry  = regexp.MustCompile(`^[A-Z]{2}$`)
	reAmount   = regexp.MustCompile(`^-?\d+(\.\d{1,2})?$`)
)

// Kódy typu dokladu, ktoré Peppol pripúšťa (PEPPOL-EN16931-P0100, P0101).
var (
	invoiceTypes = map[string]bool{"80": true, "82": true, "84": true, "380": true, "383": true, "386": true, "393": true, "395": true, "575": true, "623": true, "780": true}
	creditTypes  = map[string]bool{"81": true, "83": true, "381": true, "396": true, "532": true}
)

// Kategórie DPH (UNCL5305 v rozsahu EN 16931).
var vatCategories = map[string]string{
	"S": "štandardná sadzba", "Z": "nulová sadzba", "E": "oslobodené", "AE": "prenesenie daňovej povinnosti",
	"K": "dodanie do iného členského štátu", "G": "vývoz", "O": "nie je predmetom dane", "L": "IGIC", "M": "IPSI",
}

// Kategórie, pri ktorých musí byť sadzba 0 a uvedený dôvod oslobodenia.
var zeroRated = map[string]bool{"E": true, "AE": true, "K": true, "G": true, "O": true}

// Platobné prostriedky s prevodom na účet (BR-61).
var transferMeans = map[string]bool{"30": true, "58": true}

type checker struct {
	out  []Finding
	seen map[string]bool
}

// add pridá porušenie; to isté pravidlo s tým istým textom iba raz.
func (c *checker) add(rule, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if key := rule + "|" + msg; !c.seen[key] {
		c.seen[key] = true
		c.out = append(c.out, Finding{Rule: rule, Message: msg})
	}
}

func (c *checker) need(ok bool, rule, format string, args ...any) {
	if !ok {
		c.add(rule, format, args...)
	}
}

// within: a a b sa líšia najviac o tol.
func within(a, b, tol money.Dec) bool { return a.Sub(b).Abs().Cmp(tol) <= 0 }

func vatIDOf(party *node) string {
	for _, ts := range party.all("PartyTaxScheme") {
		if strings.EqualFold(ts.val("TaxScheme", "ID"), "VAT") {
			return ts.val("CompanyID")
		}
	}
	return ""
}

type catKey struct {
	id   string
	rate string // sadzba ako text bez koncových núl
}

func rateKey(n *node) string {
	return n.dec("Percent").String()
}

// Validate skontroluje e-faktúru (Invoice alebo CreditNote). Vráti porušené
// pravidlá; chybu iba vtedy, keď súbor nie je UBL.
func Validate(data []byte) ([]Finding, error) {
	root, err := parseTree(data)
	if err != nil {
		return nil, err
	}
	credit := root.name == "CreditNote"
	if root.name != "Invoice" && !credit {
		return nil, ErrNotUBL
	}
	c := &checker{seen: map[string]bool{}}

	// --- hlavička ---
	c.need(root.val("CustomizationID") == CustomizationID, "PEPPOL-EN16931-R004", "Identifikátor špecifikácie musí byť %s", CustomizationID)
	c.need(strings.HasPrefix(root.val("ProfileID"), "urn:fdc:peppol.eu:2017:poacc:billing:"), "PEPPOL-EN16931-R007", "Chýba alebo je nesprávny identifikátor procesu (ProfileID)")
	c.need(root.has("ID"), "BR-02", "Chýba číslo faktúry")
	date := root.val("IssueDate")
	c.need(date != "", "BR-03", "Chýba dátum vyhotovenia")
	typeEl, lineEl, qtyEl := "InvoiceTypeCode", "InvoiceLine", "InvoicedQuantity"
	types := invoiceTypes
	if credit {
		typeEl, lineEl, qtyEl, types = "CreditNoteTypeCode", "CreditNoteLine", "CreditedQuantity", creditTypes
	}
	code := root.val(typeEl)
	c.need(code != "", "BR-04", "Chýba kód typu dokladu")
	if code != "" && !types[code] {
		rule := "PEPPOL-EN16931-P0100"
		if credit {
			rule = "PEPPOL-EN16931-P0101"
		}
		c.add(rule, "Kód typu dokladu %s Peppol nepripúšťa", code)
	}
	cur := root.val("DocumentCurrencyCode")
	c.need(cur != "", "BR-05", "Chýba mena dokladu")
	c.need(cur == "" || reCurrency.MatchString(cur), "BR-CL-04", "Mena %s nie je kód ISO 4217", cur)
	c.need(len(root.all("Note")) <= 1, "PEPPOL-EN16931-R002", "Doklad môže mať najviac jednu poznámku")
	c.need(root.has("BuyerReference") || root.has("OrderReference", "ID"), "PEPPOL-EN16931-R003", "Chýba referencia kupujúceho alebo číslo objednávky")
	for _, p := range [][]string{{"IssueDate"}, {"DueDate"}, {"TaxPointDate"}, {"PaymentMeans", "PaymentDueDate"}, {"InvoicePeriod", "StartDate"}, {"InvoicePeriod", "EndDate"}, {"Delivery", "ActualDeliveryDate"}} {
		for _, d := range root.all(p...) {
			c.need(reDate.MatchString(strings.TrimSpace(d.text)), "PEPPOL-EN16931-F001", "Dátum %s musí mať tvar RRRR-MM-DD", strings.TrimSpace(d.text))
		}
	}

	// --- zmluvné strany ---
	seller, buyer := root.first("AccountingSupplierParty", "Party"), root.first("AccountingCustomerParty", "Party")
	c.need(seller.has("PartyLegalEntity", "RegistrationName"), "BR-06", "Chýba názov dodávateľa")
	c.need(buyer.has("PartyLegalEntity", "RegistrationName"), "BR-07", "Chýba názov odberateľa")
	c.need(seller.first("PostalAddress") != nil, "BR-08", "Chýba adresa dodávateľa")
	c.need(seller.has("PostalAddress", "Country", "IdentificationCode"), "BR-09", "Chýba štát dodávateľa")
	c.need(buyer.first("PostalAddress") != nil, "BR-10", "Chýba adresa odberateľa")
	c.need(buyer.has("PostalAddress", "Country", "IdentificationCode"), "BR-11", "Chýba štát odberateľa")
	for _, p := range []*node{seller, buyer} {
		if cc := p.val("PostalAddress", "Country", "IdentificationCode"); cc != "" {
			c.need(reCountry.MatchString(cc), "BR-CL-14", "Kód štátu %s nie je ISO 3166-1", cc)
		}
	}
	for _, e := range []struct {
		p         *node
		rule, who string
	}{{seller, "PEPPOL-EN16931-R020", "dodávateľa"}, {buyer, "PEPPOL-EN16931-R010", "odberateľa"}} {
		ep := e.p.first("EndpointID")
		c.need(ep != nil && strings.TrimSpace(ep.text) != "", e.rule, "Chýba elektronická adresa %s (EndpointID)", e.who)
		c.need(ep == nil || ep.attrs["schemeID"] != "", "BR-62", "Elektronická adresa %s nemá schému (schemeID)", e.who)
	}
	sellerVAT, buyerVAT := vatIDOf(seller), vatIDOf(buyer)
	c.need(sellerVAT != "" || seller.has("PartyLegalEntity", "CompanyID") || seller.has("PartyIdentification", "ID"), "BR-CO-26",
		"Dodávateľ musí mať IČ DPH, IČO alebo iný identifikátor")
	for _, id := range []string{sellerVAT, buyerVAT} {
		if id != "" {
			c.need(len(id) > 2 && reCountry.MatchString(id[:2]), "BR-CO-09", "IČ DPH %s musí začínať kódom štátu", id)
		}
	}

	// --- riadky ---
	lines := root.all(lineEl)
	c.need(len(lines) > 0, "BR-16", "Faktúra musí mať aspoň jeden riadok")
	lineSum := money.Zero
	taxable := map[catKey]money.Dec{} // základ podľa kategórie a sadzby
	cats := map[string]bool{}
	lineCheck := func(l *node, id string) {
		c.need(l.has("ID"), "BR-21", "Riadok nemá identifikátor")
		q := l.first(qtyEl)
		c.need(q != nil && strings.TrimSpace(q.text) != "", "BR-22", "Riadok %s nemá množstvo", id)
		c.need(q == nil || q.attrs["unitCode"] != "", "BR-23", "Riadok %s nemá mernú jednotku", id)
		c.need(l.has("LineExtensionAmount"), "BR-24", "Riadok %s nemá sumu bez DPH", id)
		c.need(l.has("Item", "Name"), "BR-25", "Riadok %s nemá názov položky", id)
		c.need(l.has("Price", "PriceAmount"), "BR-26", "Riadok %s nemá jednotkovú cenu", id)
		c.need(l.dec("Price", "PriceAmount").Sign() >= 0, "BR-27", "Jednotková cena v riadku %s nesmie byť záporná", id)
		tc := l.first("Item", "ClassifiedTaxCategory")
		c.need(tc.has("ID"), "BR-CO-04", "Riadok %s nemá kategóriu DPH", id)
		if tc == nil {
			return
		}
		cat := tc.val("ID")
		if _, ok := vatCategories[cat]; cat != "" && !ok {
			c.add("BR-CL-18", "Kategória DPH %s v riadku %s nie je v číselníku", cat, id)
		}
		rate := tc.dec("Percent")
		switch {
		case cat == "S":
			c.need(rate.Sign() > 0, "BR-S-05", "Riadok %s so štandardnou sadzbou musí mať sadzbu vyššiu ako 0", id)
		case cat == "Z" || zeroRated[cat]:
			c.need(rate.Sign() == 0, "BR-"+cat+"-05", "Riadok %s (%s) musí mať sadzbu 0", id, vatCategories[cat])
		}
		cats[cat] = true
		net := l.dec("LineExtensionAmount")
		lineSum = lineSum.Add(net)
		k := catKey{cat, rateKey(tc)}
		taxable[k] = taxable[k].Add(net)

		// PEPPOL-EN16931-R120: suma riadku = množstvo × cena / základné množstvo
		// + prirážky − zľavy, s toleranciou 0,02
		if q != nil && l.has("Price", "PriceAmount") && l.has("LineExtensionAmount") {
			qty, qerr := money.Parse(strings.TrimSpace(q.text))
			base := money.FromInt(1)
			if l.has("Price", "BaseQuantity") {
				base = l.dec("Price", "BaseQuantity")
			}
			if qerr == nil && base.Sign() != 0 {
				want := qty.MulRatio(l.dec("Price", "PriceAmount"), base).RoundCents()
				for _, ac := range l.all("AllowanceCharge") {
					if ac.val("ChargeIndicator") == "true" {
						want = want.Add(ac.dec("Amount"))
					} else {
						want = want.Sub(ac.dec("Amount"))
					}
				}
				c.need(within(net, want, money.FromCents(2)), "PEPPOL-EN16931-R120",
					"Suma riadku %s je %s, ale množstvo × cena dáva %s", id, net, want)
			}
		}
	}
	for i, l := range lines {
		id := l.val("ID")
		if id == "" {
			id = fmt.Sprint(i + 1)
		}
		lineCheck(l, id)
	}

	// --- zľavy a prirážky dokladu ---
	allowances, charges := money.Zero, money.Zero
	for _, ac := range root.all("AllowanceCharge") {
		amt := ac.dec("Amount")
		tc := ac.first("TaxCategory")
		cat := tc.val("ID")
		k := catKey{cat, rateKey(tc)}
		if ac.val("ChargeIndicator") == "true" {
			charges = charges.Add(amt)
			taxable[k] = taxable[k].Add(amt)
			c.need(cat != "", "BR-37", "Prirážka dokladu nemá kategóriu DPH")
		} else {
			allowances = allowances.Add(amt)
			taxable[k] = taxable[k].Sub(amt)
			c.need(cat != "", "BR-32", "Zľava dokladu nemá kategóriu DPH")
		}
		c.need(ac.has("AllowanceChargeReason") || ac.has("AllowanceChargeReasonCode"), "BR-33", "Zľava alebo prirážka dokladu nemá dôvod")
		cats[cat] = true
	}

	// --- súčty ---
	tot := root.first("LegalMonetaryTotal")
	c.need(tot.has("LineExtensionAmount"), "BR-12", "Chýba súčet riadkov bez DPH")
	c.need(tot.has("TaxExclusiveAmount"), "BR-13", "Chýba suma bez DPH")
	c.need(tot.has("TaxInclusiveAmount"), "BR-14", "Chýba suma s DPH")
	c.need(tot.has("PayableAmount"), "BR-15", "Chýba suma na úhradu")
	if tot != nil {
		lineTotal, excl, incl := tot.dec("LineExtensionAmount"), tot.dec("TaxExclusiveAmount"), tot.dec("TaxInclusiveAmount")
		c.need(lineTotal.Equal(lineSum.RoundCents()), "BR-CO-10", "Súčet riadkov je %s, ale riadky dávajú %s", lineTotal, lineSum.RoundCents())
		if tot.has("AllowanceTotalAmount") || !allowances.IsZero() {
			c.need(tot.dec("AllowanceTotalAmount").Equal(allowances.RoundCents()), "BR-CO-11", "Súčet zliav dokladu je %s, ale zľavy dávajú %s", tot.dec("AllowanceTotalAmount"), allowances.RoundCents())
		}
		if tot.has("ChargeTotalAmount") || !charges.IsZero() {
			c.need(tot.dec("ChargeTotalAmount").Equal(charges.RoundCents()), "BR-CO-12", "Súčet prirážok dokladu je %s, ale prirážky dávajú %s", tot.dec("ChargeTotalAmount"), charges.RoundCents())
		}
		want := lineTotal.Sub(tot.dec("AllowanceTotalAmount")).Add(tot.dec("ChargeTotalAmount"))
		c.need(excl.Equal(want), "BR-CO-13", "Suma bez DPH je %s, ale súčet riadkov so zľavami a prirážkami dáva %s", excl, want)
		payable := incl.Sub(tot.dec("PrepaidAmount")).Add(tot.dec("PayableRoundingAmount"))
		c.need(tot.dec("PayableAmount").Equal(payable), "BR-CO-16", "Suma na úhradu je %s, ale suma s DPH po odpočítaní zaplateného dáva %s", tot.dec("PayableAmount"), payable)
		if tot.dec("PayableAmount").Sign() > 0 {
			due := root.has("DueDate") || root.has("PaymentMeans", "PaymentDueDate") || root.has("PaymentTerms", "Note")
			c.need(due, "BR-CO-25", "Faktúra s kladnou sumou na úhradu musí mať splatnosť alebo platobné podmienky")
		}
	}

	// --- rozpis DPH ---
	var withSub []*node
	for _, tt := range root.all("TaxTotal") {
		if len(tt.all("TaxSubtotal")) > 0 {
			withSub = append(withSub, tt)
		}
	}
	c.need(len(withSub) <= 1, "PEPPOL-EN16931-R053", "Rozpis DPH môže byť iba v jednom prvku TaxTotal")
	c.need(len(withSub) > 0, "BR-CO-18", "Faktúra musí mať aspoň jeden riadok rozpisu DPH")
	if len(withSub) > 0 {
		tt := withSub[0]
		sumTax := money.Zero
		got := map[catKey]bool{}
		for _, st := range tt.all("TaxSubtotal") {
			tc := st.first("TaxCategory")
			cat := tc.val("ID")
			k := catKey{cat, rateKey(tc)}
			label := fmt.Sprintf("%s %s %%", cat, k.rate)
			c.need(st.has("TaxableAmount"), "BR-45", "Rozpis DPH %s nemá základ dane", label)
			c.need(st.has("TaxAmount"), "BR-46", "Rozpis DPH %s nemá daň", label)
			c.need(cat != "", "BR-47", "Rozpis DPH nemá kategóriu")
			c.need(!got[k], "BR-CO-18", "Rozpis DPH %s je uvedený dvakrát", label)
			got[k] = true
			base, tax := st.dec("TaxableAmount"), st.dec("TaxAmount")
			sumTax = sumTax.Add(tax)
			want := base.MulRatio(tc.dec("Percent"), money.FromInt(100)).RoundCents()
			c.need(within(tax.Abs(), want.Abs(), money.FromInt(1)), "BR-CO-17", "Daň v rozpise %s je %s, ale základ × sadzba dáva %s", label, tax, want)
			if lines, ok := taxable[k]; ok {
				c.need(base.Equal(lines.RoundCents()), "BR-"+cat+"-08", "Základ dane v rozpise %s je %s, ale riadky dávajú %s", label, base, lines.RoundCents())
			} else {
				c.add("BR-"+cat+"-08", "Rozpis DPH %s nemá žiadny riadok faktúry", label)
			}
			reason := tc.has("TaxExemptionReason") || tc.has("TaxExemptionReasonCode")
			switch {
			case zeroRated[cat]:
				c.need(tax.IsZero(), "BR-"+cat+"-09", "Daň v rozpise %s musí byť 0", label)
				c.need(reason, "BR-"+cat+"-10", "Rozpis DPH %s musí mať dôvod oslobodenia", label)
			case cat == "S" || cat == "Z":
				c.need(!reason, "BR-"+cat+"-10", "Rozpis DPH %s nesmie mať dôvod oslobodenia", label)
			}
		}
		keys := make([]catKey, 0, len(taxable))
		for k := range taxable {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i].id+keys[i].rate < keys[j].id+keys[j].rate })
		for _, k := range keys {
			if !got[k] && k.id != "" {
				c.add("BR-"+k.id+"-01", "Riadky s kategóriou %s %s %% nemajú riadok v rozpise DPH", k.id, k.rate)
			}
		}
		c.need(tt.dec("TaxAmount").Equal(sumTax), "BR-CO-14", "Daň spolu je %s, ale rozpis dáva %s", tt.dec("TaxAmount"), sumTax)
		if tot != nil {
			want := tot.dec("TaxExclusiveAmount").Add(tt.dec("TaxAmount"))
			c.need(tot.dec("TaxInclusiveAmount").Equal(want), "BR-CO-15", "Suma s DPH je %s, ale suma bez DPH a daň dávajú %s", tot.dec("TaxInclusiveAmount"), want)
		}
	}

	// --- kategórie DPH a identifikátory ---
	for _, cat := range []string{"S", "Z", "E"} {
		if cats[cat] {
			c.need(sellerVAT != "" || seller.has("PartyTaxScheme", "CompanyID") || root.has("TaxRepresentativeParty", "PartyTaxScheme", "CompanyID"),
				"BR-"+cat+"-02", "Faktúra s kategóriou %s musí mať IČ DPH alebo daňové číslo dodávateľa", cat)
		}
	}
	if cats["AE"] {
		c.need(sellerVAT != "" || seller.has("PartyTaxScheme", "CompanyID"), "BR-AE-02", "Pri prenesení daňovej povinnosti musí mať dodávateľ IČ DPH alebo daňové číslo")
		c.need(buyerVAT != "" || buyer.has("PartyLegalEntity", "CompanyID"), "BR-AE-02", "Pri prenesení daňovej povinnosti musí mať odberateľ IČ DPH alebo IČO")
	}
	if cats["K"] {
		c.need(sellerVAT != "" && buyerVAT != "", "BR-IC-02", "Pri dodaní do iného členského štátu musia mať dodávateľ aj odberateľ IČ DPH")
		c.need(root.has("Delivery", "ActualDeliveryDate") || root.first("InvoicePeriod") != nil, "BR-IC-11", "Pri dodaní do iného členského štátu chýba dátum dodania")
		c.need(root.has("Delivery", "DeliveryLocation", "Address", "Country", "IdentificationCode"), "BR-IC-12", "Pri dodaní do iného členského štátu chýba štát dodania")
	}
	if cats["O"] {
		c.need(sellerVAT == "" && buyerVAT == "", "BR-O-02", "Faktúra mimo predmetu dane nesmie obsahovať IČ DPH dodávateľa ani odberateľa")
		c.need(len(cats) == 1, "BR-O-11", "Faktúra mimo predmetu dane nesmie mať inú kategóriu DPH")
	}

	// --- platba ---
	for _, pm := range root.all("PaymentMeans") {
		mc := pm.val("PaymentMeansCode")
		c.need(mc != "", "BR-49", "Platobný prostriedok nemá kód")
		if transferMeans[mc] {
			c.need(pm.has("PayeeFinancialAccount", "ID"), "BR-61", "Pri platbe prevodom chýba číslo účtu (IBAN)")
		}
	}

	// --- sumy: mena a desatinné miesta ---
	taxCur := root.val("TaxCurrencyCode")
	var walk func(n *node, inTaxTotal bool, depth int)
	walk = func(n *node, inTaxTotal bool, depth int) {
		if len(n.kids) == 0 && strings.TrimSpace(n.text) == "" && depth > 0 {
			c.add("PEPPOL-EN16931-R008", "Doklad obsahuje prázdny prvok %s", n.name)
		}
		if id, ok := n.attrs["currencyID"]; ok {
			okCur := id == cur || (inTaxTotal && n.name == "TaxAmount" && taxCur != "" && id == taxCur)
			c.need(okCur, "PEPPOL-EN16931-R051", "Suma %s je v mene %s, doklad je v mene %s", n.name, id, cur)
			if n.name != "PriceAmount" {
				c.need(reAmount.MatchString(strings.TrimSpace(n.text)), "BR-DEC", "Suma %s (%s) môže mať najviac dve desatinné miesta", n.name, strings.TrimSpace(n.text))
			}
		}
		for _, k := range n.kids {
			walk(k, inTaxTotal || n.name == "TaxTotal", depth+1)
		}
	}
	walk(root, false, 0)
	return c.out, nil
}
