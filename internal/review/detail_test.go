package review

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestBuildDetailIncludesEveryStep(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("报告协议", "详情", protocol.DemoSteps())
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
	item, _ = runs.Get(item.ID)
	detail := BuildDetail(item)
	if len(detail.Steps) != 3 {
		t.Fatalf("steps = %d", len(detail.Steps))
	}
	if detail.Metrics.RecordedCount != 1 {
		t.Fatalf("recorded = %d", detail.Metrics.RecordedCount)
	}
	if detail.HasReport {
		t.Fatal("expected no report before publish")
	}
	if record, ok := detail.FindStep("prepare"); !ok || !record.Recorded {
		t.Fatalf("prepare record = %+v", record)
	}
	if record, ok := detail.FindStep("measure"); !ok || record.Recorded {
		t.Fatalf("measure record = %+v", record)
	}
}

func TestBuildDetailWithReport(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("报告协议", "详情", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	runs := run.NewService(memory, protocols, ids)
	item, err := runs.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{"prepare", "measure"} {
		if _, _, _, err := runs.Record(item.ID, model.Observation{StepID: step, Value: 1.2, Unit: "au", RecordedBy: "成员"}); err != nil {
			t.Fatal(err)
		}
	}
	published, err := NewService(runs, memory).Publish(item.ID, "审阅员", "完整")
	if err != nil {
		t.Fatal(err)
	}
	detail := BuildDetail(published)
	if !detail.HasReport || detail.Reviewer != "审阅员" {
		t.Fatalf("detail = %+v", detail)
	}
}
