# Installation Guide

## Prerequisites

The operator requires Go 1.21+ and Docker to build. The CRD and RBAC have already been deployed.

## Current Status

✅ CRD deployed: `nifiregistries.nifiregistry.bbr-solution.com`
✅ RBAC configured (ServiceAccount, ClusterRole, ClusterRoleBinding)
✅ NiFi Registry resource created: `simple-nifiregistry`
❌ Operator controller not running (needs to be built)

## Option 1: Build and Deploy Locally (Recommended for Development)

### Requirements
- Go 1.21+
- Docker
- kubectl access to cluster

### Steps

1. **Install Go** (if not installed):
   ```bash
   wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
   sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
   export PATH=$PATH:/usr/local/go/bin
   ```

2. **Build and deploy**:
   ```bash
   cd /home/rami/Work/nifi-registry-operator/nifi-registry-operator
   ./build-and-deploy.sh
   ```

## Option 2: Run Operator Outside Cluster (Quick Testing)

This runs the operator on your local machine, watching the cluster:

```bash
cd /home/rami/Work/nifi-registry-operator/nifi-registry-operator

# Download dependencies
go mod download

# Run operator locally
go run cmd/main.go
```

The operator will:
- Connect to your Kubernetes cluster using ~/.kube/config
- Watch for NifiRegistry resources
- Reconcile the `simple-nifiregistry` resource
- Create StatefulSet, Service, ConfigMap, PVC

## Option 3: Use Pre-built Image (If Available)

If you have a pre-built image:

```bash
# Update the image in the deployment
export IMAGE="your-registry/nifi-registry-operator:v0.1.0"
sed -i "s|image: controller:latest|image: $IMAGE|g" config/manager/manager.yaml

# Deploy
kubectl apply -f config/manager/manager.yaml
```

## Verify Deployment

### Check operator pod:
```bash
kubectl get pods -n nifi-registry-operator-system
```

### Check operator logs:
```bash
kubectl logs -n nifi-registry-operator-system -l control-plane=controller-manager -f
```

### Check NiFi Registry status:
```bash
kubectl get nifiregistries
kubectl describe nifiregistry simple-nifiregistry
```

### Check created resources:
```bash
kubectl get statefulsets
kubectl get services
kubectl get configmaps
kubectl get pvc
```

## What Happens After Operator Starts

Once the operator is running, it will immediately detect the `simple-nifiregistry` resource and:

1. Create ConfigMap: `simple-nifiregistry-config`
2. Create Service: `simple-nifiregistry`
3. Create StatefulSet: `simple-nifiregistry`
4. Create PVC: `flow-storage-simple-nifiregistry-0`
5. Update status with State, Ready, and URL

The NiFi Registry will be accessible at:
```
http://simple-nifiregistry.default.svc.cluster.local:18080
```

## Troubleshooting

### Operator fails to start
Check RBAC permissions:
```bash
kubectl get clusterrole nifi-registry-operator-role
kubectl get clusterrolebinding nifi-registry-operator-rolebinding
```

### Resources not created
Check operator logs for reconciliation errors:
```bash
kubectl logs -n nifi-registry-operator-system -l control-plane=controller-manager
```

### NiFi Registry pod not starting
Check StatefulSet and pod events:
```bash
kubectl describe statefulset simple-nifiregistry
kubectl describe pod simple-nifiregistry-0
kubectl logs simple-nifiregistry-0
```
