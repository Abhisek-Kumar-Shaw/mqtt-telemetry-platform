# 🚀 Docker & Kubernetes Beginner's Guide

## Part 1: Core Concepts

### What is Docker?
**Think of Docker as a "lunch box" for your application.**

- **Without Docker**: You install your app on your computer. Then you try to run it on your friend's computer and it breaks because they have different software versions.
- **With Docker**: You package your app + all its dependencies in a "container" (like a lunch box). Now it works on ANY computer - yours, server, VM, cloud - identically.

**Real-world example:**
```
Your Code + Go Runtime + Libraries + Configuration = Docker Image
                           ↓
                    Package it once
                           ↓
           Run it anywhere (laptop, server, cloud)
```

---

### What is Kubernetes (K8s)?
**Think of Kubernetes as an "army general" managing your containers.**

- **Without Kubernetes**: You manually start/stop containers. If one crashes, you manually restart it. If you need more instances, you start them manually.
- **With Kubernetes**: It automatically manages containers, restarts crashed ones, scales them up/down, distributes traffic, and updates them.

**Real-world analogy:**
```
Docker   = A single taxi
K8s      = A taxi company managing 100 taxis with:
           - Driver assignments (which container runs where)
           - Auto-dispatch (restart crashed containers)
           - Fleet scaling (add more taxis when demand increases)
           - Ride distribution (route traffic to available taxis)
```

---

## Part 2: Your Project Architecture

```
┌─────────────────────────────────────────────────┐
│          Virtual Machine / Kubernetes           │
├─────────────────────────────────────────────────┤
│                                                  │
│  ┌──────────────────────────────────────────┐  │
│  │        Kubernetes Cluster (K8s)          │  │
│  │                                          │  │
│  │  ┌────────────┐  ┌────────────┐        │  │
│  │  │Ingestion   │  │Ingestion   │        │  │
│  │  │Container 1 │  │Container 2 │        │  │
│  │  └────────────┘  └────────────┘        │  │
│  │        ↓              ↓                  │  │
│  │  ┌────────────────────────────┐         │  │
│  │  │  PostgreSQL Database       │         │  │
│  │  │  (TimescaleDB)             │         │  │
│  │  │  Storage: Persistent Disk  │         │  │
│  │  └────────────────────────────┘         │  │
│  │        ↑              ↑                  │  │
│  │  ┌────────────────────────────┐         │  │
│  │  │  Mosquitto MQTT Broker     │         │  │
│  │  │  Storage: Persistent Disk  │         │  │
│  │  └────────────────────────────┘         │  │
│  │                                          │  │
│  └──────────────────────────────────────────┘  │
│                                                  │
└─────────────────────────────────────────────────┘

Data Flow:
IoT Devices → MQTT Broker → Ingestion Service → Database
```

---

## Part 3: File-by-File Explanation

### 📦 **Dockerfile**
**What it does:** Instructions to build your Docker image

```dockerfile
# Step 1: Start with Go compiler
FROM golang:1.21-alpine AS builder

# Step 2: Copy your project files
COPY . .

# Step 3: Compile Go code
RUN go build -o bin/ingestion ./cmd/ingestion/main.go

# Step 4: Create final image with just the binary (smaller size)
FROM alpine:latest
COPY --from=builder /app/bin/ingestion .

# Step 5: Default settings
ENV DB_HOST=postgres
CMD ["./ingestion"]
```

**Real-world analogy:**
- `FROM golang:1.21-alpine` = Get a box with Go already installed
- `COPY . .` = Copy your code into the box
- `RUN go build...` = Compile your code inside the box
- `FROM alpine:latest` = Get a fresh, tiny box (saves space)
- `COPY --from=builder` = Take only the compiled app, leave compiler behind

**Why multi-stage build?**
```
First stage (builder):  ~300MB (includes Go compiler - we don't need this!)
Second stage (final):   ~10MB  (only the binary - much smaller!)
```

---

### 🐳 **.dockerignore**
**What it does:** Tells Docker what NOT to copy into the image

```
bin/           ← Don't copy compiled files (will compile fresh)
.git/          ← Don't copy git history (saves space)
.env           ← Don't copy local secrets (security!)
node_modules/  ← Don't copy dependencies (will download)
```

**Why?** Smaller image = faster upload/download = faster deployment

---

