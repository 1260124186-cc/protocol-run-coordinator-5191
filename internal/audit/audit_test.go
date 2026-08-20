package audit

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
)

func setup(t *testing.T) (*Service, model.Run) {
	t.Helper()
	memory := store.NewMemory()
	ids := &store.IDs{}
	protocols := protocol.NewService(memory, ids)
	definition, err := protocols.Create("流式实验", "审计", protocol.DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	runs := run.NewService(memory, protocols, ids)
	item, err := runs.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	return NewService(memory), item
}

func TestAllListsRunStarted(t *testing.T) {
	service, item := setup(t)
	log := service.All()
	if log.Count == 0 {
		t.Fatal("expected at least one event")
	}
	if last, ok := log.Latest(); !ok || last.RunID != item.ID {
		t.Fatalf("latest = %+v", last)
	}
}

func TestForRunFiltersByRun(t *testing.T) {
	service, item := setup(t)
	log, err := service.ForRun(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range log.Entries {
		if entry.RunID != item.ID {
			t.Fatalf("unexpected run id %s", entry.RunID)
		}
	}
	if log.Count == 0 {
		t.Fatal("expected events for run")
	}
}

func TestForRunRejectsMissing(t *testing.T) {
	service, _ := setup(t)
	if _, err := service.ForRun("missing"); err == nil {
		t.Fatal("expected not found error")
	}
}

func TestSummaryCountsKinds(t *testing.T) {
	service, _ := setup(t)
	summary := service.Summary()
	if summary["run_started"] != 1 {
		t.Fatalf("run_started = %d", summary["run_started"])
	}
}
