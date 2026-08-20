package model

import (
	"strings"
	"time"
)

type Protocol struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Objective string    `json:"objective"`
	Steps     []Step    `json:"steps"`
	Template  Template  `json:"template"`
	Rules     []Rule    `json:"rules"`
	CreatedAt time.Time `json:"created_at"`
	Revision  int       `json:"revision"`
}

type Step struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Instruction string `json:"instruction"`
	Required    bool   `json:"required"`
	Position    int    `json:"position"`
}

// Template 描述协议的复用模板，供协调员基于模板登记协议
type Template struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Goal    string   `json:"goal"`
	StepIDs []string `json:"step_ids"`
}

// Rule 描述单条步骤校验规则，运行期用于校验观测是否合规
type Rule struct {
	ID       string  `json:"id"`
	StepID   string  `json:"step_id"`
	MinValue float64 `json:"min_value,omitempty"`
	MaxValue float64 `json:"max_value,omitempty"`
	Unit     string  `json:"unit,omitempty"`
	Reason   string  `json:"reason"`
}

type RunStatus string

const (
	RunPrepared       RunStatus = "prepared"
	RunActive         RunStatus = "active"
	RunAwaitingReview RunStatus = "awaiting_review"
	RunCompleted      RunStatus = "completed"
	RunCancelled      RunStatus = "cancelled"
)

type Run struct {
	ID           string                 `json:"id"`
	ProtocolID   string                 `json:"protocol_id"`
	ProtocolName string                 `json:"protocol_name"`
	Steps        []Step                 `json:"steps"`
	Rules        []Rule                 `json:"rules"`
	Status       RunStatus              `json:"status"`
	StartedBy    string                 `json:"started_by"`
	StartedAt    time.Time              `json:"started_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Observations map[string]Observation `json:"observations"`
	Participants []Participant          `json:"participants"`
	Phases       []PhaseEvent           `json:"phases"`
	Quality      []QualityThreshold     `json:"quality"`
	Anomalies    []Anomaly              `json:"anomalies,omitempty"`
	Review       *Review                `json:"review,omitempty"`
}

// Participant 记录一次运行的参与者和角色
type Participant struct {
	Actor    string    `json:"actor"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// PhaseEvent 记录运行进入某个阶段的事件，用于运行参与者与阶段事件追踪
type PhaseEvent struct {
	Phase string    `json:"phase"`
	Actor string    `json:"actor"`
	At    time.Time `json:"at"`
	Note  string    `json:"note"`
}

// QualityThreshold 描述某个步骤观测值的有效区间，超出则标记异常
type QualityThreshold struct {
	StepID   string  `json:"step_id"`
	MinValue float64 `json:"min_value"`
	MaxValue float64 `json:"max_value"`
}

// Anomaly 描述一次观测违反质量阈值的标记
type Anomaly struct {
	StepID   string    `json:"step_id"`
	Value    float64   `json:"value"`
	Reason   string    `json:"reason"`
	MarkedAt time.Time `json:"marked_at"`
}

type Observation struct {
	StepID     string    `json:"step_id"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	Note       string    `json:"note"`
	RecordedBy string    `json:"recorded_by"`
	RecordedAt time.Time `json:"recorded_at"`
}

type Review struct {
	Reviewer    string        `json:"reviewer"`
	Summary     string        `json:"summary"`
	Report      string        `json:"report"`
	PublishedAt time.Time     `json:"published_at"`
	Missing     []string      `json:"missing"`
	Metrics     ReportMetrics `json:"metrics"`
}

// ReviewEntry 记录审阅意见历史，支持多次追加而非覆盖
type ReviewEntry struct {
	Reviewer string    `json:"reviewer"`
	Comment  string    `json:"comment"`
	Decision string    `json:"decision"`
	At       time.Time `json:"at"`
}

// ReportMetrics 汇总发布报告的关键指标
type ReportMetrics struct {
	StepCount        int `json:"step_count"`
	RequiredCount    int `json:"required_count"`
	RecordedCount    int `json:"recorded_count"`
	AnomalyCount     int `json:"anomaly_count"`
	ParticipantCount int `json:"participant_count"`
}

// RunQuery 描述运行列表的过滤条件，供运行查询过滤使用
type RunQuery struct {
	ProtocolID  string    `json:"protocol_id,omitempty"`
	Status      RunStatus `json:"status,omitempty"`
	Participant string    `json:"participant,omitempty"`
	Since       time.Time `json:"since,omitempty"`
	Until       time.Time `json:"until,omitempty"`
}

// Normalized returns a copy of the query with textual filter values trimmed.
func (query RunQuery) Normalized() RunQuery {
	query.ProtocolID = strings.TrimSpace(query.ProtocolID)
	query.Status = RunStatus(strings.TrimSpace(string(query.Status)))
	query.Participant = strings.TrimSpace(query.Participant)
	return query
}

// HasFilters reports whether any of the supported list filters was supplied.
func (query RunQuery) HasFilters() bool {
	return query.ProtocolID != "" || query.Status != "" || query.Participant != "" || !query.Since.IsZero() || !query.Until.IsZero()
}
