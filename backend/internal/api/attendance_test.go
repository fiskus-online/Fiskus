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
}
