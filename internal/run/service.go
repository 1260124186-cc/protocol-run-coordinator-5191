package run

import (
	"strings"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/quality"
	"example.com/protocol-run-coordinator/internal/store"
)

type Service struct {
	store     *store.Memory
	protocols *protocol.Service
	ids       *store.IDs
	assessor  *quality.Assessor
	ruleCount int
	now       func() time.Time
}

func NewService(memory *store.Memory, protocols *protocol.Service, ids *store.IDs) *Service {
	assessor := quality.NewAssessor(quality.DefaultRules(), time.Now)
	return &Service{store: memory, protocols: protocols, ids: ids, assessor: assessor, ruleCount: len(assessor.Rules()), now: time.Now}
}

// QualityRuleCount 返回运行服务当前加载的质量规则数量。
func (service *Service) QualityRuleCount() int {
	return service.ruleCount
}

func (service *Service) Start(protocolID, coordinator string) (model.Run, error) {
	definition, err := service.protocols.Get(protocolID)
	if err != nil {
		return model.Run{}, err
	}
	if strings.TrimSpace(coordinator) == "" {
		return model.Run{}, model.Invalid("started_by", "coordinator is required")
	}
	now := service.now().UTC()
	run := model.Run{
		ID: service.ids.NextRun(), ProtocolID: definition.ID, ProtocolName: definition.Name,
		Steps: append([]model.Step(nil), definition.Steps...), Status: model.RunActive,
		StartedBy: strings.TrimSpace(coordinator), StartedAt: now, UpdatedAt: now,
		Observations: make(map[string]model.Observation),
	}
	service.store.SaveRun(run, "run_started")
	return run, nil
}

func (service *Service) Get(id string) (model.Run, error) {
	run, found := service.store.Run(id)
	if !found {
		return model.Run{}, model.NotFound("run", id)
	}
	return run, nil
}

func (service *Service) Cancel(id string) (model.Run, error) {
	run, err := service.Get(id)
	if err != nil {
		return model.Run{}, err
	}
	if run.Status == model.RunCompleted || run.Status == model.RunCancelled {
		return model.Run{}, model.Transition("completed or cancelled runs cannot be cancelled again")
	}
	run.Status = model.RunCancelled
	run.UpdatedAt = service.now().UTC()
	service.store.SaveRun(run, "run_cancelled")
	return run, nil
}

func (service *Service) SaveReviewed(run model.Run) {
	service.store.SaveRun(run, "review_published")
}

// AddParticipant 把一名参与者加入运行，并追加阶段事件，用于运行参与者和阶段事件追踪
func (service *Service) AddParticipant(id, actor, role string) (model.Run, error) {
	run, err := service.Get(id)
	if err != nil {
		return model.Run{}, err
	}
	if run.Status == model.RunCompleted || run.Status == model.RunCancelled {
		return model.Run{}, model.Transition("terminal runs cannot accept participants")
	}
	for _, participant := range run.Participants {
		if participant.Actor == actor {
			return model.Run{}, model.Conflict("participant already joined: " + actor)
		}
	}
	joined := service.now().UTC()
	run.Participants = append(run.Participants, model.Participant{Actor: actor, Role: role, JoinedAt: joined})
	run.Phases = append(run.Phases, model.PhaseEvent{Phase: "join", Actor: actor, At: joined, Note: role})
	run.UpdatedAt = joined
	service.store.SaveRun(run, "participant_joined")
	service.store.RecordPhase(run.ID, "join", actor, joined)
	return run, nil
}

// RecordBatch 一次性导入多条观测，重复步骤视为冲突，用于观测批量导入
func (service *Service) RecordBatch(id string, observations []model.Observation) (model.Run, model.Progress, error) {
	run, err := service.Get(id)
	if err != nil {
		return model.Run{}, model.Progress{}, err
	}
	if run.Status != model.RunActive {
		return model.Run{}, model.Progress{}, model.Transition("observations require an active run")
	}
	seen := make(map[string]bool, len(observations))
	for _, observation := range observations {
		observation.StepID = strings.TrimSpace(observation.StepID)
		observation.Unit = strings.TrimSpace(observation.Unit)
		observation.RecordedBy = strings.TrimSpace(observation.RecordedBy)
		if err := model.ValidateObservation(observation); err != nil {
			return model.Run{}, model.Progress{}, err
		}
		if seen[observation.StepID] {
			return model.Run{}, model.Progress{}, model.Conflict("duplicate step in batch: " + observation.StepID)
		}
		if _, found := model.StepByID(run.Steps, observation.StepID); !found {
			return model.Run{}, model.Progress{}, model.Invalid("step_id", "step does not belong to this run")
		}
		observation.RecordedAt = service.now().UTC()
		run.Observations[observation.StepID] = observation
		seen[observation.StepID] = true
	}
	run.Anomalies = quality.FindingsToAnomalies(service.assessor.Assess(run.ID, run.Observations).Findings, service.now)
	progress := ProgressFor(run)
	if progress.Complete() {
		run.Status = model.RunAwaitingReview
	}
	run.UpdatedAt = service.now().UTC()
	service.store.SaveRun(run, "observations_imported")
	return run, progress, nil
}

// Progress 返回运行的完成度，复用 ProgressFor 的纯函数实现
func (service *Service) Progress(id string) (model.Progress, error) {
	run, err := service.Get(id)
	if err != nil {
		return model.Progress{}, err
	}
	return ProgressFor(run), nil
}

// List 按查询条件过滤运行，用于运行查询过滤
func (service *Service) List(query model.RunQuery) []model.Run {
	return service.store.RunsFiltered(query)
}
