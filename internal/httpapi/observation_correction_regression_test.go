package httpapi

import (
	"net/http"
	"testing"
)

func TestCorrectedObservationClearsPublishedAnomalyState(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"校正观测","objective":"修正记录","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)
	if response := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"prepare","value":99,"unit":"au","note":"异常","recorded_by":"成员"}`)); response.Code != http.StatusOK {
		t.Fatalf("record outlier = %d: %s", response.Code, response.Body.String())
	}
	corrected := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"prepare","value":1,"unit":"au","note":"已复核","recorded_by":"成员"}`))
	if corrected.Code != http.StatusOK {
		t.Fatalf("correct = %d: %s", corrected.Code, corrected.Body.String())
	}
	quality := decodeBody(t, corrected)["quality"].(map[string]any)
	if quality["summary"].(map[string]any)["errors"].(float64) != 0 {
		t.Fatalf("corrected observation still has quality errors: %#v", quality)
	}
	report := do(server, http.MethodGet, "/runs/"+runID+"/report", nil)
	if report.Code != http.StatusOK {
		t.Fatalf("report = %d", report.Code)
	}
	metrics := decodeBody(t, report)["detail"].(map[string]any)["metrics"].(map[string]any)
	if metrics["anomaly_count"].(float64) != 0 {
		t.Fatalf("report anomaly_count = %v, want 0", metrics["anomaly_count"])
	}
}
