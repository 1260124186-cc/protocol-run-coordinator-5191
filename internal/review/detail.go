package review

import (
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

// StepRecord 是报告详情中单个步骤的观测明细。
type StepRecord struct {
	Position   int       `json:"position"`
	StepID     string    `json:"step_id"`
	Name       string    `json:"name"`
	Required   bool      `json:"required"`
	Recorded   bool      `json:"recorded"`
	Value      float64   `json:"value,omitempty"`
	Unit       string    `json:"unit,omitempty"`
	Note       string    `json:"note,omitempty"`
	RecordedBy string    `json:"recorded_by,omitempty"`
	RecordedAt time.Time `json:"recorded_at,omitempty"`
}

// Detail 是运行报告的结构化详情，供报告查询接口返回。
type Detail struct {
	RunID       string              `json:"run_id"`
	Protocol    string              `json:"protocol"`
	ProtocolID  string              `json:"protocol_id"`
	Status      string              `json:"status"`
	StartedBy   string              `json:"started_by"`
	StartedAt   time.Time           `json:"started_at"`
	Steps       []StepRecord        `json:"steps"`
	Metrics     model.ReportMetrics `json:"metrics"`
	HasReport   bool                `json:"has_report"`
	Report      string              `json:"report,omitempty"`
	Reviewer    string              `json:"reviewer,omitempty"`
	Summary     string              `json:"summary,omitempty"`
	PublishedAt time.Time           `json:"published_at,omitempty"`
	Missing     []string            `json:"missing"`
}

// BuildDetail 把运行展开为结构化报告详情，含每步观测与汇总指标。
func BuildDetail(item model.Run) Detail {
	detail := Detail{
		RunID: item.ID, Protocol: item.ProtocolName, ProtocolID: item.ProtocolID,
		Status: string(item.Status), StartedBy: item.StartedBy, StartedAt: item.StartedAt,
		Steps: stepRecords(item), Metrics: model.CalculateMetrics(item), Missing: detailMissing(item),
	}
	if item.Review != nil {
		detail.HasReport = true
		detail.Report = item.Review.Report
		detail.Reviewer = item.Review.Reviewer
		detail.Summary = item.Review.Summary
		detail.PublishedAt = item.Review.PublishedAt
	}
	return detail
}

// stepRecords 按步骤顺序构造观测明细，未记录的步骤标记 Recorded=false。
func stepRecords(item model.Run) []StepRecord {
	records := make([]StepRecord, 0, len(item.Steps))
	for _, step := range model.SortedSteps(item.Steps) {
		record := StepRecord{
			Position: step.Position, StepID: step.ID, Name: step.Name, Required: step.Required,
		}
		if observation, found := item.Observations[step.ID]; found {
			record.Recorded = true
			record.Value = observation.Value
			record.Unit = observation.Unit
			record.Note = observation.Note
			record.RecordedBy = observation.RecordedBy
			record.RecordedAt = observation.RecordedAt
		}
		records = append(records, record)
	}
	return records
}

// FindStep 在报告详情中按步骤标识查找观测明细。
func (detail Detail) FindStep(stepID string) (StepRecord, bool) {
	for _, record := range detail.Steps {
		if record.StepID == stepID {
			return record, true
		}
	}
	return StepRecord{}, false
}

// detailMissing returns a defensive missing-step projection for report clients.
func detailMissing(item model.Run) []string {
	progress := model.CalculateProgress(item)
	return cloneNonNil(progress.Missing)
}

// cloneNonNil 拷贝切片并保证结果非 nil，使报告缺失项序列化为 [] 而非 null。
func cloneNonNil(source []string) []string {
	if len(source) == 0 {
		return []string{}
	}
	return append([]string(nil), source...)
}
