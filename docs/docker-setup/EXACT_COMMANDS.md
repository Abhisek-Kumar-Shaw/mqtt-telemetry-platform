# 🎯 Exact Commands & Expected Output

## Your Exact Testing Path

### Step 1: Navigate to Project
```bash
cd /path/to/POC_code
ls -la
```

**Expected to see:**
```
docker-compose.yml  ✓
Dockerfile          ✓
schema.sql          ✓
mosquitto.conf      ✓
cmd/                ✓
internal/           ✓
kubernetes/         ✓
docs/               ✓
```

---

### Step 2: Build Docker Image

**Command:**
```bash
docker build -t ingestion:latest .
```

**Expected output (takes 2-3 minutes):**
```
[+] Building 123.4s (13/13) FINISHED
 => [internal] load build definition from Dockerfile
 => => transferring dockerfile: 48B
 => [internal] load .dockerignore
 => [internal] load metadata for docker.io/library/golang:1.21-alpine
 => [builder 1/6] FROM docker.io/library/golang:1.21-alpine
 => [builder 2/6] WORKDIR /app
 => [builder 3/6] COPY go.mod go.sum ./
 => [builder 4/6] RUN go mod download
 => [builder 5/6] COPY . .
 => [builder 6/6] RUN CGO_ENABLED=0 GOOS=linux go build...
 => [stage-1 2/3] COPY ca-certificates from builder
 => [stage-1 3/3] COPY --from=builder /app/bin/ingestion .
 => exporting to docker image
 => => naming to docker.io/library/ingestion:latest

Successfully tagged ingestion:latest
```

**Verify image created:**
```bash
docker images | grep ingestion
```

**Expected:**
```
ingestion           latest    abc123def456    1 minute ago    15MB
```

---

### Step 3: Start Services

**Command:**
```bash
docker-compose up -d
```

**Expected output:**
```
Creating network "poc_code_iot-network" with driver "bridge"
Creating iot-postgres ... done
Creating mosquitto ... done
Creating ingestion ... done
```

⏳ Wait 15-20 seconds for services to initialize...

---

### Step 4: Verify All Running

**Command:**
```bash
docker-compose ps
```

**Expected output:**
```
NAME                COMMAND                  SERVICE             STATUS              PORTS
ingestion           "./ingestion"            ingestion           Up About a minute   
mosquitto           "/docker-entrypoint.s…   mosquitto           Up About a minute   0.0.0.0:1883->1883/tcp, 0.0.0.0:9001->9001/tcp
iot-postgres        "docker-entrypoint.s…   postgres            Up About a minute   0.0.0.0:5432->5432/tcp
```

✅ All should say "Up" - if any say "Exited", check logs!

---

### Step 5: Check Application Logs

**Command:**
```bash
docker-compose logs ingestion
```

**Expected output (GOOD):**
```
ingestion  | INFO  Starting Next Gen Ingestion Service
ingestion  | INFO  Building Database URL
ingestion  | INFO  Connecting to database...
ingestion  | INFO  Connected to database successfully
ingestion  | INFO  Connecting to MQTT broker...
ingestion  | INFO  Connected to MQTT broker
ingestion  | INFO  Subscribing to MQTT topic: devices/+/telemetry
ingestion  | INFO  Subscribed successfully
```

**Expected output (BAD - means something wrong):**
```
ingestion  | ERROR: connection refused
ingestion  | ERROR: cannot connect to postgres
```
→ If you see errors, wait another 10 seconds and check logs again

---

### Step 6: Check Database

**Command:**
```bash
docker exec iot-postgres psql -U iot_user -d iot_platform -c "\dt"
```

**Expected output:**
```
              List of relations
 Schema |      Name      | Type  |  Owner
--------+----------------+-------+---------
 public | telemetry      | table | iot_user
(1 row)
```

✅ If you see "telemetry" table = database initialized correctly!

---

### Step 7: Test MQTT - Subscribe

**Terminal 1 - Run this:**
```bash
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry
```

**Expected:** 
```
(waiting for messages...)
(cursor blinking - it's listening)
```

✅ Leave this running and open another terminal...

---

### Step 8: Test MQTT - Publish

**Terminal 2 - Run this:**
```bash
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5,"humidity":60}'
```

