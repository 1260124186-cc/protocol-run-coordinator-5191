package audit

import "time"

// KindLabel 把事件种类映射为审计可读的中文描述，未识别时回退为原值。
func KindLabel(kind string) string {
	labels := map[string]string{
		"run_started":          "启动运行",
		"observation_recorded": "记录观测",
		"run_cancelled":        "取消运行",
		"review_published":     "发布报告",
		"review_comment":       "追加意见",
	}
	if label, ok := labels[kind]; ok {
		return label
	}
	return kind
}

// Entry 是审计视角下的一条可读事件，附带运行与协议上下文。
type Entry struct {
	Sequence   int       `json:"sequence"`
	Kind       string    `json:"kind"`
	Label      string    `json:"label"`
	RunID      string    `json:"run_id"`
	ProtocolID string    `json:"protocol_id,omitempty"`
	RunStatus  string    `json:"run_status,omitempty"`
	Protocol   string    `json:"protocol,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

// Log 是一次审计查询的结果，按时间升序返回事件流。
type Log struct {
	RunID   string  `json:"run_id,omitempty"`
	Count   int     `json:"count"`
	Entries []Entry `json:"entries"`
}

// Latest 返回日志中最新的一条事件，空日志时返回零值与 false。
func (log Log) Latest() (Entry, bool) {
	if len(log.Entries) == 0 {
		return Entry{}, false
	}
	return log.Entries[len(log.Entries)-1], true
}
