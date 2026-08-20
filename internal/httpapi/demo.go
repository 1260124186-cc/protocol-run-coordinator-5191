package httpapi

import (
	"net/http"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/protocol"
)

const demoProtocolID = "demo-protocol"
const demoRunID = "demo-run"

func (server *Server) ensureDemoProtocol() (string, error) {
	if _, err := server.protocols.Get(demoProtocolID); err == nil {
		return demoProtocolID, nil
	}
	created, err := server.protocols.Create("演示协议", "验证协调流程", protocol.DemoSteps())
	if err != nil {
		return "", err
	}
	return created.ID, nil
}

func (server *Server) demoCreate(writer http.ResponseWriter, request *http.Request) {
	id, err := server.ensureDemoProtocol()
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"protocol": id})
}

func (server *Server) ensureDemoRun() (string, error) {
	if _, err := server.runs.Get(demoRunID); err == nil {
		return demoRunID, nil
	}
	protocolID, err := server.ensureDemoProtocol()
	if err != nil {
		return "", err
	}
	item, err := server.runs.Start(protocolID, "演示协调员")
	if err != nil {
		return "", err
	}
	return item.ID, nil
}

func (server *Server) demoStart(writer http.ResponseWriter, request *http.Request) {
	id, err := server.ensureDemoRun()
	if err != nil {
		writeError(writer, err)
		return
	}
	item, err := server.runs.Get(id)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"run": item.ID, "status": item.Status})
}

func (server *Server) demoObserve(writer http.ResponseWriter, request *http.Request) {
	id, err := server.ensureDemoRun()
	if err != nil {
		writeError(writer, err)
		return
	}
	item, progress, _, err := server.runs.Record(id, model.Observation{StepID: "prepare", Value: 1, Unit: "au", RecordedBy: "演示成员"})
	if err != nil && item.ID == "" {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"run": id, "progress": progress.Percentage(), "status": item.Status})
}

func (server *Server) demoReview(writer http.ResponseWriter, request *http.Request) {
	id, err := server.ensureDemoRun()
	if err != nil {
		writeError(writer, err)
		return
	}
	for _, step := range []string{"prepare", "measure"} {
		_, _, _, _ = server.runs.Record(id, model.Observation{StepID: step, Value: 1, Unit: "au", RecordedBy: "演示成员"})
	}
	published, err := server.reviews.Publish(id, "演示审阅员", "演示运行完整")
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"run": published.ID, "status": published.Status, "report": published.Review.Report})
}
