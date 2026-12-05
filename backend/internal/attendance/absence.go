package attendance

// AbsenceKind je dôvod neprítomnosti zamestnanca v práci.
type AbsenceKind string

const (
	Doctor    AbsenceKind = "doctor"    // lekár (prekážka v práci, § 141 ZP)
	Escort    AbsenceKind = "escort"    // sprevádzanie rodinného príslušníka k lekárovi
	Trip      AbsenceKind = "trip"      // služobná cesta
	Leave     AbsenceKind = "leave"     // dovolenka
	Sick      AbsenceKind = "sick"      // dočasná pracovná neschopnosť
	Care      AbsenceKind = "care"      // ošetrovanie člena rodiny (OČR)
	CompTime  AbsenceKind = "comp"      // náhradné voľno
	Unpaid    AbsenceKind = "unpaid"    // neplatené voľno
	Unexcused AbsenceKind = "unexcused" // neospravedlnená neprítomnosť
	OtherKind AbsenceKind = "other"     // iná prekážka v práci
)

var absenceLabels = map[AbsenceKind]string{
	Doctor: "Lekár", Escort: "Sprevádzanie k lekárovi", Trip: "Služobná cesta", Leave: "Dovolenka", Sick: "PN",
	Care: "OČR", CompTime: "Náhradné voľno", Unpaid: "Neplatené voľno", Unexcused: "Neospravedlnená neprítomnosť", OtherKind: "Iná prekážka v práci",
}

// AbsenceKinds sú dôvody v poradí, v akom sa ponúkajú.
func AbsenceKinds() []AbsenceKind {
	return []AbsenceKind{Doctor, Escort, Trip, Leave, Sick, Care, CompTime, Unpaid, Unexcused, OtherKind}
}

// Label je názov dôvodu.
func (k AbsenceKind) Label() string { return absenceLabels[k] }

// Known povie, či dôvod existuje.
func (k AbsenceKind) Known() bool { _, ok := absenceLabels[k]; return ok }

// Excused: ospravedlnená neprítomnosť sa pri porovnaní s fondom pracovného
// času ráta k odpracovanému času; neospravedlnená nie.
func (k AbsenceKind) Excused() bool { return k.Known() && k != Unexcused }

// MaxAbsence je najdlhšia neprítomnosť v jednom dni (minúty).
const MaxAbsence = 24 * 60

// Absence je neprítomnosť zamestnanca v jednom dni.
type Absence struct {
	ID         int64       `json:"id"`
	EmployeeID int64       `json:"employeeId"`
	Date       string      `json:"date"` // RRRR-MM-DD
	Kind       AbsenceKind `json:"kind"`
	// Minutes je dĺžka neprítomnosti; 0 = celý deň (denný pracovný čas zamestnanca).
	Minutes int    `json:"minutes"`
	Note    string `json:"note,omitempty"`
	// Length je dĺžka v minútach po dosadení celého dňa (iba na výstupe).
	Length int `json:"length"`
}

// WholeDay povie, či neprítomnosť trvá celý deň.
func (a Absence) WholeDay() bool { return a.Minutes == 0 }
