# Ambient Orb API

A Go-based REST API that provides sentiment data from news articles for ambient visualization orbs in Second Life/OpenSim. The API fetches news article counts from NewsAPI.org, categorizes them into sentiment levels (low/mid/high), and caches results in Redis.

## Overview

The Ambient Orb system consists of:
- **Go Backend API**: Fetches news data, calculates sentiment levels, and caches results
- **LSL Scripts**: Individual scripts for 20 different keywords that query the API and set object colors

## Features

- **20 Sentiment Keywords**: Tracks both positive (kindness, happiness, love, etc.) and negative (war, violence, crisis, etc.) sentiments
- **Intelligent Caching**: Redis caching with 24-hour TTL to minimize API calls and costs
- **Graceful Degradation**: Continues to function even if Redis is unavailable (cache disabled)
- **API Key Authentication**: Secure endpoint access with Bearer token authentication
- **RESTful Design**: Clean, simple HTTP API with JSON responses
- **Graceful Shutdown**: Proper signal handling and connection cleanup
- **Structured Logging**: Request logging with duration and status tracking
- **Error Recovery**: Panic recovery middleware for stability

## Architecture

```
┌─────────────┐         ┌──────────────┐         ┌──────────────┐
│ LSL Scripts │ ───────>│  Go API      │ ───────>│  NewsAPI.org │
│  (20 orbs)  │         │  + Redis     │         │              │
└─────────────┘         └──────────────┘         └──────────────┘
     │                         │
     │                         ├─ Cache Check
     │                         ├─ Threshold Logic
     │                         └─ Response: low|mid|high
     │
     └─ Sets object color based on sentiment level
```

## Prerequisites

