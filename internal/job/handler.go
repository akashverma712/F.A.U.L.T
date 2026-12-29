package job

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/jobs", h.Create)
	mux.HandleFunc("GET /api/v1/jobs", h.List)
	mux.HandleFunc("POST /api/v1/agents/{id}/jobs/claim", h.Claim)
	mux.HandleFunc("POST /api/v1/jobs/{id}/start", h.Start)
	mux.HandleFunc("POST /api/v1/jobs/{id}/complete", h.Complete)
	mux.HandleFunc("POST /api/v1/jobs/{id}/fail", h.Fail)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func parseUUID(value string) (uuid.UUID, error) {
	return uuid.Parse(value)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	switch req.JobType {
	case "health_check", "cpu_stress", "memory_stress", "fault_injection":
	default:
		http.Error(w, "Unsupported job type", http.StatusBadRequest)
		return
	}

	if len(req.Payload) == 0 {
		req.Payload = json.RawMessage(`{}`)
	}

	if !json.Valid(req.Payload) {
		http.Error(w, "Invalid payload JSON", http.StatusBadRequest)
		return
	}

	if req.JobType == "fault_injection" {
		var payload struct {
			ExperimentID string `json:"experiment_id"`
			Target       string `json:"target"`
			FaultType    string `json:"fault_type"`
			Duration     int    `json:"duration"`
		}

		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			http.Error(w, "Invalid fault payload", http.StatusBadRequest)
			return
		}

		if payload.ExperimentID == "" || payload.Target == "" || payload.FaultType == "" {
			http.Error(w, "experiment_id, target and fault_type are required", http.StatusBadRequest)
			return
		}

		if _, err := uuid.Parse(payload.ExperimentID); err != nil {
			http.Error(w, "Invalid experiment_id", http.StatusBadRequest)
			return
		}

		if payload.Duration < 1 || payload.Duration > 300 {
			http.Error(w, "duration must be between 1 and 300 seconds", http.StatusBadRequest)
			return
		}
	}

	j, err := h.store.Create(r.Context(), req)
	if err != nil {
		log.Printf("JOB CREATION ERROR: %v", err)
		http.Error(w, "Failed to create job", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusCreated, j)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.store.List(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch jobs", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, jobs)
}

func (h *Handler) Claim(w http.ResponseWriter, r *http.Request) {
	agentID, err := parseUUID(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid agent ID", http.StatusBadRequest)
		return
	}

	j, err := h.store.Claim(r.Context(), agentID)
	if err != nil {
		if errors.Is(err, ErrNoJobsAvailable) {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		http.Error(w, "Failed to claim job", http.StatusConflict)
		return
	}

	respondJSON(w, http.StatusOK, j)
}

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	jobID, err := parseUUID(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	var req struct {
		AgentID uuid.UUID `json:"agent_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.AgentID == uuid.Nil {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if err := h.store.Start(r.Context(), jobID, req.AgentID); err != nil {
		http.Error(w, "Failed to start job", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	h.updateResult(w, r, true)
}

func (h *Handler) Fail(w http.ResponseWriter, r *http.Request) {
	h.updateResult(w, r, false)
}

func (h *Handler) updateResult(w http.ResponseWriter, r *http.Request, completed bool) {
	jobID, err := parseUUID(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	var req struct {
		AgentID uuid.UUID       `json:"agent_id"`
		Result  json.RawMessage `json:"result"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.AgentID == uuid.Nil {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	if len(req.Result) == 0 {
		req.Result = json.RawMessage(`{}`)
	}

	if !json.Valid(req.Result) {
		http.Error(w, "Invalid result JSON", http.StatusBadRequest)
		return
	}

	if completed {
		err = h.store.Complete(r.Context(), jobID, req.AgentID, req.Result)
	} else {
		err = h.store.Fail(r.Context(), jobID, req.AgentID, req.Result)
	}

	if err != nil {
		http.Error(w, "Failed to update job", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
