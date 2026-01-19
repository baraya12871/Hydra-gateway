// Package rotator provides smart API key rotation with cooldown tracking.
// It manages multiple API keys and automatically rotates to healthy keys,
// placing failed keys on cooldown to prevent quota exhaustion.
package rotator

import (
	"log"
	"sync"
	"time"
)

// KeyStatus represents the health and state of an API key.
// It tracks the key value and when it will be available again after cooldown.
type KeyStatus struct {
	Value         string
	CooldownUntil time.Time
}

// Rotator manages the rotation strategy for API keys with smart cooldown.
// It provides thread-safe access to multiple API keys and automatically
// skips keys that are in cooldown due to rate limits or failures.
type Rotator struct {
	keys    []*KeyStatus
	mu      sync.RWMutex
	current uint64
}

// New creates a new Rotator instance with the provided API keys.
// All keys start in a healthy state with no cooldown.
// Returns a thread-safe Rotator ready for concurrent use.
func New(keys []string) *Rotator {
	statusKeys := make([]*KeyStatus, len(keys))
	for i, k := range keys {
		statusKeys[i] = &KeyStatus{Value: k}
	}
	return &Rotator{
		keys: statusKeys,
	}
}

// NextKey returns the next available (non-cooldown) key in the rotation.
// It automatically skips keys that are in cooldown and returns an empty string
// if all keys are currently in cooldown or if no keys are configured.
// This method is thread-safe and can be called concurrently.
func (r *Rotator) NextKey() string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	n := len(r.keys)
	if n == 0 {
		return ""
	}

	now := time.Now()
	// Try to find a healthy key starting from the next index
	for i := 0; i < n; i++ {
		idx := (r.current + uint64(i)) % uint64(n)
		key := r.keys[idx]
		if now.After(key.CooldownUntil) {
			// Update current index for next time (atomically if possible, but we have a lock)
			r.current = (idx + 1) % uint64(n)
			return key.Value
		}
	}

	return "" // All keys are in cooldown
}

// MarkFailed puts a specific key on cooldown for the given duration.
// The key will not be returned by NextKey() until the cooldown expires.
// If the key is not found, this method does nothing.
// This method is thread-safe and can be called concurrently.
func (r *Rotator) MarkFailed(keyValue string, duration time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, k := range r.keys {
		if k.Value == keyValue {
			k.CooldownUntil = time.Now().Add(duration)
			log.Printf("[Rotator] Key ...%s put on cooldown for %v", keyValue[len(keyValue)-4:], duration)
			return
		}
	}
}

// KeyCount returns the total number of keys managed by this rotator.
// This includes both active and cooldown keys.
func (r *Rotator) KeyCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.keys)
}

// GetKeys returns a slice of all key values in the rotator.
// The returned slice is a copy and can be safely modified.
// This method is thread-safe.
func (r *Rotator) GetKeys() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	keys := make([]string, len(r.keys))
	for i, k := range r.keys {
		keys[i] = k.Value
	}
	return keys
}

// HealthStats returns the number of active and cooldown keys.
// Returns three values: active (healthy), cooldown (temporarily unavailable), and total keys.
// This method is thread-safe.
func (r *Rotator) HealthStats() (active, cooldown, total int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	total = len(r.keys)
	now := time.Now()
	for _, k := range r.keys {
		if now.After(k.CooldownUntil) {
			active++
		} else {
			cooldown++
		}
	}
	return
}
