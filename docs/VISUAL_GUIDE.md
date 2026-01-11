# 🎨 Visual Explanations - Docker & Kubernetes

## 1. What is a Docker Image vs Container?

### Image = Blueprint
```
Docker Image (stored on disk)
│
├── Layer 1: Base OS (Alpine Linux) - ~5MB
├── Layer 2: Go Runtime - ~300MB
├── Layer 3: Your compiled app - ~10MB
├── Layer 4: Configuration - ~1MB
└── Layer 5: Instructions - What to run on startup
```

### Container = Running Instance
```
When you "docker run" an image:

Image (Blueprint) + Execution Environment = Container (Running Process)

Container 1 (running)          Container 2 (running)
├── Process ID: 1234           ├── Process ID: 5678
├── Memory: 256MB              ├── Memory: 256MB
├── Disk: /data/con1           ├── Disk: /data/con2
└── Network: eth0:172.17.0.2   └── Network: eth0:172.17.0.3

Multiple containers from SAME image!
```

---

## 2. How Docker Works - Layer by Layer

```
┌──────────────────────────────────────────┐
│        Your Dockerfile Instructions      │
└──────────────────────────────────────────┘
         ↓ docker build ↓

1️⃣  FROM golang:1.21-alpine
    ┌─────────────────────────┐
    │  Layer 1: Base Image    │
    │  Alpine Linux + Go      │
    └─────────────────────────┘

2️⃣  COPY go.mod go.sum ./
    ┌─────────────────────────┐
    │  Layer 1: Base Image    │
    │  Layer 2: go.mod + go.sum
    └─────────────────────────┘

3️⃣  RUN go mod download
    ┌─────────────────────────┐
    │  Layer 1: Base Image    │
    │  Layer 2: go.mod files  │
    │  Layer 3: Dependencies  │
    └─────────────────────────┘

4️⃣  COPY . .
    ┌─────────────────────────┐
    │  Layer 1: Base Image    │
    │  Layer 2: go.mod files  │
    │  Layer 3: Dependencies  │
    │  Layer 4: Your code     │
    └─────────────────────────┘

5️⃣  RUN go build -o bin/ingestion ./cmd/ingestion/main.go
    ┌─────────────────────────┐
    │  Layer 1-4: above       │
    │  Layer 5: Compiled app  │
    └─────────────────────────┘

6️⃣  FROM alpine:latest     (new image - throw away builder!)
    ┌─────────────────────────┐
    │  Layer 1: Fresh Alpine  │
    └─────────────────────────┘

7️⃣  COPY --from=builder /app/bin/ingestion .
    ┌─────────────────────────┐
    │  Layer 1: Fresh Alpine  │
    │  Layer 2: Only binary   │
    └─────────────────────────┘
         ↓ Result ↓
    Final Image: ~10MB (much smaller!)
```

---

## 3. Docker Compose Architecture

```
docker-compose.yml (configuration file)
│
└── docker-compose up (reads file and starts everything)
    │
    ├─→ Create docker network "iot-network"
    │
    ├─→ Service 1: PostgreSQL
    │   ├── Image: timescale/timescaledb:2.13.0-pg15
    │   ├── Port: 5432
    │   ├── Environment: [passwords]
    │   ├── Volume: postgres_data:/var/lib/postgresql/data
    │   └── Network: iot-network (can access "postgres" hostname)
    │       │
    │       └── Container running with PID 1234
    │           ├── Port 5432 accessible as "localhost:5432"
    │           ├── Also accessible as "postgres:5432" inside network
    │           └── Data stored in named volume "postgres_data"
    │
    ├─→ Service 2: Mosquitto
    │   ├── Image: eclipse-mosquitto:latest
    │   ├── Ports: 1883, 9001
    │   ├── Volume: mosquitto_data:/mosquitto/data
    │   └── Network: iot-network (can access "mosquitto" hostname)
    │       │
    │       └── Container running with PID 5678
    │           ├── Port 1883 accessible as "localhost:1883"
    │           ├── Also accessible as "mosquitto:1883" inside network
    │           └── Data stored in named volume "mosquitto_data"
    │
    ├─→ Service 3: Ingestion
    │   ├── Built from: ./Dockerfile
    │   ├── Environment: [DB_HOST=postgres, MQTT_BROKER=tcp://mosquitto:1883]
    │   └── Network: iot-network
    │       │
    │       └── Container running with PID 9012
    │           ├── Connects to postgres:5432 ✅ (same network!)
    │           ├── Connects to mosquitto:1883 ✅ (same network!)
    │           └── Ingests data into database
    │
    └── All containers can talk to each other!

Data Flow:
IoT Device → mosquitto:1883 → ingestion container → postgres:5432 → postgres_data volume (persistent!)
```

