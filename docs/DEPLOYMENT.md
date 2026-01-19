# Deployment Guide

Complete guide for deploying Hydra Gateway in various environments.

## Table of Contents

- [Local Development](#local-development)
- [Docker Deployment](#docker-deployment)
- [Production Deployment](#production-deployment)
- [Monitoring](#monitoring)
- [Troubleshooting](#troubleshooting)

---

## Local Development

### Prerequisites

- Go 1.21.6 or later
- Git

### Setup

1. **Clone the repository:**
```bash
git clone <repository-url>
cd gateway
```

2. **Configure API keys:**
```bash
cp keys.example.json keys.json
```

Edit `keys.json` with your actual API keys:
```json
{
  "gemini": ["AIzaSy..."],
  "anthropic": ["sk-ant-..."],
  "openai": ["sk-proj-..."]
}
```

3. **Run the gateway:**
```bash
chmod +x run-local.sh
./run-local.sh
```

4. **Verify it's running:**
```bash
curl http://localhost:8099/api/status
```

### Development Workflow

**Run with auto-reload:**
```bash
# Install air for hot reload
go install github.com/cosmtrek/air@latest

# Run with air
air
```

**Run tests:**
```bash
go test ./... -v
```

**Build binary:**
```bash
CGO_ENABLED=0 go build -o hydra-gateway ./cmd/server/main.go
./hydra-gateway
```

---

## Docker Deployment

### Local Docker

1. **Build the image:**
```bash
docker build -t hydra-gateway .
```

2. **Run with Docker Compose:**
```bash
docker compose up -d
```

3. **View logs:**
```bash
docker compose logs -f
```

4. **Stop the gateway:**
```bash
docker compose down
```

### Docker Configuration

**docker-compose.yml:**
```yaml
services:
  hydra:
    build: .
    container_name: hydra-gateway
    restart: always
    ports:
      - "8099:8099"
    volumes:
      - ./keys.json:/app/keys.json
    environment:
      - PORT=8099
```

**Dockerfile highlights:**
- Multi-stage build (golang:1.22-alpine → distroless/static)
- CGO disabled for static binary
- Minimal runtime image (~20MB)
- Exposed port: 8099

---

## Production Deployment

### Remote Server Deployment

The included `deploy.sh` script automates deployment to a remote server.

**Default configuration:**
- Remote Host: `10.10.12.230`
- User: `alby`
- Directory: `~/hydra-gateway`

**Customize deployment:**

Edit `deploy.sh`:
```bash
REMOTE_USER="your-user"
REMOTE_HOST="your-server-ip"
REMOTE_DIR="~/hydra-gateway"
```

**Deploy:**
```bash
chmod +x deploy.sh
./deploy.sh
```

**What it does:**
1. Syncs files via rsync (excludes .git, tmp, binaries)
2. Builds Docker image on remote server
3. Restarts container with `docker compose`

### Manual Remote Deployment

1. **Copy files to server:**
```bash
rsync -avz --exclude '.git' --exclude 'tmp' \
  . user@server:~/hydra-gateway
```

2. **SSH to server:**
```bash
ssh user@server
cd ~/hydra-gateway
```

3. **Build and run:**
```bash
docker compose down
docker compose up -d --build
```

### Systemd Service (Alternative)

For non-Docker deployments:

**Create service file:** `/etc/systemd/system/hydra-gateway.service`
```ini
[Unit]
Description=Hydra Gateway
After=network.target

[Service]
Type=simple
User=hydra
WorkingDirectory=/opt/hydra-gateway
ExecStart=/opt/hydra-gateway/hydra-gateway
Restart=always
RestartSec=10
Environment="PORT=8099"

[Install]
WantedBy=multi-user.target
```

**Enable and start:**
```bash
sudo systemctl enable hydra-gateway
sudo systemctl start hydra-gateway
sudo systemctl status hydra-gateway
```

---

## Configuration

### Environment Variables

Create `.env` file:
```bash
PORT=8099
KEYS_FILE=keys.json
CACHE_TTL=3600
HEALTH_CHECK_INTERVAL=900
LOG_LEVEL=info
```

### API Keys Management

**Hot-reload keys:**

The gateway loads `keys.json` at startup. To update keys:

1. Edit `keys.json`
2. Restart the gateway:
```bash
docker compose restart
# or
systemctl restart hydra-gateway
```

**Key rotation strategy:**
- Add new keys to the array
- Remove old/expired keys
- Keep at least 2 keys per provider for redundancy

---

## Monitoring

### Dashboard Access

Access the web dashboard:
```
http://your-server:8099/dashboard
```

**Features:**
- Real-time provider health
- Cache performance metrics
- Auto-refresh every 3 seconds

### Status API

Monitor programmatically:
```bash
curl http://your-server:8099/api/status | jq
```

**Set up monitoring alerts:**

```bash
#!/bin/bash
# check-hydra.sh
STATUS=$(curl -s http://localhost:8099/api/status)
ACTIVE_GEMINI=$(echo $STATUS | jq '.providers.Gemini.active')

if [ "$ACTIVE_GEMINI" -lt 2 ]; then
  echo "WARNING: Only $ACTIVE_GEMINI Gemini keys active"
  # Send alert (email, Slack, etc.)
fi
```

### Logs

**Docker logs:**
```bash
docker compose logs -f hydra
```

**Systemd logs:**
```bash
journalctl -u hydra-gateway -f
```

**Log format:**
```
2026/01/19 09:26:00 🐲 Hydra initialized: Gemini (6), Anthropic (2), OpenAI (1)
2026/01/19 09:26:00 [Checker] Starting background health checks every 15m0s
2026/01/19 09:26:00 Hydra Gateway listening on port 8099
2026/01/19 09:26:15 [Hydra] Routing hydra-fast -> OpenAI (gpt-4o-mini)
2026/01/19 09:26:15 [OpenAI] ⚡ Cache HIT for /v1/chat/completions
```

---

## Reverse Proxy (Nginx)

For production, use Nginx as reverse proxy:

**nginx.conf:**
```nginx
upstream hydra_backend {
    server localhost:8099;
}

server {
    listen 80;
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://hydra_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

**Enable HTTPS with Let's Encrypt:**
```bash
sudo certbot --nginx -d api.yourdomain.com
```

---

## Troubleshooting

### Gateway won't start

**Check logs:**
```bash
docker compose logs hydra
```

**Common issues:**
- Port 8099 already in use: Change `PORT` in docker-compose.yml
- Missing keys.json: Copy from keys.example.json
- Invalid JSON in keys.json: Validate with `jq . keys.json`

### All keys in cooldown

**Check status:**
```bash
curl http://localhost:8099/api/status | jq '.providers'
```

**Solutions:**
- Wait for cooldown to expire
- Add more API keys
- Check provider quotas/billing

### Cache not working

**Verify cache stats:**
```bash
curl http://localhost:8099/api/status | jq '.cache'
```

**Notes:**
- Streaming responses are not cached
- Cache key is SHA256(path + body)
- TTL is 1 hour

### High latency

**Possible causes:**
- All primary keys in cooldown (using fallback providers)
- Network issues to provider APIs
- Cache disabled or not hitting

**Solutions:**
- Add more keys per provider
- Check network connectivity
- Monitor cache hit ratio

---

## Security Best Practices

1. **Firewall:** Only expose port 8099 to trusted networks
2. **API Keys:** Store keys.json with restricted permissions (600)
3. **HTTPS:** Always use HTTPS in production (via Nginx)
4. **Updates:** Keep Go and dependencies updated
5. **Monitoring:** Set up alerts for unusual activity

---

## Scaling

### Horizontal Scaling

For high traffic, run multiple instances:

**Load balancer (Nginx):**
```nginx
upstream hydra_cluster {
    server hydra1:8099;
    server hydra2:8099;
    server hydra3:8099;
}
```

**Note:** Current cache is in-memory. For distributed setup, consider:
- Redis for shared cache
- Consistent key distribution
- Health check coordination

### Vertical Scaling

**Resource recommendations:**
- **Development:** 512MB RAM, 1 CPU
- **Production (low traffic):** 1GB RAM, 2 CPU
- **Production (high traffic):** 2GB+ RAM, 4+ CPU

---

## Backup and Recovery

**Backup keys.json:**
```bash
cp keys.json keys.json.backup
```

**Backup configuration:**
```bash
tar -czf hydra-backup-$(date +%Y%m%d).tar.gz \
  keys.json docker-compose.yml .env
```

**Recovery:**
```bash
tar -xzf hydra-backup-20260119.tar.gz
docker compose up -d
```

---

## Support

For issues and questions:
- Check logs first
- Review this documentation
- Open an issue on GitHub
- Contact support team
