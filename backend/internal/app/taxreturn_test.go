package app

import (
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/dpfo"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestTaxReturn(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.Name, c.DIC, c.Street, c.Zip, c.City = "Ján Novák – elektroservis", "1012345678", "Námestie SNP 1", "974 01", "Banská Bystrica"
	if err := a.Store.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	tr, err := a.TaxReturnFor(ctx, c.ID, 2026)
	if err != nil {
		t.Fatal(err)
	}
	tp := tr.Input.Taxpayer
	if tp.Name != "Ján" || tp.Surname != "Novák" || tp.Street != "Námestie SNP" || tp.Number != "1" || tp.DIC != "1012345678" || tr.Form != "DPFOBv25" {
		t.Fatalf("predvyplnenie %+v", tp)
	}
	if len(tr.Years) < 2 || tr.Years[0] != 2026 {
		t.Errorf("roky %v", tr.Years)
	}
	// chyby polí
	bad := tr.Input
	bad.Taxpayer.BirthDate, bad.Taxpayer.NACE, bad.NGOICO, bad.Prepaid = "1.1.80", "432", "12", money.MustParse("-1")
	_, err = a.SaveTaxReturn(ctx, c.ID, 2026, bad)
	for _, f := range []string{"taxpayer.birthDate", "taxpayer.nace", "ngoIco", "prepaid"} {
		if !fieldErr(err, f) {
			t.Errorf("chýba chyba %s: %v", f, err)
		}
	}
	if _, err := a.SaveTaxReturn(ctx, c.ID, 2019, tr.Input); !fieldErr(err, "year") {
		t.Errorf("rok bez zákonných hodnôt: %v", err)
	}
	// uloženie: sumy z kníh sa neukladajú, zadané údaje áno
	in := tr.Input
	in.Taxpayer.NACE, in.Prepaid, in.Income = "43210", money.MustParse("500"), money.MustParse("999999")
	saved, err := a.SaveTaxReturn(ctx, c.ID, 2026, in)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Input.Prepaid.Equal(money.MustParse("500")) || !saved.Input.Income.IsZero() || saved.Input.Taxpayer.NACE != "43210" {
		t.Fatalf("uložené %+v", saved.Input)
	}
	// bez príjmov je daň nula a preddavok sa vráti
	if !saved.Rows["136"].Equal(money.MustParse("500")) {
		t.Errorf("preplatok %s", saved.Rows["136"])
	}
	// rodina a straty: chyby
	fam := saved.Input
	fam.Children = []dpfo.Child{{Name: "Eva", RC: "130620/0006"}, {RC: "130620/0005"}, {}}
	fam.Spouse = &dpfo.Spouse{Months: 13, OwnIncome: money.MustParse("-1")}
	fam.Losses = []dpfo.Loss{{Year: 2019, Amount: money.MustParse("100")}, {Year: 2024, Amount: money.MustParse("100"), Used: money.MustParse("200")}}
	fam.Attachments = -1
	_, err = a.SaveTaxReturn(ctx, c.ID, 2026, fam)
	for _, f := range []string{"children.0.rc", "children.1.name", "spouse.name", "spouse.months", "spouse.ownIncome", "losses.0.year", "losses.1.used", "attachments"} {
		if !fieldErr(err, f) {
			t.Errorf("chýba chyba %s: %v", f, err)
		}
	}
	// v poriadku: prázdne riadky sa vynechajú, manžel/ka bez mena a mesiacov = neuplatňuje
	fam.Children = []dpfo.Child{{Name: "Nováková Eva", RC: "130620/0005"}, {}}
	fam.Spouse = &dpfo.Spouse{}
	fam.Losses = []dpfo.Loss{{Year: 2024, Amount: money.MustParse("100")}, {Year: 2023}}
	fam.Attachments = 1
	saved, err = a.SaveTaxReturn(ctx, c.ID, 2026, fam)
	if err != nil || len(saved.Input.Children) != 1 || saved.Input.Spouse != nil || len(saved.Input.Losses) != 1 {
		t.Fatalf("rodina: %+v %v", saved.Input, err)
	}
	data, name, err := a.TaxReturnXML(ctx, c.ID, 2026, "B")
	if err != nil || name != "DPFOB-2026.xml" || !strings.Contains(string(data), "<k1>43</k1>") || !strings.Contains(string(data), "<r133>500.00</r133>") {
		t.Fatalf("XML %s %v", name, err)
	}
}

// Typ A: daňovník len s príjmami zo zamestnania.
func TestTaxReturnTypeA(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	c.Name, c.DIC, c.Street, c.Zip, c.City = "Jana Nováková", "1020304050", "Hlavná 12", "960 01", "Zvolen"
	if err := a.Store.UpdateCompany(ctx, c); err != nil {
		t.Fatal(err)
	}
	tr, err := a.TaxReturnFor(ctx, c.ID, 2025)
	if err != nil {
		t.Fatal(err)
	}
	if tr.TypeA || tr.RowsA != nil {
		t.Fatal("bez príjmu zo zamestnania sa typ A neponúka")
	}
	if _, _, err := a.TaxReturnXML(ctx, c.ID, 2025, "A"); !fieldErr(err, "typ") {
		t.Fatalf("chyba %v", err)
	}
	in := tr.Input
	in.EmpIncome, in.EmpInsurance, in.EmpPrepaid, in.Date = money.MustParse("20000"), money.MustParse("2680"), money.MustParse("2000"), "20.03.2026"
	tr, err = a.SaveTaxReturn(ctx, c.ID, 2025, in)
	if err != nil {
		t.Fatal(err)
	}
	if !tr.TypeA || !tr.RowsA["45"].Equal(money.MustParse("2197.58")) || !tr.RowsA["71"].Equal(money.MustParse("197.58")) {
		t.Fatalf("%v %v", tr.TypeA, tr.RowsA)
	}
	data, name, err := a.TaxReturnXML(ctx, c.ID, 2025, "A")
	if err != nil || name != "DPFOA-2025.xml" {
		t.Fatalf("%s %v", name, err)
	}
	for _, want := range []string{"<DICaleboRodneCislo>1020304050</DICaleboRodneCislo>", "<priezvisko>Nováková</priezvisko><meno>Jana</meno>",
		"<r34>20000.00</r34>", "<r45>2197.58</r45>", "<r69>2000.00</r69>", "<r71>197.58</r71>"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("chýba %s", want)
		}
	}
	// typ B sa dá stiahnuť stále
	if _, name, err := a.TaxReturnXML(ctx, c.ID, 2025, ""); err != nil || name != "DPFOB-2025.xml" {
		t.Fatalf("%s %v", name, err)
	}
	// s preddavkami z podnikania už typ A nie je
	in.Prepaid = money.MustParse("100")
	if tr, err = a.SaveTaxReturn(ctx, c.ID, 2025, in); err != nil || tr.TypeA {
		t.Fatalf("%v %v", tr.TypeA, err)
	}
}