---

## 4. Kubernetes Cluster Structure

```
┌─────────────────────────────────────────────────────────────────┐
│                     KUBERNETES CLUSTER                          │
│  (This runs on your VM or cloud provider)                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │              NAMESPACE: iot-platform                     │   │
│  │                                                          │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │        DEPLOYMENT: postgres (replicas: 1)       │   │   │
│  │  │                                                  │   │   │
│  │  │  ┌────────────────────────────────────────────┐ │   │   │
│  │  │  │ POD: postgres-xyz                         │ │   │   │
│  │  │  │ ├── Container: timescaledb:2.13           │ │   │   │
│  │  │  │ ├── Volume Mount: /var/lib/postgresql    │ │   │   │
│  │  │  │ ├── Port: 5432                           │ │   │   │
│  │  │  │ └── Labels: app=postgres                 │ │   │   │
│  │  │  └────────────────────────────────────────────┘ │   │   │
│  │  │                                                  │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │           ↓                                               │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │         SERVICE: postgres (type: ClusterIP)     │   │   │
│  │  │         IP: 10.0.0.100                          │   │   │
│  │  │         DNS: postgres.iot-platform.svc.cluster  │   │   │
│  │  │         or just: postgres                        │   │   │
│  │  │         Forwards traffic to pods with           │   │   │
│  │  │         label: app=postgres                      │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │           ↓                                               │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │       PersistentVolumeClaim: postgres-pvc        │   │   │
│  │  │       ├── Size: 10Gi                            │   │   │
│  │  │       ├── Access Mode: ReadWriteOnce            │   │   │
│  │  │       └── Storage: Actual disk on VM/cloud      │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │                                                          │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │        DEPLOYMENT: mosquitto (replicas: 1)              │   │
│  │  [Same structure as postgres above]                      │   │
│  │                                                          │   │
│  ├──────────────────────────────────────────────────────────┤   │
│  │        DEPLOYMENT: ingestion (replicas: 2)              │   │
│  │                                                          │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │ POD: ingestion-abc123                           │   │   │
│  │  │ ├── initContainer: wait-for-postgres ✓          │   │   │
│  │  │ ├── initContainer: wait-for-mosquitto ✓         │   │   │
│  │  │ ├── Container: ingestion:latest                 │   │   │
│  │  │ ├── Env: DB_HOST=postgres                       │   │   │
│  │  │ ├── Env: MQTT_BROKER=tcp://mosquitto:1883       │   │   │
│  │  │ ├── Labels: app=ingestion                       │   │   │
│  │  │ └── Status: Running ✓                           │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │                                                          │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │ POD: ingestion-def456                           │   │   │
│  │  │ ├── initContainer: wait-for-postgres ✓          │   │   │
│  │  │ ├── initContainer: wait-for-mosquitto ✓         │   │   │
│  │  │ ├── Container: ingestion:latest                 │   │   │
│  │  │ ├── Env: DB_HOST=postgres                       │   │   │
│  │  │ ├── Env: MQTT_BROKER=tcp://mosquitto:1883       │   │   │
│  │  │ ├── Labels: app=ingestion                       │   │   │
│  │  │ └── Status: Running ✓                           │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │           ↓                                               │   │
│  │  ┌──────────────────────────────────────────────────┐   │   │
│  │  │      SERVICE: ingestion (type: NodePort)        │   │   │
│  │  │      External Port: 31883 (NodePort)            │   │   │
│  │  │      Internal IP: 10.0.0.101                    │   │   │
│  │  │      Forwards traffic to pods with              │   │   │
│  │  │      label: app=ingestion (BOTH pods)           │   │   │
│  │  └──────────────────────────────────────────────────┘   │   │
│  │                                                          │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Behind the scenes:                                             │
│  ├── etcd: Stores all configuration                            │
│  ├── Scheduler: Decides which pods run where                   │
│  ├── Controller Manager: Ensures desired state                 │
│  └── API Server: REST API (kubectl uses this)                  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 5. Pod Lifecycle - What Happens When You Deploy

```
INITIAL STATE (nothing running):

