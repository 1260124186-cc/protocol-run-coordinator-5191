package audit

import (
	"testing"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

func TestReviewCommentEventBelongsToRun(t *testing.T) {
	service, item := setup(t)
	service.memory.AppendReview(item.ID, model.ReviewEntry{Reviewer: "审阅员", Comment: "需要复核", Decision: "hold", At: time.Now().UTC()})
	log, err := service.ForRun(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range log.Entries {
		if entry.Kind == "review_comment" && entry.RunID == item.ID {
			return
		}
	}
	t.Fatal("expected review comment event for run")
}
