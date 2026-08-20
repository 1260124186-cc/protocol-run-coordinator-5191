package store

import (
	"example.com/protocol-run-coordinator/internal/model"
	"testing"
	"time"
)

func TestRunsFilteredMatchesParticipantActor(t *testing.T) {
	memory := NewMemory()
	now := time.Now().UTC()
	memory.SaveRun(model.Run{ID: "run-actor", ProtocolID: "p", Status: model.RunActive, StartedAt: now, Observations: map[string]model.Observation{}, Participants: []model.Participant{{Actor: "林岚", Role: "记录员"}}}, "run_started")
	got := memory.RunsFiltered(model.RunQuery{Participant: "林岚"})
	if len(got) != 1 || got[0].ID != "run-actor" {
		t.Fatalf("actor filter = %#v", got)
	}
}
