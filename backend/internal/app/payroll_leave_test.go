package app

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/edition"
	m "github.com/fiskus-online/fiskus/backend/internal/money"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Nárok, prenos z minulého roka a čerpanie dovolenky z hodín vo mzdách.
func TestLeaves(t *testing.T) {
	a, c := newApp(t, edition.Desktop)
	cid := c.ID
	// 33 rokov dovŕši v 2026 → 5 týždňov; v 2025 ešte 4
	jana, err := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Jana", LastName: "Stála", RC: "9306150007", Contract: payroll.TPP, Insurer: "25",
		Start: "2025-04-01", Wage: m.MustParse("1600"), Hours: m.MustParse("40")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.SaveEmployee(ctx, cid, payroll.Employee{FirstName: "Ivan", LastName: "Dohodár", Contract: payroll.DoVP, Insurer: "25",
		Start: "2025-04-01", Wage: m.MustParse("200")}); err != nil {
		t.Fatal(err)
	}
	// 2025: 24 h dovolenky v júli (3 dni)
	if _, err := a.SavePayroll(ctx, cid, 2025, 7, []payroll.Input{{EmployeeID: jana.ID, LeaveHours: m.MustParse("24")}}); err != nil {
		t.Fatal(err)
	}
	// 2026: 40 h v marci (5 dní), 12 h v auguste (1,5 dňa)
	for mo, h := range map[int]string{3: "40", 8: "12"} {
		if _, err := a.SavePayroll(ctx, cid, 2026, mo, []payroll.Input{{EmployeeID: jana.ID, LeaveHours: m.MustParse(h)}}); err != nil {
			t.Fatal(err)
		}
	}
	v25, err := a.Leaves(ctx, cid, 2025)
	if err != nil {
		t.Fatal(err)
	}
	v26, err := a.Leaves(ctx, cid, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(v25.List) != 1 || len(v26.List) != 1 {
		t.Fatalf("iba pracovný pomer: %d %d", len(v25.List), len(v26.List))
	}
	r25, r26 := v25.List[0], v26.List[0]
	tests := []struct{ name, got, want string }{
		// apríl – december 2025: 20 × 9 / 12 = 15
		{"2025 pomerná časť", r25.Entitled.String(), "15.00"},
		{"2025 čerpané", r25.Taken.String(), "3.00"},
		{"2025 zostatok", r25.Remaining.String(), "12.00"},
		{"2026 výmera 5 týždňov", r26.Entitled.String(), "25.00"},
		{"2026 prenos zo zostatku 2025", r26.Carry.String(), "12.00"},
		{"2026 čerpané", r26.Taken.String(), "6.50"},
		{"2026 zostatok", r26.Remaining.String(), "30.50"},
		{"2026 hodiny", r26.TakenHours.String(), "52.00"},
		{"2026 marec", r26.ByMonth[2].String(), "5.00"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: %s, chcem %s", tt.name, tt.got, tt.want)
		}
	}
	if r25.Kind != payroll.LeavePart || r26.Kind != payroll.LeaveYear || !r26.CarryAuto || r26.Weeks != 5 {
		t.Errorf("druh a prenos: %+v", r26)
	}

	// ručný prenos má prednosť
	v, err := a.SaveLeave(ctx, cid, 2026, jana.ID, LeaveSetting{CarrySet: true, Carry: m.MustParse("10"), Note: " dohoda "})
	if err != nil {
		t.Fatal(err)
	}
	if r := v.List[0]; r.Carry.String() != "10.00" || r.CarryAuto || r.Remaining.String() != "28.50" || r.Setting.Note != "dohoda" {
		t.Errorf("ručný prenos: %+v", r)
	}
	if _, err := a.SaveLeave(ctx, cid, 2026, jana.ID, LeaveSetting{CarrySet: true, Carry: m.MustParse("200")}); err == nil {
		t.Error("prenos 200 dní prešiel")
	}
	if _, err := a.SaveLeave(ctx, cid, 2026, 2, LeaveSetting{}); err == nil {
		t.Error("dohodár bez dovolenky prešiel")
	}
	// výmera zo zmluvy mimo 4 – 10 týždňov
	jana.LeaveWeeks = 2
	if _, err := a.SaveEmployee(ctx, cid, jana); err == nil {
		t.Error("výmera 2 týždne prešla")
	}
}
