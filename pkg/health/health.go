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
	db            *pgxpool.Pool
	mqttConnected bool
}

// NewHandler creates a new health check handler
func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{
		db:            db,
		mqttConnected: false,
	}
}

// SetMQTTStatus sets MQTT connection status
func (h *Handler) SetMQTTStatus(connected bool) {
	h.mqttConnected = connected
}

// ServeHTTP handles health check HTTP requests
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	health := h.getHealth()

	statusCode := http.StatusOK
	if health.Status != "healthy" {
		statusCode = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(health)
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Services  map[string]ServiceInfo `json:"services"`
	Uptime    float64                `json:"uptime_seconds"`
	Timestamp string                 `json:"timestamp"`
}

// ServiceInfo represents individual service health
type ServiceInfo struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

func (h *Handler) getHealth() HealthResponse {
	status := "healthy"
	services := make(map[string]ServiceInfo)

	// Check database
	dbStatus := h.checkDatabase()
	services["database"] = dbStatus
	if dbStatus.Status != "healthy" {
		status = "degraded"
	}

	// Check MQTT
	mqttStatus := h.checkMQTT()
	services["mqtt"] = mqttStatus
	if mqttStatus.Status != "healthy" {
		status = "degraded"
	}

	return HealthResponse{
		Status:    status,
		Services:  services,
		Uptime:    0, // Will be set by caller if needed
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

func (h *Handler) checkDatabase() ServiceInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		return ServiceInfo{
			Status:  "unhealthy",
			Message: "Database ping failed: " + err.Error(),
		}
	}
	return ServiceInfo{Status: "healthy"}
}

func (h *Handler) checkMQTT() ServiceInfo {
	if h.mqttConnected {
		return ServiceInfo{Status: "healthy"}
	}
	return ServiceInfo{
		Status:  "unhealthy",
		Message: "MQTT broker disconnected",
	}
}
