package fault

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

type RecoveryHandler struct {
	manager *RecoveryManager
	recover RecoveryFunc
}

func NewRecoveryHandler(
	manager *RecoveryManager,
	recover RecoveryFunc,
) *RecoveryHandler {
	return &RecoveryHandler{
		manager: manager,
		recover: recover,
	}
}

func (h *RecoveryHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/experiments/{id}/recoveries", h.Start)
	mux.HandleFunc("GET /api/v1/experiments/{id}/recoveries", h.ListByExperiment)
	mux.HandleFunc("GET /api/v1/recoveries/{id}", h.Get)
	mux.HandleFunc("POST /api/v1/recoveries/{id}/cancel", h.Cancel)
}

func (h *RecoveryHandler) Start(w http.ResponseWriter, r *http.Request) {
	if h.recover == nil {
		http.Error(w, "recovery executor is not configured", http.StatusServiceUnavailable)
		return
	}

	experimentID, err := uuid.Parse(r.PathValue("id"))
	if err != nil || experimentID == uuid.Nil {
		http.Error(w, "invalid experiment ID", http.StatusBadRequest)
		return
	}

	var request struct {
		Target string `json:"target"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	recovery, err := h.manager.Start(
		r.Context(),
		experimentID,
		request.Target,
		h.recover,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeRecoveryJSON(w, http.StatusAccepted, recovery)
}

func (h *RecoveryHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid recovery ID", http.StatusBadRequest)
		return
	}

	recovery, err := h.manager.Get(id)
	if err != nil {
		if errors.Is(err, ErrRecoveryNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "failed to retrieve recovery", http.StatusInternalServerError)
		return
	}

	writeRecoveryJSON(w, http.StatusOK, recovery)
}

func (h *RecoveryHandler) ListByExperiment(w http.ResponseWriter, r *http.Request) {
	experimentID, err := uuid.Parse(r.PathValue("id"))
	if err != nil || experimentID == uuid.Nil {
		http.Error(w, "invalid experiment ID", http.StatusBadRequest)
		return
	}

	recoveries, err := h.manager.ListByExperiment(experimentID)
	if err != nil {
		http.Error(w, "failed to list recoveries", http.StatusInternalServerError)
		return
	}

	writeRecoveryJSON(w, http.StatusOK, recoveries)
}

func (h *RecoveryHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid recovery ID", http.StatusBadRequest)
		return
	}

	if err := h.manager.Cancel(id); err != nil {
		if errors.Is(err, ErrRecoveryNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "failed to cancel recovery", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func writeRecoveryJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}