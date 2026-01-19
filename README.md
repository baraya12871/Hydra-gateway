# 🐲 Hydra Gateway

**Universal Multi-Provider AI API Gateway**

Hydra Gateway is a production-ready, intelligent reverse proxy that manages API keys across multiple AI providers (Gemini, OpenAI, Anthropic) with automatic failover, response caching, and real-time monitoring.

[![Go Version](https://img.shields.io/badge/Go-1.21.6-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](Dockerfile)

## ✨ Features

- 🔄 **Smart Key Rotation** - Automatic rotation with intelligent cooldown tracking
- 🚀 **Automatic Failover** - Up to 3 retry attempts with different keys per request
- 💾 **Response Caching** - SHA256-based caching with 1-hour TTL
- 🎯 **Universal API** - Provider-agnostic endpoint with intelligent routing
- 📊 **Real-time Dashboard** - Beautiful monitoring UI with live metrics
- 🔍 **Health Monitoring** - Proactive background checks every 15 minutes
- 🌐 **Multi-Provider Support** - Gemini, OpenAI, and Anthropic
- 🐳 **Docker Ready** - Minimal distroless image for production

## 🚀 Quick Start

### Prerequisites

- Go 1.21.6 or later
- Docker (optional, for containerized deployment)

### Local Development

1. **Clone the repository**
```bash
git clone <repository-url>
cd gateway
```

2. **Configure API keys**
```bash
cp keys.example.json keys.json
# Edit keys.json with your API keys
```

3. **Run locally**
```bash
chmod +x run-local.sh
./run-local.sh
```

4. **Access the gateway**
- Gateway: http://localhost:8099
- Dashboard: http://localhost:8099/dashboard
- Status API: http://localhost:8099/api/status

### Docker Deployment

```bash
docker compose up -d
```

## 📖 API Endpoints

### Universal API (Intelligent Routing)

**Endpoint**: `POST /v1/hydra/chat/completions`

Automatically routes to the healthiest provider based on availability.

**Virtual Models**:
- `hydra-fast` - Fast responses (prefers gpt-4o-mini, falls back to gemini-1.5-flash)
- `hydra-smart` - Best quality (prefers gpt-4o, falls back to claude-3-5-sonnet-latest, then gemini-1.5-pro)

**Example Request**:
```bash
curl -X POST http://localhost:8099/v1/hydra/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "hydra-fast",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

### Direct Provider Access

| Provider | Endpoint | Example |
|----------|----------|---------|
| **Gemini** | `/v1beta/models/{model}:generateContent` | `/v1beta/models/gemini-1.5-flash:generateContent` |
| **OpenAI** | `/v1/chat/completions` | Standard OpenAI format |
| **Anthropic** | `/v1/messages` | Standard Anthropic format |

### Monitoring

- **Dashboard**: `GET /` or `GET /dashboard`
- **Status API**: `GET /api/status`

**Status Response**:
```json
{
  "providers": {
    "Gemini": {"active": 6, "cooldown": 0, "total": 6},
    "OpenAI": {"active": 1, "cooldown": 0, "total": 1},
    "Anthropic": {"active": 0, "cooldown": 0, "total": 0}
  },
  "cache": {
    "hits": 42,
    "misses": 15,
    "entries": 8
  },
  "timestamp": "2026-01-19T09:26:00+07:00",
  "version": "1.2.0-dragon"
}
```

## ⚙️ Configuration

### API Keys (`keys.json`)

```json
{
  "gemini": [
    "AIzaSy...",
    "AIzaSy..."
  ],
  "anthropic": [
    "sk-ant-..."
  ],
  "openai": [
    "sk-proj-..."
  ]
}
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8099` | Server port |
| `KEYS_FILE` | `keys.json` | Path to API keys file |

## 🏗️ Architecture

```
┌─────────────┐
│   Clients   │
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────┐
│     Hydra Gateway :8099         │
│  ┌───────────────────────────┐  │
│  │  Intelligent Router       │  │
│  └───────────┬───────────────┘  │
│              │                   │
│  ┌───────────┼───────────────┐  │
│  │           │               │  │
│  ▼           ▼               ▼  │
│ Gemini    OpenAI        Anthropic│
│ Proxy      Proxy          Proxy  │
└─────────────────────────────────┘
       │           │           │
       ▼           ▼           ▼
   Gemini API  OpenAI API  Anthropic API
```

**Core Components**:
- **Rotator** - Smart key rotation with cooldown tracking
- **Proxy** - Reverse proxy with retry logic and caching
- **Checker** - Background health monitoring
- **Cache** - In-memory response cache

## 🚢 Production Deployment

### Remote Deployment

The included `deploy.sh` script automates deployment to a remote server:

```bash
chmod +x deploy.sh
./deploy.sh
```

**Default Configuration**:
- Remote Host: `10.10.12.230`
- User: `alby`
- Directory: `~/hydra-gateway`

Edit `deploy.sh` to customize for your environment.

### Docker Compose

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

## 📊 Monitoring Dashboard

Access the beautiful real-time dashboard at `http://localhost:8099/dashboard`

**Features**:
- Live provider health status
- Active/cooldown key counts
- Cache hit/miss ratio
- Auto-refresh every 3 seconds
- Premium dark theme UI

## 🔧 Development

### Project Structure

```
gateway/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── cache/              # Response caching
│   ├── checker/            # Health monitoring
│   ├── proxy/              # Reverse proxy
│   └── rotator/            # Key rotation
├── keys.json               # API key configuration
├── models.json             # Gemini model metadata
├── Dockerfile              # Production container
├── docker-compose.yml      # Docker orchestration
└── run-local.sh           # Local development script
```

### Running Tests

```bash
# Run all tests
go test ./... -v

# Run with coverage
go test ./... -cover

# Run with race detection
go test ./... -race
```

### Building

```bash
# Local build
CGO_ENABLED=0 go build -o hydra-gateway ./cmd/server/main.go

# Docker build
docker build -t hydra-gateway .
```

## 🎯 Use Cases

1. **Cost Optimization** - Reduce API costs with intelligent caching
2. **High Availability** - Automatic failover between providers
3. **Quota Management** - Smart cooldown prevents quota exhaustion
4. **Development** - Single gateway for all AI providers
5. **Multi-Provider Apps** - Abstract provider differences

## 🔒 Security

- Distroless runtime image (minimal attack surface)
- No hardcoded credentials
- API keys loaded from external file
- CORS support for web clients

## 📝 License

MIT License - see LICENSE file for details

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📧 Support

For issues and questions, please open an issue on GitHub.

---

**Version**: 1.2.0-dragon  
**Made with ❤️ using Go**
