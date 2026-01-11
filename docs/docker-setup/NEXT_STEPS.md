# ⚡ Your Next Actions - Docker Testing Setup

## What You Have Now ✅
- Code pulled to VM from git
- Docker installed on VM
- Ready to go!

---

## What You Do Next (3 Simple Steps)

### Step 1: Build Docker Image
```bash
cd /path/to/POC_code

docker build -t ingestion:latest .
```
**Time:** ~2-3 minutes  
**What happens:** Compiles your Go code into a Docker image

---

### Step 2: Start Services
```bash
docker-compose up -d
```
**Time:** ~20-30 seconds  
**What happens:** Starts PostgreSQL, Mosquitto, and your ingestion app

---

### Step 3: Verify It Works
```bash
# Check if running
docker-compose ps

# View logs
docker-compose logs ingestion
```
**What to see:**
- "Connected to database successfully"
- "Subscribed to devices/+/telemetry"
- No error messages

---

## Then Test Data Flow

### Test 1: Publish MQTT Message
**Terminal 1 - Subscribe:**
```bash
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry
```
**Keep this running, now open Terminal 2**

**Terminal 2 - Publish:**
```bash
docker exec mosquitto mosquitto_pub -h localhost -t devices/sensor1/telemetry -m '{"temp":25.5,"humidity":60}'
```
**You should see the message appear in Terminal 1! ✅**

### Test 2: Check Database
```bash
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry"
```
**You should see the data you published! ✅**

---

## Quick Reference Commands

| Command | What It Does |
|---------|-------------|
| `docker build -t ingestion:latest .` | Build Docker image |
| `docker-compose up -d` | Start all services |
| `docker-compose stop` | Stop services |
| `docker-compose down` | Stop and remove containers |
| `docker-compose ps` | See all running containers |
| `docker-compose logs ingestion` | See app logs |
| `docker-compose logs -f ingestion` | Follow app logs (live) |
| `docker kill ingestion` | Crash the app (watch it restart) |

---

## If Something Fails

### Check logs first!
```bash
docker-compose logs

# See specific service
docker-compose logs postgres
docker-compose logs mosquitto
docker-compose logs ingestion
```

### Common Issues:

| Issue | Fix |
|-------|-----|
| Image won't build | Make sure you're in POC_code folder |
| Port 5432 in use | Change port in docker-compose.yml or stop other postgres |
| Containers won't start | `docker-compose logs` - read error message |
| Ingestion won't connect | Wait 15-20 seconds for postgres to initialize |
| Data not appearing | Check if mosquitto_sub is subscribing |

---

## Success = This Output

```
$ docker-compose ps
NAME              STATUS           PORTS
iot-postgres      Up 2 minutes     5432/tcp
mosquitto         Up 2 minutes     1883/tcp, 9001/tcp
ingestion         Up 2 minutes

$ docker-compose logs ingestion
Starting Next Gen Ingestion Service
Connecting to database...
Connected to database successfully
Subscribing to MQTT topic: devices/+/telemetry
Subscribed successfully
Ready to ingest data!
```

✅ When you see this = Everything works!

---

## Full Documentation

For more details, read: `docs/DOCKER_QUICKSTART.md`

---

**Start now with:**
```bash
cd /path/to/POC_code
docker build -t ingestion:latest .
docker-compose up -d
docker-compose ps
```

**Good luck! 🚀**
