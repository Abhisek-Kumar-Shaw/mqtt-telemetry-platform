# 🗺️ Complete Deployment Flowchart & Step-by-Step Guide

## Part 1: Your Complete Journey

```
┌──────────────────────────────────────────────────────────────────┐
│                    START HERE: You Are Here                       │
│                  ✓ Local testing complete                         │
│                  ✓ Code compiles and runs locally                │
│                  ✓ Ready to deploy to VM                          │
└──────────────────────────────────────────────────────────────────┘
                           │
                           ▼
                    ┌─────────────┐
                    │ UNDERSTAND  │
                    │   CONCEPTS  │
                    └─────────────┘
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
        ▼                  ▼                  ▼
  Read This:       Read This:         Read This:
  QUICK_REF       BEGINNER_GUIDE    VISUAL_GUIDE
  (5 min)         (30 min)          (15 min)
        │                  │                  │
        └──────────────────┼──────────────────┘
                           │
                           ▼
                ┌─────────────────────┐
                │ NOW YOU UNDERSTAND: │
                │ - Docker basics     │
                │ - Kubernetes basics │
                │ - Your file purpose │
                └─────────────────────┘
                           │
                           ▼
                    ┌──────────────┐
                    │ HANDS-ON:    │
                    │ PRACTICE     │
                    │ LOCALLY      │
                    └──────────────┘
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
        ▼                  ▼                  ▼
    Week 1:         Week 2:              Week 3:
    Docker Compose  Docker Setup         Kubernetes
    (Test locally)  (Understand layers)  (Learn K8s)
        │                  │                  │
        │ docker build     │ Modify image    │ Deploy to K8s
        │ docker-compose   │ Add healthchecks│ kubectl apply
        │ up               │ Configure env  │ kubectl get all
        │                  │                │
        └──────────────────┼──────────────────┘
                           │
                           ▼
                    ┌──────────────┐
                    │ READY TO     │
                    │ DEPLOY       │
                    │ TO VM        │
                    └──────────────┘
                           │
                           ▼
                    ┌──────────────┐
                    │ FOLLOW THIS  │
                    │ GUIDE:       │
                    │ DEPLOYMENT_  │
                    │ GUIDE.md     │
                    └──────────────┘
                           │
                           ▼
              ┌────────────────────────┐
              │ YOU'RE DEPLOYING! 🚀  │
              └────────────────────────┘
```

---

## Part 2: Detailed Deployment Decision Tree

```
START: Want to deploy your application

│
├─ Question 1: Where is your target environment?
│
├─ Answer: On my VM (single machine)
│  │
│  ├─ Question 2a: Do you want easy management and auto-restart?
│  │
│  ├─ Answer: Yes, I want advanced features
│  │  │
│  │  ├─ USE: Kubernetes (even on single VM with Minikube)
│  │  │ ├─ Benefits: Auto-restart, scaling, zero-downtime updates
│  │  │ ├─ Complexity: Medium-High
│  │  │ ├─ Setup: Follow DEPLOYMENT_GUIDE.md Section 3
│  │  │ └─ Files: kubernetes/ folder
│  │  │
│  │  └─ GO TO: Kubernetes Deployment (Section below)
│  │
│  └─ Answer: Just get it running quickly
│     │
│     ├─ USE: Docker Compose
│     ├─ Benefits: Fast, simple, local testing
│     ├─ Complexity: Low
│     ├─ Setup: Follow DEPLOYMENT_GUIDE.md Section 2
│     └─ Files: docker-compose.yml
│
└─ Answer: On a production cluster (multiple machines)
   │
   ├─ USE: Kubernetes
   ├─ Benefits: Distributed, highly available, auto-scaling
   ├─ Complexity: High
   ├─ Setup: Follow DEPLOYMENT_GUIDE.md Section 3
   └─ Files: kubernetes/ folder
```

---

## Part 3: Docker Deployment Path (Fastest)

