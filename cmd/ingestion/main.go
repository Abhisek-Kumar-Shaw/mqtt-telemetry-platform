package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/climatenextgen/POC_code/internal/config"
	"github.com/climatenextgen/POC_code/internal/database"
	"github.com/climatenextgen/POC_code/internal/database/repositories"
	"github.com/climatenextgen/POC_code/internal/mqtt"
	"github.com/climatenextgen/POC_code/internal/mqtt/handlers"
	"github.com/climatenextgen/POC_code/internal/mqtt/router"
	"github.com/climatenextgen/POC_code/pkg/health"
	"github.com/climatenextgen/POC_code/pkg/logger"
	"github.com/gorilla/mux"
)

func main() {
	// ============================================
	// STEP 1: Load Configuration
	// ============================================
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// ============================================
	// STEP 2: Setup Logger
	// ============================================
	log := logger.NewLogger(cfg.Log.Level)
	log.Infof("Starting Next Gen Ingestion Service (v2.0.0)")
	log.Infof("Log level: %s", cfg.Log.Level)

	// ============================================
	// STEP 3: Connect to PostgreSQL
	// ============================================
	log.Infof("Connecting to PostgreSQL...")
	dbURL := cfg.Database.GetURL()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to create database pool: %v", err)
	}
	defer pool.Close()
	log.Infof("✓ Connected to PostgreSQL successfully")

	// ============================================
	// STEP 4: Initialize Repositories
	// ============================================
	log.Infof("Initializing repositories...")

	// Hierarchy repositories
	gatewayRepo := repositories.NewGatewayRepository(pool)

	// Device repositories
	meterRepo := repositories.NewMeterRepository(pool)
	optimizerRepo := repositories.NewOptimizerRepository(pool)

	// Telemetry repositories
	telemetryMainPhaseRepo := repositories.NewTelemetryMainPhaseRepository(pool, log)
	telemetryMainTotalRepo := repositories.NewTelemetryMainTotalRepository(pool, log)
	telemetry1PhaseRepo := repositories.NewTelemetry1PhaseRepository(pool, log)
	telemetry3PhasePhaseRepo := repositories.NewTelemetry3PhasePhaseRepository(pool, log)
	telemetry3PhaseTotalRepo := repositories.NewTelemetry3PhaseTotalRepository(pool, log)
	telemetrySchneiderPhaseRepo := repositories.NewTelemetrySchneiderPhaseRepository(pool, log)
	telemetrySchneiderTotalRepo := repositories.NewTelemetrySchneiderTotalRepository(pool, log)
	telemetryGatewayRepo := repositories.NewTelemetryGatewayRepository(pool, log)
	telemetryOptimizerRepo := repositories.NewTelemetryOptimizerRepository(pool, log)

	// Boot repository
	bootRepo := repositories.NewGatewayBootRepository(pool, log)

	log.Infof("✓ Repositories initialized")

	// ============================================
	// STEP 5: Initialize Handlers
	// ============================================
	log.Infof("Initializing MQTT handlers...")

	meterMainHandler := handlers.NewMeterMainHandler(
		telemetryMainPhaseRepo, telemetryMainTotalRepo, meterRepo, log,
	)

	meter1PhaseHandler := handlers.NewMeter1PhaseHandler(
		telemetry1PhaseRepo, meterRepo, log,
	)

	meter3PhaseHandler := handlers.NewMeter3PhaseHandler(
		telemetry3PhasePhaseRepo, telemetry3PhaseTotalRepo, meterRepo, log,
	)

	meterSchneiderHandler := handlers.NewMeterSchneiderHandler(
		telemetrySchneiderPhaseRepo, telemetrySchneiderTotalRepo, meterRepo, log,
	)

	gatewayHandler := handlers.NewGatewayHandler(
		telemetryGatewayRepo, telemetryOptimizerRepo, optimizerRepo, gatewayRepo, log,
	)

	// Boot handler will be initialized after subscriber is created
	var bootHandler *handlers.BootHandler

	log.Infof("✓ Handlers initialized")

	// ============================================
	// STEP 6: Initialize Topic Router
	// ============================================
	log.Infof("Initializing topic router...")

	topicRouter := router.NewTopicRouter(
		meterMainHandler,
		meter1PhaseHandler,
		meter3PhaseHandler,
		meterSchneiderHandler,
		gatewayHandler,
		bootHandler,
		log,
	)

	log.Infof("✓ Topic router initialized")

	// ============================================
	// STEP 7: Create MQTT Subscriber
	// ============================================
	log.Infof("Connecting to MQTT broker at %s...", cfg.MQTT.BrokerURL)

	subscriber, err := mqtt.NewSubscriber(cfg.MQTT.BrokerURL, cfg.MQTT.ClientID, topicRouter, log)
	if err != nil {
		log.Fatalf("Failed to create MQTT subscriber: %v", err)
	}
	defer subscriber.Close()

	// Initialize Boot Handler before subscribing so boot topics cannot race a nil handler.
	bootHandler = handlers.NewBootHandler(
		pool, bootRepo, gatewayRepo, meterRepo, subscriber.GetMQTTClient(), log,
	)
	topicRouter.SetBootHandler(bootHandler)

	log.Infof("✓ Boot handler initialized")

	// Subscribe to topics
	if err := subscriber.Subscribe(); err != nil {
		log.Fatalf("Failed to subscribe to MQTT topics: %v", err)
	}

	log.Infof("✓ Connected to MQTT broker and subscribed to topics")

	// ============================================
	// STEP 8: Setup Health Check Handler
	// ============================================
	healthHandler := health.NewHandler(pool)
	healthHandler.SetMQTTStatus(subscriber.IsConnected())

	// ============================================
	// STEP 9: Setup HTTP Server for Health Checks
	// ============================================
	httpRouter := mux.NewRouter()
	httpRouter.Handle("/health", healthHandler).Methods("GET")
	httpRouter.Handle("/ready", healthHandler).Methods("GET")

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: httpRouter,
	}

	// Start HTTP server in a goroutine
	go func() {
		log.Infof("Starting HTTP server on port %d", cfg.Server.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("HTTP server error: %v", err)
		}
	}()

	// ============================================
	// STEP 10: Display Banner
	// ============================================
	displayBanner(cfg)

	// ============================================
	// STEP 11: Setup Graceful Shutdown
	// ============================================
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Block until shutdown signal received
	<-stop

	log.Infof("")
	log.Infof("Shutdown signal received, gracefully shutting down...")

	// Shutdown HTTP server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Errorf("HTTP server shutdown error: %v", err)
	}

	// Close MQTT subscriber
	subscriber.Close()
	log.Infof("MQTT connection closed")

	// Close database connection
	pool.Close()
	log.Infof("Database connection closed")

	log.Infof("✓ Ingestion service stopped gracefully")
}

