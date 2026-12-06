package api

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fiskus-online/fiskus/backend/internal/edition"
)

// Dochádzka cez API: nastavenie, terminál bez prihlásenia (aj zo siete bez
// spárovania), ručné udalosti.
func TestAttendanceAPI(t *testing.T) {
	e := setup(t, edition.Desktop)
	e.app.Now = func() time.Time { return time.Date(2026, 10, 29, 7, 58, 0, 0, time.Local) }
	base := fmt.Sprintf("/api/companies/%d", e.cid)
	var emp struct {
		ID int64 `json:"id"`
	}
	e.do("POST", base+"/employees", `{"lastName":"Nová","firstName":"Jana","contract":"tpp","insurer":"25","start":"2026-01-01","wage":"1500","hours":"40"}`, 201, &emp)
	var st struct {
		Terminal bool            `json:"terminal"`
		Path     string          `json:"path"`
		HasPIN   map[string]bool `json:"hasPin"`
		Work     map[string]struct {
			From string `json:"workFrom"`
			To   string `json:"workTo"`
		} `json:"work"`
	}
	e.do("PUT", base+"/attendance-settings", `{"terminal":true,"autoBreak":true}`, 200, &st)
	if !st.Terminal || !strings.HasPrefix(st.Path, "/terminal/") {
		t.Fatalf("nastavenie: %+v", st)
	}
	token := strings.TrimPrefix(st.Path, "/terminal/")
	e.do("PUT", fmt.Sprintf("%s/attendance-pins/%d", base, emp.ID), `{"pin":"12"}`, 422, nil)
	e.do("PUT", fmt.Sprintf("%s/attendance-pins/%d", base, emp.ID), `{"pin":"4821"}`, 200, &st)
	e.do("PUT", base+"/attendance-pins/x", `{"pin":"4821"}`, 400, nil)
	e.do("PUT", fmt.Sprintf("%s/attendance-worktime/%d", base, emp.ID), `{"workFrom":"13:00"}`, 422, nil)
	e.do("PUT", fmt.Sprintf("%s/attendance-worktime/%d", base, emp.ID), `{"workFrom":"13:00","workTo":"18:00","breakAt":""}`, 200, &st)
	if w := st.Work[fmt.Sprint(emp.ID)]; w.From != "13:00" || w.To != "18:00" {
		t.Errorf("pracovná doba zamestnanca: %+v", st.Work)
	}
	st.Work = nil // dekodér by starý kľúč v mape nechal
	e.do("PUT", fmt.Sprintf("%s/attendance-worktime/%d", base, emp.ID), `{}`, 200, &st)
	if len(st.Work) != 0 {
		t.Errorf("po zrušení: %+v", st.Work)
	}
	e.do("PUT", base+"/attendance-worktime/x", `{}`, 400, nil)
	e.do("PUT", base+"/attendance-worktime/999999", `{}`, 422, nil)

	// terminál zo siete: bez spárovania, iba s tajným odkazom
	srv := &Server{App: e.app}
	lan := httptest.NewServer(srv.LANHandler(srv.Handler()))
	defer lan.Close()
	call := func(method, path, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, lan.URL+path, strings.NewReader(body))
		req.Header.Set(CSRFHeader, "1")
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(b)
	}
	pub := "/api/public/attendance/" + token
	tests := []struct {
		name, method, path, body string
		code                     int
		want                     string
	}{
		{"zoznam zamestnancov", "GET", pub, "", 200, `"name":"Nová Jana"`},
		{"zoznam neprezradí mzdu", "GET", pub, "", 200, `"hasPin":true`},
		{"nesprávny PIN", "POST", pub + "/punch", fmt.Sprintf(`{"employeeId":%d,"pin":"0000","kind":"in"}`, emp.ID), 403, "nesprávny PIN"},
		{"odchod bez príchodu", "POST", pub + "/punch", fmt.Sprintf(`{"employeeId":%d,"pin":"4821","kind":"out"}`, emp.ID), 422, "Najprv zapíšte príchod"},
		{"príchod", "POST", pub + "/punch", fmt.Sprintf(`{"employeeId":%d,"pin":"4821","kind":"in"}`, emp.ID), 200, `"state":"in"`},
		{"účtovníctvo zo siete bez spárovania nie", "GET", base + "/attendance/2026/10", "", 403, "nie je spárovaný"},
		{"neplatný odkaz", "GET", "/api/public/attendance/" + strings.Repeat("A", 43), "", 404, "neplatí"},
	}
	for _, tt := range tests {
		code, body := call(tt.method, tt.path, tt.body)
		if code != tt.code || !strings.Contains(body, tt.want) {
			t.Errorf("%s: %d %s", tt.name, code, body)
		}
		if strings.Contains(body, "wage") || strings.Contains(body, `"rc"`) {
			t.Errorf("%s: terminál vracia údaje zamestnanca: %s", tt.name, body)
		}
	}

	var v struct {
		Rows []struct {
			Minutes int    `json:"minutes"`
			State   string `json:"state"`
			Days    []struct {
				Events []struct {
					ID int64 `json:"id"`
				} `json:"events"`
			} `json:"days"`
		} `json:"rows"`
	}
	e.do("GET", base+"/attendance/2026/10", nil, 200, &v)
	if len(v.Rows) != 1 || v.Rows[0].State != "in" || len(v.Rows[0].Days) != 1 {
		t.Fatalf("dochádzka: %+v", v)
	}
	e.app.Now = func() time.Time { return time.Date(2026, 10, 29, 18, 0, 0, 0, time.Local) }
	e.do("POST", base+"/attendance/2026/10/events", fmt.Sprintf(`{"employeeId":%d,"at":"2026-10-29T16:28","kind":"out"}`, emp.ID), 200, &v)
	if v.Rows[0].Minutes != 480 || v.Rows[0].State != "out" {
		t.Fatalf("po odchode: %+v", v.Rows[0])
	}
	e.do("POST", base+"/attendance/2026/10/events", `{"employeeId":999,"at":"2026-10-29T16:28","kind":"out"}`, 422, nil)
	id := v.Rows[0].Days[0].Events[1].ID
	e.do("PUT", fmt.Sprintf("%s/attendance/2026/10/events/%d", base, id), fmt.Sprintf(`{"employeeId":%d,"at":"2026-10-29T15:58","kind":"out"}`, emp.ID), 200, &v)
	if v.Rows[0].Minutes != 450 {
		t.Fatalf("po úprave: %+v", v.Rows[0])
	}
	e.do("DELETE", fmt.Sprintf("%s/attendance/2026/10/events/%d", base, v.Rows[0].Days[0].Events[1].ID), nil, 200, &v)
	e.do("DELETE", base+"/attendance/2026/10/events/999", nil, 422, nil)
	e.do("GET", base+"/attendance/2026/13", nil, 400, nil)

	// zmeny a rozpis
	var ss struct {
		Shifts []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
			From string `json:"workFrom"`
		} `json:"shifts"`
	}
	e.do("PUT", base+"/attendance-shifts", `{"shifts":[{"name":"","workFrom":"06:00","workTo":"14:00"}]}`, 422, nil)
	e.do("PUT", base+"/attendance-shifts", `{"shifts":[{"name":"Ranná","workFrom":"06:00","workTo":"14:00","breakAt":"10:00"}]}`, 200, &ss)
	if len(ss.Shifts) != 1 || ss.Shifts[0].ID == 0 || ss.Shifts[0].From != "06:00" {
		t.Fatalf("zmeny: %+v", ss)
	}
	var pv struct {
		Rows []struct {
			Plan map[string]int `json:"plan"`
		} `json:"rows"`
	}
	e.do("PUT", base+"/attendance/2026/10/plan", fmt.Sprintf(`{"employeeId":%d,"days":{"2026-10-28":%d,"2026-10-29":%d}}`, emp.ID, ss.Shifts[0].ID, ss.Shifts[0].ID), 200, &pv)
	if len(pv.Rows[0].Plan) != 2 {
		t.Errorf("rozpis: %+v", pv.Rows[0].Plan)
	}
	e.do("PUT", base+"/attendance/2026/10/plan", fmt.Sprintf(`{"employeeId":%d,"days":{"2026-11-01":%d}}`, emp.ID, ss.Shifts[0].ID), 422, nil)
	e.do("PUT", base+"/attendance/2026/10/plan", fmt.Sprintf(`{"employeeId":%d,"days":{"2026-10-28":999}}`, emp.ID), 422, nil)
	e.do("PUT", base+"/attendance/2026/13/plan", `{}`, 400, nil)

	// čip na terminál
	e.do("PUT", fmt.Sprintf("%s/attendance-cards/%d", base, emp.ID), `{"code":"123"}`, 422, nil)
	e.do("PUT", base+"/attendance-cards/x", `{"code":"0012345678"}`, 400, nil)
	var cs struct {
		HasCard map[string]bool `json:"hasCard"`
	}
	e.do("PUT", fmt.Sprintf("%s/attendance-cards/%d", base, emp.ID), `{"code":"0012345678"}`, 200, &cs)
	if !cs.HasCard[fmt.Sprint(emp.ID)] {
		t.Errorf("čip nie je priradený: %+v", cs)
	}
	var ce struct {
		ID    int64  `json:"id"`
		State string `json:"state"`
	}
	e.do("POST", pub+"/card", `{"card":"0012345678"}`, 200, &ce)
	if ce.ID != emp.ID {
		t.Errorf("priloženie čipu: %+v", ce)
	}
	e.do("POST", pub+"/card", `{"card":"0000000000"}`, 403, nil)
	e.do("POST", pub+"/punch", `{"card":"0000000000","kind":"in"}`, 403, nil)
	e.do("POST", pub+"/punch", fmt.Sprintf(`{"card":"0012345678","kind":"%s"}`, map[string]string{"out": "in", "in": "out", "break": "back"}[ce.State]), 200, nil)
	e.do("POST", "/api/public/attendance/"+strings.Repeat("A", 43)+"/card", `{"card":"0012345678"}`, 404, nil)

	// QR kód zamestnanca: nový kód nahradí čip a vráti sa iba raz
	var qr struct {
		Code     string `json:"code"`
		Settings struct {
			HasCard map[string]bool `json:"hasCard"`
		} `json:"settings"`
	}
	e.do("POST", base+"/attendance-cards/x/qr", nil, 400, nil)
	e.do("POST", base+"/attendance-cards/999999/qr", nil, 422, nil)
	e.do("POST", fmt.Sprintf("%s/attendance-cards/%d/qr", base, emp.ID), nil, 200, &qr)
	if !strings.HasPrefix(qr.Code, "FQ-") || len(qr.Code) != 27 || !qr.Settings.HasCard[fmt.Sprint(emp.ID)] {
		t.Errorf("QR kód: %+v", qr)
	}
	e.do("POST", pub+"/card", fmt.Sprintf(`{"card":%q}`, qr.Code), 200, &ce)
	if ce.ID != emp.ID {
		t.Errorf("QR kód na termináli: %+v", ce)
	}
	e.do("POST", pub+"/card", `{"card":"0012345678"}`, 403, nil)

	// neprítomnosti
	var av struct {
		Rows []struct {
			AbsenceMinutes int `json:"absenceMinutes"`
			Days           []struct {
				Date     string `json:"date"`
				Absences []struct {
					ID     int64 `json:"id"`
					Length int   `json:"length"`
				} `json:"absences"`
			} `json:"days"`
		} `json:"rows"`
	}
	abs := base + "/attendance/2026/10/absences"
	e.do("POST", abs, fmt.Sprintf(`{"employeeId":%d,"date":"2026-10-30","kind":"doctor","minutes":90}`, emp.ID), 200, &av)
	if av.Rows[0].AbsenceMinutes != 90 {
		t.Fatalf("po zápise neprítomnosti: %+v", av.Rows[0])
	}
	var aid int64
	for _, d := range av.Rows[0].Days {
		if d.Date == "2026-10-30" && len(d.Absences) == 1 {
			aid = d.Absences[0].ID
		}
	}
	if aid == 0 {
		t.Fatalf("neprítomnosť nie je v dni: %+v", av.Rows[0].Days)
	}
	e.do("POST", abs, fmt.Sprintf(`{"employeeId":%d,"date":"2026-11-02","kind":"doctor"}`, emp.ID), 422, nil)
	e.do("POST", abs, fmt.Sprintf(`{"employeeId":%d,"date":"2026-10-30","kind":"holiday"}`, emp.ID), 422, nil)
	e.do("PUT", fmt.Sprintf("%s/%d", abs, aid), fmt.Sprintf(`{"employeeId":%d,"date":"2026-10-30","kind":"trip","minutes":0}`, emp.ID), 200, &av)
	if av.Rows[0].AbsenceMinutes != 480 {
		t.Errorf("celý deň: %+v", av.Rows[0])
	}
	e.do("PUT", abs+"/x", `{}`, 400, nil)
	e.do("PUT", abs+"/999", fmt.Sprintf(`{"employeeId":%d,"date":"2026-10-30","kind":"trip"}`, emp.ID), 422, nil)
	e.do("DELETE", fmt.Sprintf("%s/%d", abs, aid), nil, 200, &av)
	if av.Rows[0].AbsenceMinutes != 0 {
		t.Errorf("po zmazaní: %+v", av.Rows[0])
	}
	e.do("DELETE", abs+"/999", nil, 422, nil)
	e.do("DELETE", abs+"/x", nil, 400, nil)
}
