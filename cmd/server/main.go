package main

import (
	"bytes"
	"encoding/json"
	"hydra-gateway/internal/cache"
	"hydra-gateway/internal/checker"
	"hydra-gateway/internal/proxy"
	"hydra-gateway/internal/rotator"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultPort         = "8099"
	keysConfigFile      = "keys.json"
	healthCheckInterval = 15 * time.Minute
	gatewayVersion      = "1.2.0-dragon"
	cacheTTL            = 1 * time.Hour
	maxRetryAttempts    = 3
)

type Config struct {
	GeminiKeys    []string `json:"gemini"`
	AnthropicKeys []string `json:"anthropic"`
	OpenAIKeys    []string `json:"openai"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// 1. Load Keys
	config, err := loadConfig(keysConfigFile)
	if err != nil {
		log.Fatalf("❌ Failed to load %s: %v\nPlease ensure the file exists and contains valid JSON", keysConfigFile, err)
	}

	// Validate configuration
	if len(config.GeminiKeys) == 0 && len(config.AnthropicKeys) == 0 && len(config.OpenAIKeys) == 0 {
		log.Println("⚠️  Warning: No API keys configured. Gateway will not be able to proxy requests.")
	}

	log.Printf("🐲 Hydra initialized: Gemini (%d), Anthropic (%d), OpenAI (%d)",
		len(config.GeminiKeys), len(config.AnthropicKeys), len(config.OpenAIKeys))

	// 2. Init Rotators
	geminiRotator := rotator.New(config.GeminiKeys)
	anthropicRotator := rotator.New(config.AnthropicKeys)
	openaiRotator := rotator.New(config.OpenAIKeys)

	// 3. Init Cache
	memoryCache := cache.New()

	// 4. Define Proxies
	geminiProxy := proxy.NewHandler(geminiRotator, memoryCache, proxy.ProviderConfig{
		Name:          "Gemini",
		TargetHost:    "https://generativelanguage.googleapis.com",
		KeyQueryParam: "key",
	})

	anthropicProxy := proxy.NewHandler(anthropicRotator, memoryCache, proxy.ProviderConfig{
		Name:       "Anthropic",
		TargetHost: "https://api.anthropic.com",
		KeyHeader:  "x-api-key",
	})
	openaiProxy := proxy.NewHandler(openaiRotator, memoryCache, proxy.ProviderConfig{
		Name:       "OpenAI",
		TargetHost: "https://api.openai.com",
		KeyHeader:  "Authorization",
		KeyPrefix:  "Bearer ",
	})

	// 5. Init Checker
	keyChecker := checker.New(map[string]*rotator.Rotator{
		"Gemini":    geminiRotator,
		"Anthropic": anthropicRotator,
		"OpenAI":    openaiRotator,
	}, healthCheckInterval)
	keyChecker.Start()

	// 5. Status API (Phase 8)
	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		getStats := func(rot *rotator.Rotator) map[string]int {
			active, cooldown, total := rot.HealthStats()
			return map[string]int{"active": active, "cooldown": cooldown, "total": total}
		}

		hits, misses, count := memoryCache.Stats()
		stats := map[string]interface{}{
			"providers": map[string]interface{}{
				"Gemini":    getStats(geminiRotator),
				"Anthropic": getStats(anthropicRotator),
				"OpenAI":    getStats(openaiRotator),
			},
			"cache": map[string]interface{}{
				"hits":    hits,
				"misses":  misses,
				"entries": count,
			},
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   gatewayVersion,
		}
		if err := json.NewEncoder(w).Encode(stats); err != nil {
			log.Printf("[Status] Failed to encode response: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	})

	// 6. Router
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/dashboard" {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>🐲 Hydra Dashboard</title>
    <link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;600&display=swap" rel="stylesheet">
    <style>
        :root {
            --primary: #00f2fe;
            --secondary: #4facfe;
            --bg: #0b0e14;
            --card-bg: rgba(255, 255, 255, 0.03);
            --border: rgba(255, 255, 255, 0.1);
            --success: #00ff88;
            --error: #ff4d4d;
        }
        body {
            margin: 0;
            font-family: 'Outfit', sans-serif;
            background: radial-gradient(circle at 50% 50%, #1a1f2c 0%, #0b0e14 100%);
            color: white;
            min-height: 100vh;
            display: flex;
            flex-direction: column;
            align-items: center;
        }
        .container {
            width: 90%;
            max-width: 1200px;
            padding: 60px 0;
        }
        header {
            text-align: center;
            margin-bottom: 60px;
        }
        header img {
            width: 80px;
            margin-bottom: 20px;
            filter: drop-shadow(0 0 10px var(--primary));
        }
        h1 {
            font-size: 3.5rem;
            margin: 0;
            background: linear-gradient(90deg, var(--primary), var(--secondary));
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            letter-spacing: -2px;
            font-weight: 600;
        }
        .subtitle {
            color: #888;
            font-size: 1.2rem;
            margin-top: 10px;
            font-weight: 300;
        }
        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
            gap: 24px;
        }
        .card {
            background: var(--card-bg);
            backdrop-filter: blur(40px);
            border: 1px solid var(--border);
            border-radius: 32px;
            padding: 32px;
            transition: all 0.4s cubic-bezier(0.175, 0.885, 0.32, 1.275);
            position: relative;
            overflow: hidden;
        }
        .card::before {
            content: '';
            position: absolute;
            top: 0; left: 0; right: 0; height: 4px;
            background: linear-gradient(90deg, transparent, var(--border), transparent);
        }
        .card:hover {
            transform: translateY(-8px);
            border-color: var(--primary);
            box-shadow: 0 20px 40px rgba(0,0,0,0.4), 0 0 20px rgba(0, 242, 254, 0.1);
        }
        .card h2 {
            margin: 0 0 24px 0;
            font-size: 1.6rem;
            display: flex;
            align-items: center;
            gap: 12px;
            font-weight: 600;
        }
        .icon {
            width: 32px; height: 32px;
            display: flex; align-items: center; justify-content: center;
            background: rgba(255,255,255,0.05);
            border-radius: 10px;
            font-size: 1.2rem;
        }
        .stats { margin-top: 20px; }
        .stat-item {
            display: flex;
            justify-content: space-between;
            margin-bottom: 12px;
            font-size: 1.1rem;
        }
        .label { color: #666; font-weight: 400; }
        .value { font-weight: 600; font-variant-numeric: tabular-nums; }
        .indicator {
            height: 10px;
            background: rgba(255,255,255,0.05);
            border-radius: 5px;
            overflow: hidden;
            margin: 16px 0;
            border: 1px solid rgba(255,255,255,0.02);
        }
        .bar {
            height: 100%;
            background: linear-gradient(90deg, var(--primary), var(--secondary));
            transition: width 1s cubic-bezier(0.4, 0, 0.2, 1);
            border-radius: 5px;
        }
        .status-badge {
            padding: 6px 14px;
            border-radius: 20px;
            font-size: 0.75rem;
            font-weight: 600;
            letter-spacing: 0.5px;
            text-transform: uppercase;
        }
        .status-online { background: rgba(0, 255, 136, 0.1); color: var(--success); border: 1px solid rgba(0, 255, 136, 0.2); }
        
        .footer {
            margin-top: 60px;
            text-align: center;
            padding: 40px;
            border-top: 1px solid var(--border);
            width: 100%;
        }
        #last-update { color: #555; font-size: 0.9rem; font-weight: 300; }
        
        @keyframes pulse {
            0% { opacity: 1; }
            50% { opacity: 0.5; }
            100% { opacity: 1; }
        }
        .live-dot {
            width: 8px; height: 8px;
            background: var(--success);
            border-radius: 50%;
            display: inline-block;
            margin-right: 8px;
            box-shadow: 0 0 10px var(--success);
            animation: pulse 2s infinite;
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <div style="font-size: 4rem; margin-bottom: 10px;">🐲</div>
            <h1>Hydra Gateway</h1>
            <div class="subtitle">Universal Multi-Provider AI Proxy • v1.2.0-dragon</div>
        </header>
        
        <div class="grid" id="stats-grid">
            <!-- Cards will be injected here -->
        </div>

        <div class="footer">
            <div id="last-update">
                <span class="live-dot"></span>
                Connecting to Gateway...
            </div>
        </div>
    </div>

    <script>
        const providerIcons = {
            'Gemini': '✨',
            'OpenAI': '🤖',
            'Anthropic': '🎭'
        };

        async function updateStats() {
            try {
                const res = await fetch('/api/status');
                const data = await res.json();
                
                const grid = document.getElementById('stats-grid');
                grid.innerHTML = '';
                
                for (const [name, stats] of Object.entries(data.providers)) {
                    const pct = (stats.active / stats.total) * 100 || 0;
                    const icon = providerIcons[name] || '📦';
                    
                    let card = '<div class="card">';
                    card += '<h2><div class="icon">' + icon + '</div> ' + name + ' <span style="flex:1"></span> <span class="status-badge status-online">Live</span></h2>';
                    card += '<div class="stats">';
                    card += '<div class="stat-item">';
                    card += '<span class="label">Healthy Capacity</span>';
                    card += '<span class="value">' + stats.active + ' / ' + stats.total + '</span>';
                    card += '</div>';
                    card += '<div class="indicator"><div class="bar" style="width: ' + pct + '%"></div></div>';
                    card += '<div class="stat-item" style="margin-top: 20px">';
                    card += '<span class="label">Cooldown Pool</span>';
                    card += '<span class="value" style="color: var(--error)">' + stats.cooldown + '</span>';
                    card += '</div></div></div>';
                    grid.innerHTML += card;
                }

                // Cache Stats Card
                const c = data.cache;
                const ratio = (c.hits / (c.hits + c.misses)) * 100 || 0;
                let cacheCard = '<div class="card" style="border-color: var(--secondary)">';
                cacheCard += '<h2><div class="icon">🧠</div> Gateway Intel <span style="flex:1"></span> <span class="status-badge" style="background:rgba(79,172,254,0.1); color:var(--secondary); border: 1px solid rgba(79,172,254,0.2)">Active</span></h2>';
                cacheCard += '<div class="stats">';
                cacheCard += '<div class="stat-item"><span class="label">Intelligence Hits</span><span class="value">' + c.hits + '</span></div>';
                cacheCard += '<div class="stat-item"><span class="label">Misses (Routed)</span><span class="value">' + c.misses + '</span></div>';
                cacheCard += '<div class="indicator"><div class="bar" style="width: ' + ratio + '%; background:var(--secondary)"></div></div>';
                cacheCard += '<div class="stat-item" style="margin-top:20px"><span class="label">Response Accuracy</span><span class="value">' + ratio.toFixed(1) + '%</span></div>';
                cacheCard += '</div></div>';
                grid.innerHTML += cacheCard;

                document.getElementById('last-update').innerHTML = '<span class="live-dot"></span> Last sync: ' + new Date(data.timestamp).toLocaleTimeString();
            } catch (e) {
                console.error(e);
                document.getElementById('last-update').innerHTML = '<span class="live-dot" style="background:var(--error); box-shadow: 0 0 10px var(--error)"></span> Gateway Disconnected';
            }
        }
        setInterval(updateStats, 3000);
        updateStats();
    </script>
</body>
</html>
			`))
			return
		}

		// Intelligent Routing (Phase 7 Refined)
		if strings.HasPrefix(r.URL.Path, "/v1/hydra/chat/completions") {
			var targetProvider string
			var targetModel string

			// 1. Parse Request to extract requested model
			requestedModel := "hydra-fast"
			var bodyMap map[string]interface{}
			if r.Body != nil {
				bodyBytes, _ := io.ReadAll(r.Body)
				json.Unmarshal(bodyBytes, &bodyMap)
				if m, ok := bodyMap["model"].(string); ok {
					requestedModel = m
				}
				// Restore body for later
				r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}

			// 2. Decision Logic
			aOpen, _, _ := openaiRotator.HealthStats()
			aAnth, _, _ := anthropicRotator.HealthStats()

			switch requestedModel {
			case "hydra-smart":
				if aOpen > 0 {
					targetProvider = "OpenAI"
					targetModel = "gpt-4o"
				} else if aAnth > 0 {
					targetProvider = "Anthropic"
					targetModel = "claude-3-5-sonnet-latest"
				} else {
					targetProvider = "Gemini"
					targetModel = "gemini-1.5-pro"
				}
			case "hydra-fast":
				fallthrough
			default:
				if aOpen > 0 {
					targetProvider = "OpenAI"
					targetModel = "gpt-4o-mini"
				} else {
					targetProvider = "Gemini"
					targetModel = "gemini-1.5-flash"
				}
			}

			// 3. Modify Request for Target Provider
			if bodyMap != nil {
				bodyMap["model"] = targetModel
				newBody, _ := json.Marshal(bodyMap)
				r.Body = io.NopCloser(bytes.NewReader(newBody))
				r.ContentLength = int64(len(newBody))
			}

			// 4. Path Rewriting & Proxying
			log.Printf("[Hydra] Routing %s -> %s (%s)", requestedModel, targetProvider, targetModel)
			switch targetProvider {
			case "OpenAI":
				r.URL.Path = "/v1/chat/completions"
				openaiProxy(w, r)
			case "Anthropic":
				r.URL.Path = "/v1/messages"
				anthropicProxy(w, r)
			case "Gemini":
				// Gemini expects different path format: /v1beta/models/MODEL:generateContent
				r.URL.Path = "/v1beta/models/" + targetModel + ":generateContent"
				geminiProxy(w, r)
			}
			return
		}

		if strings.HasPrefix(r.URL.Path, "/v1beta") {
			geminiProxy(w, r)
		} else if strings.HasPrefix(r.URL.Path, "/v1/messages") {
			anthropicProxy(w, r)
		} else if strings.HasPrefix(r.URL.Path, "/v1/chat") ||
			strings.HasPrefix(r.URL.Path, "/v1/models") ||
			strings.HasPrefix(r.URL.Path, "/v1/embeddings") ||
			strings.HasPrefix(r.URL.Path, "/v1/completions") {
			openaiProxy(w, r)
		} else if strings.HasPrefix(r.URL.Path, "/v1") {
			// Fallback for other /v1 paths - defaults to OpenAI
			openaiProxy(w, r)
		} else {
			// Default legacy fallback to Gemini? Or 404?
			// Let's fallback to Gemini for now to preserve behavior
			geminiProxy(w, r)
		}
	})

	log.Printf("Hydra Gateway listening on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func loadConfig(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var config Config
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		return nil, err
	}
	return &config, nil
}
