// Package checker provides background health monitoring for API keys.
// It periodically checks key validity across multiple providers and marks
// unhealthy keys for cooldown to prevent quota exhaustion.
package checker

import (
	"bytes"
	"fmt"
	"hydra-gateway/internal/rotator"
	"log"
	"net/http"
	"time"
)

// defaultHTTPClient is used for health check requests with a reasonable timeout
var defaultHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

// CheckResult represents the outcome of a key health check.
type CheckResult struct {
	Key     string
	Healthy bool
	Reason  string
}

// KeyChecker manages background health checks for API keys.
// It runs periodic checks and automatically marks unhealthy keys for cooldown.
type KeyChecker struct {
	Rotators map[string]*rotator.Rotator
	Interval time.Duration
}

// New creates a new KeyChecker with the specified check interval.
// The interval determines how often health checks are performed.
func New(rotators map[string]*rotator.Rotator, interval time.Duration) *KeyChecker {
	return &KeyChecker{
		Rotators: rotators,
		Interval: interval,
	}
}

// Start begins the background check loop in a separate goroutine.
// It runs an initial check immediately, then continues at the configured interval.
func (c *KeyChecker) Start() {
	ticker := time.NewTicker(c.Interval)
	log.Printf("[Checker] Starting background health checks every %v", c.Interval)

	// Run initial check immediately
	go c.RunAllChecks()

	go func() {
		for range ticker.C {
			c.RunAllChecks()
		}
	}()
}

// RunAllChecks iterates through all rotators and checks all keys
func (c *KeyChecker) RunAllChecks() {
	for name, r := range c.Rotators {
		keys := r.GetKeys()
		for _, k := range keys {
			go func(provider string, key string, rot *rotator.Rotator) {
				healthy, reason := c.CheckKey(provider, key)
				if !healthy {
					log.Printf("[Checker] ⚠️ %s Key ...%s is unhealthy: %s", provider, key[len(key)-4:], reason)
					rot.MarkFailed(key, 24*time.Hour) // Proactive cooldown
				}
			}(name, k, r)
		}
	}
}

// CheckKey performs a provider-specific health check
func (c *KeyChecker) CheckKey(provider, key string) (bool, string) {
	switch provider {
	case "Gemini":
		return c.checkGemini(key)
	case "Anthropic":
		return c.checkAnthropic(key)
	case "OpenAI":
		return c.checkOpenAI(key)
	default:
		return true, ""
	}
}

func (c *KeyChecker) checkGemini(key string) (bool, string) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models?key=%s", key)
	resp, err := defaultHTTPClient.Get(url)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return false, "Invalid API Key"
	}
	// Note: 429 is temporary, we don't mark as "perma-failed" in background check
	// to allow it to recover naturally in the main rotator loop.
	return true, ""
}

func (c *KeyChecker) checkAnthropic(key string) (bool, string) {
	// Anthropic doesn't have a dedicated "check" endpoint without cost,
	// so we use a dummy message with 1 token.
	url := "https://api.anthropic.com/v1/messages"
	payload := []byte(`{"model": "claude-3-haiku-20240307", "max_tokens": 1, "messages": [{"role": "user", "content": "."}]}`)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("x-api-key", key)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := defaultHTTPClient.Do(req)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
		// Detect "credit balance too low" or invalid key
		return false, fmt.Sprintf("Status %d", resp.StatusCode)
	}
	return true, ""
}

func (c *KeyChecker) checkOpenAI(key string) (bool, string) {
	// OpenAI models endpoint only checks validity.
	// To check quota, we use a tiny completion request.
	url := "https://api.openai.com/v1/chat/completions"
	payload := []byte(`{"model": "gpt-4o-mini", "max_tokens": 1, "messages": [{"role": "user", "content": "."}]}`)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := defaultHTTPClient.Do(req)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusTooManyRequests {
		return false, fmt.Sprintf("Status %d", resp.StatusCode)
	}
	return true, ""
}
