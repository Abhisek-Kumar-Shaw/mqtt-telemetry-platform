# 📋 Quick Reference - All Files Explained

## Your Project Files Summary

### Core Application Files
| File | Purpose | For Beginners |
|------|---------|---|
| `cmd/ingestion/main.go` | Your Go application - MQTT consumer | This is YOUR code that processes data |
| `internal/mqtt/subscriber.go` | Subscribes to MQTT topics | Listens for IoT sensor data |
| `internal/database/database.go` | PostgreSQL connection pool | Manages database connections |
| `internal/models/ingest_model.go` | Data structures | What a telemetry message looks like |
| `pkg/logger/logger.go` | Logging utility | Prints debug info |

---

### Configuration Files
| File | Purpose | Change When |
|------|---------|---|
| `.env` | Local development settings | Testing locally on your laptop |
| `mosquitto.conf` | MQTT broker settings | Changing MQTT behavior |
| `schema.sql` | Database structure | Adding new tables/columns |

---

### Docker Files
| File | Purpose | What It Does |
|------|---------|---|
| **Dockerfile** | Build instructions | Creates a container image from your code |
| `.dockerignore` | Exclude from image | Keeps image small by skipping unnecessary files |
| **docker-compose.yml** | Run multiple containers together | For local testing - starts postgres + mosquitto + your app |

---

### Kubernetes Files (kubernetes/ folder)

#### Infrastructure Setup
```
namespace.yaml
├── Creates: iot-platform namespace
├── Think of: Isolated workspace for your app
└── Need it: To keep things organized
```

#### Secrets (Private Data)
```
postgres-secret.yaml
├── Stores: Database passwords
├── Access: Only from pods in iot-platform namespace
└── Rule: NEVER commit this to git with real passwords!

ingestion-secret.yaml
├── Stores: MQTT username/password (if needed)
├── Access: Only from ingestion pods
└── Rule: Change before production!
```

#### Configuration (Public Data)
```
postgres-configmap.yaml
├── Stores: Database initialization SQL
├── Access: Any pod in namespace
└── Use: Non-sensitive settings

mosquitto-configmap.yaml
├── Stores: MQTT broker configuration
├── Access: Any pod in namespace
└── Use: Broker settings

ingestion-configmap.yaml
├── Stores: App settings (LOG_LEVEL, MQTT_TOPIC)
├── Access: Ingestion pods only
└── Use: Easy to change without rebuilding image
```

#### Storage
```
postgres-pvc.yaml
├── Requests: 10GB persistent storage for postgres
├── Why: Database data must survive pod restarts
└── Storage: Actual disk on your VM

mosquitto-pvc.yaml
├── Requests: 2GB + 1GB for mosquitto data & logs
├── Why: Don't lose message history
└── Storage: Actual disk on your VM
```

#### Deployments (Running Services)
```
postgres-deployment.yaml
├── Runs: PostgreSQL database (timescaledb image)
├── Replicas: 1 (databases usually don't scale)
├── Storage: Mounts postgres-pvc
├── Health: Checks if database accepts connections
└── Dependencies: Starts first (mosquitto depends on it)

mosquitto-deployment.yaml
├── Runs: MQTT broker (eclipse-mosquitto image)
├── Replicas: 1 (brokers typically run as one instance)
├── Storage: Mounts both data and logs PVCs
├── Health: Checks if port 1883 is open
└── Depends: Needs postgres running (in startup order)

ingestion-deployment.yaml
├── Runs: YOUR Go application (ingestion:latest image)
├── Replicas: 2 (can scale for more processing power)
├── Wait first: Init containers wait for postgres & mosquitto
├── Health: Liveness and readiness probes
├── Environment: Gets settings from ConfigMaps/Secrets
└── Depends: Waits for both postgres and mosquitto ready
```

#### Orchestration
```
kustomization.yaml
├── Lists: All deployment files
├── Does: Deploys everything with one command
└── Command: kubectl apply -k .
    Result: All files applied in correct order
```

