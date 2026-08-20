package quality

import (
	"fmt"
	"strings"

	"example.com/protocol-run-coordinator/internal/model"
)

// checkRange 检查观测值是否落在规则阈值范围内，未配置规则时按通过处理。
func checkRange(observation model.Observation, rule Rule, exists bool) Finding {
	if !exists {
		return Finding{
			StepID: observation.StepID, Flag: FlagOK, Severity: SeverityPass,
			Value: observation.Value, Unit: observation.Unit,
			Message: "未配置阈值规则，跳过范围检查",
		}
	}
	threshold := Thresholds{Min: rule.MinValue, Max: rule.MaxValue}
	if threshold.Within(observation.Value) {
		return Finding{
			StepID: observation.StepID, Flag: FlagOK, Severity: SeverityPass,
			Value: observation.Value, Unit: observation.Unit,
			Message: "观测值在阈值范围内",
		}
	}
	if observation.Value < rule.MinValue {
		return Finding{
			StepID: observation.StepID, Flag: FlagBelowMin, Severity: SeverityError,
			Value: observation.Value, Unit: observation.Unit,
			Message: fmt.Sprintf("观测值 %.4f 低于阈值下限 %.4f", observation.Value, rule.MinValue),
		}
	}
	return Finding{
		StepID: observation.StepID, Flag: FlagAboveMax, Severity: SeverityError,
		Value: observation.Value, Unit: observation.Unit,
		Message: fmt.Sprintf("观测值 %.4f 高于阈值上限 %.4f", observation.Value, rule.MaxValue),
	}
}

// checkUnit 检查观测单位是否与规则预期一致，未配置规则时跳过。
func checkUnit(observation model.Observation, rule Rule, exists bool) (Finding, bool) {
	if !exists || strings.TrimSpace(rule.Unit) == "" {
		return Finding{}, false
	}
	if strings.EqualFold(strings.TrimSpace(observation.Unit), strings.TrimSpace(rule.Unit)) {
		return Finding{}, false
	}
	return Finding{
		StepID: observation.StepID, Flag: FlagUnitMismatch, Severity: SeverityError,
		Value: observation.Value, Unit: observation.Unit,
		Message: fmt.Sprintf("单位 %q 与规则预期 %q 不一致", observation.Unit, rule.Unit),
	}, true
}

// checkNote 检查规则要求备注时观测是否携带备注。
func checkNote(observation model.Observation, rule Rule, exists bool) (Finding, bool) {
	if !exists || !rule.RequireNote {
		return Finding{}, false
	}
	if strings.TrimSpace(observation.Note) != "" {
		return Finding{}, false
	}
	return Finding{
		StepID: observation.StepID, Flag: FlagMissingNote, Severity: SeverityWarning,
		Value: observation.Value, Unit: observation.Unit,
		Message: fmt.Sprintf("步骤 %s 要求备注但未填写", observation.StepID),
	}, true
}

// evaluate 对单条观测串行执行范围、单位、备注检查，合并为首条非通过结果。
func evaluate(observation model.Observation, rule Rule, exists bool) Finding {
	rangeFinding := checkRange(observation, rule, exists)
	if rangeFinding.Flag != FlagOK {
		return rangeFinding
	}
	if unitFinding, hit := checkUnit(observation, rule, exists); hit {
		return unitFinding
	}
	if noteFinding, hit := checkNote(observation, rule, exists); hit {
		return noteFinding
	}
	return PassFinding(observation)
}

// PassFinding 构造一条显式通过结论，供无规则或明确通过场景使用。
func PassFinding(observation model.Observation) Finding {
	return Finding{
		StepID: observation.StepID, Flag: FlagOK, Severity: SeverityPass,
		Value: observation.Value, Unit: observation.Unit,
		Message: "观测通过质量检查",
	}
}