```
┌─────────────────────────────────────────────────────────────┐
│          DEPLOYMENT PATH 1: DOCKER COMPOSE                  │
│              (For Quick Local VM Testing)                   │
└─────────────────────────────────────────────────────────────┘

STEP 1: Build Docker Image
├─ Command: docker build -t ingestion:latest .
├─ What happens:
│  ├─ Reads Dockerfile
│  ├─ Downloads Go compiler
│  ├─ Compiles your Go code
│  ├─ Creates image layers
│  └─ Result: Docker image ready
├─ Time: ~2 minutes
└─ Check: docker images | grep ingestion

STEP 2: Transfer Files to VM
├─ Command: scp docker-compose.yml user@vm-ip:/path/
├─ Transfer: docker-compose.yml
├─ Transfer: schema.sql (for DB init)
├─ Transfer: mosquitto.conf
├─ Transfer: .env (optional)
└─ Verify: ssh user@vm-ip "ls -la /path/"

STEP 3: Transfer Docker Image to VM
├─ Option A: Push to registry (if using Docker Hub)
│  ├─ docker login
│  ├─ docker tag ingestion:latest username/ingestion:latest
│  ├─ docker push username/ingestion:latest
│  ├─ On VM: docker pull username/ingestion:latest
│  └─ Update docker-compose.yml to use: username/ingestion:latest
│
└─ Option B: Save and transfer image file
   ├─ docker save ingestion:latest > ingestion.tar
   ├─ scp ingestion.tar user@vm-ip:/path/
   ├─ ssh user@vm-ip "docker load < ingestion.tar"
   └─ Verify: ssh user@vm-ip "docker images"

STEP 4: Start Services on VM
├─ SSH to VM: ssh user@vm-ip
├─ Go to directory: cd /path/to/docker-compose
├─ Start services: docker-compose up -d
├─ Verify running: docker-compose ps
├─ All should show: "Up X minutes"
└─ Time: ~1 minute

STEP 5: Check Logs
├─ Ingestion logs: docker-compose logs -f ingestion
├─ Postgres logs: docker-compose logs -f postgres
├─ Mosquitto logs: docker-compose logs -f mosquitto
├─ Watch for: No errors in logs
└─ Expected: "Connected to database" + "Subscribed to..."

STEP 6: Verify Data Flow
├─ Connect to database: docker exec iot-postgres psql -U iot_user -d iot_platform
├─ Query data: SELECT COUNT(*) FROM telemetry;
├─ Expected: Returns count of records
├─ Check MQTT: docker logs mosquitto | grep "received"
└─ Result: Data flowing! ✅

STEP 7: Test Restart Behavior
├─ Crash a container: docker-compose kill ingestion
├─ Watch it restart: docker-compose logs -f ingestion
├─ Expected: docker-compose automatically restarts
└─ Result: Resilience working! ✅

DEPLOYMENT COMPLETE! 🎉
└─ Your app is running on VM
   └─ Services: postgres, mosquitto, ingestion
   └─ Data: Persistent
   └─ Cost: None (single machine)
   └─ Maintenance: Minimal
```

---

## Part 4: Kubernetes Deployment Path (Production-Ready)

