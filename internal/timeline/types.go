package timeline

import "time"

// Node 表示运行时间线上的一个事件节点，按发生时间升序排列。
type Node struct {
	At     time.Time `json:"at"`
	Phase  string    `json:"phase"`
	Step   string    `json:"step,omitempty"`
	Actor  string    `json:"actor,omitempty"`
	Value  float64   `json:"value,omitempty"`
	Unit   string    `json:"unit,omitempty"`
	Detail string    `json:"detail"`
}

// Timeline 是一次运行的事件序列视图，附带状态摘要。
type Timeline struct {
	RunID     string `json:"run_id"`
	Protocol  string `json:"protocol"`
	Status    string `json:"status"`
	StartedBy string `json:"started_by"`
	Duration  string `json:"duration"`
	NodeCount int    `json:"node_count"`
	Nodes     []Node `json:"nodes"`
}

// phaseLabel 把事件种类映射为时间线上的阶段标签，未知种类以“阶段：”前缀呈现以便区分。
func phaseLabel(kind string) string {
	switch kind {
	case "run_started":
		return "启动"
	case "observation_recorded":
		return "观测"
	case "run_cancelled":
		return "取消"
	case "review_published":
		return "审阅"
	default:
		return "阶段：" + kind
	}
}
