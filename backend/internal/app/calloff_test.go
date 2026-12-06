package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/calloff"
	"github.com/fiskus-online/fiskus/backend/internal/edition"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/store"
	"github.com/fiskus-online/fiskus/backend/internal/vatreturn"
)

func TestCallOff(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	e, err := a.SaveCallOff(ctx, c.ID, calloff.Entry{Side: calloff.SideOut, Partner: "Stroje Brno s.r.o.", VATID: "CZ12345678",
		Sent: invoice.MustDate("2026-10-05"), Arrived: invoice.MustDate("2026-10-06"), Goods: "Ložiská 6204", Quantity: "400 ks", Value: m.MustParse("1500")})
	if err != nil || e.ID == 0 {
		t.Fatal(err)
	}
	if _, err := a.SaveCallOff(ctx, c.ID, calloff.Entry{Side: calloff.SideIn, Partner: "Lieferant GmbH", VATID: "DE811907980",
		Sent: invoice.MustDate("2026-09-01"), Arrived: invoice.MustDate("2026-09-03"), Goods: "Plechy"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveCallOff(ctx, c.ID, calloff.Entry{Side: calloff.SideOut, Partner: "X"}); !fieldErr(err, "vatId") {
		t.Fatalf("chyba %v", err)
	}
	list, err := a.CallOffList(ctx, c.ID)
	if err != nil || len(list) != 2 || list[0].ID != e.ID || list[0].Deadline.String() != "2027-10-06" || list[0].Status == "" {
		t.Fatalf("%+v %v", list, err)
	}

	// II. časť súhrnného výkazu: premiestnenie v období odoslania
	r, _, err := a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	if err != nil || len(r.SV2) != 1 || r.SV2[0].Country != "CZ" || r.SV2[0].VATID != "12345678" {
		t.Fatalf("%+v %v", r.SV2, err)
	}
	// vrátenie v tom istom období pridá riadok s „x“
	e.ReturnedOn = invoice.MustDate("2026-10-20")
	if _, err := a.SaveCallOff(ctx, c.ID, e); err != nil {
		t.Fatal(err)
	}
	r, _, _ = a.VATReturn(ctx, c.ID, "2026-10", m.Zero)
	if len(r.SV2) != 2 || !r.SV2[1].Return {
		t.Fatalf("%+v", r.SV2)
	}
	xml := string(vatreturn.SVXML(r, vatreturn.Taxpayer{ICDPH: "SK2020123456"}, invoice.Date{}))
	if strings.Count(xml, "<strana>") != 1 ||
		!strings.Contains(xml, "<zaznamCast2><kodStatu>CZ</kodStatu><idCislo>12345678</idCislo><idCislo2></idCislo2><vratenieTovaru></vratenieTovaru><oprava></oprava></zaznamCast2>") ||
		!strings.Contains(xml, "<vratenieTovaru>x</vratenieTovaru>") {
		t.Fatal(xml)
	}
	if list, _ = a.CallOffList(ctx, c.ID); list[0].Status != calloff.StatusReturned {
		t.Fatalf("stav %s", list[0].Status)
	}

	if err := a.DeleteCallOff(ctx, c.ID, e.ID); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteCallOff(ctx, c.ID, e.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("chyba %v", err)
	}
	e.ID = 999
	if _, err := a.SaveCallOff(ctx, c.ID, e); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("chyba %v", err)
	}
	if r, _, _ = a.VATReturn(ctx, c.ID, "2026-10", m.Zero); len(r.SV2) != 0 {
		t.Fatalf("%+v", r.SV2)
	}
}
