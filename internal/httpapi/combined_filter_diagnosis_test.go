package httpapi

import (
	"net/http"
	"testing"
)

func TestRunListCombinesProtocolAndStatusFilters(t *testing.T) {
	server := testServer()
	first := do(server, http.MethodPost, "/protocols", []byte(`{"name":"目标协议","objective":"目标","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	firstID := decodeBody(t, first)["protocol"].(map[string]any)["id"].(string)
	second := do(server, http.MethodPost, "/protocols", []byte(`{"name":"其他协议","objective":"其他","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	secondID := decodeBody(t, second)["protocol"].(map[string]any)["id"].(string)
	target := do(server, http.MethodPost, "/protocols/"+firstID+"/runs", []byte(`{"coordinator":"协调员"}`))
	targetRun := decodeBody(t, target)["run"].(map[string]any)["id"].(string)
	other := do(server, http.MethodPost, "/protocols/"+secondID+"/runs", []byte(`{"coordinator":"另一位协调员"}`))
	otherRun := decodeBody(t, other)["run"].(map[string]any)["id"].(string)
	if response := do(server, http.MethodPost, "/runs/"+otherRun+"/cancel", nil); response.Code != http.StatusOK {
		t.Fatalf("cancel other = %d", response.Code)
	}
	response := do(server, http.MethodGet, "/runs?protocol_id="+firstID+"&status=cancelled", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", response.Code, response.Body.String())
	}
	runs := decodeBody(t, response)["runs"].([]any)
	if len(runs) != 0 {
		t.Fatalf("combined filters returned %#v; target active run %s must not match", runs, targetRun)
	}
}
