# Running on Local Kubernetes

This guide shows you how to run the Health Reporter Operator and demo applications on your local Kubernetes cluster.

## Prerequisites

Choose one local Kubernetes option:

### Option 1: Docker Desktop (Easiest)
- [Install Docker Desktop](https://www.docker.com/products/docker-desktop)
- Enable Kubernetes in Settings → Kubernetes → Enable Kubernetes

### Option 2: Minikube
```bash
# Install minikube
brew install minikube  # macOS
# or
choco install minikube  # Windows
# or
curl -LO https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64
sudo install minikube-linux-amd64 /usr/local/bin/minikube

# Start cluster
minikube start --cpus=4 --memory=8192
```

### Option 3: Kind (Kubernetes in Docker)
```bash
# Install kind
brew install kind  # macOS
# or
choco install kind  # Windows

# Create cluster
kind create cluster --name aks-local
```

### Option 4: k3d (Lightweight K8s)
```bash
# Install k3d
brew install k3d  # macOS
# or
choco install k3d  # Windows

# Create cluster
k3d cluster create aks-local --agents 2
```

## Required Tools

```bash
# Verify kubectl is installed
kubectl version --client

# Verify cluster connection
kubectl cluster-info
kubectl get nodes
```

---

## Step 1: Build the Health Reporter Operator

### Option A: Build Locally

```bash
cd agent

# Build the Docker image
docker build -t health-reporter:local .

# For minikube, load the image
minikube image load health-reporter:local

# For kind, load the image
kind load docker-image health-reporter:local --name aks-local

# For Docker Desktop or k3d, the image is already available
```

### Option B: Use Pre-built Image (if available)

```bash
# Pull from Docker Hub or GitHub Container Registry
docker pull ghcr.io/tonyjoanes/health-reporter:latest

# Tag for local use
docker tag ghcr.io/tonyjoanes/health-reporter:latest health-reporter:local
```

---

## Step 2: Deploy the Health Reporter Operator

### Install CRDs

```bash
cd agent
kubectl apply -f config/crd/bases/health.stackdecision.io_healthreports.yaml
```

### Install RBAC

```bash
kubectl apply -f config/rbac/role.yaml
kubectl apply -f config/rbac/role_binding.yaml
```

### Update Manager Deployment for Local Use

Create a local version of the manager deployment:

```bash
# Copy the manager config
cp config/manager/manager.yaml config/manager/manager-local.yaml
```

Edit `config/manager/manager-local.yaml` and update the image:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: health-reporter-controller-manager
  namespace: health-reporter-system
spec:
  replicas: 1
  selector:
    matchLabels:
      control-plane: controller-manager
  template:
    metadata:
      labels:
        control-plane: controller-manager
    spec:
      containers:
      - name: manager
        image: health-reporter:local  # Changed from registry URL
        imagePullPolicy: IfNotPresent  # Changed for local images
        command:
        - /manager
        args:
        - --leader-elect
        livenessProbe:
          httpGet:
            path: /healthz
            port: 8081
          initialDelaySeconds: 15
          periodSeconds: 20
        readinessProbe:
          httpGet:
            path: /readyz
            port: 8081
          initialDelaySeconds: 5
          periodSeconds: 10
        resources:
          limits:
            cpu: 500m
            memory: 128Mi
          requests:
            cpu: 10m
            memory: 64Mi
        securityContext:
          allowPrivilegeEscalation: false
      securityContext:
        runAsNonRoot: true
      serviceAccountName: health-reporter-controller-manager
      terminationGracePeriodSeconds: 10
```

### Deploy the Manager

```bash
# Create namespace
kubectl create namespace health-reporter-system

# Apply the local manager deployment
kubectl apply -f config/manager/manager-local.yaml
```

### Verify Deployment

```bash
# Check if operator is running
kubectl get pods -n health-reporter-system

# Check logs
kubectl logs -n health-reporter-system -l control-plane=controller-manager -f
```

---

## Step 3: Create a Health Report

```bash
# Apply the sample health report
kubectl apply -f config/samples/health_v1_healthreport.yaml

# Check the health report status
kubectl get healthreports
kubectl describe healthreport healthreport-sample
```

---

## Step 4: Deploy Demo Applications (Optional)

### Deploy a Sample Application

```bash
# Create a test namespace
kubectl create namespace demo-app

# Deploy nginx as a test
kubectl create deployment nginx --image=nginx:latest -n demo-app
kubectl expose deployment nginx --port=80 --type=NodePort -n demo-app

# Verify deployment
kubectl get pods -n demo-app
kubectl get svc -n demo-app
```

### Access the Application

**For Minikube:**
```bash
minikube service nginx -n demo-app
```

**For Docker Desktop:**
```bash
kubectl port-forward -n demo-app svc/nginx 8080:80
# Visit http://localhost:8080
```

**For Kind:**
```bash
kubectl port-forward -n demo-app svc/nginx 8080:80
# Visit http://localhost:8080
```

---

## Step 5: Monitor Health

### View Health Reports

```bash
# List all health reports
kubectl get healthreports -A

# Detailed view
kubectl describe healthreport healthreport-sample

# Watch for changes
kubectl get healthreports -w
```

### Check Operator Logs

```bash
# View operator logs
kubectl logs -n health-reporter-system \
  -l control-plane=controller-manager \
  --tail=100 -f
```

---

## Differences from Azure AKS

| Feature | Azure AKS | Local K8s |
|---------|-----------|-----------|
| Infrastructure Provisioning | Bicep templates | Not applicable |
| Container Registry | Azure Container Registry | Local Docker / Docker Hub |
| Load Balancer | Azure Load Balancer | NodePort / Port Forwarding |
| Persistent Storage | Azure Disks | hostPath / Local PV |
| Networking | Azure CNI | Default CNI (varies by platform) |
| Health Reporter Operator | ✅ Works | ✅ Works |
| Monitoring CRDs | ✅ Works | ✅ Works |

---

## Development Workflow

### 1. Make Code Changes

```bash
cd agent
# Edit files in api/, controllers/, or main.go
```

### 2. Rebuild and Deploy

```bash
# Rebuild the image
docker build -t health-reporter:local .

# Reload into cluster (if needed)
minikube image load health-reporter:local
# or
kind load docker-image health-reporter:local --name aks-local

# Restart the operator
kubectl rollout restart deployment health-reporter-controller-manager \
  -n health-reporter-system
```

### 3. Test Changes

```bash
# Check logs
kubectl logs -n health-reporter-system \
  -l control-plane=controller-manager -f

# Test with sample CR
kubectl apply -f config/samples/health_v1_healthreport.yaml
kubectl get healthreports
```

---

## Troubleshooting

### Operator Pod Not Starting

```bash
# Check pod status
kubectl get pods -n health-reporter-system

# View pod events
kubectl describe pod -n health-reporter-system \
  -l control-plane=controller-manager

# Check logs
kubectl logs -n health-reporter-system \
  -l control-plane=controller-manager
```

### Image Pull Errors

```bash
# Verify image exists locally
docker images | grep health-reporter

# For minikube, ensure image is loaded
minikube image ls | grep health-reporter

# For kind, ensure image is loaded
docker exec -it aks-local-control-plane crictl images | grep health-reporter
```

### RBAC Issues

```bash
# Check service account
kubectl get sa -n health-reporter-system

# Check role bindings
kubectl get rolebinding,clusterrolebinding -A | grep health-reporter
```

### CRD Not Recognized

```bash
# Verify CRD is installed
kubectl get crds | grep healthreports

# Reinstall if needed
kubectl apply -f config/crd/bases/health.stackdecision.io_healthreports.yaml
```

---

## Clean Up

```bash
# Delete health reports
kubectl delete healthreport --all

# Delete operator
kubectl delete -f config/manager/manager-local.yaml
kubectl delete -f config/rbac/

# Delete CRDs
kubectl delete -f config/crd/bases/

# Delete namespace
kubectl delete namespace health-reporter-system

# Delete demo apps (if deployed)
kubectl delete namespace demo-app

# Stop the cluster (optional)
minikube stop          # for minikube
kind delete cluster --name aks-local  # for kind
k3d cluster delete aks-local          # for k3d
```

---

## Next Steps

- [Read the Health Reporter documentation](health-reporter-agent.md)
- [Learn about Kubernetes operators](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/)
- [Explore Kubebuilder](https://book.kubebuilder.io/)

---

## Tips for Local Development

1. **Use a local container registry** to speed up image loading
2. **Enable metrics server** for resource monitoring:
   ```bash
   kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml
   ```
3. **Use kubectl shortcuts**:
   ```bash
   alias k=kubectl
   alias kgp='kubectl get pods'
   alias kgs='kubectl get svc'
   ```
4. **Use stern for log aggregation**:
   ```bash
   brew install stern
   stern -n health-reporter-system .
   ```

---

**Happy Local Development! 🚀**

