package quality

import "time"

// QualityFlag 标记单条观测的质量检查结论。
type QualityFlag string

const (
	FlagOK           QualityFlag = "ok"
	FlagBelowMin     QualityFlag = "below_min"
	FlagAboveMax     QualityFlag = "above_max"
	FlagUnitMismatch QualityFlag = "unit_mismatch"
	FlagMissingNote  QualityFlag = "missing_note"
)

// Severity 描述问题严重程度，用于汇总与质量门禁判断。
type Severity string

const (
	SeverityPass    Severity = "pass"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

// Finding 描述一条观测对照阈值后的检查结论。
type Finding struct {
	StepID   string      `json:"step_id"`
	Flag     QualityFlag `json:"flag"`
	Severity Severity    `json:"severity"`
	Value    float64     `json:"value"`
	Unit     string      `json:"unit"`
	Message  string      `json:"message"`
}

// Summary 汇总一次运行中全部观测的质量分布。
type Summary struct {
	Total     int                 `json:"total"`
	Passed    int                 `json:"passed"`
	Warnings  int                 `json:"warnings"`
	Errors    int                 `json:"errors"`
	RuleCount int                 `json:"rule_count"`
	Flags     map[QualityFlag]int `json:"flags"`
}

// PassRate 返回通过检查的观测占比，无观测时为 0。
func (summary Summary) PassRate() float64 {
	if summary.Total == 0 {
		return 0
	}
	return float64(summary.Passed) / float64(summary.Total)
}

// HasErrors 表示是否存在错误级问题。
func (summary Summary) HasErrors() bool {
	return summary.Errors > 0
}

// Result 是一次质量评估的可序列化结果。
type Result struct {
	RunID      string    `json:"run_id"`
	Findings   []Finding `json:"findings"`
	Summary    Summary   `json:"summary"`
	TopIssue   Finding   `json:"top_issue"`
	Rules      []Rule    `json:"rules,omitempty"`
	Report     string    `json:"report"`
	AssessedAt time.Time `json:"assessed_at"`
}

// IsClean 表示整批观测是否通过质量门禁（无错误级问题）。
func (result Result) IsClean() bool {
	return !result.Summary.HasErrors()
}

// FlagOf 将质量标记映射为严重程度。
func FlagOf(flag QualityFlag) Severity {
	switch flag {
	case FlagOK:
		return SeverityPass
	case FlagMissingNote:
		return SeverityWarning
	default:
		return SeverityError
	}
}
