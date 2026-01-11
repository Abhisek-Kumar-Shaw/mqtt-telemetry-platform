# Deployment Guide: POC_code to Virtual Machine

## Prerequisites

### On Your VM (Ubuntu/CentOS):
```bash
# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/download/v2.24.0/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Install Kubernetes (using minikube for smaller VMs or kubeadm for production)
# Option 1: Minikube (single node - good for testing)
curl -LO https://github.com/kubernetes/minikube/releases/latest/download/minikube-linux-amd64
sudo install minikube-linux-amd64 /usr/local/bin/minikube

# Option 2: Kubernetes locally with Docker Desktop alternative or kubeadm
# For kubeadm setup, follow: https://kubernetes.io/docs/setup/production-environment/

# Install kubectl
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl
```

---

## Step 1: Build Docker Image Locally

```bash
cd /Users/abhisek/Desktop/GO-Project/POC_code

# Build the Docker image
docker build -t ingestion:latest .

# Tag for your registry (e.g., Docker Hub or private registry)
docker tag ingestion:latest your-username/ingestion:latest

# Push to registry (if using Docker Hub or similar)
docker login
docker push your-username/ingestion:latest
```

---

## Step 2: Deploy with Docker Compose (Quick Option)

**Transfer docker-compose.yml to your VM:**

```bash
scp docker-compose.yml your-user@your-vm-ip:/home/your-user/
scp schema.sql your-user@your-vm-ip:/home/your-user/
scp mosquitto.conf your-user@your-vm-ip:/home/your-user/
scp .env your-user@your-vm-ip:/home/your-user/
```

**On VM - Run services:**

```bash
cd /home/your-user/

# Update docker-compose.yml to use your built image
# Change: image: ingestion:latest to your-username/ingestion:latest

# Start services
docker-compose up -d

# Check logs
docker-compose logs -f ingestion

# Stop services
docker-compose down
```

---

## Step 3: Deploy with Kubernetes (Recommended for Production)

### 3.1 Setup Kubernetes Cluster

**Option A: Using Minikube (for development)**
```bash
# Start minikube with sufficient resources
minikube start --cpus=4 --memory=4096 --disk-size=20g

# Enable required addons
minikube addons enable storage-provisioner
```

**Option B: Using Kubeadm (for production)**
- Follow [Kubernetes official guide](https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/)

### 3.2 Create Container Registry (if using local/private registry)

```bash
# Start a local registry container
docker run -d -p 5000:5000 --restart=always --name registry registry:2

# Tag your image for local registry
docker tag ingestion:latest localhost:5000/ingestion:latest

# Push to local registry
docker push localhost:5000/ingestion:latest
```

### 3.3 Deploy to Kubernetes

**Transfer Kubernetes manifests to your VM:**

```bash
scp -r kubernetes/ your-user@your-vm-ip:/home/your-user/k8s/
```

**On VM - Deploy using Kustomize:**

```bash
# Navigate to your manifests
cd /home/your-user/k8s

# Deploy all resources
kubectl apply -k .

# Or deploy individual files
kubectl apply -f namespace.yaml
kubectl apply -f postgres-configmap.yaml
kubectl apply -f postgres-secret.yaml
kubectl apply -f postgres-pvc.yaml
kubectl apply -f postgres-deployment.yaml
kubectl apply -f mosquitto-configmap.yaml
kubectl apply -f mosquitto-pvc.yaml
kubectl apply -f mosquitto-deployment.yaml
kubectl apply -f ingestion-configmap.yaml
kubectl apply -f ingestion-secret.yaml
kubectl apply -f ingestion-deployment.yaml
```

### 3.4 Update Image Reference

Edit `kubernetes/ingestion-deployment.yaml`:
```yaml
image: your-registry/ingestion:latest  # Update this
imagePullPolicy: Always
```

If using local registry:
```yaml
image: localhost:5000/ingestion:latest
imagePullPolicy: Always
```

### 3.5 Monitor Kubernetes Deployment

```bash
# Check namespace
kubectl get namespace iot-platform

# Check all pods
kubectl get pods -n iot-platform

# Check deployments
kubectl get deployments -n iot-platform

# Check services
kubectl get services -n iot-platform

# View logs
kubectl logs -f -n iot-platform deployment/ingestion

# Get detailed status
kubectl describe pod -n iot-platform <pod-name>

# Port forward for debugging
kubectl port-forward -n iot-platform svc/postgres 5432:5432
kubectl port-forward -n iot-platform svc/mosquitto 1883:1883
```

---

## Step 4: Post-Deployment Verification

