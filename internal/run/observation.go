package run

import (
	"strings"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/quality"
)

func (service *Service) Record(id string, observation model.Observation) (model.Run, model.Progress, quality.Result, error) {
	run, err := service.Get(id)
	if err != nil {
		return model.Run{}, model.Progress{}, quality.Result{}, err
	}
	if run.Status != model.RunActive {
		return model.Run{}, model.Progress{}, quality.Result{}, model.Transition("observations require an active run")
	}
	observation.StepID = strings.TrimSpace(observation.StepID)
	observation.Unit = strings.TrimSpace(observation.Unit)
	observation.RecordedBy = strings.TrimSpace(observation.RecordedBy)
	if err := model.ValidateObservation(observation); err != nil {
		return model.Run{}, model.Progress{}, quality.Result{}, err
	}
	if _, found := model.StepByID(run.Steps, observation.StepID); !found {
		return model.Run{}, model.Progress{}, quality.Result{}, model.Invalid("step_id", "step does not belong to this run")
	}
	observation.RecordedAt = service.now().UTC()
	run.Observations[observation.StepID] = observation
	result := service.assess(run)
	run.Anomalies = quality.FindingsToAnomalies(result.Findings, service.now)
	progress := model.CalculateProgress(run)
	if progress.Complete() {
		run.Status = model.RunAwaitingReview
	}
	run.UpdatedAt = service.now().UTC()
	service.store.SaveRun(run, "observation_recorded")
	return run, progress, result, nil
}

// assess 统一质量评估入口，确保结果摘要与服务加载的规则集一致。
func (service *Service) assess(run model.Run) quality.Result {
	result := service.assessor.Assess(run.ID, run.Observations)
	result.Summary.RuleCount = service.ruleCount
	return result
}

func ProgressFor(run model.Run) model.Progress {
	return model.CalculateProgress(run)
}
