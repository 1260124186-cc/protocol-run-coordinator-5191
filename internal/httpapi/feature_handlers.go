package httpapi

import (
	"net/http"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/run"
)

// templateRulesInput 是基于模板登记协议时的请求体，可携带步骤校验规则
type templateRulesInput struct {
	TemplateID  string       `json:"template_id"`
	Name        string       `json:"name"`
	Coordinator string       `json:"coordinator"`
	Rules       []model.Rule `json:"rules"`
}

// listTemplates 返回可用的协议模板清单，用于协议模板与步骤校验规则
func (server *Server) listTemplates(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"templates": server.protocols.Templates()})
}

// createFromTemplate 基于模板登记协议，并校验附带规则，用于协议模板与步骤校验规则
func (server *Server) createFromTemplate(writer http.ResponseWriter, request *http.Request) {
	var input templateRulesInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	created, err := server.protocols.CreateFromTemplate(input.TemplateID, input.Name, input.Coordinator, input.Rules)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"protocol": created})
}

// participantInput 描述加入运行的参与者请求体
type participantInput struct {
	Actor string `json:"actor"`
	Role  string `json:"role"`
}

// addParticipant 把一名参与者加入运行并追加阶段事件，用于运行参与者和阶段事件
func (server *Server) addParticipant(writer http.ResponseWriter, request *http.Request) {
	var input participantInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	item, err := server.runs.AddParticipant(request.PathValue("id"), input.Actor, input.Role)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, run.MakeView(item))
}

// batchObservationInput 是观测批量导入的请求体
type batchObservationInput struct {
	Observations []model.Observation `json:"observations"`
}

// batchObservations 一次性导入多条观测，用于观测批量导入
func (server *Server) batchObservations(writer http.ResponseWriter, request *http.Request) {
	var input batchObservationInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	item, progress, err := server.runs.RecordBatch(request.PathValue("id"), input.Observations)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"run": item, "progress": progress, "percent": progress.Percentage()})
}

// commentInput 描述追加审阅意见的请求体
type commentInput struct {
	Reviewer string `json:"reviewer"`
	Comment  string `json:"comment"`
	Decision string `json:"decision"`
}

// addComment 把一条审阅意见追加到运行历史，用于审阅意见历史
func (server *Server) addComment(writer http.ResponseWriter, request *http.Request) {
	var input commentInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	entry, err := server.reviews.AppendComment(request.PathValue("id"), input.Reviewer, input.Comment, input.Decision)
	if err != nil {
		writeError(writer, err)
		return
	}
	auditEvents := 0
	if log, auditErr := server.audit.ForRun(request.PathValue("id")); auditErr == nil {
		auditEvents = log.Count
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"entry": entry, "audit_events": auditEvents})
}

// listComments 返回某次运行的审阅意见历史，附带计数与最新审阅员，用于审阅意见历史
func (server *Server) listComments(writer http.ResponseWriter, request *http.Request) {
	history, err := server.reviews.History(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	latestReviewer := ""
	if len(history) > 0 {
		latestReviewer = history[len(history)-1].Reviewer
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"comments":        history,
		"count":           len(history),
		"latest_reviewer": latestReviewer,
	})
}
