package run

import "example.com/protocol-run-coordinator/internal/model"

// View 是单次运行的 API 视图，附带完成度与百分比。
type View struct {
	Run      model.Run      `json:"run"`
	Progress model.Progress `json:"progress"`
	Percent  int            `json:"percent"`
}

// MakeView 构造单次运行的视图。
func MakeView(item model.Run) View {
	progress := model.CalculateProgress(item)
	return View{Run: item, Progress: progress, Percent: progress.Percentage()}
}

// MakeViews 批量构造运行视图，保持输入顺序，用于列表查询接口。
func MakeViews(items []model.Run) []View {
	views := make([]View, 0, len(items))
	for _, item := range items {
		views = append(views, MakeView(item))
	}
	return views
}
