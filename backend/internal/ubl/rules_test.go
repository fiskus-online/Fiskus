package ubl

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/vat"
)

func validXML(t *testing.T) string {
	t.Helper()
	b, err := Write(issued(line("Programovanie PLC", "8", "hod", "45", vat.Rate23), line("Kniha", "1", "ks", "20", vat.Rate5)), seller)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func rules(fs []Finding) string {
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = f.Rule
	}
	return strings.Join(out, " ")
}

// Platná e-faktúra sa pokazí jednou úpravou a kontrola musí nájsť pravidlo.
func TestValidateRules(t *testing.T) {
	re := func(expr, repl string) func(string) string {
		return func(s string) string { return regexp.MustCompile(expr).ReplaceAllString(s, repl) }
	}
	sub := func(old, new string) func(string) string {
		return func(s string) string {
			if !strings.Contains(s, old) {
				t.Fatalf("vzorka neobsahuje %q", old)
			}
			return strings.Replace(s, old, new, 1)
		}
	}
	tests := []struct {
		name string
		edit func(string) string
		rule string
	}{
		{"iná špecifikácia", sub(CustomizationID, "urn:cen.eu:en16931:2017"), "PEPPOL-EN16931-R004"},
		{"bez procesu", re(`<cbc:ProfileID>[^<]*</cbc:ProfileID>`, ""), "PEPPOL-EN16931-R007"},
		{"bez čísla", sub("<cbc:ID>FA20260041</cbc:ID>", ""), "BR-02"},
		{"bez dátumu", sub("<cbc:IssueDate>2026-10-20</cbc:IssueDate>", ""), "BR-03"},
		{"dátum v inom tvare", sub("<cbc:IssueDate>2026-10-20</cbc:IssueDate>", "<cbc:IssueDate>20.10.2026</cbc:IssueDate>"), "PEPPOL-EN16931-F001"},
		{"typ mimo číselníka", sub("<cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>", "<cbc:InvoiceTypeCode>325</cbc:InvoiceTypeCode>"), "PEPPOL-EN16931-P0100"},
		{"bez meny", re(`<cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>`, ""), "BR-05"},
		{"dve poznámky", sub("<cbc:DocumentCurrencyCode>", "<cbc:Note>a</cbc:Note><cbc:Note>b</cbc:Note><cbc:DocumentCurrencyCode>"), "PEPPOL-EN16931-R002"},
		{"bez referencie kupujúceho", re(`<cbc:BuyerReference>[^<]*</cbc:BuyerReference>`, ""), "PEPPOL-EN16931-R003"},
		{"bez názvu dodávateľa", sub("<cbc:RegistrationName>Demo elektroservis</cbc:RegistrationName>", ""), "BR-06"},
		{"bez názvu odberateľa", sub("<cbc:RegistrationName>Stavmont Zvolen, a.s.</cbc:RegistrationName>", ""), "BR-07"},
		{"bez adresy v sieti", re(`<cbc:EndpointID schemeID="0245">2020368745</cbc:EndpointID>`, ""), "PEPPOL-EN16931-R010"},
		{"IČ DPH bez štátu", sub("<cbc:CompanyID>SK2120000003</cbc:CompanyID>", "<cbc:CompanyID>2120000003</cbc:CompanyID>"), "BR-CO-09"},
		{"riadok bez jednotky", sub(` unitCode="HUR"`, ""), "BR-23"},
		{"riadok bez názvu", sub("<cbc:Name>Kniha</cbc:Name>", ""), "BR-25"},
		{"záporná cena", sub(`<cbc:PriceAmount currencyID="EUR">20.00</cbc:PriceAmount>`, `<cbc:PriceAmount currencyID="EUR">-20.00</cbc:PriceAmount>`), "BR-27"},
		{"suma riadku nesedí s množstvom a cenou", sub(`<cbc:PriceAmount currencyID="EUR">45.00</cbc:PriceAmount>`, `<cbc:PriceAmount currencyID="EUR">44.00</cbc:PriceAmount>`), "PEPPOL-EN16931-R120"},
		{"kategória mimo číselníka", sub("<cac:ClassifiedTaxCategory><cbc:ID>S</cbc:ID><cbc:Percent>5.00</cbc:Percent>", "<cac:ClassifiedTaxCategory><cbc:ID>X</cbc:ID><cbc:Percent>5.00</cbc:Percent>"), "BR-CL-18"},
		{"štandardná sadzba 0", sub("<cac:ClassifiedTaxCategory><cbc:ID>S</cbc:ID><cbc:Percent>5.00</cbc:Percent>", "<cac:ClassifiedTaxCategory><cbc:ID>S</cbc:ID><cbc:Percent>0.00</cbc:Percent>"), "BR-S-05"},
		{"súčet riadkov", sub(`<cbc:LineExtensionAmount currencyID="EUR">380.00</cbc:LineExtensionAmount><cbc:TaxExclusiveAmount`, `<cbc:LineExtensionAmount currencyID="EUR">381.00</cbc:LineExtensionAmount><cbc:TaxExclusiveAmount`), "BR-CO-10"},
		{"suma bez DPH", sub(`<cbc:TaxExclusiveAmount currencyID="EUR">380.00`, `<cbc:TaxExclusiveAmount currencyID="EUR">379.00`), "BR-CO-13"},
		{"suma s DPH", sub(`<cbc:TaxInclusiveAmount currencyID="EUR">463.80`, `<cbc:TaxInclusiveAmount currencyID="EUR">464.80`), "BR-CO-15"},
		{"suma na úhradu", sub(`<cbc:PayableAmount currencyID="EUR">463.80`, `<cbc:PayableAmount currencyID="EUR">400.00`), "BR-CO-16"},
		{"bez splatnosti", sub("<cbc:DueDate>2026-11-19</cbc:DueDate>", ""), "BR-CO-25"},
		{"daň spolu nesedí s rozpisom", sub(`<cac:TaxTotal><cbc:TaxAmount currencyID="EUR">83.80`, `<cac:TaxTotal><cbc:TaxAmount currencyID="EUR">84.80`), "BR-CO-14"},
		{"daň v rozpise nesedí so sadzbou", sub(`<cbc:TaxAmount currencyID="EUR">82.80</cbc:TaxAmount>`, `<cbc:TaxAmount currencyID="EUR">62.80</cbc:TaxAmount>`), "BR-CO-17"},
		{"základ v rozpise nesedí s riadkami", sub(`<cbc:TaxableAmount currencyID="EUR">20.00`, `<cbc:TaxableAmount currencyID="EUR">25.00`), "BR-S-08"},
		{"dôvod oslobodenia pri štandardnej sadzbe", sub("<cbc:Percent>5.00</cbc:Percent><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:TaxCategory></cac:TaxSubtotal>",
			"<cbc:Percent>5.00</cbc:Percent><cbc:TaxExemptionReason>x</cbc:TaxExemptionReason><cac:TaxScheme><cbc:ID>VAT</cbc:ID></cac:TaxScheme></cac:TaxCategory></cac:TaxSubtotal>"), "BR-S-10"},
		{"prevod bez účtu", re(`<cac:PayeeFinancialAccount>.*?</cac:PayeeFinancialAccount>`, ""), "BR-61"},
		{"suma v inej mene", sub(`<cbc:PayableAmount currencyID="EUR">`, `<cbc:PayableAmount currencyID="CZK">`), "PEPPOL-EN16931-R051"},
		{"tri desatinné miesta", sub(`<cbc:PayableAmount currencyID="EUR">463.80`, `<cbc:PayableAmount currencyID="EUR">463.800`), "BR-DEC"},
		{"prázdny prvok", sub("<cbc:DocumentCurrencyCode>", "<cbc:AccountingCost></cbc:AccountingCost><cbc:DocumentCurrencyCode>"), "PEPPOL-EN16931-R008"},
		{"bez riadkov", re(`(?s)<cac:InvoiceLine>.*</cac:InvoiceLine>`, ""), "BR-16"},
		{"bez rozpisu DPH", re(`(?s)<cac:TaxSubtotal>.*</cac:TaxSubtotal>`, ""), "BR-CO-18"},
	}
	base := validXML(t)
	if fs, err := Validate([]byte(base)); err != nil || len(fs) != 0 {
		t.Fatalf("vzorka nie je platná: %v %+v", err, fs)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs, err := Validate([]byte(tt.edit(base)))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(" "+rules(fs)+" ", " "+tt.rule+" ") {
				t.Fatalf("čakané %s, našlo sa: %+v", tt.rule, fs)
			}
		})
	}
}

