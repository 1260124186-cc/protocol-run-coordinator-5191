package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/protocol-run-coordinator/internal/audit"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/review"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
	"example.com/protocol-run-coordinator/internal/summary"
	"example.com/protocol-run-coordinator/internal/timeline"
)

func testServer() *Server {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	runs := run.NewService(memory, protocols, ids)
	return New(
		memory, protocols, runs, review.NewService(runs, memory),
		summary.NewService(protocols, memory),
		audit.NewService(memory),
		timeline.NewService(memory),
	)
}

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	testServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestCreateProtocol(t *testing.T) {
	body := []byte(`{"name":"协议","objective":"测试","steps":[{"id":"a","name":"A","required":true,"position":1},{"id":"b","name":"B","required":true,"position":2}]}`)
	response := httptest.NewRecorder()
	testServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/protocols", bytes.NewReader(body)))
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}
}
