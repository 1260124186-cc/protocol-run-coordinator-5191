package model

func CloneProtocol(source Protocol) Protocol {
	result := source
	result.Steps = append([]Step(nil), source.Steps...)
	result.Rules = append([]Rule(nil), source.Rules...)
	return result
}

func CloneObservation(source Observation) Observation {
	return source
}

// CloneObservations copies observation state so callers can retain a stable assessment input.
func CloneObservations(source map[string]Observation) map[string]Observation {
	result := make(map[string]Observation, len(source))
	for key, observation := range source {
		result[key] = CloneObservation(observation)
	}
	return result
}

func CloneRun(source Run) Run {
	result := source
	result.Steps = append([]Step(nil), source.Steps...)
	result.Rules = append([]Rule(nil), source.Rules...)
	result.Observations = CloneObservations(source.Observations)
	result.Participants = append([]Participant(nil), source.Participants...)
	result.Phases = append([]PhaseEvent(nil), source.Phases...)
	result.Quality = append([]QualityThreshold(nil), source.Quality...)
	result.Anomalies = append([]Anomaly(nil), source.Anomalies...)
	if source.Review != nil {
		review := *source.Review
		review.Missing = append([]string(nil), source.Review.Missing...)
		result.Review = &review
	}
	return result
}

func StepByID(steps []Step, id string) (Step, bool) {
	for _, step := range steps {
		if step.ID == id {
			return step, true
		}
	}
	return Step{}, false
}

// RequiredStepIDs 返回必填步骤的标识，用于缺失项检查与报告指标
func RequiredStepIDs(steps []Step) []string {
	ids := make([]string, 0, len(steps))
	for _, step := range steps {
		if step.Required {
			ids = append(ids, step.ID)
		}
	}
	return ids
}
