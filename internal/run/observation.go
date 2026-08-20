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
	observation = normalizeObservation(observation)
	if err := model.ValidateObservation(observation); err != nil {
		return model.Run{}, model.Progress{}, quality.Result{}, err
	}
	if _, found := model.StepByID(run.Steps, observation.StepID); !found {
		return model.Run{}, model.Progress{}, quality.Result{}, model.Invalid("step_id", "step does not belong to this run")
	}
	observation.RecordedAt = service.now().UTC()
	run.Observations[observation.StepID] = observation
	result := service.assessor.Assess(run.ID, run.Observations)
	run.Anomalies = quality.FindingsToAnomalies(result.Findings, service.now)
	progress := model.CalculateProgress(run)
	if progress.Complete() {
		run.Status = model.RunAwaitingReview
	}
	run.UpdatedAt = service.now().UTC()
	service.store.SaveRun(run, "observation_recorded")
	return run, progress, result, nil
}

// normalizeObservation 统一清洗单条和批量入口的文本字段，避免两条工作流语义漂移。
func normalizeObservation(observation model.Observation) model.Observation {
	observation.StepID = strings.TrimSpace(observation.StepID)
	observation.Unit = strings.TrimSpace(observation.Unit)
	observation.RecordedBy = strings.TrimSpace(observation.RecordedBy)
	return observation
}

func ProgressFor(run model.Run) model.Progress {
	return model.CalculateProgress(run)
}