---

## File Dependencies (Deployment Order)

```
1️⃣  namespace.yaml
    └─ Creates: iot-platform (container for everything else)

2️⃣  postgres-secret.yaml + postgres-configmap.yaml
    └─ Creates: Secrets & ConfigMaps (reference data)

3️⃣  mosquitto-secret.yaml + mosquitto-configmap.yaml
    └─ Creates: Secrets & ConfigMaps

4️⃣  ingestion-secret.yaml + ingestion-configmap.yaml
    └─ Creates: Secrets & ConfigMaps

5️⃣  postgres-pvc.yaml + mosquitto-pvc.yaml
    └─ Creates: Storage volume claims

6️⃣  postgres-deployment.yaml
    ├─ Starts: PostgreSQL pod
    ├─ Mounts: postgres-pvc (storage)
    └─ Waits: Until database is ready

7️⃣  mosquitto-deployment.yaml
    ├─ Starts: Mosquitto pod
    ├─ Mounts: mosquitto-pvc (storage)
    └─ Depends: postgres is running

8️⃣  ingestion-deployment.yaml
    ├─ Starts: 2 Ingestion pods
    ├─ Init: Wait for postgres AND mosquitto
    └─ Depends: Both services are ready

RESULT: All pods running and interconnected! ✅
```

---

## Real-World Analogy

Think of your deployment like a restaurant opening:

### **Dockerfile** = Recipe
```
"To make Great Pasta:
1. Start with flour (base OS)
2. Add eggs (dependencies)
3. Mix and knead (compile code)
4. Cook (create image)
5. Plate it (ready to serve)"
```

### **docker-compose.yml** = Running a food truck
```
"The manager needs:
- Stove (postgres service)
- Prep station (mosquitto service)
- Cook (ingestion service)

All in same truck, can communicate directly"
```

### **Kubernetes manifests** = Opening a restaurant chain
```
"Corporate HQ declares:
- We want 50 restaurants (namespace + config)
- Each needs: kitchen (postgres), prep (mosquitto), cooking staff (ingestion)
- Staff count: 1 head chef + 2 line cooks (replicas)
- Storage: Warehouse (PVC)
- Rules: Check temperature every 10 mins (livenessProbe)
- Boss: If a cook quits, hire another (restart policy)

Regional manager makes it happen"
```

---

## What Each Concept Does in Practice

### Dockerfile
```
Without:
- Compiled locally on your laptop
- "Works for me!"
- Doesn't work on team member's laptop
- Doesn't work on VM
- Doesn't work in cloud

With Dockerfile:
- Compiled INSIDE Docker image
- Works on laptop: ✓
- Works on team member's laptop: ✓
- Works on VM: ✓
- Works in cloud: ✓
```

### docker-compose.yml
```
Without:
- Run 3 commands separately to start services
- Manually configure networking
- Environmental variables scattered

With docker-compose.yml:
- One command: docker-compose up -d
- Automatic networking (postgres talks to ingestion)
- All env vars in one file
```

### Kubernetes
```
Without:
- Container crashes → You SSH in and restart manually
- Need more traffic handling → You start more containers manually
- New version → You stop old, start new (downtime!)
- Monitor everything yourself

With Kubernetes:
- Pod crashes → Auto-restarts
- Scale: kubectl scale ... --replicas=10
- New version → Rolling update (zero downtime!)
- Self-healing and self-managing
```

---

## Quick Troubleshooting Matrix

| Problem | Check This | Command |
|---------|------------|---------|
| Container won't start | Image exists | `docker images \| grep ingestion` |
| Service unreachable | Container running | `kubectl get pods -n iot-platform` |
| Data disappeared | Persistent storage | `kubectl get pvc -n iot-platform` |
| Database connection fails | Network connectivity | `kubectl exec debug -- nc -zv postgres 5432` |
| MQTT not receiving | Broker running | `kubectl logs deployment/mosquitto -n iot-platform` |
| Memory issues | Resource limits | `kubectl top pods -n iot-platform` |

