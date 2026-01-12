# Kubernetes Deployment

Simple Kubernetes manifests for deploying the Ambient Orb API with Redis cache.

## Files

- `namespace.yaml` - Creates the ambient-orb namespace
- `secrets.yaml` - Stores API keys and passwords (update before deploying!)
- `redis-deployment.yaml` - Redis cache deployment (ephemeral, no persistence)
- `redis-service.yaml` - Redis service
- `api-deployment.yaml` - API deployment (2 replicas)
- `api-service.yaml` - API service
- `ingress.yaml` - Ingress for external access (optional)

## Quick Deploy

### 1. Create Namespace and Secrets

```bash
kubectl apply -f namespace.yaml

# Create secrets (REQUIRED - use your actual values)
kubectl create secret generic ambient-orb-secrets \
  --from-literal=news-api-key=YOUR_NEWS_API_KEY \
  --from-literal=api-key=$(openssl rand -hex 32) \
  --from-literal=redis-password=$(openssl rand -hex 16) \
  -n ambient-orb
```

### 2. Deploy Redis and API

```bash
kubectl apply -f redis-deployment.yaml
kubectl apply -f redis-service.yaml
kubectl apply -f api-deployment.yaml
kubectl apply -f api-service.yaml
```

### 3. Deploy Ingress (Optional)

First, update `ingress.yaml` with your domain, then:

```bash
kubectl apply -f ingress.yaml
```

## All-in-One Deploy

```bash
# Create secrets first
kubectl create namespace ambient-orb
kubectl create secret generic ambient-orb-secrets \
  --from-literal=news-api-key=YOUR_NEWS_API_KEY \
  --from-literal=api-key=$(openssl rand -hex 32) \
  --from-literal=redis-password=$(openssl rand -hex 16) \
  -n ambient-orb

# Deploy everything
kubectl apply -f .
```

## Verify Deployment

```bash
# Check pods
kubectl get pods -n ambient-orb

# Check services
kubectl get svc -n ambient-orb

# View logs
kubectl logs -f deployment/ambient-orb-api -n ambient-orb
kubectl logs -f deployment/redis -n ambient-orb
```

## Test the API

### From within the cluster

```bash
# Get API key
API_KEY=$(kubectl get secret ambient-orb-secrets -n ambient-orb -o jsonpath='{.data.api-key}' | base64 -d)

# Test health endpoint
kubectl run -it --rm test --image=curlimages/curl --restart=Never -n ambient-orb -- \
  curl http://ambient-orb-api/health

# Test sentiment endpoint
kubectl run -it --rm test --image=curlimages/curl --restart=Never -n ambient-orb -- \
  curl -H "Authorization: Bearer $API_KEY" \
  http://ambient-orb-api/api/sentiment/kindness
```

### From outside the cluster (requires ingress)

```bash
API_KEY=$(kubectl get secret ambient-orb-secrets -n ambient-orb -o jsonpath='{.data.api-key}' | base64 -d)

curl -H "Authorization: Bearer $API_KEY" \
  https://api.ambient-orb.example.com/api/sentiment/kindness
```

## Configuration

### Update Domain

Edit `ingress.yaml` and change:
```yaml
- host: api.ambient-orb.example.com  # Your domain here
```

### Scale Replicas

```bash
# Manual scaling
kubectl scale deployment ambient-orb-api -n ambient-orb --replicas=3

# Or edit deployment
kubectl edit deployment ambient-orb-api -n ambient-orb
```

### Update Image

```bash
kubectl set image deployment/ambient-orb-api api=ambient-orb-api:v1.1.0 -n ambient-orb
```

## Architecture

```
┌─────────────────────┐
│   Ingress (nginx)   │
│   api.example.com   │
└──────────┬──────────┘
           │
           ↓
┌──────────────────────┐
│  ambient-orb-api     │
│  Service (ClusterIP) │
└──────────┬───────────┘
           │
    ┌──────┴──────┐
    ↓             ↓
┌────────┐   ┌────────┐
│API Pod │   │API Pod │
│  (2+)  │   │        │
└───┬────┘   └───┬────┘
    │            │
    └─────┬──────┘
          ↓
    ┌──────────┐
    │  Redis   │
    │ Service  │
    └─────┬────┘
          ↓
    ┌──────────┐
    │  Redis   │
    │   Pod    │
    └──────────┘
```

## Redis Notes

- **No Persistence**: Redis is deployed as a stateless cache
- **Data Loss on Restart**: Cache will be empty after pod restarts (this is intentional)
- **Cache Rebuild**: API will refetch from NewsAPI and rebuild cache automatically
- **Memory Limit**: 200MB max memory with LRU eviction policy
- **Optional Service**: API continues to function if Redis is unavailable (degrades gracefully)

## Troubleshooting

### Pods not starting

```bash
kubectl describe pod <pod-name> -n ambient-orb
kubectl get events -n ambient-orb --sort-by='.lastTimestamp'
```

### Check secrets

```bash
kubectl get secret ambient-orb-secrets -n ambient-orb
kubectl describe secret ambient-orb-secrets -n ambient-orb
```

### Redis connection issues

```bash
# Test Redis from API pod
kubectl exec -it deployment/ambient-orb-api -n ambient-orb -- sh
# Then: nc -zv redis 6379
```

### View all resources

```bash
kubectl get all -n ambient-orb
```

## Cleanup

```bash
# Delete all resources
kubectl delete -f .

# Or delete namespace (removes everything)
kubectl delete namespace ambient-orb
```

## Prerequisites

- Kubernetes cluster (1.24+)
- kubectl configured
- Container image built and available (or use imagePullPolicy: Never for local)
- Ingress controller (nginx-ingress) - if using ingress

## Production Recommendations

1. **Use a container registry**: Push your image to Docker Hub, GCR, ECR, etc.
2. **Configure TLS**: Uncomment TLS section in ingress.yaml and install cert-manager
3. **Set resource limits**: Adjust based on your traffic
4. **Monitor logs**: Use a logging solution like ELK or Loki
5. **Add NetworkPolicies**: Restrict pod-to-pod communication (optional)
6. **Use external secrets**: Consider using External Secrets Operator or Vault
