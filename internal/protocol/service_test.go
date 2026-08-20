package protocol

import (
	"testing"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/store"
)

func TestCreateRejectsDuplicateSteps(t *testing.T) {
	service := NewService(store.NewMemory(), &store.IDs{})
	_, err := service.Create("试验", "验证流程", []model.Step{
		{ID: "one", Name: "第一步", Required: true, Position: 1},
		{ID: "one", Name: "重复步骤", Required: true, Position: 2},
	})
	if err == nil {
		t.Fatal("expected duplicate steps to fail")
	}
}

func TestCreateStoresSortedSteps(t *testing.T) {
	service := NewService(store.NewMemory(), &store.IDs{})
	created, err := service.Create("试验", "验证流程", DemoSteps())
	if err != nil {
		t.Fatal(err)
	}
	if created.Steps[0].ID != "prepare" {
		t.Fatalf("first step = %s", created.Steps[0].ID)
	}
}
