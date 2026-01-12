#!/bin/bash
# Simple deployment script for Ambient Orb API on Kubernetes

set -e

echo "=== Ambient Orb API Kubernetes Deployment ==="
echo ""

# Check kubectl
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl not installed"
    exit 1
fi

# Check cluster connection
if ! kubectl cluster-info &> /dev/null; then
    echo "Error: Cannot connect to Kubernetes cluster"
    exit 1
fi

# Check if secrets exist
if kubectl get secret ambient-orb-secrets -n ambient-orb &> /dev/null 2>&1; then
    echo "✓ Secrets already exist"
else
    echo "Creating secrets..."
    echo ""
    read -p "Enter NEWS_API_KEY: " NEWS_API_KEY

    if [ -z "$NEWS_API_KEY" ]; then
        echo "Error: NEWS_API_KEY is required"
        exit 1
    fi

    API_KEY=$(openssl rand -hex 32)
    REDIS_PASSWORD=$(openssl rand -hex 16)

    kubectl create namespace ambient-orb 2>/dev/null || true

    kubectl create secret generic ambient-orb-secrets \
        --from-literal=news-api-key=$NEWS_API_KEY \
        --from-literal=api-key=$API_KEY \
        --from-literal=redis-password=$REDIS_PASSWORD \
        -n ambient-orb

    echo ""
    echo "✓ Secrets created"
    echo ""
    echo "Your API_KEY (save this for LSL scripts):"
    echo "$API_KEY"
    echo ""
fi

# Deploy resources
echo "Deploying resources..."
kubectl apply -f namespace.yaml
kubectl apply -f redis-deployment.yaml
kubectl apply -f redis-service.yaml
kubectl apply -f api-deployment.yaml
kubectl apply -f api-service.yaml

# Optional: Deploy ingress
read -p "Deploy ingress? (y/N) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    kubectl apply -f ingress.yaml
fi

echo ""
echo "Waiting for pods to be ready..."
kubectl wait --for=condition=ready pod -l app=redis -n ambient-orb --timeout=60s
kubectl wait --for=condition=ready pod -l app=ambient-orb-api -n ambient-orb --timeout=120s

echo ""
echo "=== Deployment Complete ==="
echo ""
kubectl get pods -n ambient-orb
echo ""
echo "View logs:"
echo "  kubectl logs -f deployment/ambient-orb-api -n ambient-orb"
echo ""
echo "Test API:"
echo "  kubectl run -it --rm test --image=curlimages/curl --restart=Never -n ambient-orb -- \\"
echo "    curl http://ambient-orb-api/health"
