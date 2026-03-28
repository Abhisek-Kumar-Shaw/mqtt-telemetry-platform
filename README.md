# Next Gen Ingestion Service

IoT device telemetry ingestion service using MQTT and PostgreSQL.

## Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 12+
- MQTT Broker (Mosquitto)

### Build
```bash
cd /Users/abhisek/Desktop/GO-Project/POC_code
go mod tidy
go build -o bin/ingestion ./cmd/ingestion/main.go
```

### Configure Environment Variables
```bash
# Database
export DB_USER=iot_user
export DB_PASSWORD=iot_password
export DB_HOST=localhost
export DB_PORT=5432
export DB_NAME=iot_platform

# MQTT
export MQTT_BROKER_URL=tcp://localhost:1883
export MQTT_CLIENT_ID=nextgen-ingestion
export MQTT_TOPIC=devices/+/telemetry

# Logging
export LOG_LEVEL=info
export SERVER_PORT=8080
```

### Run
```bash
./bin/ingestion
```

## Health Check
```bash
curl http://localhost:8080/health
```

## Metrics
```bash
curl http://localhost:8080/metrics
```

## Architecture

- **cmd/ingestion/main.go** - Entry point
- **internal/mqtt/** - MQTT subscriber
- **internal/database/** - Database layer
- **pkg/config/** - Configuration management
- **pkg/errors/** - Error handling
- **pkg/health/** - Health checks
- **pkg/middleware/** - Metrics collection

## Docker

### Build Image
```bash
docker build -t ingestion:latest .
```

### Run with Docker Compose
```bash
docker-compose up -d
```

## Features

-  MQTT message ingestion
-  PostgreSQL time-series storage
-  Health checks & metrics
-  Structured logging
-  Graceful shutdown
-  Kubernetes-ready

## Configuration

See environment variables in Quick Start section.

## Production Deployment
Local development continues to use [docker-compose.yml](/Users/abhisek/Desktop/GO-Project/POC_code/docker-compose.yml), which starts the bundled `postgres` container.

For production with an external PostgreSQL database:

1. Edit [`.env.production`](/Users/abhisek/Desktop/GO-Project/POC_code/.env.production) and set the database credentials.
2. The production DB host is already set to `10.10.1.97`.
3. Fill the password on the `DB_PASSWORD=` line in [`.env.production`](/Users/abhisek/Desktop/GO-Project/POC_code/.env.production).
4. Start the production stack with:

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

The production compose file does not start a local `postgres` container. It uses the DB values from [`.env.production`](/Users/abhisek/Desktop/GO-Project/POC_code/.env.production) instead.

## Support

For configuration issues, check env vars in Quick Start section.
