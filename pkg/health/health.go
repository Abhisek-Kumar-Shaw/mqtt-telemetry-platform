package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Handler handles health check requests
type Handler struct {
	pool           *pgxpool.Pool
	mqttConnected  bool
	startTime      time.Time
}

// NewHandler creates a new health check handler
func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool:      pool,
		startTime: time.Now(),
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp string                 `json:"timestamp"`
	Uptime    string                 `json:"uptime"`
	Services  map[string]interface{} `json:"services"`
}

// ServeHTTP handles HTTP requests for health checks
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Check database
	dbHealthy := false
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err == nil {
		dbHealthy = true
	}

	// Check MQTT
	mqttHealthy := h.mqttConnected

	// Determine overall status
	overallStatus := "healthy"
	if !dbHealthy || !mqttHealthy {
		overallStatus = "degraded"
		if !dbHealthy && ! mqttHealthy {
			overallStatus = "unhealthy"
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusOK)
		}
	} else {
		w.WriteHeader(http.StatusOK)
	}

	uptime := time.Since(h. startTime).String()

	response := HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Uptime:    uptime,
		Services:  map[string]interface{}{
			"database": map[string]bool{"healthy": dbHealthy},
			"mqtt":     map[string]bool{"healthy": mqttHealthy},
		},
	}

	json.NewEncoder(w).Encode(response)
}

// SetMQTTStatus updates MQTT connection status
func (h *Handler) SetMQTTStatus(connected bool) {
	h.mqttConnected = connected
}