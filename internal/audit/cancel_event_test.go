package audit

import (
	"testing"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestCancelEventKindIsPreserved(t *testing.T) {
	memory := store.NewMemory()
	memory.SaveRun(model.Run{ID: "run-1", ProtocolID: "protocol-1", ProtocolName: "取消", Status: model.RunCancelled, UpdatedAt: time.Unix(2, 0)}, "run_cancelled")
	service := NewService(memory)
	latest, ok := service.CancellationAudit("run-1")
	if !ok {
		t.Fatal("missing audit event")
	}
	if latest.Kind != "run_cancelled" || latest.Label != "取消运行" {
		t.Fatalf("latest = %+v", latest)
	}
}
