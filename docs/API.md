# API Documentation

Complete API reference for Hydra Gateway endpoints.

## Base URL

```
http://localhost:8099
```

## Authentication

API keys are configured in `keys.json` and managed automatically by the gateway. No authentication headers are required from clients.

---

## Universal API

### POST /v1/hydra/chat/completions

Intelligent routing endpoint that automatically selects the healthiest provider.

**Virtual Models:**

| Model | Description | Routing Logic |
|-------|-------------|---------------|
| `hydra-fast` | Fast responses | Prefers `gpt-4o-mini` (OpenAI), falls back to `gemini-1.5-flash` (Gemini) |
| `hydra-smart` | Best quality | Prefers `gpt-4o` (OpenAI), falls back to `claude-3-5-sonnet-latest` (Anthropic), then `gemini-1.5-pro` (Gemini) |

**Request:**

```bash
curl -X POST http://localhost:8099/v1/hydra/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "hydra-fast",
    "messages": [
      {"role": "user", "content": "What is the capital of France?"}
    ],
    "temperature": 0.7,
    "max_tokens": 100
  }'
```

**Response:**

The response format matches the selected provider (OpenAI/Anthropic/Gemini format).

**Headers:**
- `X-Hydra-Cache: HIT|MISS` - Indicates if response was served from cache

---

## Provider-Specific Endpoints

### Gemini

**Endpoint:** `POST /v1beta/models/{model}:generateContent`

**Example:**

```bash
curl -X POST http://localhost:8099/v1beta/models/gemini-1.5-flash:generateContent \
  -H "Content-Type: application/json" \
  -d '{
    "contents": [{
      "parts": [{"text": "Explain quantum computing"}]
    }]
  }'
```

**Available Models:**
- `gemini-1.5-flash`
- `gemini-1.5-pro`
- `gemini-2.0-flash`
- `gemini-2.5-flash`
- `gemini-2.5-pro`
- See `models.json` for complete list

### OpenAI

**Endpoint:** `POST /v1/chat/completions`

**Example:**

```bash
curl -X POST http://localhost:8099/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o-mini",
    "messages": [
      {"role": "system", "content": "You are a helpful assistant."},
      {"role": "user", "content": "Hello!"}
    ]
  }'
```

**Supported Endpoints:**
- `/v1/chat/completions`
- `/v1/completions`
- `/v1/embeddings`
- `/v1/models`

### Anthropic

**Endpoint:** `POST /v1/messages`

**Example:**

```bash
curl -X POST http://localhost:8099/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-3-5-sonnet-latest",
    "max_tokens": 1024,
    "messages": [
      {"role": "user", "content": "Hello, Claude!"}
    ]
  }'
```

**Available Models:**
- `claude-3-5-sonnet-latest`
- `claude-3-haiku-20240307`
- `claude-3-opus-latest`

---

## Monitoring Endpoints

### GET /api/status

Returns real-time gateway statistics.

**Example:**

```bash
curl http://localhost:8099/api/status
```

**Response:**

```json
{
  "providers": {
    "Gemini": {
      "active": 6,
      "cooldown": 0,
      "total": 6
    },
    "OpenAI": {
      "active": 1,
      "cooldown": 0,
      "total": 1
    },
    "Anthropic": {
      "active": 2,
      "cooldown": 0,
      "total": 2
    }
  },
  "cache": {
    "hits": 142,
    "misses": 58,
    "entries": 23
  },
  "timestamp": "2026-01-19T09:26:00+07:00",
  "version": "1.2.0-dragon"
}
```

**Fields:**

- `providers.{name}.active` - Number of healthy keys
- `providers.{name}.cooldown` - Number of keys in cooldown
- `providers.{name}.total` - Total number of keys
- `cache.hits` - Cache hit count
- `cache.misses` - Cache miss count
- `cache.entries` - Number of cached responses

### GET / or GET /dashboard

Returns the monitoring dashboard HTML interface.

**Features:**
- Real-time provider health visualization
- Cache performance metrics
- Auto-refresh every 3 seconds
- Premium dark theme UI

---

## Error Responses

### 503 Service Unavailable

All API keys are in cooldown or exhausted.

```json
{
  "error": "Hydra Gateway: All healthy keys exhausted"
}
```

**Solution:** Wait for cooldown period to expire or add more API keys.

### 429 Too Many Requests

Provider rate limit exceeded (automatically handled with retry).

**Cooldown Duration:**
- Gemini: 1 minute
- OpenAI: 5 minutes
- Anthropic: 1 minute

### 401 Unauthorized

Invalid API key detected.

**Cooldown Duration:** 24 hours (automatic)

---

## Caching Behavior

**Cache Key:** SHA256 hash of (URL path + request body)

**TTL:** 1 hour

**Excluded from Cache:**
- Streaming responses (`Content-Type: text/event-stream`)
- Failed requests (non-200 status codes)

**Cache Headers:**
- `X-Hydra-Cache: HIT` - Response served from cache
- `X-Hydra-Cache: MISS` - Response from provider (now cached)

---

## Retry Logic

**Maximum Attempts:** 3

**Retry Conditions:**
- 429 Too Many Requests
- 401 Unauthorized
- 400 Bad Request (OpenAI/Anthropic only)

**Behavior:**
- Each retry uses a different API key
- Failed keys are marked for cooldown
- Returns last response if all attempts fail

---

## Rate Limiting

Rate limiting is handled at the provider level. The gateway:
1. Detects rate limit responses (429)
2. Marks the key for cooldown
3. Automatically retries with a different key
4. Returns error only if all keys are exhausted

---

## Best Practices

1. **Use Universal API** for automatic failover
2. **Monitor `/api/status`** to track key health
3. **Configure multiple keys** per provider for high availability
4. **Enable caching** for repeated queries
5. **Handle 503 errors** gracefully in your application

---

## Examples

### Python

```python
import requests

response = requests.post(
    "http://localhost:8099/v1/hydra/chat/completions",
    json={
        "model": "hydra-fast",
        "messages": [{"role": "user", "content": "Hello!"}]
    }
)

print(response.json())
```

### JavaScript

```javascript
const response = await fetch('http://localhost:8099/v1/hydra/chat/completions', {
  method: 'POST',
  headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({
    model: 'hydra-smart',
    messages: [{role: 'user', content: 'Hello!'}]
  })
});

const data = await response.json();
console.log(data);
```

### cURL

```bash
curl -X POST http://localhost:8099/v1/hydra/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "hydra-fast",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```
