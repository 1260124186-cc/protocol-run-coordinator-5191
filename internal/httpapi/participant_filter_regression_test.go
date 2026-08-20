package httpapi

import (
	"net/http"
	"testing"
)

func TestRunListFiltersByParticipantActor(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"参与者筛选","objective":"核对成员运行","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	first := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	firstID := decodeBody(t, first)["run"].(map[string]any)["id"].(string)
	if response := do(server, http.MethodPost, "/runs/"+firstID+"/participants", []byte(`{"actor":"林岚","role":"记录员"}`)); response.Code != http.StatusOK {
		t.Fatalf("add participant = %d: %s", response.Code, response.Body.String())
	}
	second := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"另一位协调员"}`))
	secondID := decodeBody(t, second)["run"].(map[string]any)["id"].(string)
	if response := do(server, http.MethodPost, "/runs/"+secondID+"/participants", []byte(`{"actor":"周哲","role":"记录员"}`)); response.Code != http.StatusOK {
		t.Fatalf("add second participant = %d", response.Code)
	}
	listed := do(server, http.MethodGet, "/runs?participant=%E6%9E%97%E5%B2%9A", nil)
	if listed.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", listed.Code, listed.Body.String())
	}
	runs := decodeBody(t, listed)["runs"].([]any)
	if len(runs) != 1 {
		t.Fatalf("participant filter returned %d runs, want only %s: %#v", len(runs), firstID, runs)
	}
	if id := runs[0].(map[string]any)["run"].(map[string]any)["id"]; id != firstID {
		t.Fatalf("participant filter returned %s, want only %s", id, firstID)
	}
}