- Go 1.22 or later
- Redis server
- NewsAPI.org API key (get one at https://newsapi.org)

## Installation

### Option 1: Download Binary (Recommended)

Download pre-built binaries from the [Releases page](https://github.com/yourusername/ambient-orb-api/releases):

```bash
# Linux amd64
wget https://github.com/yourusername/ambient-orb-api/releases/download/v1.0.0/ambient-orb-api_1.0.0_linux_x86_64.tar.gz
tar xzf ambient-orb-api_1.0.0_linux_x86_64.tar.gz
./ambient-orb-api
```

### Option 2: Docker/GHCR

```bash
docker pull ghcr.io/yourusername/ambient-orb-api:latest
```

### Option 3: Build from Source

```bash
# Clone repository
git clone https://github.com/yourusername/ambient-orb-api
cd ambient-orb-api

# Install dependencies
go mod download

# Build
go build -o ambient-orb-api ./cmd/server
```

### 3. Configure environment variables

Create a `.env` file or export these variables:

```bash
# Required
export NEWS_API_KEY="your-newsapi-key-here"
export API_KEY="your-secure-api-key-for-lsl-scripts"

# Optional (defaults shown)
export REDIS_ADDR="localhost:6379"
export REDIS_PASSWORD=""
export PORT="8080"
```

### 4. Start Redis

```bash
# Using Docker
docker run -d -p 6379:6379 redis:7-alpine

# Or using local Redis
redis-server
```

### 5. Run the server

```bash
go run cmd/server/main.go
```

## API Endpoints

### GET /api/sentiment/:keyword

Get sentiment level for a specific keyword.

**Headers:**
```
Authorization: Bearer YOUR_API_KEY
```

**Response:**
```json
{
  "level": "mid",
  "count": 450,
  "cached": true
}
```

**Status Codes:**
- `200 OK`: Success
- `400 Bad Request`: Invalid keyword
- `401 Unauthorized`: Invalid or missing API key
- `500 Internal Server Error`: Server or upstream error

**Supported Keywords:**

*Positive sentiments:*
- kindness, happiness, love, peace, breakthrough
- recovery, victory, growth, innovation, agreement

*Negative sentiments:*
- war, violence, sadness, anger, crisis
- collapse, conflict, scandal, decline, threat

### GET /api/keywords

List all supported keywords.

**Response:**
```json
{
  "keywords": ["kindness", "happiness", "love", ...]
}
```

### GET /health

Health check endpoint (no authentication required).

**Response:**
```json
{
  "status": "healthy"
}
```

## Threshold Logic

Each keyword has thresholds based on monthly averages:

| Keyword | Avg | Low Threshold | High Threshold |
|---------|-----|---------------|----------------|
| kindness | 64 | < 32 | > 96 |
| happiness | 80 | < 40 | > 120 |
| love | 1494 | < 747 | > 2241 |
| war | 2159 | < 1079 | > 3238 |
| ... | ... | ... | ... |

Levels are calculated as:
- **Low**: count < low_threshold
- **Mid**: low_threshold ≤ count ≤ high_threshold
- **High**: count > high_threshold

## LSL Scripts

Individual LSL scripts are provided in `lsl/ambient-orb/` for each keyword. Each script:
1. Queries the API every 12 hours
2. Parses the JSON response
3. Sets the object color based on the sentiment level
4. Supports manual refresh on touch

### Configuration

Edit each LSL script to set:
```lsl
string API_URL = "https://your-domain.com/api/sentiment/kindness";
string API_KEY = "your-api-key-here";
```

### Color Scheme

Each keyword has three color levels:
- **COLOR_LOW**: Barely visible (low news activity)
- **COLOR_MID**: Midway intensity (moderate activity)
- **COLOR_HIGH**: Full color (high activity)

## Deployment

### Docker Compose (Quick Start)

Build and run with Docker Compose:

```bash
docker-compose up -d
```

This will start both the API and Redis with persistent storage.

### Kubernetes (Production)

Simple Kubernetes manifests for production deployment.

**Quick Deploy:**
```bash
# Create namespace and secrets
kubectl create namespace ambient-orb
kubectl create secret generic ambient-orb-secrets \
  --from-literal=news-api-key=YOUR_NEWS_API_KEY \
  --from-literal=api-key=$(openssl rand -hex 32) \
  --from-literal=redis-password=$(openssl rand -hex 16) \
  -n ambient-orb

# Deploy all resources
kubectl apply -f k8s/

# Check status
kubectl get pods -n ambient-orb
```

**What's Included:**
- Redis deployment (ephemeral cache, no persistence)
- API deployment (2 replicas by default)
- Services for both components
- Ingress for external access (optional)
- Health checks and resource limits

See [k8s/README.md](k8s/README.md) for detailed Kubernetes documentation.

### Environment Variables for Production

```bash
NEWS_API_KEY=your_newsapi_key
API_KEY=your_secure_random_key
REDIS_ADDR=redis:6379
REDIS_PASSWORD=your_redis_password
PORT=8080
```

## Development

### Run tests

```bash
go test ./...
```

### Format code

```bash
go fmt ./...
```

### Lint

```bash
golangci-lint run
```

## Monitoring

The API logs all requests with:
- HTTP method and path
- Status code
- Request duration
- Remote address

Example log output:
```
method=GET path=/api/sentiment/kindness status=200 duration=45ms remote_addr=127.0.0.1:12345
```

## Rate Limiting

NewsAPI.org free tier limits:
- 100 requests per day
- 1 request per second

The Redis cache (24-hour TTL) helps stay within these limits:
- 20 keywords × 1 request/day = 20 requests/day

## Security

- API key authentication on all sentiment endpoints
- CORS headers for browser/LSL access
- Panic recovery middleware
- No sensitive data in logs
- Environment-based configuration

## Cost Optimization

- **Redis caching**: Reduces API calls by >95%
- **Yesterday's data**: Consistent cache keys per day
- **12-hour polling**: LSL scripts query twice daily max
- **Batch efficiency**: Single request per keyword per day

## Troubleshooting

### Redis connection error
```
failed to connect to redis: dial tcp: connection refused
```
**Solution**: Ensure Redis is running on the configured address.

### NewsAPI error
```
newsapi returned status 401
```
**Solution**: Check your NEWS_API_KEY is valid.

### LSL HTTP 401 error
```
Error: Invalid API key
```
**Solution**: Verify API_KEY in LSL script matches server configuration.

## License

MIT License - see LICENSE file for details.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## Support

For issues and questions, please open an issue on GitHub.
