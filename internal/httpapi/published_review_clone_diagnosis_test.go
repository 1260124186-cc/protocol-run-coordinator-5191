package httpapi

import (
	"net/http"
	"testing"
)

func TestReportReadKeepsPublishedReview(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"发布读取","objective":"检查报告","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)
	for _, step := range []string{"prepare", "measure"} {
		if response := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"`+step+`","value":1,"unit":"au","note":"正常","recorded_by":"成员"}`)); response.Code != http.StatusOK {
			t.Fatalf("record = %d", response.Code)
		}
	}
	published := do(server, http.MethodPost, "/runs/"+runID+"/review", []byte(`{"reviewer":"审阅员","summary":"已发布"}`))
	if published.Code != http.StatusOK {
		t.Fatalf("publish = %d: %s", published.Code, published.Body.String())
	}
	report := do(server, http.MethodGet, "/runs/"+runID+"/report", nil)
	if report.Code != http.StatusOK {
		t.Fatalf("report = %d", report.Code)
	}
	if decodeBody(t, report)["has_report"] != true {
		t.Fatalf("published run lost report on read: %s", report.Body.String())
	}
}
