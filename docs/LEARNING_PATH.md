# 📚 Docker & Kubernetes Learning Paths

## Quick Reference Cheat Sheet

### Docker Commands You'll Use

```bash
# Build a Docker image from Dockerfile
docker build -t ingestion:latest .

# Run a container
docker run ingestion:latest

# Run with environment variables
docker run -e DB_HOST=postgres -e DB_PASSWORD=secret ingestion:latest

# See running containers
docker ps

# See all containers (including stopped)
docker ps -a

# View logs from a container
docker logs <container-id>
docker logs <container-id> -f    # Follow logs (live)

# Stop a running container
docker stop <container-id>

# Delete a container
docker rm <container-id>

# Push to registry
docker push your-username/ingestion:latest

# Pull from registry
docker pull your-username/ingestion:latest
```

---

### Kubernetes Commands You'll Use

```bash
# Deploy everything
kubectl apply -k kubernetes/

# See what's running
kubectl get all -n iot-platform

# See just pods
kubectl get pods -n iot-platform

# See deployment status
kubectl get deployments -n iot-platform

# View logs
kubectl logs deployment/ingestion -n iot-platform -f

# Execute command in pod
kubectl exec deployment/postgres -- psql -U iot_user

# Port forward to access service locally
kubectl port-forward svc/postgres 5432:5432 -n iot-platform

# Delete everything
kubectl delete namespace iot-platform

# Scale up replicas
kubectl scale deployment ingestion --replicas=5 -n iot-platform

# Get detailed info
kubectl describe pod <pod-name> -n iot-platform
```

---

## Learning Progression

### Week 1: Docker Basics
**Goal:** Understand containers and run your app in Docker locally

```bash
# Day 1-2: Build the image
cd /Users/abhisek/Desktop/GO-Project/POC_code
docker build -t ingestion:v1 .

# Day 3-4: Run locally with Docker Compose
docker-compose up -d
docker-compose logs -f ingestion

# Day 5-7: Understand what happened
- Read BEGINNER_GUIDE.md Part 1-2
- Understand Dockerfile line by line
- Crash a container → see docker-compose restart it
```

### Week 2: Docker Compose Deep Dive
**Goal:** Manage multiple containers, understand networking

```bash
# Day 1-3: Modify docker-compose.yml
- Change replica count
- Add healthchecks
- Configure environment variables

# Day 4-7: Troubleshoot
- What happens if postgres is slow to start?
- How does ingestion connect to mqtt?
- Where is data stored? Is it persistent?
```

### Week 3: Kubernetes Concepts
**Goal:** Understand Kubernetes building blocks

```bash
# Day 1-2: Understand namespace
- It's like a folder for your application
- Everything in one place
- Easy to delete everything

# Day 3-4: Understand ConfigMap & Secret
- ConfigMap = settings file (public)
- Secret = passwords file (private)
- Both injected into pods as environment variables

# Day 5-7: Understand Deployment
- It manages pods
- Defines replicas
- Auto-restart if pod crashes
```

### Week 4: Kubernetes Hands-On
**Goal:** Deploy to actual Kubernetes cluster

```bash
# Day 1-2: Setup cluster
# (follow DEPLOYMENT_GUIDE.md)

# Day 3-5: Deploy
kubectl apply -k kubernetes/
kubectl get all -n iot-platform

# Day 6-7: Observe and experiment
- Scale up to 5 replicas
- Check logs from each pod
- Crash a pod → watch it restart
```

---

## File Organization Explained

```
POC_code/
│
├── Dockerfile                  ← How to build Docker image
├── .dockerignore              ← What to exclude from image
│
├── docker-compose.yml         ← Local testing (all services together)
│
├── kubernetes/                ← Kubernetes manifests
│   ├── namespace.yaml         ← Create isolated workspace
│   ├── postgres-secret.yaml   ← Store passwords
│   ├── postgres-configmap.yaml← Store config
│   ├── postgres-pvc.yaml      ← Request storage
│   ├── postgres-deployment.yaml← Run PostgreSQL
│   ├── mosquitto-configmap.yaml
│   ├── mosquitto-pvc.yaml
│   ├── mosquitto-deployment.yaml← Run MQTT
│   ├── ingestion-configmap.yaml
│   ├── ingestion-secret.yaml
│   ├── ingestion-deployment.yaml← Run your app
│   └── kustomization.yaml     ← Deploy all at once
│
├── DEPLOYMENT_GUIDE.md        ← Step-by-step to deploy
├── BEGINNER_GUIDE.md          ← What you're reading!
│
├── cmd/ingestion/main.go      ← Your Go application
├── internal/                  ← Business logic
├── pkg/                       ← Shared packages
└── scripts/                   ← Helper scripts
```

