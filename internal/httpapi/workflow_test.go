package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func do(server *Server, method, target string, body []byte) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	} else {
		reader = bytes.NewReader(nil)
	}
	server.Handler().ServeHTTP(recorder, httptest.NewRequest(method, target, reader))
	return recorder
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}
	return payload
}

func TestFullWorkflow(t *testing.T) {
	server := testServer()
	body := []byte(`{"name":"流式实验","objective":"端到端","steps":[{"id":"prepare","name":"样本准备","required":true,"position":1},{"id":"measure","name":"信号测量","required":true,"position":2},{"id":"note","name":"附加说明","required":false,"position":3}]}`)
	create := do(server, http.MethodPost, "/protocols", body)
	if create.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", create.Code, create.Body.String())
	}
	protocolID := decodeBody(t, create)["protocol"].(map[string]any)["id"].(string)

	list := do(server, http.MethodGet, "/protocols", nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list = %d", list.Code)
	}

	summary := do(server, http.MethodGet, "/protocols/"+protocolID+"/summary", nil)
	if summary.Code != http.StatusOK {
		t.Fatalf("summary = %d", summary.Code)
	}

	start := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	if start.Code != http.StatusCreated {
		t.Fatalf("start = %d: %s", start.Code, start.Body.String())
	}
	runID := decodeBody(t, start)["run"].(map[string]any)["id"].(string)

	runs := do(server, http.MethodGet, "/runs", nil)
	if runs.Code != http.StatusOK {
		t.Fatalf("runs = %d", runs.Code)
	}

	for _, step := range []string{"prepare", "measure"} {
		rec := do(server, http.MethodPost, "/runs/"+runID+"/observations", []byte(`{"step_id":"`+step+`","value":1.2,"unit":"au","note":"正常","recorded_by":"成员"}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("observe %s = %d: %s", step, rec.Code, rec.Body.String())
		}
	}

	timeline := do(server, http.MethodGet, "/runs/"+runID+"/timeline", nil)
	if timeline.Code != http.StatusOK {
		t.Fatalf("timeline = %d", timeline.Code)
	}
	if payload := decodeBody(t, timeline); payload["node_count"].(float64) < 2 {
		t.Fatalf("timeline nodes = %v", payload["node_count"])
	}

	audit := do(server, http.MethodGet, "/runs/"+runID+"/audit", nil)
	if audit.Code != http.StatusOK {
		t.Fatalf("audit = %d", audit.Code)
	}

	events := do(server, http.MethodGet, "/audit/events", nil)
	if events.Code != http.StatusOK {
		t.Fatalf("events = %d", events.Code)
	}

	review := do(server, http.MethodPost, "/runs/"+runID+"/review", []byte(`{"reviewer":"审阅员","summary":"完整"}`))
	if review.Code != http.StatusOK {
		t.Fatalf("review = %d: %s", review.Code, review.Body.String())
	}

	report := do(server, http.MethodGet, "/runs/"+runID+"/report", nil)
	if report.Code != http.StatusOK {
		t.Fatalf("report = %d", report.Code)
	}
	if payload := decodeBody(t, report); !payload["has_report"].(bool) {
		t.Fatal("expected has_report after publish")
	}
}

func TestCancelRun(t *testing.T) {
	server := testServer()
	create := do(server, http.MethodPost, "/protocols", []byte(`{"name":"取消","objective":"取消","steps":[{"id":"a","name":"A","required":true,"position":1},{"id":"b","name":"B","required":true,"position":2}]}`))
	if create.Code != http.StatusCreated {
		t.Fatal(create.Code)
	}
	protocolID := decodeBody(t, create)["protocol"].(map[string]any)["id"].(string)
	start := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	runID := decodeBody(t, start)["run"].(map[string]any)["id"].(string)
	cancel := do(server, http.MethodPost, "/runs/"+runID+"/cancel", nil)
	if cancel.Code != http.StatusOK {
		t.Fatalf("cancel = %d", cancel.Code)
	}
}

func TestTemplateAndFeatureRoutes(t *testing.T) {
	server := testServer()

	templates := do(server, http.MethodGet, "/templates", nil)
	if templates.Code != http.StatusOK {
		t.Fatalf("templates = %d", templates.Code)
	}

	create := do(server, http.MethodPost, "/protocols/from-template", []byte(`{"template_id":"tpl-flow","name":"模板协议","coordinator":"协调员","rules":[]}`))
	if create.Code != http.StatusCreated {
		t.Fatalf("from-template = %d: %s", create.Code, create.Body.String())
	}
	protocolID := decodeBody(t, create)["protocol"].(map[string]any)["id"].(string)

	start := do(server, http.MethodPost, "/protocols/"+protocolID+"/runs", []byte(`{"coordinator":"协调员"}`))
	if start.Code != http.StatusCreated {
		t.Fatalf("start = %d: %s", start.Code, start.Body.String())
	}
	runID := decodeBody(t, start)["run"].(map[string]any)["id"].(string)

	participant := do(server, http.MethodPost, "/runs/"+runID+"/participants", []byte(`{"actor":"实验成员","role":"operator"}`))
	if participant.Code != http.StatusOK {
		t.Fatalf("participant = %d: %s", participant.Code, participant.Body.String())
	}

	batch := do(server, http.MethodPost, "/runs/"+runID+"/observations/batch", []byte(`{"observations":[{"step_id":"prepare","value":1,"unit":"au","note":"正常","recorded_by":"成员"},{"step_id":"measure","value":2,"unit":"au","note":"正常","recorded_by":"成员"}]}`))
	if batch.Code != http.StatusOK {
		t.Fatalf("batch = %d: %s", batch.Code, batch.Body.String())
	}
	if percent := decodeBody(t, batch)["percent"].(float64); percent != 100 {
		t.Fatalf("percent = %v", percent)
	}

	comment := do(server, http.MethodPost, "/runs/"+runID+"/comments", []byte(`{"reviewer":"审阅员","comment":"复核通过","decision":"approved"}`))
	if comment.Code != http.StatusCreated {
		t.Fatalf("comment = %d: %s", comment.Code, comment.Body.String())
	}

	history := do(server, http.MethodGet, "/runs/"+runID+"/comments", nil)
	if history.Code != http.StatusOK {
		t.Fatalf("history = %d", history.Code)
	}
	if payload := decodeBody(t, history); len(payload["comments"].([]any)) != 1 {
		t.Fatalf("comments = %+v", payload["comments"])
	}
}
