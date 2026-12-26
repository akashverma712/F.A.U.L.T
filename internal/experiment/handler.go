
package experiment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateExperimentRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Target = strings.TrimSpace(req.Target)
	req.FaultType = strings.TrimSpace(req.FaultType)

	if req.Name == "" || req.Target == "" || req.FaultType == "" {
		writeError(w, http.StatusBadRequest, "Name, target and fault_type are required")
		return
	}

	if req.Duration <= 0 || req.Duration > 3600 {
		writeError(w, http.StatusBadRequest, "Duration must be between 1 and 3600 seconds")
		return
	}

	ctx, cancel := contextWithTimeout(r)
	defer cancel()

	exp, err := h.store.Create(ctx, req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create experiment")
		return
	}

	writeJSON(w, http.StatusCreated, exp)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()

	experiments, err := h.store.List(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to list experiments")
		return
	}

	writeJSON(w, http.StatusOK, experiments)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextWithTimeout(r)
	defer cancel()

	exp, err := h.store.Get(ctx, r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "Experiment not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to get experiment")
		return
	}

	writeJSON(w, http.StatusOK, exp)
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	var req UpdateStatusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	switch req.Status {
	case StatusRunning, StatusCompleted, StatusFailed, StatusCancelled:
	default:
		writeError(w, http.StatusBadRequest, "Invalid status")
		return
	}

	ctx, cancel := contextWithTimeout(r)
	defer cancel()

	exp, err := h.store.UpdateStatus(ctx, r.PathValue("id"), req.Status)

	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "Experiment not found")
		return
	}

	if errors.Is(err, ErrConflict) {
		writeError(w, http.StatusConflict, "Invalid status transition")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update experiment")
		return
	}

	writeJSON(w, http.StatusOK, exp)
}

func contextWithTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
