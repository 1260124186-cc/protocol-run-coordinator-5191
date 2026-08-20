package quality

import (
	"strconv"
	"strings"
)

// Rule 描述某个步骤的预期质量约束，用于评估观测是否合规。
type Rule struct {
	StepID      string  `json:"step_id"`
	MinValue    float64 `json:"min_value"`
	MaxValue    float64 `json:"max_value"`
	Unit        string  `json:"unit"`
	RequireNote bool    `json:"require_note"`
}

// Thresholds 把阈值集中表达为可复用的边界范围。
type Thresholds struct {
	Min float64
	Max float64
}

// Within 判断给定值是否落在阈值范围 [min, max] 内。
func (threshold Thresholds) Within(value float64) bool {
	return value >= threshold.Min && value <= threshold.Max
}

// ruleBook 按 step id 索引规则，避免评估热路径上的线性查找。
type ruleBook struct {
	entries map[string]Rule
}

func cloneRules(rules []Rule) []Rule {
	return append([]Rule(nil), rules...)
}

func newRuleBook(rules []Rule) ruleBook {
	rules = cloneRules(rules)
	book := ruleBook{entries: make(map[string]Rule, len(rules))}
	for _, rule := range rules {
		book.entries[rule.StepID] = rule
	}
	return book
}

func (book ruleBook) lookup(stepID string) (Rule, bool) {
	rule, ok := book.entries[stepID]
	return rule, ok
}

// all 返回全部规则，用于按步骤顺序渲染报告。
func (book ruleBook) all() []Rule {
	rules := make([]Rule, 0, len(book.entries))
	for _, rule := range book.entries {
		rules = append(rules, rule)
	}
	return rules
}

// DefaultRules 为流式实验的常用步骤内置一组保守阈值。
func DefaultRules() []Rule {
	return []Rule{
		{StepID: "prepare", MinValue: 0.1, MaxValue: 10, Unit: "au", RequireNote: false},
		{StepID: "measure", MinValue: 0.5, MaxValue: 5, Unit: "au", RequireNote: true},
		{StepID: "note", MinValue: 0, MaxValue: 100, Unit: "au", RequireNote: true},
	}
}

// Describe 返回规则的人类可读摘要，用于报告展示。
func Describe(rule Rule) string {
	pieces := []string{
		rule.StepID,
		formatThreshold(rule.MinValue, rule.MaxValue),
		"unit=" + rule.Unit,
	}
	if rule.RequireNote {
		pieces = append(pieces, "note=required")
	} else {
		pieces = append(pieces, "note=optional")
	}
	return strings.Join(pieces, " ")
}

func formatThreshold(min, max float64) string {
	return formatNumber(min) + ".." + formatNumber(max)
}

func formatNumber(value float64) string {
	if float64(int64(value)) == value {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', 2, 64)
}
