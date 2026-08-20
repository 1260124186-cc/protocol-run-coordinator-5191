package httpapi

import (
	"net/http"
	"testing"
)

func TestCommentAuditEntryKeepsRunIdentity(t *testing.T) {
	server := testServer()
	create := do(server, http.MethodPost, "/protocols", []byte(`{"name":"审阅协议","objective":"审阅","steps":[{"id":"a","name":"A","required":true,"position":1},{"id":"b","name":"B","required":true,"position":2}]}`))
	protocolID := decodeBody(t, create)["protocol"].(map[string]any)["id"].(string)
	start := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, start)["run"].(map[string]any)["id"].(string)
	comment := do(server, http.MethodPost, "/runs/"+runID+"/comments", []byte(`{"reviewer":"审阅员","comment":"需要复核","decision":"hold"}`))
	if comment.Code != http.StatusCreated {
		t.Fatalf("comment = %d: %s", comment.Code, comment.Body.String())
	}
	audit := do(server, http.MethodGet, "/runs/"+runID+"/audit", nil)
	if audit.Code != http.StatusOK {
		t.Fatalf("audit = %d: %s", audit.Code, audit.Body.String())
	}
	entries := decodeBody(t, audit)["entries"].([]any)
	for _, raw := range entries {
		entry := raw.(map[string]any)
		if entry["kind"] == "review_comment" {
			if entry["run_id"] != runID {
				t.Fatalf("review event run_id = %v, want %s", entry["run_id"], runID)
			}
			return
		}
	}
	t.Fatal("expected review_comment in run audit")
}
