package handler

import (
	"net/http"
	"time"
)

// HealthHandler manages liveness and readiness probes.
type HealthHandler struct {
	startTime time.Time
	version   string
}

// NewHealthHandler constructs a HealthHandler.
func NewHealthHandler(version string) *HealthHandler {
	return &HealthHandler{
		startTime: time.Now().UTC(),
		version:   version,
	}
}

// RegisterRoutes attaches probe routes to an http.ServeMux.
func (h *HealthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.Root)
	mux.HandleFunc("GET /healthz", h.Liveness)
	mux.HandleFunc("GET /readyz", h.Readiness)
}

// Root handles GET / (exact match) and returns API service information.
func (h *HealthHandler) Root(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]any{
		"name":        "Student Management API",
		"version":     h.version,
		"status":      "running",
		"endpoints": map[string]string{
			"health":   "/healthz",
			"ready":    "/readyz",
			"students": "/api/v1/students",
		},
	}, nil)
}

// Liveness handles GET /healthz (Kubernetes / Docker liveness probe).
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(h.startTime).Round(time.Second).String()

	WriteJSON(w, http.StatusOK, map[string]any{
		"status":    "UP",
		"version":   h.version,
		"uptime":    uptime,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, nil)
}

// Readiness handles GET /readyz (Kubernetes readiness probe).
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	// If backing storage checks or queue checks exist, evaluate here.
	WriteJSON(w, http.StatusOK, map[string]any{
		"status":    "READY",
		"version":   h.version,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, nil)
}
