package httpapi

import (
	"net/http"
	"testing"
)

func TestPublishedReportDoesNotMarkOptionalStepMissing(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"可选步骤报告","objective":"只完成必填步骤","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2},{"id":"note","name":"补充说明","required":false,"position":3}]}`))
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)
	for _, step := range []string{"prepare", "measure"} {
		response := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"`+step+`","value":1,"unit":"au","note":"正常","recorded_by":"成员"}`))
		if response.Code != http.StatusOK {
			t.Fatalf("record %s = %d: %s", step, response.Code, response.Body.String())
		}
	}
	published := do(server, http.MethodPost, "/runs/"+runID+"/review", []byte(`{"reviewer":"审阅员","summary":"完成"}`))
	if published.Code != http.StatusOK {
		t.Fatalf("publish = %d: %s", published.Code, published.Body.String())
	}
	report := do(server, http.MethodGet, "/runs/"+runID+"/report", nil)
	if report.Code != http.StatusOK {
		t.Fatalf("report = %d", report.Code)
	}
	detail := decodeBody(t, report)["detail"].(map[string]any)
	if missing := detail["missing"].([]any); len(missing) != 0 {
		t.Fatalf("optional step appeared in missing list: %#v", missing)
	}
	if detail["report"].(string) == "" {
		t.Fatal("expected persisted report")
	}
}