```
┌─────────────────────────────────────────────────────────────┐
│         DEPLOYMENT PATH 2: KUBERNETES                       │
│    (For Production-Grade Deployment with Auto-Scaling)      │
└─────────────────────────────────────────────────────────────┘

PHASE 1: SETUP KUBERNETES CLUSTER

STEP 1: Install Kubernetes on VM
├─ Option A: Minikube (single node, development)
│  ├─ Install: curl -LO https://...minikube-linux-amd64
│  ├─ Make executable: chmod +x minikube-linux-amd64
│  ├─ Move: sudo mv minikube-linux-amd64 /usr/local/bin/minikube
│  ├─ Start cluster: minikube start --cpus=4 --memory=4096 --disk-size=20g
│  └─ Verify: minikube status
│
├─ Option B: Kubeadm (single node, can scale)
│  ├─ Install Docker: curl -fsSL https://get.docker.com | sh
│  ├─ Install kubeadm, kubectl, kubelet
│  ├─ Initialize: sudo kubeadm init
│  ├─ Setup kubeconfig: mkdir -p ~/.kube...
│  └─ Join worker nodes if needed
│
└─ Option C: Docker Desktop (if not on Linux)
   ├─ Enable Kubernetes in Docker Desktop settings
   └─ kubectl will automatically work

STEP 2: Install kubectl (if not installed)
├─ Command: curl -LO https://dl.k8s.io/release/.../kubectl
├─ Make executable: chmod +x kubectl
├─ Move: sudo mv kubectl /usr/local/bin/
├─ Verify: kubectl version
└─ Test: kubectl get nodes

STEP 3: Verify Kubernetes Running
├─ Command: kubectl cluster-info
├─ Command: kubectl get nodes
├─ Expected: At least 1 node with status "Ready"
└─ Result: K8s cluster ready! ✅

PHASE 2: BUILD & PUSH CONTAINER IMAGE

STEP 4: Build Docker Image (if not done)
├─ Command: docker build -t ingestion:latest .
├─ Result: Docker image ready locally
└─ Verify: docker images | grep ingestion

STEP 5: Push to Container Registry
├─ If using Docker Hub:
│  ├─ Create account: https://hub.docker.com
│  ├─ Create repo: "ingestion"
│  ├─ Login: docker login
│  ├─ Tag: docker tag ingestion:latest YOUR-USERNAME/ingestion:latest
│  ├─ Push: docker push YOUR-USERNAME/ingestion:latest
│  └─ Verify: Check on Docker Hub website
│
├─ If using Local Registry (for testing):
│  ├─ Start registry: docker run -d -p 5000:5000 --name registry registry:2
│  ├─ Tag: docker tag ingestion:latest localhost:5000/ingestion:latest
│  ├─ Push: docker push localhost:5000/ingestion:latest
│  └─ Update kubernetes/ingestion-deployment.yaml:
│     └─ Change image to: localhost:5000/ingestion:latest
│
└─ Result: Image in registry! ✅

PHASE 3: PREPARE KUBERNETES MANIFESTS

STEP 6: Update Kubernetes Configuration Files
├─ Edit: kubernetes/postgres-secret.yaml
│  └─ Change password to strong password
│
├─ Edit: kubernetes/ingestion-secret.yaml
│  └─ Add MQTT credentials if needed
│
├─ Edit: kubernetes/ingestion-deployment.yaml
│  └─ Update image line:
│     FROM: image: your-registry/ingestion:latest
│     TO:   image: YOUR-USERNAME/ingestion:latest
│     OR:   image: localhost:5000/ingestion:latest
│
└─ Result: Configuration ready! ✅

PHASE 4: DEPLOY TO KUBERNETES

STEP 7: Deploy All Resources
├─ Command: kubectl apply -k kubernetes/
├─ K8s creates:
│  ├─ Namespace: iot-platform
│  ├─ ConfigMaps: postgres, mosquitto, ingestion
│  ├─ Secrets: passwords
│  ├─ PVCs: storage claims
│  ├─ Deployments: postgres, mosquitto, ingestion
│  └─ Services: Internal DNS names
├─ Watch: kubectl get pods -n iot-platform -w
├─ Time: 1-2 minutes (depending on image pull)
└─ Expected: All pods transition to "Running"

STEP 8: Verify Deployment
├─ Check all resources:
│  └─ Command: kubectl get all -n iot-platform
│  └─ Should show: 3 Deployments, 4 Pods, 3 Services
│
├─ Check specific pods:
│  ├─ Command: kubectl get pods -n iot-platform
│  ├─ Expected status: Running (all 4)
│  └─ Expected ready: 1/1 (for each pod)
│
├─ Check services:
│  └─ Command: kubectl get svc -n iot-platform
│  └─ Expected: postgres (ClusterIP), mosquitto (NodePort), ingestion (NodePort)
│
└─ Result: Deployment successful! ✅

STEP 9: Check Logs
├─ Ingestion logs:
│  └─ Command: kubectl logs deployment/ingestion -n iot-platform -f
│  └─ Expected: Connected to DB, Subscribed to topics
│
├─ Database logs:
│  └─ Command: kubectl logs deployment/postgres -n iot-platform
│  └─ Expected: Database started
│
├─ MQTT logs:
│  └─ Command: kubectl logs deployment/mosquitto -n iot-platform
│  └─ Expected: Broker listening
│
└─ Result: All services healthy! ✅

PHASE 5: TEST FUNCTIONALITY

STEP 10: Verify Data Persistence
├─ Connect to database:
│  └─ kubectl exec -it deployment/postgres -n iot-platform -- psql -U iot_user -d iot_platform
│
├─ Query data:
│  └─ Command: SELECT COUNT(*) FROM telemetry;
│  └─ Expected: Some records (or 0 if no data published yet)
│
├─ Exit psql:
│  └─ Command: \q
│
└─ Result: Database connected! ✅

STEP 11: Test Auto-Restart
├─ Delete a pod:
│  └─ kubectl delete pod -n iot-platform <ingestion-pod-name>
│
├─ Watch it restart:
│  └─ Command: kubectl get pods -n iot-platform -w
│  └─ Old pod: Terminating → Terminated
│  └─ New pod: Pending → Running
│
├─ Verify still processing:
│  └─ Command: kubectl logs deployment/ingestion -n iot-platform
│  └─ Expected: New pod processing messages
│
└─ Result: Self-healing works! ✅

STEP 12: Test Scaling
├─ Scale to 3 replicas:
│  └─ Command: kubectl scale deployment ingestion --replicas=3 -n iot-platform
│
├─ Watch new pods start:
│  └─ Command: kubectl get pods -n iot-platform -w
│  └─ Expected: 3 ingestion pods running
│
├─ Check load distribution:
│  └─ Command: kubectl logs deployment/ingestion -n iot-platform --tail=5
│  └─ Expected: See logs from different pods
│
├─ Scale back down:
│  └─ Command: kubectl scale deployment ingestion --replicas=2 -n iot-platform
│
└─ Result: Auto-scaling works! ✅

DEPLOYMENT COMPLETE! 🎉
└─ Your app is running on K8s
   ├─ Services: 3 deployments, 4 pods
   ├─ Scaling: Easy (kubectl scale ...)
   ├─ Updates: Zero downtime (rolling updates)
   ├─ Recovery: Automatic
   ├─ Storage: Persistent
   ├─ Networking: Service discovery built-in
   └─ Production ready!
```

