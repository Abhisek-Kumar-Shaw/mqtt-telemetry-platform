package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/climatenextgen/POC_code/internal/database"
	"github.com/climatenextgen/POC_code/internal/mqtt"
	"github.com/climatenextgen/POC_code/pkg/logger"
)

func main() {
	// Set log level from env
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	logger.SetLevel(logLevel)

	logger.Info("🚀 Starting Next Gen Ingestion Service")

	// ============================================
	// STEP 1: Build Database URL
	// ============================================
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		user := os.Getenv("DB_USER")
		if user == "" {
			user = "iot_user"
		}
		pass := os.Getenv("DB_PASSWORD")
		if pass == "" {
			pass = "iot_password"
		}
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "5432"
		}
		dbname := os.Getenv("DB_NAME")
		if dbname == "" {
			dbname = "iot_platform"
		}
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, dbname)
	}

	logger.Infof("📊 Database:  %s (password masked)", maskPassword(dbURL))

	// ============================================
	// STEP 2: Get MQTT Configuration
	// ============================================
	brokerURL := os.Getenv("MQTT_BROKER")
	if brokerURL == "" {
		brokerURL = "tcp://localhost:1883"
	}
	logger.Infof("🌐 MQTT Broker: %s", brokerURL)

	clientID := os.Getenv("MQTT_CLIENT_ID")
	if clientID == "" {
		clientID = "nextgen-ingestion"
	}
	logger.Infof("🔐 MQTT Client ID: %s", clientID)

	topic := os.Getenv("MQTT_TOPIC")
	println("MQTT_TOPIC:", topic)
	if topic == "" {
		topic = "devices"
	}
	logger.Infof("📡 MQTT Topic: %s", topic)

	// ============================================
	// STEP 3: Connect to PostgreSQL with Pool
	// ============================================
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	logger.Info("🔗 Connecting to PostgreSQL...")
	pool, err := database.NewPool(ctx, dbURL) // ✅ USE THE NEW FUNCTION
	if err != nil {
		logger.Fatalf("❌ Failed to create database pool: %v", err)
	}
	defer pool.Close()

	logger.Info("✅ Connected to PostgreSQL successfully")

	// ============================================
	// STEP 4: Create MQTT Subscriber
	// ============================================
	logger.Info("🔗 Connecting to MQTT broker...")
	subscriber, err := mqtt.NewSubscriber(brokerURL, clientID, pool, topic)
	if err != nil {
		logger.Fatalf("❌ Failed to create MQTT subscriber: %v", err)
	}
	defer subscriber.Close()

	// ============================================
	// STEP 5: Setup Graceful Shutdown
	// ============================================
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Display startup banner
	logger.Info("")
	logger.Info("╔════════════════════════════════════════════╗")
	logger.Info("║   NEXT GEN INGESTION SERVICE RUNNING       ║")
	logger.Info("╠════════════════════════════════════════════╣")
	logger.Info(fmt.Sprintf("║ 📡 Topic: %-33s ║", topic))
	logger.Info(fmt.Sprintf("║ 🌐 Broker: %-32s ║", brokerURL))
	logger.Info(fmt.Sprintf("║ 📊 Database: %-30s ║", "iot_platform"))
	logger.Info("║                                            ║")
	logger.Info("║ Listening for device telemetry...          ║")
	logger.Info("╚════════════════════════════════════════════╝")
	logger.Info("")

	// ============================================
	// STEP 6: Block Until Shutdown Signal
	// ============================================
	<-stop

	logger.Info("")
	logger.Info("🛑 Shutdown signal received")
	logger.Info("🔌 Closing connections...")
	time.Sleep(100 * time.Millisecond) // Allow final logs to flush
	logger.Info("✅ Ingestion service stopped gracefully")
}

// maskPassword masks the database password in URL for logging
func maskPassword(dbURL string) string {
	// Simple implementation:  find and mask password
	// Format: postgres://user:password@host:port/db
	if len(dbURL) < 20 {
		return "***"
	}
	// Return first 30 chars + ...  to hide password
	if len(dbURL) > 50 {
		return dbURL[:30] + "..." + dbURL[len(dbURL)-10:]
	}
	return dbURL[:20] + "***"
}
