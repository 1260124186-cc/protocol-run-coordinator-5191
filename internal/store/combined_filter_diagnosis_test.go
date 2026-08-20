package store

import (
	"example.com/protocol-run-coordinator/internal/model"
	"testing"
	"time"
)

func TestRunsFilteredRequiresAllSuppliedCriteria(t *testing.T) {
	memory := NewMemory()
	now := time.Now().UTC()
	memory.SaveRun(model.Run{ID: "active-target", ProtocolID: "target", Status: model.RunActive, StartedAt: now, Observations: map[string]model.Observation{}}, "run_started")
	memory.SaveRun(model.Run{ID: "cancelled-other", ProtocolID: "other", Status: model.RunCancelled, StartedAt: now.Add(time.Second), Observations: map[string]model.Observation{}}, "run_cancelled")
	got := memory.RunsFiltered(model.RunQuery{ProtocolID: "target", Status: model.RunCancelled})
	if len(got) != 0 {
		t.Fatalf("combined filter=%#v", got)
	}
}