Namespace: iot-platform (empty)
├── Deployments: 0
├── Pods: 0
└── Services: 0

STEP 1: kubectl apply -k kubernetes/

K8s reads all YAML files

STEP 2: Create StatefulResources

ConfigMaps created:
├── postgres-config
├── mosquitto-config
└── ingestion-config

Secrets created:
├── postgres-secret
└── ingestion-secret

PVCs created (storage requested):
├── postgres-pvc (requested 10Gi)
├── mosquitto-data-pvc (requested 2Gi)
└── mosquitto-logs-pvc (requested 1Gi)

STEP 3: Create Deployments

Deployment: postgres (replicas: 1)
Deployment: mosquitto (replicas: 1)
Deployment: ingestion (replicas: 2)

STEP 4: Scheduler assigns pods to nodes

Postgres pod assigned to Node 1
Mosquitto pod assigned to Node 1
Ingestion pod 1 assigned to Node 1
Ingestion pod 2 assigned to Node 1

STEP 5: Containers start (NOT in order!)

postgres-xyz: Starting... ⏳
mosquitto-abc: Starting... ⏳
ingestion-def: Starting... ⏳
ingestion-ghi: Starting... ⏳

STEP 6: Postgres pod initializes

postgres-xyz: Running ✓ (database accepts connections)

STEP 7: Mosquitto pod initializes

mosquitto-abc: Running ✓ (broker accepts connections)

STEP 8: Ingestion pods wait

ingestion-def: Wait for postgres... ✓
ingestion-def: Wait for mosquitto... ✓
ingestion-def: Starting application... ✓
ingestion-def: Running ✓ (consuming messages!)

ingestion-ghi: Wait for postgres... ✓
ingestion-ghi: Wait for mosquitto... ✓
ingestion-ghi: Starting application... ✓
ingestion-ghi: Running ✓ (consuming messages!)

FINAL STATE:

Namespace: iot-platform
├── Deployments: 3
│   ├── postgres (1/1 desired)
│   ├── mosquitto (1/1 desired)
│   └── ingestion (2/2 desired) ← Both running!
├── Pods: 4 (all Running ✓)
├── Services: 3 (all LoadBalanced)
└── PVCs: 3 (all Bound ✓)

All systems operational! 🚀
```

---

## 6. What Happens When a Pod Crashes

```
SCENARIO: Ingestion Pod 1 crashes

BEFORE:
Deployment: ingestion (replicas: 2, desired state)
├── Pod: ingestion-def (Running ✓)
└── Pod: ingestion-ghi (Running ✓)

CRASH EVENT:
application error in ingestion-ghi process
→ Process exits with code 1
→ Container stops
→ Pod enters state: CrashLoopBackOff
→ K8s controller notices pod is not running

K8S RESPONDS:
Deployment controller sees:
  - Desired: 2 replicas
  - Actual: 1 replica (only ingestion-def is running)
  - Action: START NEW POD!

K8s creates new pod: ingestion-jkl
├── Scheduling: Place on available node
├── Pulling image: Get fresh image
├── Init containers: Wait for postgres & mosquitto ✓
├── Container start: application starts
└── Ready: Running ✓

NEW STATE:
Deployment: ingestion (replicas: 2)
├── Pod: ingestion-def (Running ✓)
└── Pod: ingestion-jkl (Running ✓)

Desired state: 2 replicas ✓
Actual state: 2 replicas ✓
→ Reconciliation complete! ✅

Service automatically routes traffic to both:
ingestion service → load balance traffic → ingestion-def + ingestion-jkl
                 (no manual intervention needed!)
