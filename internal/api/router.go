package api

import (
	"encoding/json"
	"net/http"

	"github.com/akashverma712/faultline/internal/agent"
	"github.com/akashverma712/faultline/internal/experiment"
	"github.com/akashverma712/faultline/internal/fault"
	"github.com/akashverma712/faultline/internal/job"
	"github.com/akashverma712/faultline/internal/middleware"
	"github.com/akashverma712/faultline/internal/monitoring"
)

func NewRouter(
	store *experiment.Store,
	agentStore *agent.Store,
	jobStore *job.Store,
	recoveryHandlers ...*fault.RecoveryHandler,
) http.Handler {
	mux := http.NewServeMux()

	dispatcher := experiment.NewJobDispatcher(jobStore)

	handler := experiment.NewHandler(store, dispatcher)
	agentHandler := agent.NewHandler(agentStore)
	jobHandler := job.NewHandler(jobStore)

	agentHandler.RegisterRoutes(mux)
	jobHandler.RegisterRoutes(mux)

	for _, recoveryHandler := range recoveryHandlers {
		if recoveryHandler != nil {
			recoveryHandler.RegisterRoutes(mux)
		}
	}

	mux.HandleFunc("POST /api/v1/experiments", handler.Create)
	mux.HandleFunc("GET /api/v1/experiments", handler.List)
	mux.HandleFunc("GET /api/v1/experiments/{id}", handler.Get)
	mux.HandleFunc("PATCH /api/v1/experiments/{id}/status", handler.UpdateStatus)

	mux.HandleFunc("GET /api/v1/system/metrics", func(w http.ResponseWriter, r *http.Request) {
		metrics, err := monitoring.ReadMetrics(r.Context())
		if err != nil {
			http.Error(w, "failed to read system metrics", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(metrics); err != nil {
			return
		}
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"faultline"}`))
	})

	return middleware.Logger(mux)
}
