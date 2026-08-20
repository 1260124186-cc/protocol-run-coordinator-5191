package quality

import (
	"fmt"
	"strings"
)

// RenderReport 把评估结果渲染为人类可读的多行摘要
func RenderReport(result Result) string {
	lines := []string{
		fmt.Sprintf("质量评估 %s：通过 %d 警告 %d 错误 %d", result.RunID, result.Summary.Passed, result.Summary.Warnings, result.Summary.Errors),
		fmt.Sprintf("通过率 %.1f%%", result.Summary.PassRate()*100),
	}
	if len(result.Findings) == 0 {
		lines = append(lines, "暂无观测记录")
		return strings.Join(lines, "\n")
	}
	for _, finding := range result.Findings {
		lines = append(lines, formatFinding(finding))
	}
	if len(result.Rules) > 0 {
		lines = append(lines, "规则：")
		lines = append(lines, RenderRules(result.Rules))
	}
	return strings.Join(lines, "\n")
}

// formatFinding 把单条结论格式化为单行文本，严重度由标记派生保证单一事实源
func formatFinding(finding Finding) string {
	status := string(FlagOf(finding.Flag))
	return fmt.Sprintf("- %s [%s] %.4f %s：%s", finding.StepID, status, finding.Value, finding.Unit, finding.Message)
}

// RenderRules 把规则集渲染为可读列表，便于调试与展示
func RenderRules(rules []Rule) string {
	if len(rules) == 0 {
		return "无规则配置"
	}
	lines := make([]string, 0, len(rules))
	for _, rule := range rules {
		lines = append(lines, Describe(rule))
	}
	return strings.Join(lines, "\n")
}
