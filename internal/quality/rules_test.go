package quality

import (
	"testing"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

func TestAssessorKeepsAllRules(t *testing.T) {
	assessor := NewAssessor([]Rule{
		{StepID: "first", MinValue: 0, MaxValue: 10},
		{StepID: "second", MinValue: 0, MaxValue: 10},
	}, func() time.Time { return time.Unix(0, 0) })
	if got := len(assessor.Rules()); got != 2 {
		t.Fatalf("rule count = %d", got)
	}
	result := assessor.Assess("run-1", map[string]model.Observation{
		"first":  {StepID: "first", Value: 1},
		"second": {StepID: "second", Value: 99},
	})
	if result.Summary.RuleCount != 2 {
		t.Fatalf("summary rule count = %d", result.Summary.RuleCount)
	}
	if len(result.Findings) != 2 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	if result.Findings[1].StepID != "second" || result.Findings[1].Severity != SeverityError {
		t.Fatalf("second finding = %+v", result.Findings[1])
	}
}
