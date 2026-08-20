package httpapi

import (
	"net/http"
	"testing"
)

func TestBatchObservationIsAtomic(t *testing.T) {
	server := testServer()
	created := do(server, http.MethodPost, "/protocols", []byte(`{"name":"批量原子性","objective":"验证批量导入","steps":[{"id":"prepare","name":"准备","required":true,"position":1},{"id":"measure","name":"测量","required":true,"position":2}]}`))
	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", created.Code, created.Body.String())
	}
	protocolID := decodeBody(t, created)["protocol"].(map[string]any)["id"].(string)
	started := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	if started.Code != http.StatusCreated {
		t.Fatalf("start = %d: %s", started.Code, started.Body.String())
	}
	runID := decodeBody(t, started)["run"].(map[string]any)["id"].(string)

	failed := do(server, http.MethodPost, "/runs/"+runID+"/observations/batch", []byte(`{"observations":[{"step_id":"prepare","value":1,"unit":"au","recorded_by":"成员"},{"step_id":"missing","value":2,"unit":"au","recorded_by":"成员"}]}`))
	if failed.Code == http.StatusOK {
		t.Fatal("invalid batch unexpectedly succeeded")
	}
	current := do(server, http.MethodGet, "/runs/"+runID, nil)
	if current.Code != http.StatusOK {
		t.Fatalf("get run = %d: %s", current.Code, current.Body.String())
	}
	observations := decodeBody(t, current)["run"].(map[string]any)["observations"].(map[string]any)
	if len(observations) != 0 {
		t.Fatalf("partial batch mutation = %+v", observations)
	}
}