**Expected output in Terminal 2:**
```
(command completes immediately - no output)
```

**Expected output in Terminal 1 (subscriber):**
```
{"temp":25.5,"humidity":60}
```

✅ If you see the message = MQTT working!

---

### Step 9: Verify Data in Database

**Command:**
```bash
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry"
```

**Expected output:**
```
 id | device_id |  timestamp   | temperature | humidity | pressure | co2 |         created_at
----+-----------+--------------+-----+----------+------+---+--
  1 | sensor1   | 1672686789   | 25.5        | 60       |          |     | 2026-01-03 10:30:45.123
(1 row)
```

✅ If you see data = COMPLETE SUCCESS!

---

## Full Command Sequence (Copy-Paste Ready)

```bash
# 1. Navigate
cd /path/to/POC_code

# 2. Build image (takes 2-3 min)
docker build -t ingestion:latest .

# 3. Start services
docker-compose up -d

# 4. Wait 20 seconds for initialization...
sleep 20

# 5. Check status
docker-compose ps

# 6. Check logs
docker-compose logs ingestion

# 7. Verify database
docker exec iot-postgres psql -U iot_user -d iot_platform -c "\dt"

# 8. Test MQTT subscribe (open in terminal 1)
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry

# 9. Test MQTT publish (open in terminal 2)
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5,"humidity":60}'

# 10. Check data (in terminal 3)
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry"
```

---

## Success Indicators

### Indicator 1: Image Built ✓
```bash
docker images | grep ingestion
# Should show: ingestion  latest  xxxxx
```

### Indicator 2: Services Running ✓
```bash
docker-compose ps
# All should say "Up"
```

### Indicator 3: Ingestion Connected ✓
```bash
docker-compose logs ingestion | grep "Connected\|Subscribed"
# Should show: "Connected to database successfully"
#              "Subscribed successfully"
```

### Indicator 4: Database Has Table ✓
```bash
docker exec iot-postgres psql -U iot_user -d iot_platform -c "\dt"
# Should show: telemetry table
```

### Indicator 5: Data Flowing ✓
```bash
# Publish message
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5}'

# Check database
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT COUNT(*) FROM telemetry"
# Should show count increased
```

---

## If It Fails at Any Step

### Build fails?
```bash
# Make sure you're in the right directory
pwd
# Should end with: POC_code

# Check Dockerfile exists
ls -la Dockerfile

# Try again
docker build -t ingestion:latest .
```

### Compose won't start?
```bash
# Check docker-compose.yml exists
ls -la docker-compose.yml

# Check file is valid
docker-compose config

# Try again
docker-compose up -d
```

### Ingestion won't connect to DB?
```bash
# This is normal! Postgres takes 15-20 seconds to initialize
# Wait and check again
sleep 20
docker-compose logs ingestion

# If still failing, check postgres
docker-compose logs postgres
```

### MQTT test fails?
```bash
# Make sure mosquitto is running
docker-compose ps | grep mosquitto

# Try with explicit localhost
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry

# If port error, make sure port 1883 is not in use
lsof -i :1883
```

### Data not in database?
```bash
# 1. Make sure you published a message
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5}'

# 2. Wait a moment for ingestion to process
sleep 2

# 3. Check database
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT COUNT(*) FROM telemetry"

# 4. Check ingestion logs for errors
docker-compose logs ingestion
```

---

## Final Verification Command

```bash
# Run this to verify everything is working
echo "=== Checking Services ===" && \
docker-compose ps && \
echo -e "\n=== Checking Ingestion Logs ===" && \
docker-compose logs ingestion | tail -5 && \
echo -e "\n=== Checking Database ===" && \
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT COUNT(*) as total_records FROM telemetry" && \
echo -e "\n=== ALL SYSTEMS OPERATIONAL ===" 
```

**If this shows:**
- ✅ All services "Up"
- ✅ No errors in logs
- ✅ Database count shown

**THEN YOU'RE READY! 🎉**

---

## Next: Keep Services Running

```bash
# View live logs
docker-compose logs -f ingestion

# Keep monitoring for any errors
# Publish more test messages
# Data should keep flowing

# To stop everything
docker-compose down

# To start again
docker-compose up -d
```

---

**Now: Follow these exact commands on your VM!** 🚀
