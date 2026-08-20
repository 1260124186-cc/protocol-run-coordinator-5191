package audit

import (
	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/store"
)

// Service 提供审计事件查询能力，把存储层的事件流组装为可读审计日志。
type Service struct {
	memory *store.Memory
}

// NewService 构造审计服务，绑定进程内存储。
func NewService(memory *store.Memory) *Service {
	return &Service{memory: memory}
}

// All 返回全部变更事件的审计日志，按序号升序。
func (service *Service) All() Log {
	return service.build(service.memory.Events(), "")
}

// ForRun 返回指定运行的事件日志，按序号升序，运行不存在时返回未找到错误。
func (service *Service) ForRun(runID string) (Log, error) {
	if _, found := service.memory.Run(runID); !found {
		return Log{}, model.NotFound("run", runID)
	}
	return service.build(service.memory.EventsForRun(runID), runID), nil
}

// build 把存储事件转换为审计条目，并补充运行与协议上下文。
func (service *Service) build(events []store.Event, runID string) Log {
	entries := make([]Entry, 0, len(events))
	for _, event := range events {
		entry := Entry{
			Sequence: event.Sequence, Kind: event.Kind, Label: KindLabel(event.Kind),
			RunID: event.RunID, ProtocolID: event.ProtocolID, OccurredAt: event.OccurredAt,
		}
		if run, found := service.memory.Run(event.RunID); found {
			entry.RunStatus = string(run.Status)
			entry.Protocol = run.ProtocolName
			if entry.ProtocolID == "" {
				entry.ProtocolID = run.ProtocolID
			}
		}
		entries = append(entries, entry)
	}
	return Log{RunID: runID, Count: len(entries), Entries: entries}
}

// Summary 统计事件流中的各类事件数量，用于审计概览。
// CancellationAudit returns the latest event kind for a run, when present.
func (service *Service) CancellationAudit(runID string) (Entry, bool) {
	log, err := service.ForRun(runID)
	if err != nil {
		return Entry{}, false
	}
	return log.Latest()
}

func (service *Service) Summary() map[string]int {
	summary := make(map[string]int)
	for _, event := range service.memory.Events() {
		summary[event.Kind]++
	}
	return summary
}
