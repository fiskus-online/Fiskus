package payroll

import (
	"github.com/fiskus-online/fiskus/backend/internal/dpfo"
	"github.com/fiskus-online/fiskus/backend/internal/money"
)

// Nárok na dovolenku (§ 101 – 105 Zákonníka práce) pri päťdňovom
// pracovnom týždni: základná výmera 4 týždne, 5 týždňov, ak zamestnanec do
// konca roka dovŕši 33 rokov alebo sa trvalo stará o dieťa (§ 103 ods. 2);
// pomerná časť 1/12 za každý celý kalendárny mesiac pracovného pomeru
// v roku (§ 102); pri menej ako 60 dňoch práce 1/12 za každých 21 dní
// (§ 105). Zákon zaokrúhľovanie neurčuje — Fiškus zaokrúhľuje na pol dňa
// nahor v prospech zamestnanca.

// LeaveWeeks je ročná výmera dovolenky v týždňoch.
func LeaveWeeks(e Employee, year int) int {
	if e.LeaveWeeks > 0 {
		return e.LeaveWeeks
	}
	if e.ChildCare {
		return 5
	}
	if b, err := dpfo.BirthDate(e.RC); err == nil && year-b.Year() >= 33 {
		return 5
	}
	return 4
}

// LeaveKind je druh nároku na dovolenku.
type LeaveKind string

const (
	LeaveYear    LeaveKind = "rok"     // za kalendárny rok
	LeavePart    LeaveKind = "pomerna" // pomerná časť
	LeaveWorked  LeaveKind = "odprac"  // za odpracované dni
	LeaveNoRight LeaveKind = "bez"     // bez nároku (dohoda, nepracoval)
)

// LeaveDays vypočíta nárok v dňoch: weeks × 5 dní celý rok, inak pomerne.
// wholeYear: pracovný pomer trval celý rok; months: celé kalendárne mesiace
// pracovného pomeru v roku; workdays: pracovné dni pracovného pomeru v roku.
func LeaveDays(weeks int, wholeYear bool, months, workdays int) (money.Dec, LeaveKind) {
	full := money.FromInt(int64(weeks * 5))
	switch {
	case workdays <= 0:
		return money.Zero, LeaveNoRight
	case workdays < 60:
		return halfUp(full.MulRatio(money.FromInt(int64(workdays/21)), money.FromInt(12))), LeaveWorked
	case wholeYear:
		return full, LeaveYear
	}
	return halfUp(full.MulRatio(money.FromInt(int64(months)), money.FromInt(12))), LeavePart
}

// halfUp zaokrúhli dni na pol dňa nahor.
func halfUp(d money.Dec) money.Dec {
	const half = 5000 // 0,5 v jednotkách 0,0001
	v := d.Raw()
	if r := v % half; r != 0 {
		v += half - r
	}
	return money.FromRaw(v)
}
