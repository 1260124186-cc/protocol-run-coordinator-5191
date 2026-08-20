package httpapi

import "net/http"

type reviewInput struct {
	Reviewer string `json:"reviewer"`
	Summary  string `json:"summary"`
}

func (server *Server) publishReview(writer http.ResponseWriter, request *http.Request) {
	var input reviewInput
	if err := decode(request, &input); err != nil {
		writeError(writer, err)
		return
	}
	published, err := server.reviews.Publish(request.PathValue("id"), input.Reviewer, input.Summary)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"run": published, "report": published.Review.Report,
		"metrics": published.Review.Metrics,
	})
}
