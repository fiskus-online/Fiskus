package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/fiskus-online/fiskus/backend/internal/app"
	"github.com/fiskus-online/fiskus/backend/internal/invoice"
	"github.com/fiskus-online/fiskus/backend/internal/payroll"
)

// Mzdy: /api/companies/{cid}/employees a /api/companies/{cid}/payroll/{year}/{month}

func (s *Server) listEmployees(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	list, err := s.App.Employees(r.Context(), cid)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) saveEmployee(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	var e payroll.Employee
	if !decode(w, r, &e) {
		return
	}
	e.ID = 0
	if id := r.PathValue("id"); id != "" {
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "Neplatné ID", nil)
			return
		}
		e.ID = n
	}
	out, err := s.App.SaveEmployee(r.Context(), cid, e)
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusOK
	if r.Method == http.MethodPost {
		status = http.StatusCreated
	}
	writeJSON(w, status, out)
}

func (s *Server) deleteEmployee(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatné ID", nil)
		return
	}
	if err := s.App.DeleteEmployee(r.Context(), cid, id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// payrollPeriod prečíta firmu, rok a mesiac z adresy.
func (s *Server) payrollPeriod(w http.ResponseWriter, r *http.Request) (int64, int, int, bool) {
	cid, year, ok := s.yearCloseYear(w, r)
	if !ok {
		return 0, 0, 0, false
	}
	month, err := strconv.Atoi(r.PathValue("month"))
	if err != nil || month < 1 || month > 12 {
		writeErr(w, http.StatusBadRequest, "Neplatný mesiac", nil)
		return 0, 0, 0, false
	}
	return cid, year, month, true
}

func (s *Server) payrollResult(w http.ResponseWriter, v app.PayrollView, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) getPayroll(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		v, err := s.App.Payroll(r.Context(), cid, year, month)
		s.payrollResult(w, v, err)
	}
}

