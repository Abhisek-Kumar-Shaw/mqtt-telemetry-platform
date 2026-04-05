# Multi-stage build for Go application
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Ensure HTTPS and direct module fallback work reliably in the builder image.
RUN apk --no-cache add ca-certificates git

ENV GOPROXY=https://proxy.golang.org,direct \
    GOSUMDB=sum.golang.org

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN set -eux; \
    for attempt in 1 2 3; do \
        go mod download && exit 0; \
        echo "go mod download failed on attempt ${attempt}, retrying..."; \
        sleep 5; \
    done; \
    exit 1

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/ingestion ./cmd/ingestion/main.go

# Final stage - minimal runtime image
FROM alpine:latest

# Install ca-certificates for HTTPS and PostgreSQL client
RUN apk --no-cache add ca-certificates postgresql-client

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/bin/ingestion .
COPY schema.sql ./schema.sql
COPY seed.sql ./seed.sql
COPY migrations ./migrations
COPY scripts/run-migrations.sh ./run-migrations.sh
COPY scripts/docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./run-migrations.sh ./docker-entrypoint.sh

# Expose port if needed (for debugging/health checks)
EXPOSE 8080

# Environment variables defaults
ENV LOG_LEVEL=info \
    DB_HOST=postgres \
    DB_PORT=5432 \
    DB_USER=iot_user \
    DB_PASSWORD=iot_password \
    DB_NAME=iot_platform \
    DB_SSLMODE=disable \
    MQTT_BROKER_URL=tcp://localhost:1883 \
    MQTT_CLIENT_ID=nextgen-ingestion \
    LOAD_SAMPLE_DATA=false \
    RUN_DB_MIGRATIONS=true \
    SERVER_PORT=8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD pg_isready -h $DB_HOST -U $DB_USER -d $DB_NAME || exit 1

ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["./ingestion"]
