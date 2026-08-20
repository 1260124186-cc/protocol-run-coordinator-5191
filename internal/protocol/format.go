package protocol

import "example.com/protocol-run-coordinator/internal/model"

func StepNames(protocol model.Protocol) []string {
	names := make([]string, 0, len(protocol.Steps))
	for _, step := range protocol.Steps {
		names = append(names, step.Name)
	}
	return names
}

// Describe 把协议渲染为单行可读描述，列出名称与有序步骤名。
func Describe(protocol model.Protocol) string {
	return protocol.Name + "：" + joinNames(StepNames(protocol))
}

// joinNames 用箭头连接步骤名，空列表时返回空串。
func joinNames(names []string) string {
	out := ""
	for index, name := range names {
		if index > 0 {
			out += " -> "
		}
		out += name
	}
	return out
}
