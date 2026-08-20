package summary

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestProtocolSummarizesStepsAndRuns(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("流式实验", "摘要", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	runs := run.NewService(memory, protocols, ids)
	if _, err := runs.Start(definition.ID, "协调员"); err != nil {
		t.Fatal(err)
	}
	service := NewService(protocols, memory)
	summary, err := service.Protocol(definition.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.StepCount != 3 || summary.Required != 2 {
		t.Fatalf("steps=%d required=%d", summary.StepCount, summary.Required)
	}
	if summary.RunCount != 1 || summary.ActiveRuns != 1 {
		t.Fatalf("runs=%d active=%d", summary.RunCount, summary.ActiveRuns)
	}
	if len(summary.StepNames) != 3 || summary.StepNames[0] != "样本准备" {
		t.Fatalf("step names = %+v", summary.StepNames)
	}
}

func TestProtocolsListsAll(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	if _, err := protocols.Create("一", "a", protocol.DemoSteps()); err != nil {
		t.Fatal(err)
	}
	if _, err := protocols.Create("二", "b", protocol.DemoSteps()); err != nil {
		t.Fatal(err)
	}
	service := NewService(protocols, memory)
	list := service.Protocols()
	if len(list) != 2 {
		t.Fatalf("count = %d", len(list))
	}
}

func TestRunsReturnsOverviews(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("流式实验", "概览", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	runs := run.NewService(memory, protocols, ids)
	if _, err := runs.Start(definition.ID, "协调员"); err != nil {
		t.Fatal(err)
	}
	service := NewService(protocols, memory)
	overviews := service.Runs()
	if len(overviews) != 1 || overviews[0].Status != string(model.RunActive) {
		t.Fatalf("overviews = %+v", overviews)
	}
}

func TestDescribeRendersOneLine(t *testing.T) {
	summary := ProtocolSummary{Name: "流式实验", Revision: 2, StepCount: 3, Required: 2, RunCount: 1}
	if line := Describe(summary); line == "" {
		t.Fatal("expected non-empty description")
	}
}
