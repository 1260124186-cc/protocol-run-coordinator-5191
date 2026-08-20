package httpapi

import (
	"net/http"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/review"
	"example.com/protocol-run-coordinator/internal/run"
)

// listProtocols 返回全部已登记协议的摘要列表。
func (server *Server) listProtocols(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"protocols": server.summary.Protocols()})
}

// protocolSummary 返回单个协议的摘要，含步骤与关联运行统计。
func (server *Server) protocolSummary(writer http.ResponseWriter, request *http.Request) {
	summary, err := server.summary.Protocol(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"summary":    summary,
		"step_count": summary.StepCount,
		"run_count":  summary.RunCount,
	})
}

// listRuns 返回运行的精简概览；当携带 protocol_id/status/participant 查询参数时按条件过滤。
func (server *Server) listRuns(writer http.ResponseWriter, request *http.Request) {
	query := model.RunQuery{
		ProtocolID:  request.URL.Query().Get("protocol_id"),
		Status:      model.RunStatus(request.URL.Query().Get("status")),
		Participant: request.URL.Query().Get("participant"),
	}
	if query.ProtocolID == "" && query.Status == "" && query.Participant == "" {
		writeJSON(writer, http.StatusOK, map[string]any{"runs": server.summary.Runs()})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"runs": run.MakeViews(server.runs.List(query))})
}

// auditEvents 返回全局审计事件日志。
func (server *Server) auditEvents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.audit.All())
}

// runTimeline 返回指定运行的时间线。
func (server *Server) runTimeline(writer http.ResponseWriter, request *http.Request) {
	timeline, err := server.timeline.Build(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, timeline)
}

// runAuditLog 返回指定运行的审计事件日志。
func (server *Server) runAuditLog(writer http.ResponseWriter, request *http.Request) {
	log, err := server.audit.ForRun(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, log)
}

// runReport 返回指定运行的结构化报告详情，附带审计事件计数与报告标记。
func (server *Server) runReport(writer http.ResponseWriter, request *http.Request) {
	item, err := server.runs.Get(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	eventCount := 0
	if log, logErr := server.audit.ForRun(item.ID); logErr == nil {
		eventCount = log.Count
	}
	detail := review.BuildDetail(item)
	writeJSON(writer, http.StatusOK, map[string]any{
		"detail":     detail,
		"events":     eventCount,
		"status":     item.Status,
		"has_report": detail.HasReport,
	})
}