### 🎯 **kubernetes/namespace.yaml**
**What it does:** Creates an isolated workspace for your application

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: iot-platform
```

**Real-world analogy:**
Think of Kubernetes like an apartment building:
- Each apartment = namespace
- Tenants in apartment A can't interfere with apartment B
- You keep all your stuff (Postgres, MQTT, Ingestion) in one apartment

**Why separate namespaces?**
```
✅ Organization (keep prod separate from dev)
✅ Access control (only team A can access namespace A)
✅ Resource quotas (namespace A gets max 4GB RAM)
✅ Easy cleanup (delete namespace = delete everything)
```

---

### 🐘 **kubernetes/postgres-secret.yaml**
**What it does:** Stores sensitive passwords safely

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: postgres-secret
  namespace: iot-platform
type: Opaque
stringData:
  username: iot_user
  password: iot_password_secure_change_this  ← CHANGE THIS!
  database: iot_platform
```

**Why not just put passwords in config files?**
```
❌ Git history exposes passwords
❌ Everyone can see them
❌ Hard to rotate passwords
❌ If someone gets your code repo, they have prod passwords!

✅ Secrets are stored separately
✅ Only accessible to authorized pods
✅ Can be rotated without redeploying
✅ Can be encrypted at rest
```

---

### ⚙️ **kubernetes/postgres-configmap.yaml**
**What it does:** Stores non-sensitive configuration

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: postgres-config
data:
  init.sql: |  ← Database initialization script
    CREATE TABLE IF NOT EXISTS telemetry (...)
```

**Difference from Secret:**
```
ConfigMap = Public config (database name, table schema, log levels)
Secret     = Private config (passwords, API keys, tokens)

Think of it like a cookbook:
- Recipe (ConfigMap): Everyone can see
- Password to safe (Secret): Only you know
```

---

### 💾 **kubernetes/postgres-pvc.yaml**
**What it does:** Requests persistent storage for your database

```yaml
kind: PersistentVolumeClaim
spec:
  accessModes:
    - ReadWriteOnce        ← Only one pod can write at a time
  resources:
    requests:
      storage: 10Gi        ← Request 10 gigabytes
```

**Why do we need this?**

**Without persistent storage:**
```
Container crashes → Data deleted → 😱 All your data gone!
```

**With persistent storage:**
```
Container crashes → Data stays on disk → Container restarts → Data still there → ✅
```

**Real-world analogy:**
- Container = A temporary worker
- Persistent storage = A filing cabinet
- Worker can quit/restart, but files stay in the cabinet

---

### 🗄️ **kubernetes/postgres-deployment.yaml**
**What it does:** Instructions to run your PostgreSQL database

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres
  namespace: iot-platform
spec:
  replicas: 1              ← Run 1 copy
  selector:
    matchLabels:
      app: postgres        ← Find pods labeled "app: postgres"
  template:
    spec:
      containers:
      - name: postgres
        image: timescale/timescaledb:2.13.0-pg15  ← Use this image
        ports:
        - containerPort: 5432
        env:                ← Environment variables
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: username
        volumeMounts:       ← Attach storage
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        livenessProbe:      ← Check if alive every 10 seconds
        readinessProbe:     ← Check if ready to accept traffic
```

**Breaking it down:**