### 4.1 Check Database Connection

```bash
# Using Docker Compose
docker exec iot-postgres psql -U iot_user -d iot_platform -c "\dt"

# Using Kubernetes
kubectl exec -n iot-platform deployment/postgres -- psql -U iot_user -d iot_platform -c "\dt"
```

### 4.2 Test MQTT Broker

```bash
# Using Docker Compose
docker exec mosquitto mosquitto_sub -h localhost -t devices/+/telemetry

# Using Kubernetes
kubectl exec -n iot-platform deployment/mosquitto -- mosquitto_sub -h localhost -t devices/+/telemetry
```

### 4.3 Verify Ingestion Service

```bash
# Check if pods are running
kubectl get pods -n iot-platform

# View real-time logs
kubectl logs -f -n iot-platform deployment/ingestion
```

---

## Step 5: Production Considerations

### 5.1 Update Secrets

**Edit kubernetes/postgres-secret.yaml:**
```yaml
stringData:
  password: your-strong-password-here  # Change this!
```

**Edit kubernetes/ingestion-secret.yaml:**
```yaml
stringData:
  MQTT_USERNAME: "your-mqtt-user"
  MQTT_PASSWORD: "your-mqtt-password"
```

Apply changes:
```bash
kubectl apply -f kubernetes/postgres-secret.yaml
kubectl apply -f kubernetes/ingestion-secret.yaml
```

### 5.2 Set Resource Limits

Already configured in the deployment manifests. Adjust based on your VM resources.

### 5.3 Enable Persistent Storage

The manifests use `PersistentVolumeClaim` (PVC). For production:
- Use storage classes appropriate for your infrastructure
- Configure backup strategies
- Set up monitoring and alerting

### 5.4 Implement Health Checks & Monitoring

Add Prometheus monitoring (optional):
```yaml
# Add to your ingestion deployment
annotations:
  prometheus.io/scrape: "true"
  prometheus.io/port: "8080"
  prometheus.io/path: "/metrics"
```

---

## Step 6: Scaling & Updates

### 6.1 Scale Ingestion Service

```bash
# Scale to 3 replicas
kubectl scale deployment ingestion -n iot-platform --replicas=3

# Auto-scaling (requires metrics-server)
kubectl autoscale deployment ingestion -n iot-platform --min=1 --max=5 --cpu-percent=80
```

### 6.2 Update Application Image

```bash
# Rebuild locally
docker build -t your-registry/ingestion:v2 .
docker push your-registry/ingestion:v2

# Update deployment
kubectl set image deployment/ingestion ingestion=your-registry/ingestion:v2 -n iot-platform

# Verify rollout
kubectl rollout status deployment/ingestion -n iot-platform
```

---

## Troubleshooting

### Pods not starting?
```bash
# Check events
kubectl describe pod <pod-name> -n iot-platform

# View logs
kubectl logs -n iot-platform <pod-name>
```

### Database connection issues?
```bash
# Test connectivity
kubectl run -it --rm debug --image=busybox --restart=Never -- sh
# Inside container: nc -zv postgres 5432
```

### MQTT not connecting?
```bash
# Check mosquitto logs
kubectl logs -n iot-platform deployment/mosquitto

# Test MQTT port
kubectl run -it --rm debug --image=busybox --restart=Never -- sh
# Inside container: nc -zv mosquitto 1883
```

---

## Clean Up

### Remove Kubernetes Deployment
```bash
kubectl delete namespace iot-platform
```

### Remove Docker Compose
```bash
docker-compose down -v  # -v removes volumes
```

---

## CI/CD Integration (Optional)

Add to GitHub Actions `.github/workflows/deploy.yml`:
```yaml
name: Build and Deploy

on:
  push:
    branches: [main]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Build Docker Image
        run: docker build -t ${{ secrets.REGISTRY }}/ingestion:${{ github.sha }} .
      
      - name: Push to Registry
        run: docker push ${{ secrets.REGISTRY }}/ingestion:${{ github.sha }}
      
      - name: Deploy to VM
        run: |
          ssh user@vm-ip "cd /path && \
          docker pull ${{ secrets.REGISTRY }}/ingestion:${{ github.sha }} && \
          docker-compose up -d"
```

---

## Summary

✅ **Docker Compose** - Quick local testing, easy debugging  
✅ **Kubernetes** - Production-ready, scalable, self-healing  
✅ **Both** - Persistent storage, health checks, proper networking  

**Next Steps:**
1. Update image registry paths
2. Change default credentials
3. Configure resource limits for your VM
4. Set up monitoring
5. Test failover scenarios
