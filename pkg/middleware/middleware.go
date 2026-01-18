package middleware

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// HTTP Request metrics
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// MQTT metrics
	mqttMessagesReceived = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mqtt_messages_received_total",
			Help: "Total number of MQTT messages received",
		},
		[]string{"topic"},
	)

	mqttMessagesProcessed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "mqtt_messages_processed_total",
			Help: "Total number of MQTT messages processed",
		},
		[]string{"topic", "status"},
	)

	// Database metrics
	databaseOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_operations_total",
			Help: "Total number of database operations",
		},
		[]string{"operation", "status"},
	)

	databaseOperationDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_operation_duration_seconds",
			Help:    "Database operation duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)

// Health status
type HealthStatus struct {
	Status   string            `json:"status"` // "healthy" or "unhealthy"
	Services map[string]string `json:"services"`
	Uptime   float64           `json:"uptime_seconds"`
}

var startTime = time.Now()

// GetHealth returns current health status
func GetHealth(dbHealthy bool, mqttConnected bool) HealthStatus {
	status := "healthy"
	if !dbHealthy || !mqttConnected {
		status = "degraded"
	}

	services := map[string]string{
		"database": "unknown",
		"mqtt":     "unknown",
	}

	if dbHealthy {
		services["database"] = "healthy"
	} else {
		services["database"] = "unhealthy"
	}

	if mqttConnected {
		services["mqtt"] = "healthy"
	} else {
		services["mqtt"] = "unhealthy"
	}

	return HealthStatus{
		Status:   status,
		Services: services,
		Uptime:   time.Since(startTime).Seconds(),
	}
}

// RecordHTTPRequest records HTTP request metrics
func RecordHTTPRequest(method, endpoint string, statusCode int, duration time.Duration) {
	httpRequestsTotal.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Inc()
	httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

// RecordMQTTMessageReceived records MQTT message received metric
func RecordMQTTMessageReceived(topic string) {
	mqttMessagesReceived.WithLabelValues(topic).Inc()
}

// RecordMQTTMessageProcessed records MQTT message processed metric
func RecordMQTTMessageProcessed(topic string, success bool) {
	status := "success"
	if !success {
		status = "failed"
	}
	mqttMessagesProcessed.WithLabelValues(topic, status).Inc()
}

// RecordDatabaseOperation records database operation metrics
func RecordDatabaseOperation(operation string, success bool, duration time.Duration) {
	status := "success"
	if !success {
		status = "failed"
	}
	databaseOperations.WithLabelValues(operation, status).Inc()
	databaseOperationDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

// SetupMetricsRoutes sets up Prometheus metrics routes
func SetupMetricsRoutes(router *mux.Router) {
	router.Handle("/metrics", promhttp.Handler())
}

// LoggingMiddleware logs HTTP requests and responses
func LoggingMiddleware(log interface {
	Infof(string, ...interface{})
	Errorf(string, ...interface{})
}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			duration := time.Since(start)
			log.Infof("HTTP %s %s %v", r.Method, r.RequestURI, duration)
		})
	}
}