---

## Real-World Scenarios

### Scenario 1: "Why did my container crash?"

```bash
# Step 1: Check if it's still running
docker ps                    # Not in this list? It crashed

# Step 2: Find it
docker ps -a                 # Find the crashed container

# Step 3: Read why it crashed
docker logs <container-id>   # Last 100 lines printed before crash

# Example output:
# Failed to connect to postgres:5432
# → Problem: Postgres wasn't running yet!

# Step 4: Fix it
# → Make sure postgres starts first
# → Add wait script to ingestion startup
# → Set proper dependencies in docker-compose
```

### Scenario 2: "Data disappeared when I restarted!"

```bash
# Without persistent storage:
docker run postgres
# Data in memory
# Container stops → DELETE DATA → Data gone!

# With persistent storage:
docker run -v postgres_data:/var/lib/postgresql/data postgres
# Data on disk
# Container stops → DATA STAYS → Container restarts → DATA THERE!

# In Kubernetes (PersistentVolumeClaim):
# K8s manages the disk for you
# No matter which pod uses it, data survives
```

### Scenario 3: "One instance crashed. Can the other handle all traffic?"

```bash
# Without Kubernetes:
# You manually restart the crashed one
# OR traffic overloads the one still running
# OR you miss the crash and lose data

# With Kubernetes:
# Deployment: "I want 2 replicas"
# Pod 1 crashes
# K8s: "Oh no! I only have 1. Let me start a new Pod 1"
# Pod 2 handles traffic while Pod 1 is starting
# When Pod 1 is ready, traffic is balanced again
```

### Scenario 4: "I need to update my application code"

```bash
# Old way:
# 1. Stop container
# 2. Rebuild image with new code
# 3. Start new container (downtime!)

# Kubernetes way:
# 1. Rebuild image with new code
# 2. kubectl set image deployment/ingestion ingestion=new-image:v2
# 3. Kubernetes does rolling update:
#    - Starts new pod with v2
#    - New pod becomes healthy
#    - Kills old pod
#    - Starts another new pod with v2
#    - Kills another old pod
#    - Result: Zero downtime! ✅
```

---

## Common Questions Answered

### Q1: Do I need both Docker and Kubernetes?

**Short answer:** No. Use one or the other depending on your needs.

```
Local development:     Docker Compose
Small VM:             Docker Compose  
Multiple VMs:         Kubernetes (overkill for small setups)
Production, scaling:  Kubernetes
```

### Q2: Why does my Kubernetes manifest look so long?

**Because it's explicit!** Everything is declared:
- How many replicas
- What environment variables
- What storage needed
- How to check if healthy
- What to do if it crashes

Old way (manual script):
```bash
ssh server
cd /app
docker pull image
docker run ...
# Hope it works!
```

Kubernetes way:
```yaml
# Declare state:
replicas: 2
env: [...]
storage: 10Gi
livenessProbe: [...]
# K8s makes it happen and keeps it that way
```

### Q3: What's the difference between ConfigMap and Secret?

```
ConfigMap:
- Public information
- Database name, table schema, log level
- Not encrypted
- Use for anything non-sensitive

Secret:
- Private information
- Passwords, API keys, tokens
- Encrypted at rest (optional)
- Never commit to git
- Use for sensitive data only
```

### Q4: Why do I need initContainers?

**Without:**
```
Ingestion starts → Connects to postgres → Postgres not ready! → CRASH! 😱
```

**With:**
```
Check: Is postgres ready?  No → Wait
Check: Is postgres ready?  No → Wait
Check: Is postgres ready?  Yes → Start ingestion ✅
```

### Q5: Why replicas: 2?

