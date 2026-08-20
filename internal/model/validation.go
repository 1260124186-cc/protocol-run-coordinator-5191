package model

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

func ValidateProtocol(protocol Protocol) error {
	if strings.TrimSpace(protocol.Name) == "" {
		return Invalid("name", "protocol name is required")
	}
	if strings.TrimSpace(protocol.Objective) == "" {
		return Invalid("objective", "protocol objective is required")
	}
	if len(protocol.Steps) < 2 {
		return Invalid("steps", "at least two steps are required")
	}
	seen := make(map[string]bool)
	for index, step := range protocol.Steps {
		if strings.TrimSpace(step.ID) == "" {
			return Invalid("steps", "every step needs an id")
		}
		if strings.TrimSpace(step.Name) == "" {
			return Invalid("steps", "every step needs a name")
		}
		if seen[step.ID] {
			return Invalid("steps", "step ids must be unique")
		}
		if step.Position != index+1 {
			return Invalid("steps", "positions must be continuous")
		}
		seen[step.ID] = true
	}
	if err := ValidateRules(protocol.Steps, protocol.Rules); err != nil {
		return err
	}
	return nil
}

// ValidateRules 校验步骤校验规则：每条规则必须指向存在的步骤且区间合法
func ValidateRules(steps []Step, rules []Rule) error {
	known := make(map[string]bool, len(steps))
	for _, step := range steps {
		known[step.ID] = true
	}
	for _, rule := range rules {
		if strings.TrimSpace(rule.ID) == "" {
			return Invalid("rules", "every rule needs an id")
		}
		if !known[rule.StepID] {
			return Invalid("rules", "rule step does not exist: "+rule.StepID)
		}
		if rule.MinValue > rule.MaxValue {
			return Invalid("rules", "rule min exceeds max: "+rule.ID)
		}
	}
	return nil
}

// ValidateTemplate 校验协议模板引用的步骤是否都存在且唯一
func ValidateTemplate(steps []Step, template Template) error {
	known := make(map[string]bool, len(steps))
	for _, step := range steps {
		known[step.ID] = true
	}
	seen := make(map[string]bool, len(template.StepIDs))
	for _, id := range template.StepIDs {
		if strings.TrimSpace(id) == "" {
			return Invalid("template", "template step id is required")
		}
		if !known[id] {
			return Invalid("template", "template step does not exist: "+id)
		}
		if seen[id] {
			return Invalid("template", "template step duplicated: "+id)
		}
		seen[id] = true
	}
	if len(template.StepIDs) < 2 {
		return Invalid("template", "template needs at least two steps")
	}
	return nil
}

func ValidateObservation(observation Observation) error {
	if strings.TrimSpace(observation.StepID) == "" {
		return Invalid("step_id", "step id is required")
	}
	if math.IsNaN(observation.Value) || math.IsInf(observation.Value, 0) || observation.Value < 0 {
		return Invalid("value", "observation value must be finite and non-negative")
	}
	if strings.TrimSpace(observation.Unit) == "" {
		return Invalid("unit", "observation unit is required")
	}
	if strings.TrimSpace(observation.RecordedBy) == "" {
		return Invalid("recorded_by", "recorder is required")
	}
	return nil
}

// EvaluateQuality 根据质量阈值检查观测值，返回是否越界与原因
func EvaluateQuality(thresholds []QualityThreshold, observation Observation) (bool, string) {
	for _, threshold := range thresholds {
		if threshold.StepID != observation.StepID {
			continue
		}
		if observation.Value < threshold.MinValue {
			return false, fmt.Sprintf("value %.4f below minimum %.4f", observation.Value, threshold.MinValue)
		}
		if observation.Value > threshold.MaxValue {
			return false, fmt.Sprintf("value %.4f above maximum %.4f", observation.Value, threshold.MaxValue)
		}
	}
	return true, ""
}

func SortedSteps(steps []Step) []Step {
	copySteps := append([]Step(nil), steps...)
	sort.Slice(copySteps, func(left, right int) bool { return copySteps[left].Position < copySteps[right].Position })
	return copySteps
}
