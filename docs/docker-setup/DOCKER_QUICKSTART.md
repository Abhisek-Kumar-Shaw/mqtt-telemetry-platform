 # 🚀 Quick Docker Compose Setup - Step by Step

## Current Status
✅ Code pulled from git to VM
✅ Docker installed
❓ Next: Run with docker-compose

---

## Step 1: Verify Docker Installation

```bash
# Check Docker version
docker --version

# Check Docker Compose version
docker-compose --version

# Expected output:
# Docker version 20.10.x or higher
# Docker Compose version 2.x or higher
```

---

## Step 2: Navigate to Your Project

```bash
cd /path/to/POC_code
# or wherever you pulled the code

# Verify files are there
ls -la
# Should see: docker-compose.yml, Dockerfile, schema.sql, mosquitto.conf, etc.
```

---

## Step 3: Build Docker Image

```bash
# Build the Docker image
docker build -t ingestion:latest .

# This will:
# 1. Download Go compiler
# 2. Compile your Go code
# 3. Create Docker image
# Takes: 2-3 minutes first time
# (cached after, so 10-20 seconds next time)

# Verify image was created
docker images | grep ingestion
# Should show: ingestion  latest  xxxxx  2 minutes ago
```

---

## Step 4: Start Services with Docker Compose

```bash
# Start all services (postgres, mosquitto, ingestion)
docker-compose up -d

# The -d means "detached" (runs in background)
# Without -d: shows logs in terminal (Ctrl+C to stop)

# Expected output:
# Creating iot-postgres  ... done
# Creating mosquitto     ... done
# Creating ingestion     ... done
```

---

## Step 5: Verify Services Are Running

```bash
# Check all containers
docker-compose ps

# Expected output:
# NAME              STATUS           PORTS
# iot-postgres      Up 1 minute      5432/tcp
# mosquitto         Up 1 minute      1883/tcp, 9001/tcp
# ingestion         Up 1 minute      (no ports)

# All should show "Up X minutes"
```

---

## Step 6: Check Logs

```bash
# View logs from all services
docker-compose logs

# View logs from specific service
docker-compose logs postgres      # Database logs
docker-compose logs mosquitto     # MQTT logs
docker-compose logs ingestion     # Your app logs

# Follow logs in real-time (live)
docker-compose logs -f ingestion

# Expected to see:
# "Connected to database successfully"
# "Subscribed to devices/+/telemetry"
# No error messages
```

---

## Step 7: Test Database Connection

```bash
# Connect to postgres
docker exec iot-postgres psql -U iot_user -d iot_platform

# Inside psql, run:
\dt
# Should show tables

SELECT COUNT(*) FROM telemetry;
# Should show count (0 if no data yet)

# Exit psql
\q
```

---

## Step 8: Test MQTT Broker

```bash
# Subscribe to MQTT topic (will wait for messages)
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry

# In another terminal, publish a test message:
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5,"humidity":60}'

# You should see the message in the first terminal!
```

---

## Step 9: Verify Data in Database

```bash
# After publishing MQTT message, check database
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry;"

# Should show the data you published!
```

---

## Common Commands You'll Need

```bash
# Start services
docker-compose up -d

# Stop services (keeps containers)
docker-compose stop

# Stop and remove containers
docker-compose down

# View real-time logs
docker-compose logs -f ingestion

# Restart a service
docker-compose restart ingestion

# View all containers
docker ps

# Execute command in container
docker exec container-name command

# Kill a container (simulate crash)
docker kill ingestion

# See if docker-compose restarts it
docker-compose logs -f ingestion
# Should automatically restart!
```

---

## If Something Goes Wrong

### Containers not starting?
```bash
# Check what went wrong
docker-compose logs

# Look for error messages
# Common issues:
# - Port already in use
# - Image build failed
# - Database initialization failed
```

### Port already in use?
```bash
# Find what's using the port
lsof -i :5432        # PostgreSQL
lsof -i :1883        # MQTT
lsof -i :9001        # MQTT WebSocket

# Stop the process or change port in docker-compose.yml
```