```
1 replica:
- If it crashes → NO service! ❌
- If it's slow → ALL traffic waits

2 replicas:
- If 1 crashes → Other handles traffic ✅
- If 1 is slow → Other helps ✅
- 2x data processing power

3+ replicas:
- Even more resilience
- More cost
- Trade-off: resilience vs cost
```

---

## Debugging Commands Cheat Sheet

```bash
# PROBLEM: Pod won't start
kubectl describe pod <pod-name> -n iot-platform
# Shows: Image errors, mount errors, resource errors, etc.

# PROBLEM: App is crashing
kubectl logs deployment/ingestion -n iot-platform
# Shows: Last 100 lines of output before crash

# PROBLEM: Can't connect to other service
kubectl run -it --rm debug --image=busybox --restart=Never -- sh
# Opens shell in temporary pod
# Try: nc -zv servicename port

# PROBLEM: Storage is full
kubectl get pvc -n iot-platform
# Shows: How much storage is used

# PROBLEM: Too slow
kubectl top pods -n iot-platform
# Shows: CPU and memory usage of each pod

# PROBLEM: Service is unavailable
kubectl get endpoints <service-name> -n iot-platform
# Shows: Which pods are behind the service (0 = no pods running)

# PROBLEM: Can't see recent logs
kubectl logs <pod-name> -n iot-platform --tail=50 -f
# Show last 50 lines and follow new ones

# PROBLEM: Multiple containers in pod
kubectl logs <pod-name> -n iot-platform -c <container-name>
```

---

## Your First Kubernetes Deployment Checklist

- [ ] Read BEGINNER_GUIDE.md (this file!)
- [ ] Understand Dockerfile
- [ ] Test locally with docker-compose
- [ ] Build Docker image successfully
- [ ] Push to registry
- [ ] Update image name in ingestion-deployment.yaml
- [ ] Change passwords in postgres-secret.yaml
- [ ] Run: `kubectl apply -k kubernetes/`
- [ ] Run: `kubectl get pods -n iot-platform`
- [ ] Verify all pods are Running
- [ ] Check logs: `kubectl logs -f deployment/ingestion -n iot-platform`
- [ ] Test data flow: MQTT → Postgres
- [ ] Crash a pod (delete it): `kubectl delete pod <name> -n iot-platform`
- [ ] Watch new pod start automatically
- [ ] Celebrate! 🎉

---

## Resources to Learn More

### Docker
- [Docker Official Docs](https://docs.docker.com/)
- [Docker Compose Guide](https://docs.docker.com/compose/)

### Kubernetes
- [Kubernetes Official Docs](https://kubernetes.io/docs/)
- [Kubectl Cheat Sheet](https://kubernetes.io/docs/reference/kubectl/cheatsheet/)
- [Interactive Kubernetes Tutorial](https://www.katacoda.com/courses/kubernetes/)

### Best Practices
- [12 Factor App](https://12factor.net/) - How to build good apps
- [Container Best Practices](https://docs.docker.com/develop/dev-best-practices/)

---

## Next: Practical Exercise

### Exercise 1: Break and Fix (Local)

```bash
# 1. Start everything
docker-compose up -d

# 2. Simulate crash
docker kill ingestion

# 3. Watch what happens
docker-compose logs -f ingestion
# → It auto-restarts!

# 4. Delete data
docker exec iot-postgres psql -U iot_user -d iot_platform -c "DELETE FROM telemetry;"

# 5. Check if persistent
docker-compose restart
docker exec iot-postgres psql -U iot_user -d iot_platform -c "SELECT COUNT(*) FROM telemetry;"
# → Data is gone (not persistent in docker-compose)
```

### Exercise 2: Scale Up (Kubernetes)

```bash
# 1. Deploy
kubectl apply -k kubernetes/

# 2. Watch pods start
kubectl get pods -n iot-platform -w

# 3. Scale to 5 replicas
kubectl scale deployment ingestion --replicas=5 -n iot-platform

# 4. Watch new pods spin up
kubectl get pods -n iot-platform -w

# 5. Check load is balanced
kubectl logs deployment/ingestion -n iot-platform
# → Should see logs from different pods

# 6. Scale back down
kubectl scale deployment ingestion --replicas=1 -n iot-platform
```

---

**You've got this! Start with Docker, understand the concepts, then move to Kubernetes. 💪**
