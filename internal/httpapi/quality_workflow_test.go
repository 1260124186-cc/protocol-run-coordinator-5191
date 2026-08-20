package httpapi

import (
	"net/http"
	"testing"
)

func TestQualityChecksEveryObservedStep(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"质量规则","objective":"逐步检查","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", created.Code, created.Body.String())
	}
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)
	first := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"prepare","value":1,"unit":"au","recorded_by":"成员"}`))
	if first.Code != http.StatusOK {
		t.Fatalf("first = %d: %s", first.Code, first.Body.String())
	}
	second := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"measure","value":9,"unit":"bad","note":"有问题","recorded_by":"成员"}`))
	if second.Code != http.StatusOK {
		t.Fatalf("second = %d: %s", second.Code, second.Body.String())
	}
	quality := decodeBody(t, second)["quality"].(map[string]any)
	if int(quality["summary"].(map[string]any)["rule_count"].(float64)) < 2 {
		t.Fatalf("quality summary = %+v", quality["summary"])
	}
	findings := quality["findings"].([]any)
	foundMeasure := false
	for _, raw := range findings {
		if raw.(map[string]any)["step_id"] == "measure" {
			foundMeasure = true
		}
	}
	if !foundMeasure {
		t.Fatalf("measure finding missing: %+v", findings)
	}
}
