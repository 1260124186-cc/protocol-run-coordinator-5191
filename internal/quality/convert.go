package quality

import (
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

// FromThreshold 把 model 质量阈值转换为 quality 规则
// model.QualityThreshold 只描述值区间，不携带单位与备注要求，故以保守默认填充
func FromThreshold(threshold model.QualityThreshold) Rule {
	return Rule{
		StepID:      threshold.StepID,
		MinValue:    threshold.MinValue,
		MaxValue:    threshold.MaxValue,
		Unit:        "",
		RequireNote: false,
	}
}

// FromRule 把 model 校验规则转换为 quality 规则
// model.Rule 携带原因文本，但不强制备注，故 RequireNote 默认关闭
func FromRule(rule model.Rule) Rule {
	return Rule{
		StepID:      rule.StepID,
		MinValue:    rule.MinValue,
		MaxValue:    rule.MaxValue,
		Unit:        rule.Unit,
		RequireNote: false,
	}
}

// RulesFromRun 从运行自带的质量阈值与规则构建规则集
// 优先采用阈值（区间语义最直接），再用规则补充，缺失步骤回退到默认规则
func RulesFromRun(run model.Run) []Rule {
	rules := make([]Rule, 0, len(run.Quality)+len(run.Rules))
	covered := make(map[string]bool, len(run.Quality)+len(run.Rules))
	for _, threshold := range run.Quality {
		if covered[threshold.StepID] {
			continue
		}
		rules = append(rules, FromThreshold(threshold))
		covered[threshold.StepID] = true
	}
	for _, rule := range run.Rules {
		if covered[rule.StepID] {
			continue
		}
		rules = append(rules, FromRule(rule))
		covered[rule.StepID] = true
	}
	for _, rule := range DefaultRules() {
		if covered[rule.StepID] {
			continue
		}
		if !stepExists(run.Steps, rule.StepID) {
			continue
		}
		rules = append(rules, rule)
		covered[rule.StepID] = true
	}
	return rules
}

// stepExists 判断步骤标识是否出现在给定步骤列表中
func stepExists(steps []model.Step, stepID string) bool {
	for _, step := range steps {
		if step.ID == stepID {
			return true
		}
	}
	return false
}

// FindingsToAnomalies 把错误级结论转换为 model 异常标记，用于持久化保存
func FindingsToAnomalies(findings []Finding, at func() time.Time) []model.Anomaly {
	anomalies := make([]model.Anomaly, 0, len(findings))
	for _, finding := range findings {
		if finding.Severity != SeverityError {
			continue
		}
		anomalies = append(anomalies, model.Anomaly{
			StepID: finding.StepID, Value: finding.Value,
			Reason: finding.Message, MarkedAt: at().UTC(),
		})
	}
	return anomalies
}
