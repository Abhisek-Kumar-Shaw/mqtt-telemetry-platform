package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration
type Config struct {
	// Database
	Database DatabaseConfig
	// MQTT
	MQTT MQTTConfig
	// Logging
	Log LogConfig
	// Server
	Server ServerConfig
}

// DatabaseConfig holds database connection settings
type DatabaseConfig struct {
	User            string
	Password        string
	Host            string
	Port            string
	Name            string
	URL             string // Full connection string if provided
	MaxConnections  int
	MinConnections  int
	MaxConnLifetime int // minutes
	MaxIdleTime     int // minutes
}

// MQTTConfig holds MQTT broker settings
type MQTTConfig struct {
	BrokerURL      string
	ClientID       string
	Username       string
	Password       string
	Topic          string
	QoS            byte
	ConnectTimeout int // seconds
	KeepAlive      int // seconds
	MaxReconnect   int // seconds
}

// LogConfig holds logging settings
type LogConfig struct {
	Level string // debug, info, warn, error, fatal
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Port int
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Database: loadDatabaseConfig(),
		MQTT:     loadMQTTConfig(),
		Log:      loadLogConfig(),
		Server:   loadServerConfig(),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

func loadDatabaseConfig() DatabaseConfig {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL != "" {
		return DatabaseConfig{
			URL:             dbURL,
			MaxConnections:  25,
			MinConnections:  5,
			MaxConnLifetime: 60,
			MaxIdleTime:     30,
		}
	}

	return DatabaseConfig{
		User:            getEnv("DB_USER", "iot_user"),
		Password:        getEnv("DB_PASSWORD", "iot_password"),
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            getEnv("DB_PORT", "5432"),
		Name:            getEnv("DB_NAME", "iot_platform"),
		MaxConnections:  getEnvInt("DB_MAX_CONNS", 25),
		MinConnections:  getEnvInt("DB_MIN_CONNS", 5),
		MaxConnLifetime: getEnvInt("DB_MAX_CONN_LIFETIME", 60),
		MaxIdleTime:     getEnvInt("DB_MAX_IDLE_TIME", 30),
	}
}

func loadMQTTConfig() MQTTConfig {
	return MQTTConfig{
		BrokerURL:      getEnv("MQTT_BROKER_URL", "tcp://localhost:1883"),
		ClientID:       getEnv("MQTT_CLIENT_ID", "nextgen-ingestion"),
		Username:       os.Getenv("MQTT_USERNAME"),
		Password:       os.Getenv("MQTT_PASSWORD"),
		Topic:          getEnv("MQTT_TOPIC", "devices/+/telemetry"),
		QoS:            byte(getEnvInt("MQTT_QOS", 0)),
		ConnectTimeout: getEnvInt("MQTT_CONNECT_TIMEOUT", 10),
		KeepAlive:      getEnvInt("MQTT_KEEP_ALIVE", 30),
		MaxReconnect:   getEnvInt("MQTT_MAX_RECONNECT", 5),
	}
}

func loadLogConfig() LogConfig {
	return LogConfig{
		Level: getEnv("LOG_LEVEL", "info"),
	}
}

func loadServerConfig() ServerConfig {
	return ServerConfig{
		Port: getEnvInt("SERVER_PORT", 8080),
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	// Validate Database
	if c.Database.URL == "" {
		if c.Database.User == "" || c.Database.Password == "" || c.Database.Host == "" {
			return fmt.Errorf("database configuration is incomplete: missing user, password, or host")
		}
	}

	// Validate MQTT
	if c.MQTT.BrokerURL == "" {
		return fmt.Errorf("MQTT broker URL is required")
	}
	if c.MQTT.Topic == "" {
		return fmt.Errorf("MQTT topic is required")
	}

	// Validate Log Level
	validLevels := []string{"debug", "info", "warn", "error", "fatal"}
	level := strings.ToLower(c.Log.Level)
	found := false
	for _, v := range validLevels {
		if level == v {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("invalid log level: %s (must be one of %v)", c.Log.Level, validLevels)
	}

	return nil
}

// GetDatabaseURL returns the full database connection URL
func (c *DatabaseConfig) GetURL() string {
	if c.URL != "" {
		return c.URL
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.User, c.Password, c.Host, c.Port, c.Name)
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
