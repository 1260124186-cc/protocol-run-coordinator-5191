package model

import "testing"

func TestCloneRunKeepsReviewSnapshot(t *testing.T) {
	source := Run{Review: &Review{Reviewer: "审阅员", Summary: "已发布", Report: "正文"}, Observations: map[string]Observation{}}
	clone := CloneRun(source)
	if clone.Review == nil || clone.Review.Report != "正文" {
		t.Fatalf("review clone=%#v", clone.Review)
	}
}
