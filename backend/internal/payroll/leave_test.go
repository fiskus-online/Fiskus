package payroll

import (
	"testing"

	"github.com/fiskus-online/fiskus/backend/internal/money"
)

func TestLeaveWeeks(t *testing.T) {
	tests := []struct {
		name string
		e    Employee
		year int
		want int
	}{
		{"mladší ako 33", Employee{RC: "0012310001"}, 2026, 4},
		{"dovŕši 33 do konca roka", Employee{RC: "9306150007"}, 2026, 5},
		{"dovŕši 33 až o rok", Employee{RC: "9306150007"}, 2025, 4},
		{"31. 12. v roku 33. narodenín", Employee{RC: "0012310001"}, 2033, 5},
		{"stará sa o dieťa", Employee{RC: "0012310001", ChildCare: true}, 2026, 5},
		{"výmera zo zmluvy", Employee{RC: "9001010007", LeaveWeeks: 6}, 2026, 6},
		{"bez rodného čísla", Employee{}, 2026, 4},
	}
	for _, tt := range tests {
		if got := LeaveWeeks(tt.e, tt.year); got != tt.want {
			t.Errorf("%s: %d, chcem %d", tt.name, got, tt.want)
		}
	}
}

func TestLeaveDays(t *testing.T) {
	tests := []struct {
		name             string
		weeks            int
		whole            bool
		months, workdays int
		want             string
		kind             LeaveKind
	}{
		{"celý rok 4 týždne", 4, true, 12, 250, "20.00", LeaveYear},
		{"celý rok 5 týždňov", 5, true, 12, 250, "25.00", LeaveYear},
		{"9 mesiacov: 18,75 → 19", 5, false, 9, 190, "19.00", LeavePart},
		{"7 mesiacov: 11,67 → 12", 4, false, 7, 150, "12.00", LeavePart},
		{"3 mesiace: 5", 4, false, 3, 64, "5.00", LeavePart},
		{"3 mesiace pri 5 týždňoch: 6,25 → 6,5", 5, false, 3, 64, "6.50", LeavePart},
		{"menej ako 60 dní: 45 / 21 = 2 × 1/12", 4, false, 2, 45, "3.50", LeaveWorked},
		{"20 dní práce", 4, false, 0, 20, "0.00", LeaveWorked},
		{"bez pracovného pomeru", 4, false, 0, 0, "0.00", LeaveNoRight},
	}
	for _, tt := range tests {
		got, kind := LeaveDays(tt.weeks, tt.whole, tt.months, tt.workdays)
		if got.String() != tt.want || kind != tt.kind {
			t.Errorf("%s: %s %s, chcem %s %s", tt.name, got, kind, tt.want, tt.kind)
		}
	}
}

func TestLeaveCut(t *testing.T) {
	tests := []struct {
		name      string
		weeks     int
		entitled  string
		whole     bool
		missed    int
		unexcused string
		rate      int
		want      string
	}{
		{"99 zameškaných dní nekráti", 4, "20", true, 99, "0", 1, "0.00"},
		{"100 dní: 1/12 z 20 = 1,67 → 1,5", 4, "20", true, 100, "0", 1, "1.50"},
		{"120 dní: stále 1/12", 4, "20", true, 120, "0", 1, "1.50"},
		{"121 dní: 2/12 z 25 = 4,17 → 4", 5, "25", true, 121, "0", 1, "4.00"},
		{"142 dní: 3/12 z 20 = 5", 4, "20", true, 142, "0", 1, "5.00"},
		{"neospravedlnené 2 zmeny po 2 dni", 4, "20", true, 0, "2", 2, "4.00"},
		{"pol zmeny, sadzba neurčená = 1 deň", 4, "20", true, 0, "0.5", 0, "0.50"},
		{"oboje spolu", 4, "20", true, 100, "1", 1, "2.50"},
		{"celý rok: zostane aspoň týždeň", 4, "20", true, 250, "10", 2, "15.00"},
		{"časť roka: najviac celý nárok", 4, "10", false, 0, "10", 2, "10.00"},
	}
	for _, tt := range tests {
		got := LeaveCut(tt.weeks, money.MustParse(tt.entitled), tt.whole, tt.missed, money.MustParse(tt.unexcused), tt.rate)
		if got.String() != tt.want {
			t.Errorf("%s: %s, chcem %s", tt.name, got, tt.want)
		}
	}
}
