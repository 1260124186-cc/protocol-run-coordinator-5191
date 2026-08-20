package model

import "testing"

func TestCalculateProgressReportsOnlyRequiredMissing(t *testing.T) {
	run := Run{Steps: []Step{{ID: "required", Required: true}, {ID: "optional", Required: false}}, Observations: map[string]Observation{"required": {StepID: "required"}}}
	progress := CalculateProgress(run)
	if len(progress.Missing) != 0 {
		t.Fatalf("missing=%#v", progress.Missing)
	}
}
