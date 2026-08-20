package summary

import (
	"strings"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/store"
)

// Service 提供协议摘要与运行概览查询，聚合协议元信息与关联运行统计。
type Service struct {
	protocols *protocol.Service
	memory    *store.Memory
}

// NewService 构造摘要服务，依赖协议服务与存储以读取运行统计。
func NewService(protocols *protocol.Service, memory *store.Memory) *Service {
	return &Service{protocols: protocols, memory: memory}
}

// Protocol 返回指定协议的摘要，协议不存在时返回未找到错误。
func (service *Service) Protocol(id string) (ProtocolSummary, error) {
	definition, err := service.protocols.Get(id)
	if err != nil {
		return ProtocolSummary{}, err
	}
	runs := service.memory.RunsByProtocol(id)
	summary := ProtocolSummary{
		ID: definition.ID, Name: definition.Name, Objective: definition.Objective,
		Revision: definition.Revision, StepCount: len(definition.Steps),
		Required: len(model.RequiredStepIDs(definition.Steps)), StepNames: protocol.StepNames(definition),
		RunCount: len(runs), CreatedAt: definition.CreatedAt,
	}
	for _, run := range runs {
		switch run.Status {
		case model.RunActive, model.RunAwaitingReview:
			summary.ActiveRuns++
		case model.RunCompleted:
			summary.CompletedRuns++
		}
	}
	return summary, nil
}

// Runs 返回全部运行的精简概览，按启动时间升序。
func (service *Service) Runs() []RunOverview {
	runs := service.memory.Runs()
	overviews := make([]RunOverview, 0, len(runs))
	for _, run := range runs {
		overviews = append(overviews, RunOverview{
			ID: run.ID, Protocol: run.ProtocolName, Status: string(run.Status),
			StartedBy: run.StartedBy, StartedAt: run.StartedAt,
			Percent: model.CalculateProgress(run).Percentage(),
		})
	}
	return overviews
}

// Protocols 返回全部协议的摘要列表，按创建时间升序。
func (service *Service) Protocols() []ProtocolSummary {
	definitions := service.memory.Protocols()
	summaries := make([]ProtocolSummary, 0, len(definitions))
	for _, definition := range definitions {
		summary, err := service.Protocol(definition.ID)
		if err != nil {
			continue
		}
		summaries = append(summaries, summary)
	}
	return summaries
}

// Describe 把协议摘要渲染为单行可读描述，便于日志与列表展示。
func Describe(summary ProtocolSummary) string {
	return strings.Join([]string{
		summary.Name, "#" + itoa(summary.Revision),
		"steps=" + itoa(summary.StepCount), "required=" + itoa(summary.Required),
		"runs=" + itoa(summary.RunCount),
	}, " ")
}

// itoa 是 strconv.Itoa 的本地零依赖实现，避免为单次转换引入 strconv。
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	digits := make([]byte, 0, 8)
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	if negative {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}
