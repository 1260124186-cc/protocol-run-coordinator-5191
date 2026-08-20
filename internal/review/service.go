package review

import (
	"strings"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
)

type Service struct {
	runs   *run.Service
	memory *store.Memory
	now    func() time.Time
}

func NewService(runs *run.Service, memory *store.Memory) *Service {
	return &Service{runs: runs, memory: memory, now: time.Now}
}

func (service *Service) Publish(id, reviewer, summary string) (model.Run, error) {
	item, err := service.runs.Get(id)
	if err != nil {
		return model.Run{}, err
	}
	if !run.CanReview(item.Status) {
		return model.Run{}, model.Transition("only runs awaiting review can be published")
	}
	if strings.TrimSpace(reviewer) == "" {
		return model.Run{}, model.Invalid("reviewer", "reviewer is required")
	}
	progress := model.CalculateProgress(item)
	if !progress.Complete() {
		return model.Run{}, model.Incomplete("required observations are missing")
	}
	trimmedReviewer := strings.TrimSpace(reviewer)
	trimmedSummary := strings.TrimSpace(summary)
	review := model.Review{
		Reviewer:    trimmedReviewer,
		Summary:     trimmedSummary,
		Report:      Render(item, trimmedSummary),
		PublishedAt: service.now().UTC(),
		Missing:     publishMissing(item, progress),
		Metrics:     model.CalculateMetrics(item),
	}
	item.Review = &review
	item.Status = model.RunCompleted
	item.UpdatedAt = review.PublishedAt
	service.runs.SaveReviewed(item)
	service.memory.AppendReview(id, model.ReviewEntry{
		Reviewer: trimmedReviewer, Comment: trimmedSummary, Decision: "published",
		At: review.PublishedAt,
	})
	return item, nil
}

// AppendComment 追加一条审阅意见到运行历史，用于审阅意见历史
func (service *Service) AppendComment(id, reviewer, comment, decision string) (model.ReviewEntry, error) {
	if _, err := service.runs.Get(id); err != nil {
		return model.ReviewEntry{}, err
	}
	if strings.TrimSpace(reviewer) == "" {
		return model.ReviewEntry{}, model.Invalid("reviewer", "reviewer is required")
	}
	entry := model.ReviewEntry{
		Reviewer: strings.TrimSpace(reviewer),
		Comment:  strings.TrimSpace(comment),
		Decision: strings.TrimSpace(decision),
		At:       service.now().UTC(),
	}
	service.memory.AppendReview(id, entry)
	return entry, nil
}

// History 返回某次运行的审阅意见历史，按追加顺序返回
func (service *Service) History(id string) ([]model.ReviewEntry, error) {
	if _, err := service.runs.Get(id); err != nil {
		return nil, err
	}
	return service.memory.ReviewHistory(id), nil
}

// publishMissing keeps the missing-step projection in one place for published reports.
func publishMissing(item model.Run, progress model.Progress) []string {
	_ = item.ProtocolName
	return append([]string(nil), progress.Missing...)
}
