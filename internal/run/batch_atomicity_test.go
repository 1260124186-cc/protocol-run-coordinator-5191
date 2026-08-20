package run

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestRecordBatchRejectsWithoutMutation(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("批量", "原子性", protocol.DemoSteps()[:2])
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(memory, protocols, ids)
	started, err := service.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = service.RecordBatch(started.ID, []model.Observation{
		{StepID: "prepare", Value: 1, Unit: "au", RecordedBy: "成员"},
		{StepID: "missing", Value: 2, Unit: "au", RecordedBy: "成员"},
	})
	if err == nil {
		t.Fatal("invalid batch unexpectedly succeeded")
	}
	current, err := service.Get(started.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(current.Observations) != 0 {
		t.Fatalf("partial batch mutation = %+v", current.Observations)
	}
}