```

---

## 7. Data Persistence - With and Without Persistent Storage

### WITHOUT Persistent Storage (Docker container):

```
Container starts
│
├── Creates files in /container/filesystem
│   ├── File 1: data.txt
│   ├── File 2: log.txt
│   └── Database: telemetry table (in memory/local disk)
│
└── Container stops/crashes
    │
    ├── Container filesystem DELETED ❌
    ├── File 1: GONE 💥
    ├── File 2: GONE 💥
    └── Database: GONE 💥

New container starts:
└── Empty filesystem
    └── All data lost 😱
```

### WITH Persistent Storage (Docker Compose):

```
Persistent Volume (on host disk):
/var/lib/docker/volumes/postgres_data/_data/
│
└── [Physical disk with data]

Container 1 starts
├── Mounts volume: /var/lib/postgresql/data → /var/lib/docker/volumes/postgres_data/_data/
├── Writes data: CREATE TABLE telemetry (...)
│   └── Actually written to: /var/lib/docker/volumes/postgres_data/_data/
├── Data persists even if container stops
│
Container 1 stops/crashes
│
Container 2 starts
├── Mounts SAME volume: /var/lib/postgresql/data → /var/lib/docker/volumes/postgres_data/_data/
├── Sees existing data: SELECT * FROM telemetry → 1000 rows!
└── Continues processing
```

### WITH Kubernetes Persistent Storage:

```
Kubernetes Cluster (VM)

Persistent Storage Pool:
├── Disk 1: 10GB
├── Disk 2: 2GB
└── Disk 3: 1GB

PersistentVolumeClaim: postgres-pvc
├── Requests: 10GB storage
├── K8s finds: Disk 1 available
└── Binds: postgres-pvc → Disk 1

Pod: postgres-xyz starts
├── Mounts: postgres-pvc → /var/lib/postgresql/data
├── Writes: CREATE TABLE...
└── Data on: Disk 1

Pod: postgres-xyz crashes
└── K8s starts new pod: postgres-abc
    ├── Mounts: SAME postgres-pvc → /var/lib/postgresql/data
    ├── Sees: All existing tables!
    └── Data intact ✓

Key difference from Docker:
- Docker: Volume = specific host path
- K8s: PVC = abstract storage (could move between hosts!)
```

---

## 8. Networking - How Services Find Each Other

### Without Service (direct pod communication):

```
Pod IP: 10.0.0.5 (ingestion)
Pod IP: 10.0.0.10 (postgres)

Ingestion tries: 10.0.0.10:5432
├── Works! (connects to postgres)
│
Pod crashes and restarts:
├── New IP: 10.0.0.25
├── Old config still has: 10.0.0.10:5432
└── Connection fails! ❌

Solution: Hardcoded IPs are fragile
```

### WITH Service (Kubernetes DNS):

```
Deployment: postgres
└── Pod: postgres-abc (IP: 10.0.0.10)
    Pod: postgres-def (IP: 10.0.0.25)

