# Quick Start Guide

Get your Ambient Orb system running in 5 minutes.

## Step 1: Get API Keys

### NewsAPI Key
1. Go to https://newsapi.org/register
2. Sign up for a free account
3. Copy your API key

### Generate Ambient Orb API Key
```bash
openssl rand -hex 32
```

## Step 2: Configure Environment

```bash
cd ambient-orb-api
cp .env.example .env
```

Edit `.env` and add your keys:
```bash
NEWS_API_KEY=your_newsapi_key_here
API_KEY=your_generated_api_key_here
```

## Step 3: Start the Server

### Option A: Using Docker Compose (Recommended)

```bash
docker-compose up -d
```

### Option B: Local Development

```bash
# Start Redis (optional - server works without it, but no caching)
docker run -d -p 6379:6379 redis:7-alpine

# Install dependencies
go mod download

# Run server (works even if Redis is not running)
go run cmd/server/main.go
```

**Note:** The API gracefully degrades if Redis is unavailable - it continues to function but without caching, so every request will fetch from NewsAPI.

## Step 4: Test the API

```bash
# Health check (no auth required)
curl http://localhost:8080/health

# Get sentiment (requires API key)
curl -H "Authorization: Bearer YOUR_API_KEY" \
     http://localhost:8080/api/sentiment/kindness
```

Expected response:
```json
{
  "level": "mid",
  "count": 64,
  "cached": false
}
```

## Step 5: Configure LSL Scripts

1. Open any LSL script in `lsl/ambient-orb/`
2. Update these two lines:
   ```lsl
   string API_URL = "https://your-domain.com/api/sentiment/kindness";
   string API_KEY = "your_generated_api_key_here";
   ```
3. Copy the script into your Second Life/OpenSim object

## Verification Checklist

- [ ] Server starts without errors
- [ ] Redis is connected
- [ ] Health endpoint returns `{"status":"healthy"}`
- [ ] Sentiment endpoint returns JSON with level/count/cached
- [ ] LSL script successfully queries the API
- [ ] Object changes color based on sentiment

## Common Issues

### "NEWS_API_KEY environment variable is required"
- Ensure `.env` file exists with valid NEWS_API_KEY

### "failed to connect to redis"
- Start Redis: `docker run -d -p 6379:6379 redis:7-alpine`

### LSL returns "Error: Invalid API key"
- Verify API_KEY in LSL script matches server configuration

## Next Steps

- Deploy to production (see README.md deployment section)
- Set up monitoring and logging
- Configure firewall rules
- Set up HTTPS with Let's Encrypt
- Create Kubernetes manifests for scaling

## Production Deployment

For production deployment:

1. Use a proper domain with HTTPS
2. Set up a reverse proxy (nginx/Caddy)
3. Configure Redis persistence
4. Set up monitoring (Prometheus/Grafana)
5. Enable structured logging
6. Configure rate limiting
7. Set up backup for Redis data

See README.md for detailed deployment instructions.
