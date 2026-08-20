package timeline

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestBuildOrdersNodesByTime(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("流式实验", "时间线", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	runs := run.NewService(memory, protocols, ids)
	item, err := runs.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := runs.Record(item.ID, model.Observation{StepID: "prepare", Value: 1, Unit: "au", RecordedBy: "成员"}); err != nil {
		t.Fatal(err)
	}
	service := NewService(memory)
	timeline, err := service.Build(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if timeline.NodeCount < 2 {
		t.Fatalf("node count = %d", timeline.NodeCount)
	}
	if timeline.Nodes[0].Phase != "启动" {
		t.Fatalf("first phase = %s", timeline.Nodes[0].Phase)
	}
	for index := 1; index < len(timeline.Nodes); index++ {
		if timeline.Nodes[index].At.Before(timeline.Nodes[index-1].At) {
			t.Fatal("nodes not ordered by time")
		}
	}
}

func TestBuildRejectsMissingRun(t *testing.T) {
	service := NewService(store.NewMemory())
	if _, err := service.Build("missing"); err == nil {
		t.Fatal("expected not found error")
	}
}
