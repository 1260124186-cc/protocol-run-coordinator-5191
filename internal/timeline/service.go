package timeline

import (
	"fmt"
	"sort"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/store"
)

// Service 构建一次运行的可读时间线，合并状态变更事件与观测详情。
type Service struct {
	memory *store.Memory
	now    func() time.Time
}

// NewService 构造时间线服务，绑定进程内存储。
func NewService(memory *store.Memory) *Service {
	return &Service{memory: memory, now: time.Now}
}

// Build 返回指定运行的时间线；运行不存在时返回未找到错误。
func (service *Service) Build(runID string) (Timeline, error) {
	run, found := service.memory.Run(runID)
	if !found {
		return Timeline{}, model.NotFound("run", runID)
	}
	nodes := service.collect(run)
	return Timeline{
		RunID: run.ID, Protocol: run.ProtocolName, Status: string(run.Status),
		StartedBy: run.StartedBy, Duration: durationLabel(run, service.now()),
		NodeCount: len(nodes), Nodes: nodes,
	}, nil
}

// collect 汇总启动、观测、取消与审阅事件，按发生时间升序返回节点序列。
func (service *Service) collect(run model.Run) []Node {
	nodes := make([]Node, 0, len(run.Observations)+2)
	nodes = append(nodes, Node{
		At: run.StartedAt, Phase: phaseLabel("run_started"), Actor: run.StartedBy,
		Detail: fmt.Sprintf("%s 启动运行 %s", run.StartedBy, run.ProtocolName),
	})
	for _, observation := range run.Observations {
		nodes = append(nodes, Node{
			At: observation.RecordedAt, Phase: phaseLabel("observation_recorded"), Step: observation.StepID,
			Actor: observation.RecordedBy, Value: observation.Value, Unit: observation.Unit,
			Detail: fmt.Sprintf("步骤 %s 记录观测 %.4f %s", observation.StepID, observation.Value, observation.Unit),
		})
	}
	if run.Status == model.RunCancelled {
		nodes = append(nodes, Node{At: run.UpdatedAt, Phase: phaseLabel("run_cancelled"), Detail: "运行被取消"})
	}
	if run.Review != nil {
		nodes = append(nodes, Node{
			At: run.Review.PublishedAt, Phase: phaseLabel("review_published"), Actor: run.Review.Reviewer,
			Detail: fmt.Sprintf("%s 发布审阅报告", run.Review.Reviewer),
		})
	}
	sort.SliceStable(nodes, func(left, right int) bool { return nodes[left].At.Before(nodes[right].At) })
	return nodes
}

// durationLabel 计算运行从启动到当前（或结束）的耗时描述。
func durationLabel(run model.Run, now time.Time) string {
	end := now
	if run.Status == model.RunCompleted || run.Status == model.RunCancelled {
		end = run.UpdatedAt
	}
	elapsed := end.Sub(run.StartedAt)
	if elapsed < 0 {
		elapsed = 0
	}
	return fmt.Sprintf("%.0f 秒", elapsed.Seconds())
}
