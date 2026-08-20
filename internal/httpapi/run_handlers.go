package httpapi

import (
	"net/http"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/quality"
	"example.com/protocol-run-coordinator/internal/run"
)

type startInput struct {
	Coordinator string `json:"coordinator"`
}
type observationInput struct {
	StepID   string  `json:"step_id"`
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	Note     string  `json:"note"`
	Recorder string  `json:"recorded_by"`
}

func (server *Server) startRun(writer http.ResponseWriter, request *http.Request) {
	var input startInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	started, err := server.runs.Start(request.PathValue("id"), input.Coordinator)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, run.MakeView(started))
}

func (server *Server) getRun(writer http.ResponseWriter, request *http.Request) {
	item, err := server.runs.Get(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, run.MakeView(item))
}

func (server *Server) recordObservation(writer http.ResponseWriter, request *http.Request) {
	var input observationInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	item, progress, qualityResult, err := server.runs.Record(request.PathValue("id"), model.Observation{StepID: input.StepID, Value: input.Value, Unit: input.Unit, Note: input.Note, RecordedBy: input.Recorder})
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, qualityResponse{Run: item, Progress: progress, Percent: progress.Percentage(), Quality: qualityResult})
}

// qualityResponse 是观测记录请求的响应体，显式携带质量评估结果
type qualityResponse struct {
	Run      model.Run      `json:"run"`
	Progress model.Progress `json:"progress"`
	Percent  int            `json:"percent"`
	Quality  quality.Result `json:"quality"`
}

func (server *Server) cancelRun(writer http.ResponseWriter, request *http.Request) {
	item, err := server.runs.Cancel(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	eventCount := 0
	if log, logErr := server.audit.ForRun(item.ID); logErr == nil {
		eventCount = log.Count
	}
	latest, _ := server.audit.CancellationAudit(item.ID)
	writeJSON(writer, http.StatusOK, map[string]any{
		"run":       run.MakeView(item),
		"cancelled": true,
		"events":    eventCount,
		"audit":     model.CancellationAudit{Status: string(item.Status), Kind: latest.Kind},
	})
}
