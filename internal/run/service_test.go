package run

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/store"
)

func setup(t *testing.T) (*Service, model.Protocol) {
	t.Helper()
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("流式实验", "验证运行", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	return NewService(memory, protocols, ids), definition
}

func TestRecordMovesRunToReview(t *testing.T) {
	service, definition := setup(t)
	item, err := service.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{"prepare", "measure"} {
		item, _, _, err = service.Record(item.ID, model.Observation{StepID: step, Value: 2.5, Unit: "au", RecordedBy: "成员"})
		if err != nil {
			t.Fatal(err)
		}
	}
	if item.Status != model.RunAwaitingReview {
		t.Fatalf("status = %s", item.Status)
	}
}

func TestRecordRejectsForeignStep(t *testing.T) {
	service, definition := setup(t)
	item, err := service.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, err = service.Record(item.ID, model.Observation{StepID: "other", Value: 1, Unit: "au", RecordedBy: "成员"})
	if err == nil {
		t.Fatal("expected foreign step failure")
	}
}
