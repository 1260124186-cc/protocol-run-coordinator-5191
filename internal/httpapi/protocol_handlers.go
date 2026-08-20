package httpapi

import (
	"net/http"
	"strings"

	"example.com/protocol-run-coordinator/internal/model"
)

type protocolInput struct {
	Name      string       `json:"name"`
	Objective string       `json:"objective"`
	Steps     []model.Step `json:"steps"`
}

func (server *Server) createProtocol(writer http.ResponseWriter, request *http.Request) {
	var input protocolInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	created, err := server.protocols.Create(input.Name, input.Objective, input.Steps)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"protocol": created})
}

func (server *Server) getProtocol(writer http.ResponseWriter, request *http.Request) {
	protocol, err := server.protocols.Get(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"protocol": protocol})
}

func (server *Server) reviseProtocol(writer http.ResponseWriter, request *http.Request) {
	var input protocolInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	updated, err := server.protocols.Revise(request.PathValue("id"), strings.TrimSpace(input.Objective), input.Steps)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"protocol": updated})
}
