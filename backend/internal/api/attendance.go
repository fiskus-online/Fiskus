package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/app"
	"github.com/fiskus-online/fiskus/backend/internal/attendance"
)

// attendanceMonth: GET …/attendance/{year}/{month} — dochádzka za mesiac
func (s *Server) attendanceMonth(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		s.attendanceResult(w)(s.App.Attendance(r.Context(), cid, year, month))
	}
}

func (s *Server) attendanceResult(w http.ResponseWriter) func(app.AttendanceView, error) {
	return func(v app.AttendanceView, err error) {
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

// saveAttendanceEvent: POST …/attendance/{year}/{month}/events (nová) a
// PUT …/events/{id} (úprava) — ručný zápis udalosti
func (s *Server) saveAttendanceEvent(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	var e attendance.Event
	if !decode(w, r, &e) {
		return
	}
	e.ID = 0
	if r.Method == http.MethodPut {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusBadRequest, "Neplatná udalosť", nil)
			return
		}
		e.ID = id
	}
	s.attendanceResult(w)(s.App.SaveAttendanceEvent(r.Context(), cid, year, month, e))
}

// deleteAttendanceEvent: DELETE …/attendance/{year}/{month}/events/{id}
func (s *Server) deleteAttendanceEvent(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatná udalosť", nil)
		return
	}
	s.attendanceResult(w)(s.App.DeleteAttendanceEvent(r.Context(), cid, year, month, id))
}

// saveAttendanceAbsence: POST …/attendance/{year}/{month}/absences, PUT …/absences/{id}
func (s *Server) saveAttendanceAbsence(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	var ab attendance.Absence
	if !decode(w, r, &ab) {
		return
	}
	ab.ID = 0
	if r.Method == http.MethodPut {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusBadRequest, "Neplatná neprítomnosť", nil)
			return
		}
		ab.ID = id
	}
	s.attendanceResult(w)(s.App.SaveAttendanceAbsence(r.Context(), cid, year, month, ab))
}

// deleteAttendanceAbsence: DELETE …/attendance/{year}/{month}/absences/{id}
func (s *Server) deleteAttendanceAbsence(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatná neprítomnosť", nil)
		return
	}
	s.attendanceResult(w)(s.App.DeleteAttendanceAbsence(r.Context(), cid, year, month, id))
}

// putAttendanceSettings: PUT …/attendance-settings — terminál a automatická prestávka
func (s *Server) putAttendanceSettings(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	var in app.AttendanceSettingsInput
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SaveAttendanceSettings(r.Context(), cid, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// putAttendancePIN: PUT …/attendance-pins/{employee} — PIN zamestnanca na terminál
func (s *Server) putAttendancePIN(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	emp, err := strconv.ParseInt(r.PathValue("employee"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatný zamestnanec", nil)
		return
	}
	var in struct {
		PIN string `json:"pin"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SetAttendancePIN(r.Context(), cid, emp, in.PIN)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// putAttendanceWorkTime: PUT …/attendance-worktime/{employee} — vlastná
// pracovná doba zamestnanca (prázdna = podľa firmy)
func (s *Server) putAttendanceWorkTime(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	emp, err := strconv.ParseInt(r.PathValue("employee"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatný zamestnanec", nil)
		return
	}
	var in app.WorkTime
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SetAttendanceWorkTime(r.Context(), cid, emp, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// putAttendanceShifts: PUT …/attendance-shifts — zoznam zmien firmy
func (s *Server) putAttendanceShifts(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	var in struct {
		Shifts []app.Shift `json:"shifts"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SaveAttendanceShifts(r.Context(), cid, in.Shifts)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// putAttendancePlan: PUT …/attendance/{year}/{month}/plan — rozpis zmien zamestnanca
func (s *Server) putAttendancePlan(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	var in app.PlanInput
	if !decode(w, r, &in) {
		return
	}
	s.attendanceResult(w)(s.App.SaveAttendancePlan(r.Context(), cid, year, month, in))
}

// putAttendanceCard: PUT …/attendance-cards/{employee} — čip alebo karta zamestnanca
// newAttendanceQR: POST …/attendance-cards/{employee}/qr — nový kód na QR
// kód zamestnanca; kód sa vracia iba v tejto odpovedi
func (s *Server) newAttendanceQR(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	emp, err := strconv.ParseInt(r.PathValue("employee"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatný zamestnanec", nil)
		return
	}
	code, v, err := s.App.NewAttendanceQR(r.Context(), cid, emp)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"code": code, "settings": v})
}

func (s *Server) putAttendanceCard(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	emp, err := strconv.ParseInt(r.PathValue("employee"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatný zamestnanec", nil)
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SetAttendanceCard(r.Context(), cid, emp, in.Code)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// ---- terminál (bez prihlásenia, tajný odkaz) ----

func (s *Server) failTerminal(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, app.ErrTerminalNotFound):
		s.shareLimit.fail(clientIP(r), time.Now())
		writeErr(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, app.ErrTerminalPIN), errors.Is(err, app.ErrTerminalCard):
		writeErr(w, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, app.ErrTerminalLocked):
		writeErr(w, http.StatusTooManyRequests, err.Error(), nil)
	default:
		fail(w, err)
	}
}

// terminal: GET /api/public/attendance/{token} — zamestnanci a ich stav
func (s *Server) terminal(w http.ResponseWriter, r *http.Request) {
	if !s.publicGuard(w, r) {
		return
	}
	v, err := s.App.Terminal(r.Context(), r.PathValue("token"))
	if err != nil {
		s.failTerminal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	writeJSON(w, http.StatusOK, v)
}

// terminalPunch: POST /api/public/attendance/{token}/punch — zápis udalosti s PIN-om
func (s *Server) terminalPunch(w http.ResponseWriter, r *http.Request) {
	if !s.publicGuard(w, r) {
		return
	}
	var in struct {
		EmployeeID int64           `json:"employeeId"`
		PIN        string          `json:"pin"`
		Card       string          `json:"card"` // priložený čip namiesto mena a PIN-u
		Kind       attendance.Kind `json:"kind"`
	}
	if !decode(w, r, &in) {
		return
	}
	var v app.TerminalResult
	var err error
	if in.Card != "" {
		v, err = s.App.TerminalPunchCard(r.Context(), r.PathValue("token"), in.Card, in.Kind)
	} else {
		v, err = s.App.TerminalPunch(r.Context(), r.PathValue("token"), in.EmployeeID, in.PIN, in.Kind)
	}
	if err != nil {
		s.failTerminal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// terminalCard: POST /api/public/attendance/{token}/card — komu patrí priložený čip
func (s *Server) terminalCard(w http.ResponseWriter, r *http.Request) {
	if !s.publicGuard(w, r) {
		return
	}
	var in struct {
		Card string `json:"card"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.TerminalCard(r.Context(), r.PathValue("token"), in.Card)
	if err != nil {
		s.failTerminal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}