### Database won't start?
```bash
# Check postgres logs
docker-compose logs postgres

# Usually takes 10-20 seconds to start
# Wait a bit and try again

docker-compose logs postgres
```

### Still not working?
```bash
# Nuclear option: start fresh
docker-compose down -v    # -v removes volumes (clears data!)
docker system prune        # Clean up old images
docker-compose up -d       # Start fresh
```

---

## Testing Workflow

### Test 1: Services Running?
```bash
docker-compose ps
# All should be "Up"
```

### Test 2: Database Ready?
```bash
docker-compose logs postgres | grep "database system is ready"
```

### Test 3: Can Connect to Database?
```bash
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT 1"
# Should return: 1
```

### Test 4: MQTT Broker Running?
```bash
docker-compose logs mosquitto | grep "listening"
```

### Test 5: Ingestion Connected?
```bash
docker-compose logs ingestion | grep "Connected\|Subscribed"
```

### Test 6: Data Flowing?
```bash
# Publish message
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5}'

# Check database
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT COUNT(*) FROM telemetry"
# Should increase by 1
```

---

## Expected Output Timeline

```
0 sec:  docker-compose up -d
        Creating iot-postgres ... done
        Creating mosquitto ... done
        Creating ingestion ... done

5 sec:  Postgres starting...
10 sec: MQTT broker starting...
15 sec: Ingestion connecting to postgres... 
20 sec: Ingestion subscribing to MQTT...
25 sec: ✅ ALL RUNNING AND READY!

docker-compose logs ingestion
ingestion_1  | INFO  Starting Next Gen Ingestion Service
ingestion_1  | INFO  Building Database URL
ingestion_1  | INFO  Connecting to database...
ingestion_1  | INFO  Connected to database successfully
ingestion_1  | INFO  Connecting to MQTT broker...
ingestion_1  | INFO  Connected to MQTT broker
ingestion_1  | INFO  Subscribed to: devices/+/telemetry
```

---

## Next Steps After Verify Everything Works

1. **Monitor in real-time:**
   ```bash
   docker-compose logs -f ingestion
   ```

2. **Publish test data:**
   ```bash
   docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5,"humidity":60}'
   ```

3. **Check it's saved:**
   ```bash
   docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry LIMIT 5"
   ```

4. **Test crash recovery:**
   ```bash
   docker kill ingestion
   # Watch logs
   docker-compose logs -f ingestion
   # Should restart automatically!
   ```

---

## Troubleshooting Quick Reference

| Issue | Check | Fix |
|-------|-------|-----|
| "docker: command not found" | Docker installed? | Install Docker |
| "port 5432 already in use" | What's using it? | Change port in docker-compose.yml |
| "image not found" | Ran `docker build`? | Run: `docker build -t ingestion:latest .` |
| "containers won't start" | Check logs | `docker-compose logs` |
| "database errors" | Wait longer? | Give postgres 15-20 seconds to initialize |
| "MQTT not connecting" | Broker running? | `docker-compose logs mosquitto` |
| "No data in database" | Data published? | Try publishing test message manually |

---

## Success Checklist

- [ ] `docker --version` returns a version
- [ ] `docker-compose --version` returns a version
- [ ] `docker build -t ingestion:latest .` completes successfully
- [ ] `docker-compose up -d` shows "done"
- [ ] `docker-compose ps` shows all containers "Up"
- [ ] `docker-compose logs ingestion` shows "Connected to database"
- [ ] `docker-compose logs ingestion` shows "Subscribed to devices/+/telemetry"
- [ ] Can connect to postgres and see tables
- [ ] Can publish MQTT message
- [ ] Can see data in database

---

## Quick Copy-Paste Command Sequence

```bash
# Build
docker build -t ingestion:latest .

# Start
docker-compose up -d

# Wait 20 seconds for services to initialize...

# Verify
docker-compose ps

# Check ingestion logs
docker-compose logs ingestion

# Test MQTT (in terminal 1)
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry

# Test MQTT publish (in terminal 2)
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5,"humidity":60}'

# Check database
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry"
```

---

**Now: Follow steps 1-9 on your VM! 🚀**
