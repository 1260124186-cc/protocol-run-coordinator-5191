package review

import (
	"fmt"
	"strings"

	"example.com/protocol-run-coordinator/internal/model"
)

func Render(item model.Run, summary string) string {
	lines := []string{fmt.Sprintf("运行 %s：%s", item.ID, item.ProtocolName), "审阅说明：" + strings.TrimSpace(summary)}
	for _, step := range model.SortedSteps(item.Steps) {
		observation, found := item.Observations[step.ID]
		if !found {
			lines = append(lines, step.Name+"：未记录")
			continue
		}
		lines = append(lines, fmt.Sprintf("%s：%.2f %s", step.Name, observation.Value, observation.Unit))
	}
	return strings.Join(lines, "\n")
}