---

## Part 5: What to Do After Deployment

```
AFTER EVERYTHING IS DEPLOYED:

1. MONITOR YOUR SYSTEM
   ├─ Watch logs: kubectl logs -f deployment/ingestion -n iot-platform
   ├─ Monitor resources: kubectl top pods -n iot-platform
   └─ Check status: kubectl get all -n iot-platform

2. TEST DATA FLOW
   ├─ Publish test message to MQTT (or device sends real data)
   ├─ Check database: See data appearing in telemetry table
   └─ Verify: Multiple ingestion pods processing in parallel

3. VERIFY PERSISTENCE
   ├─ Delete a pod: kubectl delete pod <name> -n iot-platform
   ├─ New pod starts automatically
   ├─ Check database: Data still there!
   └─ Result: Persistent storage working

4. PLAN FOR UPDATES
   ├─ Modify code locally
   ├─ Test with docker-compose up
   ├─ Build new image: docker build -t ingestion:v2 .
   ├─ Push to registry: docker push username/ingestion:v2
   └─ Deploy: kubectl set image deployment/ingestion ingestion=username/ingestion:v2 -n iot-platform

5. SETUP MONITORING (Optional but Recommended)
   ├─ Install Prometheus for metrics
   ├─ Setup alerts for pod crashes
   ├─ Monitor CPU/Memory usage
   └─ Track data ingestion rates

6. BACKUP DATA (Important!)
   ├─ Regular database backups
   ├─ Export PVC data periodically
   ├─ Test restore procedures
   └─ Document disaster recovery plan

7. DOCUMENT YOUR SETUP
   ├─ Keep notes on configuration changes
   ├─ Document any custom settings
   ├─ Create runbooks for common issues
   └─ Train team members
```

