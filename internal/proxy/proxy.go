// Package proxy provides a reverse proxy handler with automatic retries, failover, and caching.
// It manages API key rotation and implements intelligent retry logic for failed requests.
package proxy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"hydra-gateway/internal/cache"
	"hydra-gateway/internal/rotator"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"time"
)

// defaultHTTPClient is a shared HTTP client with proper timeouts and connection pooling
var defaultHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:   false,
	},
}

type ProviderConfig struct {
	Name          string
	TargetHost    string
	KeyHeader     string // If set, key is injected here (e.g., "x-api-key")
	KeyPrefix     string // If set, prepended to the key (e.g., "Bearer ")
	KeyQueryParam string // If set, key is injected here (e.g., "key")
}

type contextKey string

const apiKeyContextKey contextKey = "apiKey"

// NewHandler creates a reverse proxy handler with automatic retries, failover and caching.
// It returns an http.HandlerFunc that can be used directly with http.HandleFunc.
func NewHandler(r *rotator.Rotator, c *cache.MemoryCache, cfg ProviderConfig) http.HandlerFunc {
	targetURL, err := url.Parse(cfg.TargetHost)
	if err != nil {
		log.Fatalf("[%s] Invalid target host '%s': %v", cfg.Name, cfg.TargetHost, err)
	}

	// Single target proxy instance
	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = targetURL.Scheme
			req.URL.Host = targetURL.Host
			req.Host = targetURL.Host

			if cfg.KeyHeader != "" {
				req.Header.Del(cfg.KeyHeader)
			}
			if cfg.KeyQueryParam != "" {
				q := req.URL.Query()
				q.Del(cfg.KeyQueryParam)
				req.URL.RawQuery = q.Encode()
			}

			key := r.NextKey()
			if key == "" {
				return
			}

			*req = *req.WithContext(context.WithValue(req.Context(), apiKeyContextKey, key))

			if cfg.KeyHeader != "" {
				val := key
				if cfg.KeyPrefix != "" {
					val = cfg.KeyPrefix + key
				}
				req.Header.Set(cfg.KeyHeader, val)
			}

			if cfg.KeyQueryParam != "" {
				q := req.URL.Query()
				q.Set(cfg.KeyQueryParam, key)
				req.URL.RawQuery = q.Encode()
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			key, _ := resp.Request.Context().Value(apiKeyContextKey).(string)
			if key == "" {
				return nil
			}

			// Capture status and mark as failed if needed
			switch resp.StatusCode {
			case http.StatusTooManyRequests, http.StatusUnauthorized:
				cooldown := 1 * time.Minute
				if cfg.Name == "OpenAI" {
					cooldown = 5 * time.Minute
				}
				if resp.StatusCode == http.StatusUnauthorized {
					cooldown = 24 * time.Hour
				}
				r.MarkFailed(key, cooldown)
				// Returning error here triggers ErrorHandler or failover loop
				return io.EOF

			case http.StatusBadRequest:
				if cfg.Name == "OpenAI" || cfg.Name == "Anthropic" {
					r.MarkFailed(key, 24*time.Hour)
					return io.EOF
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			// Don't write anything, we handle this in the outer retry loop
		},
	}

	return func(w http.ResponseWriter, req *http.Request) {
		// Basic CORS
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		if req.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Buffer the request body for retries and caching
		var bodyBytes []byte
		if req.Body != nil {
			bodyBytes, _ = io.ReadAll(req.Body)
			req.Body.Close() // Ensure body is closed
			req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// Generate Cache Key (Hash of URL + Body)
		hash := sha256.Sum256(append([]byte(req.URL.Path), bodyBytes...))
		cacheKey := hex.EncodeToString(hash[:])

		// Check Cache
		if entry, ok := c.Get(cacheKey); ok {
			log.Printf("[%s] ⚡ Cache HIT for %s", cfg.Name, req.URL.Path)
			copyHeaders(w.Header(), entry.Headers)
			w.Header().Set("X-Hydra-Cache", "HIT")
			w.WriteHeader(entry.StatusCode)
			w.Write(entry.Body)
			return
		}

		const maxAttempts = 3
		var lastResp *httptest.ResponseRecorder

		for attempt := 1; attempt <= maxAttempts; attempt++ {
			// Restore body for this attempt
			if bodyBytes != nil {
				req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}

			recorder := httptest.NewRecorder()
			proxy.ServeHTTP(recorder, req)

			// Check if we should retry
			// We use a custom protocol: we return specific codes or empty body to trigger retry
			if recorder.Code == http.StatusTooManyRequests ||
				recorder.Code == http.StatusUnauthorized ||
				(recorder.Code == http.StatusBadRequest && (cfg.Name == "OpenAI" || cfg.Name == "Anthropic")) {

				log.Printf("[%s] ⚠️ Attempt %d failed. Retrying with different key...", cfg.Name, attempt)
				lastResp = recorder
				continue
			}

			// Success or non-retryable error
			copyHeaders(w.Header(), recorder.Header())
			w.Header().Set("X-Hydra-Cache", "MISS")
			w.WriteHeader(recorder.Code)
			w.Write(recorder.Body.Bytes())

			// Store in cache if successful and not streaming
			if recorder.Code == http.StatusOK && recorder.Header().Get("Content-Type") != "text/event-stream" {
				c.Set(cacheKey, cache.CacheEntry{
					Body:       recorder.Body.Bytes(),
					Headers:    recorder.Header(),
					StatusCode: recorder.Code,
				}, 1*time.Hour)
			}
			return
		}

		// If we reached here, all attempts failed
		if lastResp != nil {
			copyHeaders(w.Header(), lastResp.Header())
			w.WriteHeader(lastResp.Code)
			w.Write(lastResp.Body.Bytes())
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("Hydra Gateway: All healthy keys exhausted"))
		}
	}
}

func copyHeaders(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
