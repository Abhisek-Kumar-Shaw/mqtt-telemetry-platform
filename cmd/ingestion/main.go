package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/climatenextgen/POC_code/internal/database"
	"github.com/climatenextgen/POC_code/internal/mqtt"
	"github.com/climatenextgen/POC_code/pkg/config"
	apperrors "github.com/climatenextgen/POC_code/pkg/errors"
	"github.com/climatenextgen/POC_code/pkg/health"
	"github.com/climatenextgen/POC_code/pkg/migrations"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

func init() {
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetOutput(os.Stdout)
}

func main() {
	// ============================================
	// STEP 1: Load Configuration
	// ============================================
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set log level
	setLogLevel(cfg.Log.Level)
	log.Infof("Starting Next Gen Ingestion Service (v1.0.0)")
	log.Infof("Configuration loaded successfully")

	// ============================================
	// STEP 2: Connect to PostgreSQL
	// ============================================
	dbURL := cfg.Database.GetURL()
	log.Info("Connecting to PostgreSQL...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to create database pool: %v", apperrors.Wrap(err, apperrors.ErrCodeDatabase, "Database connection failed"))
	}
	defer pool.Close()
	log.Info("Connected to PostgreSQL successfully")

	// ============================================
	// STEP 2A: Run Database Migrations
	// ============================================
	log.Info("Running database migrations...")
	if err := migrations.Run(dbURL); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Info("Migrations completed successfully")

	// ============================================
	// STEP 3: Setup Health Check Handler
	// ============================================
	healthHandler := health.NewHandler(pool)

	// ============================================
	// STEP 4: Create MQTT Subscriber
	// ============================================
	log.Infof("Connecting to MQTT broker at %s...", cfg.MQTT.BrokerURL)
	subscriber, err := mqtt.NewSubscriber(cfg.MQTT.BrokerURL, cfg.MQTT.ClientID, pool, cfg.MQTT.Topic, log)
	if err != nil {
		log.Fatalf("Failed to create MQTT subscriber: %v", apperrors.Wrap(err, apperrors.ErrCodeMQTT, "MQTT connection failed"))
	}
	defer subscriber.Close()

	// Update health status when MQTT connects
	healthHandler.SetMQTTStatus(true)
	log.Infof("Connected to MQTT broker successfully")

	// ============================================
	// STEP 5: Setup HTTP Server for Health & Metrics
	// ============================================
	router := mux.NewRouter()
	router.Handle("/health", healthHandler).Methods("GET")
	router.Handle("/ready", healthHandler).Methods("GET")

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	go func() {
		log.Infof("Starting HTTP server on port %d", cfg.Server.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("HTTP server error: %v", err)
		}
	}()

	// ============================================
	// STEP 6: Setup Graceful Shutdown
	// ============================================
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Display startup banner
	log.Info("")
	log.Info("╔════════════════════════════════════════════╗")
	log.Info("║   NEXT GEN INGESTION SERVICE RUNNING       ║")
	log.Info("╠════════════════════════════════════════════╣")
	log.Infof("║ Topic: %-33s ║", cfg.MQTT.Topic)
	log.Infof("║ Broker: %-32s ║", cfg.MQTT.BrokerURL)
	log.Infof("║ Database: %-30s ║", cfg.Database.Host)
	log.Info("║                                            ║")
	log.Info("║ Listening for device telemetry...          ║")
	log.Info("╚════════════════════════════════════════════╝")
	log.Info("")

	// ============================================
	// STEP 7: Block Until Shutdown Signal
	// ============================================
	<-stop

	log.Info("")
	log.Info("Shutdown signal received, gracefully shutting down...")

	// Shutdown HTTP server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Errorf("HTTP server shutdown error: %v", err)
	}

	// Close MQTT connection
	subscriber.Close()
	log.Info("MQTT connection closed")

	// Close database connection
	pool.Close()
	log.Info("Database connection closed")

	log.Info("Ingestion service stopped gracefully")
}

// setLogLevel sets the logrus log level
func setLogLevel(level string) {
	switch level {
	case "debug":
		log.SetLevel(logrus.DebugLevel)
	case "info":
		log.SetLevel(logrus.InfoLevel)
	case "warn":
		log.SetLevel(logrus.WarnLevel)
	case "error":
		log.SetLevel(logrus.ErrorLevel)
	case "fatal":
		log.SetLevel(logrus.FatalLevel)
	default:
		log.SetLevel(logrus.InfoLevel)
	}
}
