package httpapi

import (
	"net/http"
	"testing"
)

func TestReportPreservesAnomalyMetric(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"异常报告","objective":"保留异常指标","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", created.Code, created.Body.String())
	}
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)
	for _, body := range []string{`{"step_id":"prepare","value":1,"unit":"au","recorded_by":"成员"}`, `{"step_id":"measure","value":99,"unit":"au","note":"超限","recorded_by":"成员"}`} {
		response := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(body))
		if response.Code != http.StatusOK {
			t.Fatalf("observe = %d: %s", response.Code, response.Body.String())
		}
	}
	review := do(server, http.MethodPost, "/runs/"+runID+"/review", []byte(`{"reviewer":"审阅员","summary":"异常需复核"}`))
	if review.Code != http.StatusOK {
		t.Fatalf("review = %d: %s", review.Code, review.Body.String())
	}
	report := do(server, http.MethodGet, "/runs/"+runID+"/report", nil)
	detail := decodeBody(t, report)["detail"].(map[string]any)
	metrics := detail["metrics"].(map[string]any)
	if metrics["anomaly_count"].(float64) != 1 {
		t.Fatalf("metrics = %+v", metrics)
	}
}
