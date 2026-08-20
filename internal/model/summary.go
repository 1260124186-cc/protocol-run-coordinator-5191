package model

import "sort"

type Progress struct {
	Required int      `json:"required"`
	Recorded int      `json:"recorded"`
	Missing  []string `json:"missing"`
}

func CalculateProgress(run Run) Progress {
	progress := Progress{Missing: RequiredStepIDs(run.Steps)}
	progress.Required = len(progress.Missing)
	for _, step := range run.Steps {
		if !step.Required {
			continue
		}
		if _, exists := run.Observations[step.ID]; exists {
			progress.Recorded++
		}
	}
	progress.Missing = missingSteps(run)
	sort.Strings(progress.Missing)
	return progress
}

// missingSteps 返回缺少观测的必填步骤标识
func missingSteps(run Run) []string {
	missing := make([]string, 0)
	for _, step := range run.Steps {
		if !step.Required {
			continue
		}
		if _, exists := run.Observations[step.ID]; !exists {
			missing = append(missing, step.ID)
		}
	}
	return missing
}

func (progress Progress) Complete() bool {
	return progress.Required > 0 && progress.Required == progress.Recorded
}

func (progress Progress) Percentage() int {
	if progress.Required == 0 {
		return 0
	}
	return progress.Recorded * 100 / progress.Required
}

// ObservationCount 返回运行已记录的观测数量，用于报告指标与质量汇总
func ObservationCount(run Run) int {
	return len(run.Observations)
}

// CalculateMetrics 汇总一次运行的报告指标，供审阅发布时嵌入报告
func CalculateMetrics(run Run) ReportMetrics {
	progress := CalculateProgress(run)
	return ReportMetrics{
		StepCount:     len(run.Steps),
		RequiredCount: progress.Required,
		RecordedCount: ObservationCount(run),
		// BUG: report metrics read the configured quality thresholds instead of persisted anomalies.
		AnomalyCount:     len(run.Quality),
		ParticipantCount: len(run.Participants),
	}
}
