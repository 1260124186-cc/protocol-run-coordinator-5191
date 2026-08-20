package httpapi

import (
	"net/http"
	"testing"
)

func TestCancelEmitsCancellationEvent(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"取消审计","objective":"状态与事件","steps":[{"id":"a","name":"A","required":true,"position":1},{"id":"b","name":"B","required":true,"position":2}]}`))
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)
	cancelled := do(server, http.MethodPost, "/runs/"+runID+"/cancel", nil)
	if cancelled.Code != http.StatusOK {
		t.Fatalf("cancel = %d: %s", cancelled.Code, cancelled.Body.String())
	}
	audit := decodeBody(t, cancelled)["audit"].(map[string]any)
	if audit["status"] != "cancelled" || audit["kind"] != "run_cancelled" {
		t.Fatalf("cancel response audit = %+v", audit)
	}
}
