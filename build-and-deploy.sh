#!/bin/bash
set -e

# Script to build and deploy the NiFi Registry Operator

echo "========================================="
echo "NiFi Registry Operator Build & Deploy"
echo "========================================="

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "ERROR: Go is not installed!"
    echo "Please install Go 1.21+ from https://go.dev/dl/"
    exit 1
fi

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "ERROR: Docker is not installed!"
    echo "Please install Docker from https://docs.docker.com/get-docker/"
    exit 1
fi

# Set variables
OPERATOR_DIR="/home/rami/Work/nifi-registry-operator/nifi-registry-operator"
IMAGE_NAME="${IMAGE_NAME:-localhost:5000/nifi-registry-operator:latest}"

cd "$OPERATOR_DIR"

echo ""
echo "Step 1: Download dependencies..."
go mod download

echo ""
echo "Step 2: Build the operator..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -o bin/manager cmd/main.go

echo ""
echo "Step 3: Build Docker image..."
docker build -t "$IMAGE_NAME" .

echo ""
echo "Step 4: Push to registry (if using remote registry)..."
# Uncomment if pushing to remote registry
# docker push "$IMAGE_NAME"

echo ""
echo "Step 5: Update deployment manifest..."
sed -i "s|image: controller:latest|image: $IMAGE_NAME|g" config/manager/manager.yaml

echo ""
echo "Step 6: Deploy operator..."
kubectl apply -f config/manager/manager.yaml

echo ""
echo "========================================="
echo "Deployment complete!"
echo "========================================="
echo ""
echo "Check operator status:"
echo "  kubectl get pods -n nifi-registry-operator-system"
echo ""
echo "Check operator logs:"
echo "  kubectl logs -n nifi-registry-operator-system -l control-plane=controller-manager -f"
echo ""
echo "Check NiFi Registry resources:"
echo "  kubectl get nifiregistries"
