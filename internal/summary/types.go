package summary

import "time"

// ProtocolSummary 汇总单个协议的元信息与关联运行统计。
type ProtocolSummary struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Objective     string    `json:"objective"`
	Revision      int       `json:"revision"`
	StepCount     int       `json:"step_count"`
	Required      int       `json:"required_count"`
	StepNames     []string  `json:"step_names"`
	RunCount      int       `json:"run_count"`
	ActiveRuns    int       `json:"active_runs"`
	CompletedRuns int       `json:"completed_runs"`
	CreatedAt     time.Time `json:"created_at"`
}

// RunOverview 是运行列表中单条运行的精简视图。
type RunOverview struct {
	ID        string    `json:"id"`
	Protocol  string    `json:"protocol"`
	Status    string    `json:"status"`
	StartedBy string    `json:"started_by"`
	StartedAt time.Time `json:"started_at"`
	Percent   int       `json:"percent"`
}