| Part | What It Does |
|------|-------------|
| `replicas: 1` | Run exactly 1 PostgreSQL (databases usually can't scale like web servers) |
| `image: timescale/timescaledb:2.13.0-pg15` | Use pre-built image from Docker Hub |
| `env:` | Pass passwords from Secrets to container |
| `volumeMounts:` | Connect persistent storage to container |
| `livenessProbe:` | If `pg_isready` fails 3 times, restart container |
| `readinessProbe:` | Only accept traffic when database is ready |

**Probes explained:**
```
Liveness probe:  "Hey! Are you still alive?" 
                 If no → Restart container

Readiness probe: "Are you ready to work?"
                 If no → Stop sending traffic to you
                 If yes → Okay, people can connect now
```

---

### 📡 **kubernetes/mosquitto-deployment.yaml**
**What it does:** Instructions to run your MQTT broker

Similar to postgres-deployment, but:
- `replicas: 1` - One broker (queue brokers typically don't scale like this)
- Port 1883 (MQTT) and 9001 (WebSockets)
- Mounts 2 persistent volumes (data + logs)

**Key section - livenessProbe:**
```yaml
livenessProbe:
  tcpSocket:
    port: 1883
  initialDelaySeconds: 10
```

Translation: "Try connecting to port 1883. If you can't, something is wrong. Restart me."

---

### 🚀 **kubernetes/ingestion-deployment.yaml**
**What it does:** Instructions to run YOUR Go application

```yaml
spec:
  replicas: 2             ← Run 2 copies (can handle more traffic)
  
  initContainers:         ← Run before main container
  - name: wait-for-postgres
    command: ['sh', '-c', 'until nc -z postgres 5432; do echo waiting...; sleep 2; done;']
```

**Why `initContainers`?**
```
Problem: Ingestion starts → Tries to connect to DB → DB not ready yet → Crash!

Solution: Before starting ingestion:
  1. Wait until Postgres is responsive
  2. Wait until MQTT broker is responsive
  3. THEN start ingestion
  4. Now all dependencies are ready!
```

**Environment variables section:**
```yaml
env:
- name: DB_HOST
  value: "postgres"       ← Kubernetes DNS: "postgres" = postgres service
- name: DB_PASSWORD
  valueFrom:
    secretKeyRef:
      name: postgres-secret
      key: password       ← Gets password from Secret
```

**Key concept - Kubernetes DNS:**
```
In your local .env:  DB_HOST=localhost
In Kubernetes:       DB_HOST=postgres

Why? Kubernetes has built-in DNS!
- "postgres" automatically resolves to Postgres service IP
- No need to know actual IP addresses
```

---

### 🎛️ **kubernetes/ingestion-configmap.yaml & ingestion-secret.yaml**
**ConfigMap:**
```yaml
data:
  LOG_LEVEL: "info"       ← Change this easily without rebuilding image
  MQTT_TOPIC: "devices/+/telemetry"
```

**Secret:**
```yaml
stringData:
  MQTT_USERNAME: ""       ← Empty for now (no auth needed)
  MQTT_PASSWORD: ""
```

---

### 🧩 **kubernetes/kustomization.yaml**
**What it does:** Deploy ALL files with one command

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
  - namespace.yaml
  - postgres-configmap.yaml
  - postgres-secret.yaml
  - postgres-pvc.yaml
  - postgres-deployment.yaml
  - mosquitto-configmap.yaml
  - mosquitto-pvc.yaml
  - mosquitto-deployment.yaml
  - ingestion-configmap.yaml
  - ingestion-secret.yaml
  - ingestion-deployment.yaml
```

**Without Kustomization:**
```bash
kubectl apply -f namespace.yaml
kubectl apply -f postgres-configmap.yaml
kubectl apply -f postgres-secret.yaml
kubectl apply -f postgres-pvc.yaml
kubectl apply -f postgres-deployment.yaml
kubectl apply -f mosquitto-configmap.yaml
... (7 more files)
```

**With Kustomization:**
```bash
kubectl apply -k .       ← ONE command does all!
```

---

## Part 4: How It All Works Together

### Step-by-step deployment process:

```
1. YOU RUN: kubectl apply -k kubernetes/
   │
   ├─→ Kubernetes reads kustomization.yaml
   │
   ├─→ Creates namespace "iot-platform"
   │
   ├─→ Creates secrets (passwords)
   │
   ├─→ Creates configmaps (settings)
   │
   ├─→ Creates PVC (storage requests)
   │
   ├─→ Starts Postgres pod
   │   ├─ Waits for storage to be ready
   │   ├─ Initializes database with schema.sql
   │   └─ Exposes as service "postgres"
   │
   ├─→ Starts Mosquitto pod
   │   ├─ Mounts storage
   │   ├─ Exposes as service "mosquitto"
   │   └─ Ready for connections
   │
   ├─→ Starts 2 Ingestion pods
   │   ├─ Each runs initContainers
   │   │  ├─ Wait for postgres:5432 ✓
   │   │  └─ Wait for mosquitto:1883 ✓
   │   ├─ Start Go application
   │   ├─ Connect to postgres service
   │   ├─ Subscribe to MQTT topics
   │   └─ Ingest telemetry data
   │
   └─→ Everything running! ✅
```

---

### Data flow during operation:

```
IoT Device
    │
    └─→ MQTT Publish (topic: devices/sensor1/telemetry)
           │
           └─→ Mosquitto MQTT Broker
                  │
                  ├─→ Store message in memory
                  │
                  └─→ Forward to subscribers
                         │
                         ├─→ Ingestion Pod 1
                         │      │
                         │      └─→ Parse JSON
                         │           │
                         │           └─→ Save to Postgres
                         │
                         └─→ Ingestion Pod 2
                                │
                                └─→ Parse JSON
                                     │
                                     └─→ Save to Postgres

Persistent Storage (Disk)
    └─→ Postgres writes telemetry data
        └─→ Data survives pod restarts! ✅
```

---

## Part 5: Key Kubernetes Concepts Explained

### 1. **Pod**
The smallest unit in Kubernetes. Contains one or more containers.

```
Think: Pod = Apartment
       Container = Room inside apartment
       
Usually: 1 container per pod
Special case: Multiple containers in 1 pod (need to communicate closely)
```

---

### 2. **Deployment**
Manages pods. Says "I want 2 replicas of my app running."

```
Without Deployment:
- Pod crashes → dead → no one restarts it

With Deployment:
- Pod crashes → Deployment says "Oh no! I want 2 running" → Starts new pod
```

---

### 3. **Service**
Provides stable DNS name and load balancing for pods.

```
Deployment: Pods may die/restart (IP changes)
Service:    Stable name that always works

Example:
- Pod 1 dies (10.0.0.1 gone)
- Pod 2 created (10.0.0.5)
- Service name "postgres" still works!
- It automatically routes to whatever postgres pod is running
```

---

### 4. **PersistentVolumeClaim (PVC)**
Requests storage. Kubernetes finds available storage and gives it to you.

```
You ask: "I need 10GB of storage"
K8s:     "Here's this disk"
Pod:     "Thanks! I'll use this disk to store data"

If pod dies:
- Disk stays
- New pod gets same disk
- Data is safe!
```

---

### 5. **ConfigMap & Secret**
Environment variables for pods.

```
ConfigMap: Non-sensitive data
Secret:    Sensitive data (passwords, API keys)

Both work same way:
Pod says: "I need variable DB_PASSWORD"
K8s:      "Here it is from the Secret"
```

---

## Part 6: Common Commands

```bash
# See what's running
kubectl get all -n iot-platform

# Check specific pods
kubectl get pods -n iot-platform

# See detailed info about a pod
kubectl describe pod postgres-xyz -n iot-platform

# Read logs
kubectl logs deployment/ingestion -n iot-platform
kubectl logs deployment/ingestion -n iot-platform -f    # Follow (live)

# Execute command inside pod
kubectl exec -it postgres-xyz -n iot-platform -- psql -U iot_user

# Check resource usage
kubectl top pods -n iot-platform

# Delete everything
kubectl delete namespace iot-platform

# Restart a deployment
kubectl rollout restart deployment/ingestion -n iot-platform

# Scale up
kubectl scale deployment ingestion --replicas=5 -n iot-platform

# Update image
kubectl set image deployment/ingestion ingestion=new-image:v2 -n iot-platform
```

---

## Part 7: Troubleshooting Guide

### Problem: Pod won't start

```bash
# Check what went wrong
kubectl describe pod your-pod-name -n iot-platform

# Look for:
- Image pull errors (image doesn't exist)
- Mount errors (storage not found)
- Resource errors (not enough CPU/RAM)

# Check logs
kubectl logs your-pod-name -n iot-platform
```

### Problem: Can't connect between services

```bash
# Test network connectivity
kubectl run -it --rm debug --image=busybox --restart=Never -- sh

# Inside container, try:
nc -zv postgres 5432          # Can you reach postgres?
nc -zv mosquitto 1883         # Can you reach mosquitto?
```

### Problem: Storage full

```bash
# Check storage
kubectl get pvc -n iot-platform

# Connect to postgres and check database size
kubectl exec postgres-xyz -n iot-platform -- psql -U iot_user -d iot_platform -c "SELECT pg_database.datname, pg_size_pretty(pg_database_size(pg_database.datname)) FROM pg_database ORDER BY pg_database_size(pg_database.datname);"
```

---

## Part 8: Comparison: Local vs Docker vs Kubernetes

```
┌─────────────────────────────────────────────────────────────────┐
│                    LOCAL DEVELOPMENT                            │
├─────────────────────────────────────────────────────────────────┤
│ You write code → Run 'go run' → Works on your laptop            │
│ Problem: Takes time, hard to test in isolation                  │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                    DOCKER (Container)                           │
├─────────────────────────────────────────────────────────────────┤
│ Package app + dependencies → Run anywhere                        │
│ Benefit: Same environment on laptop, server, VM, cloud           │
│ Problem: Manual management (start/stop/restart)                 │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│               KUBERNETES (Container Orchestration)              │
├─────────────────────────────────────────────────────────────────┤
│ Tell K8s what you want → It makes it happen & keeps it running  │
│ Benefit: Auto-restart, scaling, updates, networking             │
│ Best for: Production, multiple services, high availability      │
└─────────────────────────────────────────────────────────────────┘
```

---

## Part 9: What Each File Does (Summary Table)

| File | Purpose | Think of it as |
|------|---------|----------------|
| `Dockerfile` | Build instructions | Recipe for making a meal |
| `.dockerignore` | What NOT to include | Don't pack garbage in your suitcase |
| `namespace.yaml` | Isolated workspace | Apartment in a building |
| `postgres-secret.yaml` | Store passwords | Safe for your valuables |
| `postgres-configmap.yaml` | Store config | Cookbook in the kitchen |
| `postgres-pvc.yaml` | Storage request | Lease an apartment |
| `postgres-deployment.yaml` | Run Postgres | Hiring a database manager |
| `mosquitto-deployment.yaml` | Run MQTT broker | Hiring a mail manager |
| `ingestion-deployment.yaml` | Run your app | Hiring your software engineer |
| `kustomization.yaml` | Deploy everything | One button to hire everyone |

---

## Part 10: Next Steps

### 1. Understand Docker first
```bash
# Build your image
docker build -t ingestion:latest .

# Run a container
docker run -e DB_HOST=localhost ingestion:latest

# Check what's running
docker ps

# Stop it
docker stop <container-id>
```

### 2. Try Docker Compose locally
```bash
# Run everything locally
docker-compose up -d

# Check logs
docker-compose logs -f

# Stop everything
docker-compose down
```

### 3. Move to Kubernetes
```bash
# Apply to cluster
kubectl apply -k kubernetes/

# Monitor
kubectl get all -n iot-platform

# Check logs
kubectl logs -f deployment/ingestion -n iot-platform
```

### 4. Learn by doing
- Crash a pod intentionally → See Kubernetes restart it
- Scale up → See new pods start
- Update image → See rolling update
- Delete a pod → See new one created

---

## Key Takeaways 🎯

✅ **Docker** = Package your app so it runs anywhere  
✅ **Kubernetes** = Orchestrator that manages your containers  
✅ **Namespaces** = Organization (like folders)  
✅ **ConfigMap** = Public settings  
✅ **Secret** = Private passwords  
✅ **PVC** = Storage that survives pod restarts  
✅ **Deployment** = "I want 2 copies running, restart if they crash"  
✅ **Service** = Stable name for pods that come and go  
✅ **Probes** = Health checks (is it alive? is it ready?)  

---

## Questions to Ask Yourself

1. ✅ "Why do I need Docker?" → So my app works on any computer
2. ✅ "Why do I need Kubernetes?" → So I don't manually manage containers
3. ✅ "Why persistent storage?" → So data survives when containers crash
4. ✅ "Why initContainers?" → So dependencies are ready before app starts
5. ✅ "Why 2 replicas?" → So if one crashes, the other keeps working

---

## Visualization: Your System in Action

```
BEFORE DEPLOYMENT:
Your VM: Empty
   └─ No apps running
   └─ No databases
   └─ Nothing

YOU RUN: kubectl apply -k kubernetes/

DURING DEPLOYMENT:
K8s works:
   ├─ Creating namespace...
   ├─ Creating storage...
   ├─ Starting Postgres (wait... wait... ready!)
   ├─ Starting MQTT (wait... wait... ready!)
   ├─ Starting Ingestion Pod 1 (wait for deps... ready!)
   └─ Starting Ingestion Pod 2 (wait for deps... ready!)

AFTER DEPLOYMENT:
Your VM: Fully running
   ├─ Namespace: iot-platform
   ├─ Storage: postgres-pvc (10GB), mosquitto-data-pvc (2GB)
   ├─ Postgres: Running, persisting data
   ├─ Mosquitto: Running, accepting MQTT messages
   ├─ Ingestion Pod 1: Running, ingesting telemetry
   └─ Ingestion Pod 2: Running, ingesting telemetry

DURING OPERATION:
IoT Devices → MQTT → Mosquitto → Ingestion Pods → Postgres → Disk ✅

IF INGESTION POD 1 CRASHES:
   ├─ K8s detects it's dead
   ├─ K8s says "I want 2 replicas, but I only have 1"
   ├─ K8s starts new Ingestion Pod 1
   ├─ New pod waits for dependencies
   ├─ New pod starts processing data
   └─ Still 2 replicas running ✅

IF POSTGRES CRASHES:
   ├─ K8s restarts Postgres pod
   ├─ Pod mounts persistent storage
   ├─ Data is still there (wasn't deleted!)
   └─ Everything continues ✅
```

---

Hope this helps! Start with understanding Docker first, then move to Kubernetes. Each concept builds on the previous one!
