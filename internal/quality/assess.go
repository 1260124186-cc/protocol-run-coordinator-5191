package quality

import (
	"sort"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
)

// Assessor 依据一组阈值规则对运行观测执行批量质量评估。
type Assessor struct {
	rules []Rule
	book  ruleBook
	now   func() time.Time
}

// NewAssessor 构造评估器，rules 为空时回退到内置默认规则。
func NewAssessor(rules []Rule, now func() time.Time) *Assessor {
	if now == nil {
		now = time.Now
	}
	if len(rules) == 0 {
		rules = DefaultRules()
	}
	return &Assessor{rules: rules, book: newRuleBook(rules), now: now}
}

// Rules 返回评估器当前采用的规则集，按规则书顺序输出。
func (assessor *Assessor) Rules() []Rule {
	return assessor.book.all()
}

// HasRule 报告某步骤是否配置了质量规则。
func (assessor *Assessor) HasRule(stepID string) bool {
	_, exists := assessor.book.lookup(stepID)
	return exists
}

// Assess 对整批观测执行批量评估，结果可序列化。
func (assessor *Assessor) Assess(runID string, observations map[string]model.Observation) Result {
	findings := make([]Finding, 0, len(observations))
	for _, observation := range observations {
		rule, exists := assessor.book.lookup(observation.StepID)
		findings = append(findings, evaluate(observation, rule, exists))
	}
	sort.Slice(findings, func(left, right int) bool {
		return findings[left].StepID < findings[right].StepID
	})
	summary := summarize(findings, len(assessor.rules))
	result := Result{
		RunID: runID, Findings: findings, Summary: summary,
		TopIssue: topIssue(findings), Rules: assessor.book.all(),
		AssessedAt: assessor.now().UTC(),
	}
	result.Report = RenderReport(result)
	return result
}

// summarize 把 findings 聚合为统计摘要。
func summarize(findings []Finding, ruleCount int) Summary {
	summary := Summary{Total: len(findings), RuleCount: ruleCount, Flags: make(map[QualityFlag]int)}
	for _, finding := range findings {
		summary.Flags[finding.Flag]++
		switch finding.Severity {
		case SeverityPass:
			summary.Passed++
		case SeverityWarning:
			summary.Warnings++
		case SeverityError:
			summary.Errors++
		}
	}
	return summary
}

// topIssue 从 findings 中选出最具代表性的一条问题，无问题时返回通过项。
func topIssue(findings []Finding) Finding {
	if len(findings) == 0 {
		return Finding{Flag: FlagOK, Severity: SeverityPass, Message: "无观测可供评估"}
	}
	for _, finding := range findings {
		if finding.Severity == SeverityError {
			return finding
		}
	}
	for _, finding := range findings {
		if finding.Severity == SeverityWarning {
			return finding
		}
	}
	return findings[0]
}

// AssessSnapshot evaluates an explicitly supplied observation snapshot.
// It keeps callers from depending on the mutability of a Run while composing a response.
func (assessor *Assessor) AssessSnapshot(runID string, observations map[string]model.Observation) Result {
	return assessor.Assess(runID, observations)
}
