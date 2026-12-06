package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/postman"
)

// Vlastná kontrola pravidiel: vytvorená e-faktúra prejde, pokazená prijatá
// dostane upozornenia s číslom pravidla a počet nálezov v schránke.
func TestEInvoiceRuleCheck(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.DIC, c.Street, c.City, c.Zip, c.IBAN = "2020372640", "Hlavná 1", "Zvolen", "960 01", "SK3112000000198742637541"
	if err := a.Store.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	d := validDraft()
	d.Customer = invoice.Party{Name: "Odberateľ s.r.o.", City: "Bratislava", Country: "SK", DIC: "2120000003"}
	inv, err := a.SaveDraft(ctx, c.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if inv, err = a.Issue(ctx, c.ID, inv.ID); err != nil {
		t.Fatal(err)
	}
	doc, err := a.InvoiceUBL(ctx, c.ID, inv.ID)
	if err != nil {
		t.Fatalf("vytvorená e-faktúra neprešla kontrolou: %v", err)
	}

	tests := []struct {
		name string
		edit func(string) string
		rule string
	}{
		{"platná e-faktúra bez nálezu", func(s string) string { return s }, ""},
		{"nesedí suma na úhradu", func(s string) string {
			i := strings.Index(s, "<cbc:PayableAmount")
			j := strings.Index(s[i:], "</cbc:PayableAmount>")
			return s[:i] + `<cbc:PayableAmount currencyID="EUR">1.00` + s[i+j:]
		}, "BR-CO-16"},
		{"chýba referencia kupujúceho", func(s string) string {
			i := strings.Index(s, "<cbc:BuyerReference>")
			j := strings.Index(s, "</cbc:BuyerReference>") + len("</cbc:BuyerReference>")
			return s[:i] + s[j:]
		}, "PEPPOL-EN16931-R003"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			draft, err := a.ImportUBL(ctx, c.ID, "faktura.xml", []byte(tt.edit(string(doc.Data))))
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(draft.Warnings, "\n")
			if tt.rule == "" && strings.Contains(got, "nespĺňa pravidlo") {
				t.Fatalf("nečakané nálezy: %s", got)
			}
			if tt.rule != "" && !strings.Contains(got, "E-faktúra nespĺňa pravidlo "+tt.rule+":") {
				t.Fatalf("chýba %s: %s", tt.rule, got)
			}
		})
	}

	// schránka poštára ukáže počet nálezov
	dir := t.TempDir()
	set := postman.Settings{Mode: postman.ModeFolder, OutDir: filepath.Join(dir, "von"), InDir: filepath.Join(dir, "dnu"), Provider: "Môj poštár"}
	if _, err := a.SetEInvoiceSettings(ctx, c.ID, set); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(set.InDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(set.InDir, "a-dobra.xml"), doc.Data, 0o644)
	_ = os.WriteFile(filepath.Join(set.InDir, "b-chybna.xml"), []byte(tests[2].edit(string(doc.Data))), 0o644)
	inbox, err := a.EInvoiceInbox(ctx, c.ID)
	if err != nil || len(inbox) != 2 {
		t.Fatalf("%+v %v", inbox, err)
	}
	byName := map[string]int{}
	for _, it := range inbox {
		byName[it.Name] = it.Problems
	}
	if byName["a-dobra.xml"] != 0 || byName["b-chybna.xml"] != 1 {
		t.Fatalf("%v", byName)
	}
}

func TestRuleWarningsLimit(t *testing.T) {
	// e-faktúra takmer bez údajov má veľa nálezov — vypíše sa prvých 8 a počet zvyšných
	w := ruleWarnings([]byte(`<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"><ID xmlns="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">1</ID></Invoice>`))
	if len(w) != maxRuleWarnings+1 || !strings.HasPrefix(w[maxRuleWarnings], "… a ďalších ") {
		t.Fatalf("%d %v", len(w), w)
	}
	if ruleWarnings([]byte("nie je xml")) != nil {
		t.Fatal("neplatný súbor nemá nálezy pravidiel")
	}
}
