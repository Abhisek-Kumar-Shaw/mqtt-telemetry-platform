# 🎓 Study Guide - Learn Docker & Kubernetes

## Your Complete Learning Path

I've created 6 comprehensive guides for you. Here's how to use them:

---

## 📚 Documentation Created for You

### 1. **QUICK_REFERENCE.md** ⭐ START HERE
- **Time:** 5 minutes
- **What:** One-page overview of every file
- **Why:** Quickly understand what each file does
- **Read when:** First thing (this morning!)

### 2. **VISUAL_GUIDE.md** 🎨 SECOND
- **Time:** 15 minutes
- **What:** ASCII diagrams and visualizations
- **Why:** See how everything connects
- **Read when:** After QUICK_REFERENCE (this afternoon)

### 3. **BEGINNER_GUIDE.md** 📖 CORE LEARNING
- **Time:** 30-45 minutes
- **What:** Deep dive into Docker & Kubernetes concepts
- **Why:** Understand the "why" behind everything
- **Read when:** When you have time to focus (tomorrow)

### 4. **LEARNING_PATH.md** 🗺️ PRACTICE GUIDE
- **Time:** Exercises for 4 weeks
- **What:** Hands-on exercises to learn by doing
- **Why:** Theory alone isn't enough - practice matters
- **Read when:** Use as reference while practicing

### 5. **FLOWCHART.md** 🗺️ DEPLOYMENT GUIDE
- **Time:** Reference during deployment
- **What:** Step-by-step flowcharts for deployment
- **Why:** Follow exact steps without confusion
- **Read when:** When you're ready to deploy

### 6. **DEPLOYMENT_GUIDE.md** 🚀 FINAL GUIDE
- **Time:** 60+ minutes (actual deployment)
- **What:** Complete deployment instructions
- **Why:** Everything needed from setup to verification
- **Read when:** After you've learned the concepts

---

## 🎯 Recommended Reading Order

### Week 1: Understand Concepts (Beginner)

**Monday:**
```
Morning:
1. Read: QUICK_REFERENCE.md (5 min)
   └─ Goal: Know what each file does

Afternoon:
2. Read: VISUAL_GUIDE.md (15 min)
   └─ Goal: Understand architecture with diagrams

Evening:
3. Skim: BEGINNER_GUIDE.md Part 1-2 (10 min)
   └─ Goal: Basic concepts
```

**Tuesday-Friday:**
```
Daily:
1. Read: BEGINNER_GUIDE.md (30 min per day)
   ├─ Part 1: Core Concepts
   ├─ Part 2: Architecture
   ├─ Part 3: File Explanations
   └─ Part 4: Working Together

2. Read: Corresponding visuals in VISUAL_GUIDE.md
   └─ Reinforce understanding with diagrams
```

### Week 2: Hands-On Practice (Intermediate)

**Monday-Tuesday:**
```
1. Test Locally:
   ├─ docker build -t ingestion:latest .
   ├─ docker-compose up -d
   └─ docker-compose logs -f

2. Practice Commands:
   ├─ docker ps
   ├─ docker logs
   ├─ docker-compose down
   └─ docker-compose up

Goal: Get comfortable with Docker commands
```

**Wednesday-Friday:**
```
1. Practice Kubernetes Concepts (on your own laptop):
   ├─ minikube start
   ├─ kubectl apply -k kubernetes/
   ├─ kubectl get all
   └─ kubectl logs

2. Practice Troubleshooting:
   ├─ Crash a pod
   ├─ Watch it restart
   ├─ Scale up/down
   └─ Check resource usage

Goal: Understand Kubernetes self-healing
```

### Week 3: Deployment Preparation (Advanced)

**Monday-Wednesday:**
```
1. Prepare:
   ├─ Have VM ready
   ├─ Have access credentials
   ├─ Docker installed on VM
   ├─ Kubernetes cluster ready (or plan to use Minikube)
   └─ All files transferred

2. Review:
   ├─ Read DEPLOYMENT_GUIDE.md Section 1-2
   ├─ Read FLOWCHART.md
   └─ Note any questions
```

**Thursday-Friday:**
```
1. Deploy to VM:
   ├─ Follow DEPLOYMENT_GUIDE.md exactly
   ├─ Choose Docker Compose OR Kubernetes
   ├─ Test each step
   └─ Verify everything works

Goal: Working deployment on VM!
```

---

## 📋 File-by-File Study Guide

### To Understand Dockerfile:

