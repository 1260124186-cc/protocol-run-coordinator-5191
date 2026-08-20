package protocol

import "example.com/protocol-run-coordinator/internal/model"

func DemoSteps() []model.Step {
	return []model.Step{
		{ID: "prepare", Name: "样本准备", Instruction: "准备研究样本", Required: true, Position: 1},
		{ID: "measure", Name: "信号测量", Instruction: "记录测量结果", Required: true, Position: 2},
		{ID: "note", Name: "附加说明", Instruction: "记录可选说明", Required: false, Position: 3},
	}
}
