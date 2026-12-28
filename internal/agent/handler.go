package agent

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Hostname = strings.TrimSpace(req.Hostname)

	if req.Name == "" || req.Hostname == "" {
		http.Error(w, "Name and hostname required", http.StatusBadRequest)
		return
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	a, err := h.store.Register(r.Context(), req, ip)
	if err != nil {
		http.Error(w, "Registration failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(a)
}

func (h *Handler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid agent ID", http.StatusBadRequest)
		return
	}

	err = h.store.Heartbeat(r.Context(), id)
	if err != nil {
		http.Error(w, "Agent not found or update failed", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	agents, err := h.store.List(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch agents", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agents)
}

// Metrics receives and persists an agent's system metrics.
func (h *Handler) Metrics(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid agent ID", http.StatusBadRequest)
		return
	}

	var metrics AgentMetrics

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))

	if err := decoder.Decode(&metrics); err != nil {
		http.Error(w, "Invalid metrics payload", http.StatusBadRequest)
		return
	}

	if err := h.store.SaveMetrics(r.Context(), id, metrics); err != nil {
		http.Error(w, "Failed to save metrics", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/agents", h.Register)

	mux.HandleFunc(
		"POST /api/v1/agents/{id}/heartbeat",
		h.Heartbeat,
	)

	mux.HandleFunc(
		"GET /api/v1/agents",
		h.List,
	)

	mux.HandleFunc(
		"POST /api/v1/agents/{id}/metrics",
		h.Metrics,
	)
}
