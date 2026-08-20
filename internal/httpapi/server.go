package httpapi

import (
	"net/http"

	"example.com/protocol-run-coordinator/internal/audit"
	"example.com/protocol-run-coordinator/internal/protocol"
	"example.com/protocol-run-coordinator/internal/review"
	"example.com/protocol-run-coordinator/internal/run"
	"example.com/protocol-run-coordinator/internal/store"
	"example.com/protocol-run-coordinator/internal/summary"
	"example.com/protocol-run-coordinator/internal/timeline"
)

// Server 汇聚协议、运行、审阅、审计、时间线与摘要服务，对外暴露 HTTP API。
type Server struct {
	protocols *protocol.Service
	runs      *run.Service
	reviews   *review.Service
	summary   *summary.Service
	audit     *audit.Service
	timeline  *timeline.Service
	memory    *store.Memory
	mux       *http.ServeMux
}

// New 构造 HTTP 服务并注册全部路由，所有依赖服务由调用方注入。
func New(memory *store.Memory, protocols *protocol.Service, runs *run.Service, reviews *review.Service, summaryService *summary.Service, auditService *audit.Service, timelineService *timeline.Service) *Server {
	server := &Server{
		protocols: protocols, runs: runs, reviews: reviews,
		summary: summaryService, audit: auditService, timeline: timelineService,
		memory: memory, mux: http.NewServeMux(),
	}
	server.routes()
	return server
}

// Handler 返回底层多路复用器，供 HTTP 服务直接监听。
func (server *Server) Handler() http.Handler {
	return server.mux
}

// routes 注册协议、运行、审阅、审计、时间线与摘要相关的全部 HTTP 路由。
func (server *Server) routes() {
	server.mux.HandleFunc("GET /healthz", server.health)
	server.mux.HandleFunc("POST /protocols", server.createProtocol)
	server.mux.HandleFunc("GET /protocols", server.listProtocols)
	server.mux.HandleFunc("GET /protocols/{id}", server.getProtocol)
	server.mux.HandleFunc("GET /protocols/{id}/summary", server.protocolSummary)
	server.mux.HandleFunc("PUT /protocols/{id}", server.reviseProtocol)
	server.mux.HandleFunc("POST /protocols/{id}/runs", server.startRun)
	server.mux.HandleFunc("GET /runs", server.listRuns)
	server.mux.HandleFunc("GET /runs/{id}", server.getRun)
	server.mux.HandleFunc("GET /runs/{id}/timeline", server.runTimeline)
	server.mux.HandleFunc("GET /runs/{id}/audit", server.runAuditLog)
	server.mux.HandleFunc("GET /runs/{id}/report", server.runReport)
	server.mux.HandleFunc("POST /runs/{id}/observations", server.recordObservation)
	server.mux.HandleFunc("POST /runs/{id}/review", server.publishReview)
	server.mux.HandleFunc("POST /runs/{id}/cancel", server.cancelRun)
	server.mux.HandleFunc("GET /audit/events", server.auditEvents)
	server.mux.HandleFunc("POST /demo/create", server.demoCreate)
	server.mux.HandleFunc("POST /demo/start", server.demoStart)
	server.mux.HandleFunc("POST /demo/observe", server.demoObserve)
	server.mux.HandleFunc("POST /demo/review", server.demoReview)
	server.mux.HandleFunc("GET /templates", server.listTemplates)
	server.mux.HandleFunc("POST /protocols/from-template", server.createFromTemplate)
	server.mux.HandleFunc("POST /runs/{id}/participants", server.addParticipant)
	server.mux.HandleFunc("POST /runs/{id}/observations/batch", server.batchObservations)
	server.mux.HandleFunc("POST /runs/{id}/comments", server.addComment)
	server.mux.HandleFunc("GET /runs/{id}/comments", server.listComments)
}
