package run

import (
	"example.com/protocol-run-coordinator/internal/model"
	"testing"
)

func TestCorrectedObservationReassessesCurrentValue(t *testing.T) {
	service, definition := setup(t)
	item, err := service.Start(definition.ID, "协调员")
	if err != nil {
		t.Fatal(err)
	}
	_, _, first, err := service.Record(item.ID, model.Observation{StepID: "prepare", Value: 99, Unit: "au", RecordedBy: "成员"})
	if err != nil || !first.Summary.HasErrors() {
		t.Fatalf("first=%#v err=%v", first, err)
	}
	_, _, corrected, err := service.Record(item.ID, model.Observation{StepID: "prepare", Value: 1, Unit: "au", RecordedBy: "成员"})
	if err != nil {
		t.Fatal(err)
	}
	if corrected.Summary.HasErrors() {
		t.Fatalf("corrected result retained prior error: %#v", corrected)
	}
}