// putPayroll: PUT …/payroll/{year}/{month} {inputs: […]}
func (s *Server) putPayroll(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	var in struct {
		Inputs []payroll.Input `json:"inputs"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SavePayroll(r.Context(), cid, year, month, in.Inputs)
	s.payrollResult(w, v, err)
}

// payrollAttendanceHours: POST …/payroll/{year}/{month}/attendance-hours —
// prevezme hodiny z dochádzky zamestnancom s hodinovou mzdou
func (s *Server) payrollAttendanceHours(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		v, err := s.App.PayrollHoursFromAttendance(r.Context(), cid, year, month)
		s.payrollResult(w, v, err)
	}
}

func (s *Server) closePayroll(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		v, err := s.App.ClosePayroll(r.Context(), cid, year, month)
		s.payrollResult(w, v, err)
	}
}

// reopenPayroll: POST …/payroll/{year}/{month}/reopen {reason}
func (s *Server) reopenPayroll(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.ReopenPayroll(r.Context(), cid, year, month, in.Reason)
	s.payrollResult(w, v, err)
}

// payrollPosting: GET …/payroll/{year}/{month}/posting — návrh zaúčtovania miezd
func (s *Server) payrollPosting(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		pp, err := s.App.PayrollPostingFor(r.Context(), cid, year, month)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, pp)
	}
}

// postPayroll: POST …/payroll/{year}/{month}/posting — zaúčtuje mzdy do hlavnej knihy
func (s *Server) postPayroll(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		doc, err := s.App.PostPayroll(r.Context(), cid, year, month)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, doc)
	}
}

// payrollPayments: GET …/payroll/{year}/{month}/payments — úhrady uzavretého mesiaca
func (s *Server) payrollPayments(w http.ResponseWriter, r *http.Request) {
	if cid, year, month, ok := s.payrollPeriod(w, r); ok {
		pp, err := s.App.PayrollPaymentsFor(r.Context(), cid, year, month)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, pp)
	}
}

// payrollPaymentOrder: POST …/payroll/{year}/{month}/payment-order {keys, date} — XML pain.001
func (s *Server) payrollPaymentOrder(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	var body struct {
		Keys []string     `json:"keys"`
		Date invoice.Date `json:"date"`
	}
	if !decode(w, r, &body) {
		return
	}
	name, data, err := s.App.PayrollPaymentOrder(r.Context(), cid, year, month, body.Keys, body.Date)
	var poe *app.PaymentOrderError
	if errors.As(err, &poe) {
		writeErr(w, http.StatusUnprocessableEntity, poe.Msg, nil)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

// putPayrollPaySettings: PUT …/payroll/payment-settings — účty a symboly pre odvody
// putPayrollRates: PUT …/payroll-rates — sadzby mzdových zvýhodnení firmy
func (s *Server) putPayrollRates(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	// sadzby a (nepovinne) pravidlá náhradného voľna a výpočtu miezd
	var in app.PayrollRulesInput
	if !decode(w, r, &in) {
		return
	}
	out, err := s.App.SavePayrollRules(r.Context(), cid, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) putPayrollPaySettings(w http.ResponseWriter, r *http.Request) {
	cid, ok := s.company(w, r)
	if !ok {
		return
	}
	var in app.PayrollPaySettings
	if !decode(w, r, &in) {
		return
	}
	out, err := s.App.SavePayrollPaySettings(r.Context(), cid, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// payrollMVPP: GET …/payroll/{year}/{month}/mvpp?typ=R|O — mesačný výkaz poistného (XML)
func (s *Server) payrollMVPP(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	kind := r.URL.Query().Get("typ")
	if kind == "" {
		kind = "R"
	}
	name, data, err := s.App.PayrollMVPP(r.Context(), cid, year, month, kind)
	var me *app.MVPPError
	if errors.As(err, &me) {
		writeErr(w, http.StatusUnprocessableEntity, me.Error(), nil)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

// payrollHealthReport: GET …/payroll/{year}/{month}/zp/{insurer}?typ=N|O —
// mesačný výkaz preddavkov pre zdravotnú poisťovňu (dávka 514)
func (s *Server) payrollHealthReport(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	kind := r.URL.Query().Get("typ")
	if kind == "" {
		kind = "N"
	}
	name, data, err := s.App.PayrollHealthReport(r.Context(), cid, year, month, r.PathValue("insurer"), kind)
	var me *app.MVPPError
	if errors.As(err, &me) {
		writeErr(w, http.StatusUnprocessableEntity, me.Error(), nil)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

// settlements: GET …/payroll-settlement/{year} — ročné zúčtovanie preddavkov
func (s *Server) settlements(w http.ResponseWriter, r *http.Request) {
	if cid, year, ok := s.yearCloseYear(w, r); ok {
		v, err := s.App.Settlements(r.Context(), cid, year)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

// putSettlement: PUT …/payroll-settlement/{year}/{employee} — žiadosť a doložené údaje
func (s *Server) putSettlement(w http.ResponseWriter, r *http.Request) {
	cid, year, ok := s.yearCloseYear(w, r)
	if !ok {
		return
	}
	emp, err := strconv.ParseInt(r.PathValue("employee"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatný zamestnanec", nil)
		return
	}
	var in app.SettlementRequest
	if !decode(w, r, &in) {
		return
	}
	if err := s.App.SaveSettlementRequest(r.Context(), cid, year, emp, in); err != nil {
		fail(w, err)
		return
	}
	v, err := s.App.Settlements(r.Context(), cid, year)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// leaves: GET …/payroll-leave/{year} — nárok, čerpanie a zostatok dovolenky
func (s *Server) leaves(w http.ResponseWriter, r *http.Request) {
	if cid, year, ok := s.yearCloseYear(w, r); ok {
		v, err := s.App.Leaves(r.Context(), cid, year)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

// putLeave: PUT …/payroll-leave/{year}/{employee} — prenos z minulého roka a poznámka
func (s *Server) putLeave(w http.ResponseWriter, r *http.Request) {
	cid, year, ok := s.yearCloseYear(w, r)
	if !ok {
		return
	}
	emp, err := strconv.ParseInt(r.PathValue("employee"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Neplatný zamestnanec", nil)
		return
	}
	var in app.LeaveSetting
	if !decode(w, r, &in) {
		return
	}
	v, err := s.App.SaveLeave(r.Context(), cid, year, emp, in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// payrollPrehlad: GET …/payroll/{year}/{month}/prehlad?typ=R|O — mesačný
// prehľad o preddavkoch na daň (XML); ?format=json vráti riadky na kontrolu.
func (s *Server) payrollPrehlad(w http.ResponseWriter, r *http.Request) {
	cid, year, month, ok := s.payrollPeriod(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("format") == "json" {
		out, err := s.App.PayrollTaxReport(r.Context(), cid, year, month)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	kind := r.URL.Query().Get("typ")
	if kind == "" {
		kind = "R"
	}
	name, data, err := s.App.PayrollPrehlad(r.Context(), cid, year, month, kind)
	var me *app.MVPPError
	if errors.As(err, &me) {
		writeErr(w, http.StatusUnprocessableEntity, me.Error(), nil)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

// payrollHlasenie: GET …/payroll-settlement/{year}/hlasenie — ročné hlásenie
// o vyúčtovaní dane ako XML (?typ=R|O) alebo na kontrolu (?format=json)
func (s *Server) payrollHlasenie(w http.ResponseWriter, r *http.Request) {
	cid, year, ok := s.yearCloseYear(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("format") == "json" {
		out, err := s.App.PayrollAnnualReport(r.Context(), cid, year)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	kind := r.URL.Query().Get("typ")
	if kind == "" {
		kind = "R"
	}
	name, data, err := s.App.PayrollHlasenie(r.Context(), cid, year, kind)
	var me *app.MVPPError
	if errors.As(err, &me) {
		writeErr(w, http.StatusUnprocessableEntity, me.Error(), nil)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

// putPayrollHlasenie: PUT …/payroll-settlement/{year}/hlasenie — odvedené
// preddavky zadané ručne
func (s *Server) putPayrollHlasenie(w http.ResponseWriter, r *http.Request) {
	cid, year, ok := s.yearCloseYear(w, r)
	if !ok {
		return
	}
	var in app.AnnualReportInput
	if !decode(w, r, &in) {
		return
	}
	if err := s.App.SaveAnnualReport(r.Context(), cid, year, in); err != nil {
		fail(w, err)
		return
	}
	out, err := s.App.PayrollAnnualReport(r.Context(), cid, year)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