func displayBanner(cfg *config.Config) {
	log := logger.NewLogger(cfg.Log.Level)

	log.Infof("")
	log.Infof("╔════════════════════════════════��═══════════════════════════════╗")
	log.Infof("║                                                                ║")
	log.Infof("║     NEXT GEN INGESTION SERVICE RUNNING (v2.0.0)                ║")
	log.Infof("║                                                                ║")
	log.Infof("╠════════════════════════════════════════════════════════════════╣")
	log.Infof("║                                                                ║")
	log.Infof("║  MQTT Topics Subscribed:                                       ║")
	log.Infof("║    ✓ gt/sub/+/m0  (Main Meter)                                 ║")
	log.Infof("║    ✓ gt/sub/+/m1  (Single-Phase Meter)                         ║")
	log.Infof("║    ✓ gt/sub/+/m2  (Schneider Meter)                            ║")
	log.Infof("║    ✓ gt/sub/+/m3  (Three-Phase Meter)                          ║")
	log.Infof("║    ✓ gt/sub/+/gateway                                          ║")
	log.Infof("║    ✓ gt/sub/+/boot                                             ║")
	log.Infof("║    ✓ gt/sub/+/conf_ack                                         ║")
	log.Infof("║                                                                ║")
	log.Infof("║  MQTT Broker: %-56s ║", cfg.MQTT.BrokerURL)
	log.Infof("║  Database:     %-56s ║", cfg.Database.Host)
	log.Infof("║  HTTP Port:   %-56d ║", cfg.Server.Port)
	log.Infof("║                                                                ║")
	log.Infof("║  Status:  Listening for device & meter telemetry...            ║")
	log.Infof("║                                                                ║")
	log.Infof("╚════════════════════════════════════════════════════════════════╝")
	log.Infof("")
}
