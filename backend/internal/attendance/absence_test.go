package attendance

import "testing"

func TestAbsenceKinds(t *testing.T) {
	seen := map[AbsenceKind]bool{}
	for _, k := range AbsenceKinds() {
		if !k.Known() || k.Label() == "" || seen[k] {
			t.Errorf("dôvod %q: známy %v, názov %q, opakuje sa %v", k, k.Known(), k.Label(), seen[k])
		}
		seen[k] = true
	}
	if len(seen) != len(absenceLabels) {
		t.Errorf("ponúka sa %d dôvodov z %d", len(seen), len(absenceLabels))
	}
	tests := []struct {
		kind           AbsenceKind
		known, excused bool
	}{
		{Doctor, true, true},
		{Trip, true, true},
		{Unpaid, true, true},
		{Unexcused, true, false},
		{"", false, false},
		{"holiday", false, false},
	}
	for _, tt := range tests {
		if tt.kind.Known() != tt.known || tt.kind.Excused() != tt.excused {
			t.Errorf("%q: známy %v, ospravedlnený %v", tt.kind, tt.kind.Known(), tt.kind.Excused())
		}
	}
	if !(Absence{}).WholeDay() || (Absence{Minutes: 90}).WholeDay() {
		t.Error("celý deň je neprítomnosť bez dĺžky")
	}
}
