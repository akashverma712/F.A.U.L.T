package api

import (
	"net/http"

	"github.com/akashverma712/faultline/internal/agent"
	"github.com/akashverma712/faultline/internal/experiment"
	"github.com/akashverma712/faultline/internal/job"
	"github.com/akashverma712/faultline/internal/middleware"
)

func NewRouter(
	store *experiment.Store,
	agentStore *agent.Store,
	jobStore *job.Store,
) http.Handler {
	mux := http.NewServeMux()

	handler := experiment.NewHandler(store)
	agentHandler := agent.NewHandler(agentStore)
	jobHandler := job.NewHandler(jobStore)

	agentHandler.RegisterRoutes(mux)
	jobHandler.RegisterRoutes(mux)

	mux.HandleFunc("POST /api/v1/experiments", handler.Create)
	mux.HandleFunc("GET /api/v1/experiments", handler.List)
	mux.HandleFunc("GET /api/v1/experiments/{id}", handler.Get)
	mux.HandleFunc("PATCH /api/v1/experiments/{id}/status", handler.UpdateStatus)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy","service":"faultline"}`))
	})

	return middleware.Logger(mux)
}
