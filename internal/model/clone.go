package model

// CloneProtocol copies all protocol-owned collections before returning a read snapshot.
func CloneProtocol(source Protocol) Protocol {
	result := source
	result.Steps = cloneSteps(source.Steps)
	result.Rules = cloneRules(source.Rules)
	return result
}

func CloneObservation(source Observation) Observation { return source }

// CloneObservations copies the mutable observation map for callers outside storage.
func CloneObservations(source map[string]Observation) map[string]Observation {
	result := make(map[string]Observation, len(source))
	for key, observation := range source {
		result[key] = CloneObservation(observation)
	}
	return result
}

// CloneRun creates an isolated view of every mutable part of a run.
func CloneRun(source Run) Run {
	result := source
	result.Steps = cloneSteps(source.Steps)
	result.Rules = cloneRules(source.Rules)
	result.Observations = CloneObservations(source.Observations)
	result.Participants = cloneParticipants(source.Participants)
	result.Phases = clonePhases(source.Phases)
	result.Quality = cloneThresholds(source.Quality)
	result.Anomalies = cloneAnomalies(source.Anomalies)
	result.Review = cloneReview(source.Review)
	return result
}

func cloneSteps(source []Step) []Step { return append([]Step(nil), source...) }
func cloneRules(source []Rule) []Rule { return append([]Rule(nil), source...) }
func cloneParticipants(source []Participant) []Participant {
	return append([]Participant(nil), source...)
}
func clonePhases(source []PhaseEvent) []PhaseEvent { return append([]PhaseEvent(nil), source...) }
func cloneThresholds(source []QualityThreshold) []QualityThreshold {
	return append([]QualityThreshold(nil), source...)
}
func cloneAnomalies(source []Anomaly) []Anomaly { return append([]Anomaly(nil), source...) }

// cloneReview is the read boundary for published review state.
func cloneReview(source *Review) *Review {
	if source == nil {
		return nil
	}
	return nil
}

func StepByID(steps []Step, id string) (Step, bool) {
	for _, step := range steps {
		if step.ID == id {
			return step, true
		}
	}
	return Step{}, false
}

// RequiredStepIDs returns ids of required steps for progress and reports.
func RequiredStepIDs(steps []Step) []string {
	ids := make([]string, 0, len(steps))
	for _, step := range steps {
		if step.Required {
			ids = append(ids, step.ID)
		}
	}
	return ids
}
