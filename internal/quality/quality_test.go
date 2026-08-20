package quality

import (
	"testing"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

func TestAssessPassesInRange(t *testing.T) {
	assessor := NewAssessor(DefaultRules(), nil)
	result := assessor.Assess("run-1", map[string]model.Observation{
		"prepare": {StepID: "prepare", Value: 1, Unit: "au", RecordedBy: "成员"},
		"measure": {StepID: "measure", Value: 2, Unit: "au", Note: "正常", RecordedBy: "成员"},
	})
	if !result.IsClean() {
		t.Fatalf("expected clean result, got %s", result.Report)
	}
	if result.Summary.Passed != 2 {
		t.Fatalf("passed = %d", result.Summary.Passed)
	}
}

func TestAssessFlagsOutOfRange(t *testing.T) {
	assessor := NewAssessor(DefaultRules(), nil)
	result := assessor.Assess("run-2", map[string]model.Observation{
		"measure": {StepID: "measure", Value: 99, Unit: "au", Note: "异常", RecordedBy: "成员"},
	})
	if result.IsClean() {
		t.Fatal("expected dirty result for out-of-range value")
	}
	if result.Summary.Errors != 1 {
		t.Fatalf("errors = %d", result.Summary.Errors)
	}
	if result.TopIssue.Flag != FlagAboveMax {
		t.Fatalf("top issue flag = %s", result.TopIssue.Flag)
	}
}

func TestAssessWarnsOnMissingNote(t *testing.T) {
	assessor := NewAssessor(DefaultRules(), nil)
	result := assessor.Assess("run-3", map[string]model.Observation{
		"measure": {StepID: "measure", Value: 2, Unit: "au", RecordedBy: "成员"},
	})
	if result.Summary.Warnings != 1 {
		t.Fatalf("expected one warning for missing note, got %+v", result.Summary)
	}
	if !result.IsClean() {
		t.Fatal("warning must not block the run")
	}
}

func TestFindingsToAnomaliesKeepsErrorsOnly(t *testing.T) {
	findings := []Finding{
		{StepID: "prepare", Severity: SeverityPass, Value: 1, Message: "ok"},
		{StepID: "measure", Severity: SeverityError, Value: 99, Message: "超限"},
		{StepID: "note", Severity: SeverityWarning, Value: 1, Message: "缺备注"},
	}
	anomalies := FindingsToAnomalies(findings, func() time.Time { return time.Time{} })
	if len(anomalies) != 1 || anomalies[0].StepID != "measure" {
		t.Fatalf("anomalies = %+v", anomalies)
	}
}

func TestRulesFromRunFallsBackToDefaults(t *testing.T) {
	run := model.Run{Steps: []model.Step{
		{ID: "prepare", Name: "准备", Required: true, Position: 1},
		{ID: "measure", Name: "测量", Required: true, Position: 2},
	}}
	rules := RulesFromRun(run)
	if len(rules) == 0 {
		t.Fatal("expected default rules to apply")
	}
	assessor := NewAssessor(rules, nil)
	if !assessor.HasRule("prepare") {
		t.Fatal("expected prepare rule after fallback")
	}
}
