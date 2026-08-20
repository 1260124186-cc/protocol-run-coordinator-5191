package review

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestPublishBuildsReport(t *testing.T) {
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("报告协议", "检查报告", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	runs := run.NewService(memory, protocols, ids)
	item, err := runs.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"prepare", "measure"} {
		item, _, _, err = runs.Record(item.ID, model.Observation{StepID: id, Value: 1.2, Unit: "au", RecordedBy: "成员"})
		if err != nil {
			t.Fatal(err)
		}
	}
	published, err := NewService(runs, memory).Publish(item.ID, "审阅员", "完整")
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != model.RunCompleted || published.Review == nil || published.Review.Report == "" {
		t.Fatal("report was not published")
	}
}
