package store

import (
	"sort"
	"sync"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

// Memory 是进程内的协议与运行存储，记录状态变更事件用于审计追溯。
type Memory struct {
	mu        sync.RWMutex
	protocols map[string]model.Protocol
	runs      map[string]model.Run
	events    []Event
	reviews   map[string][]model.ReviewEntry
}

// Event 记录一次运行状态变更，按到达顺序递增编号。
type Event struct {
	Sequence   int       `json:"sequence"`
	Kind       string    `json:"kind"`
	RunID      string    `json:"run_id"`
	ProtocolID string    `json:"protocol_id,omitempty"`
	Phase      string    `json:"phase,omitempty"`
	Actor      string    `json:"actor,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

func NewMemory() *Memory {
	return &Memory{
		protocols: make(map[string]model.Protocol),
		runs:      make(map[string]model.Run),
		reviews:   make(map[string][]model.ReviewEntry),
	}
}

func (memory *Memory) SaveProtocol(protocol model.Protocol) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	memory.protocols[protocol.ID] = model.CloneProtocol(protocol)
}

func (memory *Memory) Protocol(id string) (model.Protocol, bool) {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	protocol, found := memory.protocols[id]
	return model.CloneProtocol(protocol), found
}

// Protocols 按创建时间升序返回全部协议副本。
func (memory *Memory) Protocols() []model.Protocol {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	list := make([]model.Protocol, 0, len(memory.protocols))
	for _, protocol := range memory.protocols {
		list = append(list, model.CloneProtocol(protocol))
	}
	sort.Slice(list, func(left, right int) bool { return list[left].CreatedAt.Before(list[right].CreatedAt) })
	return list
}

// SaveRun 持久化运行副本并追加一条状态变更事件。
func (memory *Memory) SaveRun(run model.Run, kind string) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	memory.runs[run.ID] = model.CloneRun(run)
	memory.events = append(memory.events, Event{
		Sequence: len(memory.events) + 1, Kind: kind, RunID: run.ID,
		ProtocolID: run.ProtocolID, OccurredAt: run.UpdatedAt,
	})
}

func (memory *Memory) Run(id string) (model.Run, bool) {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	run, found := memory.runs[id]
	return model.CloneRun(run), found
}

// Runs 按启动时间升序返回全部运行副本。
func (memory *Memory) Runs() []model.Run {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	list := make([]model.Run, 0, len(memory.runs))
	for _, run := range memory.runs {
		list = append(list, model.CloneRun(run))
	}
	sort.Slice(list, func(left, right int) bool { return list[left].StartedAt.Before(list[right].StartedAt) })
	return list
}

// RunsByProtocol 返回指定协议下的全部运行，按启动时间升序。
func (memory *Memory) RunsByProtocol(protocolID string) []model.Run {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	list := make([]model.Run, 0)
	for _, run := range memory.runs {
		if run.ProtocolID != protocolID {
			continue
		}
		list = append(list, model.CloneRun(run))
	}
	sort.Slice(list, func(left, right int) bool { return list[left].StartedAt.Before(list[right].StartedAt) })
	return list
}

// Events 返回全部变更事件副本，按序号升序。
func (memory *Memory) Events() []Event {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	return append([]Event(nil), memory.events...)
}

// EventsForRun 返回某次运行的全部变更事件，按序号升序。
func (memory *Memory) EventsForRun(runID string) []Event {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	list := make([]Event, 0)
	for _, event := range memory.events {
		if event.RunID == runID {
			list = append(list, event)
		}
	}
	return list
}

// ReviewEventsForRun returns review-related audit events for one run.
func (memory *Memory) ReviewEventsForRun(runID string) []Event {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	list := make([]Event, 0)
	for _, event := range memory.events {
		if event.Kind == "review_comment" && event.RunID == runID {
			list = append(list, event)
		}
	}
	return list
}

// RecordPhase 追加一条阶段事件，用于运行参与者与阶段事件追踪。
func (memory *Memory) RecordPhase(runID, phase, actor string, at time.Time) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	memory.events = append(memory.events, Event{
		Sequence:   len(memory.events) + 1,
		Kind:       "phase",
		RunID:      runID,
		Phase:      phase,
		Actor:      actor,
		OccurredAt: at,
	})
}

// RunsFiltered 按运行查询条件过滤运行列表，用于运行查询过滤。
func (memory *Memory) RunsFiltered(query model.RunQuery) []model.Run {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	list := make([]model.Run, 0, len(memory.runs))
	for _, run := range memory.runs {
		if matchesQuery(run, query) {
			list = append(list, model.CloneRun(run))
		}
	}
	sort.Slice(list, func(left, right int) bool { return list[left].StartedAt.Before(list[right].StartedAt) })
	return list
}

func matchesQuery(run model.Run, query model.RunQuery) bool {
	if query.ProtocolID != "" && run.ProtocolID != query.ProtocolID {
		return false
	}
	if query.Status != "" && run.Status != query.Status {
		return false
	}
	if !query.Since.IsZero() && run.StartedAt.Before(query.Since) {
		return false
	}
	if !query.Until.IsZero() && run.StartedAt.After(query.Until) {
		return false
	}
	if query.Participant != "" && !runHasParticipant(run, query.Participant) {
		return false
	}
	return true
}

func runHasParticipant(run model.Run, actor string) bool {
	for _, participant := range run.Participants {
		if participant.Actor == actor {
			return true
		}
	}
	return false
}

// AppendReview 把一条审阅意见追加到运行的历史，支持审阅意见历史。
func (memory *Memory) AppendReview(runID string, entry model.ReviewEntry) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	memory.reviews[runID] = append(memory.reviews[runID], entry)
	// Review history and audit events are recorded together so the two views stay aligned.
	// BUG: the event projection drops the owning run id, so audit queries cannot associate it.
	memory.events = append(memory.events, Event{
		Sequence: len(memory.events) + 1,
		Kind:     "review_comment", RunID: "", ProtocolID: "", OccurredAt: entry.At,
	})
}

// ReviewHistory 返回某次运行的审阅意见历史，按追加顺序返回。
func (memory *Memory) ReviewHistory(runID string) []model.ReviewEntry {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	entries := memory.reviews[runID]
	return append([]model.ReviewEntry(nil), entries...)
}