Service: postgres (Stable abstraction)
├── Internal IP: 10.0.0.100 (stable, doesn't change)
├── DNS: postgres.iot-platform.svc.cluster.local
├── or: postgres (short name within namespace)
└── Routes traffic to: 10.0.0.10 or 10.0.0.25 (load balanced)

Ingestion config: DB_HOST=postgres ✓ (no IP!)

Ingestion tries: postgres:5432
├── Kubernetes DNS resolves: postgres → 10.0.0.100
├── Service routes: 10.0.0.100 → 10.0.0.10 (or .25)
└── Works!

Postgres pod crashes:
├── New pod starts: 10.0.0.35
├── Service updates routing: automatically!
├── Ingestion still uses: DB_HOST=postgres ✓
└── No config changes needed!
```

---

## 9. Deployment Process - Side by Side Comparison

### Docker Compose Way:

```
Manual Process:

1. docker build -t image:v1 .
   └── Build image

2. docker-compose up -d
   └── Start containers (single version)

3. Container crashes → Manual restart needed
   └── docker-compose restart

4. Need new version?
   ├── docker build -t image:v2 .
   ├── docker-compose down
   ├── docker-compose up -d
   └── Downtime while restarting! ⚠️

5. Need 3 replicas?
   └── Scale: docker-compose up -d --scale ingestion=3
       (Each replica reads same configs, might use same storage!)
```

### Kubernetes Way:

```
Declarative Process:

1. kubectl apply -k kubernetes/
   └── Tell K8s what you want (entire state)

2. K8s makes it happen:
   ├── Starts pods
   ├── Attaches storage
   ├── Sets environment variables
   └── Configures networking

3. Pod crashes?
   └── K8s detects and restarts (automatic!)

4. Need new version?
   ├── docker build -t image:v2 .
   ├── kubectl set image deployment/ingestion ingestion=image:v2
   └── Rolling update:
       ├── Start new pod with v2
       ├── Wait for ready
       ├── Kill old pod
       ├── Start another v2
       ├── Kill another old
       └── Zero downtime! ✓

5. Need 3 replicas?
   └── kubectl scale deployment ingestion --replicas=3
       ├── K8s starts 2 new pods
       ├── Each gets own copy of storage  
       ├── Each set with same config
       └── Load balanced automatically!
```

---

## 10. The Complete Data Journey

```
┌──────────────────────────────────────────────────────────────┐
│              IoT Sensor Device (ESP32/Arduino)               │
│              Topic: devices/sensor1/telemetry                │
│              Payload: {"temp":25.5, "humidity":60}           │
└──────────────────────────────────────────────────────────────┘
                           │
                MQTT Publish (port 1883)
                           │
                           ▼
┌──────────────────────────────────────────────────────────────┐
│            Mosquitto MQTT Broker (Container)                 │
│            ├── Receives message                              │
│            ├── Stores in memory queue                        │
│            └── Notifies all subscribers on that topic        │
└──────────────────────────────────────────────────────────────┘
                           │
    ┌───────────────────────┴────────────────────────┐
    │                                                 │
    ▼ (Pod 1)                                   ▼ (Pod 2)
┌────────────────────┐                  ┌────────────────────┐
│ Ingestion Pod 1    │                  │ Ingestion Pod 2    │
│                    │                  │                    │
│ Subscriber active  │                  │ Subscriber active  │
│ Receives message   │                  │ Receives message   │
│ ├─ Parse JSON      │                  │ ├─ Parse JSON      │
│ ├─ Extract fields  │                  │ ├─ Extract fields  │
│ └─ Format record   │                  │ └─ Format record   │
│                    │                  │                    │
└────────────────────┘                  └────────────────────┘
    │                                                 │
    └───────────────────────┬────────────────────────┘
                           │
            INSERT into database (parallel)
                           │
                           ▼
┌──────────────────────────────────────────────────────────────┐
│        PostgreSQL Database (Container)                       │
│        SQL: INSERT INTO telemetry (device_id, temp,humidity) │
│               VALUES ('sensor1', 25.5, 60)                   │
│        ├── Transaction begins                                │
│        ├── Data validated                                    │
│        ├── Written to WAL (Write-Ahead Log)                  │
│        ├── Written to table                                  │
│        ├── Transaction committed                             │
│        └── Return: OK ✓                                      │
└──────────────────────────────────────────────────────────────┘
                           │
                    (via Persistent
                     Storage Mount)
                           │
                           ▼
┌──────────────────────────────────────────────────────────────┐
│         Persistent Volume (Physical Disk on VM)              │
│         Data physically written to:                          │
│         /var/lib/postgresql/data/base/xxxx/xxxxx            │
│         ├── Survives pod restarts ✓                          │
│         ├── Survives VM restarts ✓ (if disk not corrupted)  │
│         └── Data safe! 🛡️                                   │
└──────────────────────────────────────────────────────────────┘

Later: Query the data
└─→ SELECT * FROM telemetry WHERE device_id='sensor1'
    └─→ Returns: temp=25.5, humidity=60
        (from persistent storage!)
```

---

**These visuals should help you understand how everything connects! Go back to BEGINNER_GUIDE.md or LEARNING_PATH.md if you need more details on any concept.** 🚀
