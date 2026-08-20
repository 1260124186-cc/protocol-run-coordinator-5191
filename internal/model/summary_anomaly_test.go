package model

import (
	"testing"
	"time"
)

func TestCalculateMetricsCountsAnomalies(t *testing.T) {
	metrics := CalculateMetrics(Run{
		Steps:        []Step{{ID: "prepare", Required: true}},
		Observations: map[string]Observation{"prepare": {StepID: "prepare", Value: 99}},
		Anomalies:    []Anomaly{{StepID: "prepare", Value: 99, MarkedAt: time.Unix(0, 0)}},
	})
	if metrics.AnomalyCount != 1 {
		t.Fatalf("anomaly count = %d", metrics.AnomalyCount)
	}
}