---

## Part 6: Quick Decision Guide

```
┌────────────────────────────────────────────────────────┐
│        WHICH DEPLOYMENT SHOULD YOU CHOOSE?             │
└────────────────────────────────────────────────────────┘

CHOOSE DOCKER COMPOSE IF:
├─ ✓ You have 1 VM only
├─ ✓ Learning Docker/Kubernetes
├─ ✓ Simple local testing
├─ ✓ Don't need auto-restart
├─ ✓ Want minimal overhead
└─ Setup time: 15 minutes

CHOOSE KUBERNETES IF:
├─ ✓ Production deployment
├─ ✓ Need high availability
├─ ✓ Plan to scale
├─ ✓ Want auto-restart/healing
├─ ✓ Multiple services to manage
├─ ✓ Team managing deployments
└─ Setup time: 30-60 minutes

START WITH:
1. Docker Compose (Week 1) → Understand concepts
2. Then Kubernetes (Week 2+) → Production ready

NOT BOTH AT ONCE!
```

---

## Part 7: Troubleshooting Decision Tree

```
┌─────────────────────────────────────────┐
│        SOMETHING WENT WRONG?             │
└─────────────────────────────────────────┘

Is your app running at all?
│
├─ NO: Can't even start
│  ├─ Docker Compose:
│  │  └─ docker-compose logs -f ingestion
│  │     Look for: Image pull errors, permission denied, port in use
│  │
│  └─ Kubernetes:
│     └─ kubectl describe pod <name> -n iot-platform
│        Look for: ImagePullBackOff, CrashLoopBackOff, Pending
│
├─ PARTIALLY: Some parts work, some don't
│  ├─ Check which service is failing:
│  │  └─ docker ps (Docker Compose)
│  │  └─ kubectl get pods (Kubernetes)
│  │
│  └─ Read logs of failing service:
│     └─ docker logs <container-id>
│     └─ kubectl logs pod/<name>
│
└─ YES: Running but not working correctly
   ├─ Data not appearing in database?
   │  ├─ Check MQTT connection:
   │  │  └─ docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry
   │  │
   │  └─ Check database:
   │     └─ docker exec postgres psql -U iot_user -d iot_platform -c "SELECT * FROM telemetry;"
   │
   ├─ Performance issues?
   │  ├─ Check resource usage:
   │  │  └─ docker stats (Docker Compose)
   │  │  └─ kubectl top pods (Kubernetes)
   │  │
   │  └─ Adjust resource limits in deployment.yaml
   │
   └─ Connectivity issues?
      ├─ Check networking:
      │  └─ docker network ls (Docker Compose)
      │  └─ kubectl get svc (Kubernetes)
      │
      └─ Test connectivity:
         └─ docker exec debug nc -zv postgres 5432
         └─ kubectl exec debug -- nc -zv postgres 5432
```

---

## Your Checklist for Success

```
BEFORE DEPLOYMENT:
□ Understand Dockerfile (BEGINNER_GUIDE.md)
□ Understand Kubernetes (BEGINNER_GUIDE.md)
□ Read VISUAL_GUIDE.md for architecture
□ Tested locally with docker-compose
□ Docker image builds successfully
□ VM is ready and accessible

DEPLOYMENT DAY:
□ Follow DEPLOYMENT_GUIDE.md step by step
□ Don't skip steps!
□ Test each phase before moving to next
□ Keep terminal output for troubleshooting

AFTER DEPLOYMENT:
□ Check all pods running: kubectl get all -n iot-platform
□ Check logs for errors: kubectl logs -f deployment/ingestion
□ Test data flow: Verify database has data
□ Test resilience: Delete a pod, watch restart
□ Document any issues and solutions
□ Celebrate! 🎉

ONGOING:
□ Monitor system health
□ Plan for backups
□ Keep documentation updated
□ Test disaster recovery
□ Plan for scaling as data grows
```

---

**You have everything you need! Pick your path, follow the steps, and deploy! 🚀**