**Read:** BEGINNER_GUIDE.md Part 3
**Then:** VISUAL_GUIDE.md Section 2
**Then:** [Dockerfile](Dockerfile) in your project
**Practice:** Modify Dockerfile, rebuild, test
**Understand:**
- Multi-stage builds (why they're important)
- Layers (caching, size optimization)
- Base images (alpine vs ubuntu)

### To Understand docker-compose.yml:

**Read:** BEGINNER_GUIDE.md Part 3
**Then:** VISUAL_GUIDE.md Section 3
**Then:** [docker-compose.yml](docker-compose.yml) in your project
**Practice:**
- Run: `docker-compose up -d`
- Check: `docker-compose ps`
- Kill container: `docker kill <name>`
- Watch restart: `docker-compose logs -f`
**Understand:**
- Services definition
- Network connectivity
- Volume mounting
- Environment variables

### To Understand Kubernetes Namespace:

**Read:** BEGINNER_GUIDE.md Part 5
**Then:** [namespace.yaml](kubernetes/namespace.yaml)
**Practice:**
- Create: `kubectl apply -f namespace.yaml`
- List: `kubectl get namespace`
- Delete: `kubectl delete namespace iot-platform`
**Understand:**
- Isolation of resources
- Organization principle
- Access control boundary

### To Understand Secrets:

**Read:** BEGINNER_GUIDE.md Part 3
**Then:** [postgres-secret.yaml](kubernetes/postgres-secret.yaml)
**Practice:**
- Deploy: `kubectl apply -f kubernetes/postgres-secret.yaml`
- View: `kubectl get secret -n iot-platform`
- Read: `kubectl describe secret postgres-secret -n iot-platform`
**Understand:**
- Why secrets matter
- How they're injected into pods
- Security implications

### To Understand ConfigMaps:

**Read:** BEGINNER_GUIDE.md Part 3
**Then:** [postgres-configmap.yaml](kubernetes/postgres-configmap.yaml)
**Practice:**
- Deploy: `kubectl apply -f kubernetes/postgres-configmap.yaml`
- View: `kubectl get configmap -n iot-platform`
- Edit: Change a value, reapply
**Understand:**
- Public configuration
- How pods access them
- When to use ConfigMap vs Secret

### To Understand Deployments:

**Read:** BEGINNER_GUIDE.md Part 5
**Then:** VISUAL_GUIDE.md Section 4-6
**Then:** [postgres-deployment.yaml](kubernetes/postgres-deployment.yaml)
**Practice:**
- Deploy: `kubectl apply -f kubernetes/postgres-deployment.yaml`
- Scale: `kubectl scale deployment postgres --replicas=2`
- Monitor: `kubectl rollout status deployment/postgres`
- Update: Change image, redeploy
**Understand:**
- Replica management
- Pod lifecycle
- Self-healing
- Rolling updates

### To Understand Services:

**Read:** BEGINNER_GUIDE.md Part 5
**Then:** VISUAL_GUIDE.md Section 8
**Then:** [postgres-deployment.yaml](kubernetes/postgres-deployment.yaml) (look for Service section)
**Practice:**
- Deploy with service: `kubectl apply -f kubernetes/postgres-deployment.yaml`
- Test DNS: `kubectl exec <pod> -- nslookup postgres`
- Port forward: `kubectl port-forward svc/postgres 5432:5432`
**Understand:**
- DNS names
- Load balancing
- Service types (ClusterIP, NodePort, LoadBalancer)

### To Understand PersistentVolumeClaims:

**Read:** BEGINNER_GUIDE.md Part 7
**Then:** VISUAL_GUIDE.md Section 7
**Then:** [postgres-pvc.yaml](kubernetes/postgres-pvc.yaml)
**Practice:**
- Deploy PVC: `kubectl apply -f kubernetes/postgres-pvc.yaml`
- Check status: `kubectl get pvc -n iot-platform`
- Verify mount: `kubectl describe pvc postgres-pvc -n iot-platform`
**Understand:**
- Data persistence
- Storage allocation
- Pod/Storage binding

---

## 🧠 Key Concepts Quiz

### After Reading BEGINNER_GUIDE.md, you should know:

**Docker Questions:**
- Q1: What's the difference between Docker image and container?
  A: Image = blueprint, Container = running instance
- Q2: Why use multi-stage Docker builds?
  A: Smaller final image (compiler not included)
- Q3: What does .dockerignore do?
  A: Excludes files from being copied into image

**Kubernetes Questions:**
- Q1: What is a namespace?
  A: Isolated workspace for your application
- Q2: What's the difference between ConfigMap and Secret?
  A: ConfigMap = public, Secret = private/sensitive
- Q3: What happens when a pod crashes?
  A: Deployment restarts it automatically
- Q4: Why use Services?
  A: Stable DNS names for pods that come and go

**Architecture Questions:**
- Q1: How does ingestion connect to postgres?
  A: Through Service DNS name "postgres"
- Q2: How does data survive pod restarts?
  A: Persistent storage (PVC)
- Q3: What happens during rolling update?
  A: New pods start with new image, old pods killed gradually

---

## 📊 Study Checklist

### Week 1: Concepts

- [ ] Read QUICK_REFERENCE.md
- [ ] Read VISUAL_GUIDE.md
- [ ] Read BEGINNER_GUIDE.md Part 1-2
- [ ] Read BEGINNER_GUIDE.md Part 3 (Files explanation)
- [ ] Read BEGINNER_GUIDE.md Part 4-5 (How it works)
- [ ] Review BEGINNER_GUIDE.md Part 6-8 (Advanced concepts)

### Week 2: Practice

- [ ] Build docker image locally
- [ ] Run docker-compose up/down 5 times
- [ ] Kill containers and watch restart
- [ ] Check docker logs
- [ ] Start Kubernetes (minikube or kubeadm)
- [ ] Deploy kubernetes manifests locally
- [ ] Scale up and down
- [ ] Check kubernetes logs

### Week 3: Real Deployment

- [ ] Prepare VM environment
- [ ] Install Docker on VM
- [ ] Install Kubernetes on VM
- [ ] Transfer files to VM
- [ ] Follow DEPLOYMENT_GUIDE.md exactly
- [ ] Test each step
- [ ] Verify all services running
- [ ] Test data flow
- [ ] Test resilience (crash a pod)

---

## 💡 Learning Tips

### Tip 1: Learn by Breaking Things
```
✓ Crash a container
✓ Watch Kubernetes restart it
✓ Scale to 10 replicas
✓ Scale back to 1
✓ Update image version
✓ Delete PVC (data gone!)
✓ Delete PVC and recreate (data back!)

This teaches more than reading!
```

### Tip 2: Read Logs Constantly
```
docker logs <container>
docker-compose logs -f ingestion
kubectl logs deployment/ingestion -n iot-platform

Logs tell you everything:
- What succeeded ✓
- What failed ✗
- Why it failed (error message)
```

### Tip 3: Use kubectl describe
```
kubectl describe pod <name> -n iot-platform

Shows:
- Current state
- Startup sequence
- Events (what happened and when)
- Mounted volumes
- Environment variables
```

### Tip 4: Practice CLI Commands
```
Practice these commands until muscle memory:
- docker build
- docker run
- docker-compose up/down
- kubectl apply
- kubectl get
- kubectl logs
- kubectl describe
- kubectl scale
- kubectl delete
```

### Tip 5: Understand Errors
```
Don't skip error messages!

Example error: "ImagePullBackOff"
→ Means: Image doesn't exist or can't be pulled
→ Check: Image name, registry access, internet

Example error: "CrashLoopBackOff"
→ Means: Container starts but immediately crashes
→ Check: Container logs - read the error message!

Example error: "Pending"
→ Means: Waiting for resources (CPU, memory, storage)
→ Check: kubectl describe pod - "insufficient resources"
```

---

## 🎯 Your Goals

### By End of Week 1:
- ✅ Understand what Docker is
- ✅ Understand what Kubernetes is
- ✅ Know what each file does
- ✅ See how they connect

### By End of Week 2:
- ✅ Comfortable with Docker commands
- ✅ Can run docker-compose locally
- ✅ Familiar with kubectl commands
- ✅ Can deploy to Kubernetes locally

### By End of Week 3:
- ✅ Application running on VM
- ✅ Data persisting across restarts
- ✅ Auto-restart working
- ✅ Scaling working
- ✅ Ready for production!

---

## 🚀 Next Actions

**Right Now (Next 10 minutes):**
1. Open QUICK_REFERENCE.md
2. Skim it quickly
3. Identify which concepts are new to you

**Today (Next 2 hours):**
1. Read VISUAL_GUIDE.md carefully
2. Look at each diagram
3. Draw your own simplified version

**This Week:**
1. Read BEGINNER_GUIDE.md all the way through
2. Run docker-compose locally
3. Try kubectl commands locally

**Next Week:**
1. Prepare VM
2. Follow DEPLOYMENT_GUIDE.md
3. Deploy to VM

---

## ❓ Common Questions Beginners Have

**Q: Do I need to memorize all commands?**
A: No! You'll use the same commands repeatedly and they'll stick. Keep notes handy.

**Q: Should I use Docker or Kubernetes?**
A: Start with Docker Compose (easier), then Kubernetes (production-ready).

**Q: Why is this so complex?**
A: It's not complex, it's just new. Once you understand the concepts, it's actually simpler than manual management.

**Q: How long will this take to learn?**
A: Basic understanding: 1-2 weeks. Mastery: 3-6 months of practice.

**Q: Can I skip Kubernetes and just use Docker?**
A: Yes, for small single-VM setups. But Kubernetes is industry standard.

**Q: What if I break something?**
A: Perfect! That's how you learn. Delete namespace and start fresh.

---

## 📚 External Resources

### Official Documentation:
- Docker Docs: https://docs.docker.com
- Kubernetes Docs: https://kubernetes.io/docs
- kubectl Cheat Sheet: https://kubernetes.io/docs/reference/kubectl/cheatsheet

### Interactive Learning:
- Katacoda Kubernetes Tutorial (free): https://www.katacoda.com/courses/kubernetes
- Play with Docker (online): https://www.play-with-docker.com
- Play with Kubernetes (online): https://www.play-with-k8s.com

### Best Practices:
- 12 Factor App: https://12factor.net
- Container Best Practices: Official docs

---

**You have everything you need! Start reading, practice actively, and deploy with confidence! 💪**

*Last updated: January 2026*
