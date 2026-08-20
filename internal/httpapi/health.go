package httpapi

import (
	"net/http"
	"time"
)

func (server *Server) health(writer http.ResponseWriter, request *http.Request) {
	protocols, runs := server.memory.Counts()
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "service": "protocol-run-coordinator", "time": time.Now().UTC().Format(time.RFC3339), "protocols": protocols, "runs": runs})
}