// Druhy faktúr, ktoré Fiškus vytvára, musia prejsť bez nálezu.
func TestValidateWritten(t *testing.T) {
	eu := issued(line("Ložiská", "100", "ks", "3.50", vat.Rate23))
	eu.Customer = invoice.Party{Name: "Bohemia Control s.r.o.", Street: "Tuřanka 12", City: "Brno", Zip: "627 00", Country: "CZ", ICDPH: "CZ27654321"}
	eu.ReverseCharge, eu.SupplyKind = true, invoice.SupplyGoods
	_ = eu.Recalculate()
	nonPayer := seller
	nonPayer.VATPayer, nonPayer.ICDPH = false, ""
	np := issued(line("Servis", "2", "hod", "30", vat.Rate0))
	np.Customer.ICDPH = ""
	_ = np.Recalculate()
	cn := issued(line("Vrátený kábel", "-2", "m", "1.99", vat.Rate23))
	cn.Kind, cn.Number = invoice.KindCreditNote, "DB20260003"
	_ = cn.Recalculate()
	tests := []struct {
		name string
		inv  invoice.Invoice
		s    Seller
	}{
		{"tovar do EÚ (K)", eu, seller},
		{"neplatiteľ DPH (O)", np, nonPayer},
		{"dobropis", cn, seller},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := Write(tt.inv, tt.s)
			if err != nil {
				t.Fatal(err)
			}
			if fs, err := Validate(b); err != nil || len(fs) > 0 {
				t.Fatalf("%v %+v\n%s", err, fs, b)
			}
		})
	}
}

func TestValidateNotUBL(t *testing.T) {
	for _, in := range []string{"", "nie je xml", "<Order xmlns='x'><ID>1</ID></Order>", "<Invoice><ID>1"} {
		if _, err := Validate([]byte(in)); !errors.Is(err, ErrNotUBL) {
			t.Errorf("%q: %v", in, err)
		}
	}
}

func TestRuleErrorText(t *testing.T) {
	e := &RuleError{Findings: []Finding{{"BR-02", "Chýba číslo faktúry"}, {"BR-16", "Faktúra musí mať aspoň jeden riadok"}}}
	if got := e.Error(); got != "e-faktúra nespĺňa pravidlá Peppol: BR-02: Chýba číslo faktúry; BR-16: Faktúra musí mať aspoň jeden riadok" {
		t.Fatal(got)
	}
}