---

## Reading Order (For Complete Understanding)

**Start here:** 
1. Read this file (Quick Reference) - 5 minutes
2. Read VISUAL_GUIDE.md - understand with diagrams - 15 minutes
3. Read BEGINNER_GUIDE.md - deep dive - 30 minutes
4. Read LEARNING_PATH.md - practice exercises - ongoing

**Then deploy:**
1. Follow DEPLOYMENT_GUIDE.md step-by-step

---

## File Cheat Sheet

### Commands to Remember

**Building:**
```bash
docker build -t ingestion:latest .
docker tag ingestion:latest your-registry/ingestion:latest
docker push your-registry/ingestion:latest
```

**Local Testing:**
```bash
docker-compose up -d
docker-compose logs -f ingestion
docker-compose down
```

**Kubernetes:**
```bash
kubectl apply -k kubernetes/
kubectl get all -n iot-platform
kubectl logs deployment/ingestion -n iot-platform -f
kubectl delete namespace iot-platform
```

---

## The Relationship Between All Files

```
Your Code (Go)
    │
    ├─ Dockerfile ─→ Build Docker Image
    │                    │
    ├─ docker-compose.yml ─→ Run locally for testing
    │
    ├─ kubernetes/
    │   ├─ namespace.yaml ─→ Organize
    │   ├─ ConfigMaps ─→ Configuration
    │   ├─ Secrets ─→ Passwords
    │   ├─ PVCs ─→ Storage
    │   ├─ Deployments ─→ Run on cluster
    │   └─ kustomization.yaml ─→ Deploy all
    │
    └─ DEPLOYMENT_GUIDE.md ─→ How to do it all

Result: Your app running on VM with:
- Auto-restart if crashes ✅
- Persistent data ✅
- Easy scaling ✅
- Zero-downtime updates ✅
```

---

## File Size Reference

```
ingestion:latest (Docker image)
├── Base alpine image: ~5MB
├── Go runtime: ~0MB (statically compiled)
├── Your binary: ~15MB
└── Total: ~20MB (very small!)

Kubernetes resources (YAML files)
├── All .yaml files combined: ~40KB (just text!)
├── Describes what to run: 100% clear
└── Can be version controlled: all in git ✓

PostgreSQL container
├── Image size: ~200MB
├── Data storage: Grows with data (10GB reserved)
└── Persists between restarts ✓

Mosquitto container
├── Image size: ~15MB
├── Data storage: 2GB reserved
└── Message queue survives restart ✓
```

---

## Before You Deploy - Checklist

- [ ] Read BEGINNER_GUIDE.md to understand concepts
- [ ] Read VISUAL_GUIDE.md to see how it connects
- [ ] Read LEARNING_PATH.md to know what to practice
- [ ] Update docker-compose.yml with VM IP addresses
- [ ] Change all default passwords in secrets
- [ ] Build Docker image: `docker build -t ingestion:latest .`
- [ ] Test locally: `docker-compose up -d`
- [ ] Review kubernetes/ingestion-deployment.yaml image name
- [ ] Have Kubernetes cluster ready (minikube or kubeadm)
- [ ] Have kubectl configured to access cluster
- [ ] Ready to deploy!

---

## Success Indicators

### Docker Compose Success
```bash
✅ All containers running: docker ps
✅ Data persists: docker-compose down && docker-compose up -d && check data
✅ Logs are clean: docker-compose logs ingestion (no errors)
```

### Kubernetes Success
```bash
✅ All pods running: kubectl get pods -n iot-platform (4/4 Running)
✅ Services accessible: kubectl get svc -n iot-platform
✅ Data persists: kubectl scale ... --replicas=0 && scale ... --replicas=2 (data still there)
✅ Pod auto-restart: kubectl delete pod <name> -n iot-platform (restarts automatically)
```

---

**You now have complete documentation! Start with understanding, then practice, then deploy.** 🚀
