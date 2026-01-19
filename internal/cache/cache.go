// Package cache provides an in-memory cache with TTL support.
// It includes automatic cleanup of expired entries and thread-safe operations.
package cache

import (
	"log"
	"sync"
	"time"
)

// CacheEntry represents a stored HTTP response with expiration.
type CacheEntry struct {
	Body       []byte
	Headers    map[string][]string
	StatusCode int
	Expires    time.Time
}

// MemoryCache is a thread-safe in-memory cache with automatic expiration.
// It tracks hit/miss statistics and periodically cleans up expired entries.
type MemoryCache struct {
	entries map[string]CacheEntry
	hits    uint64
	misses  uint64
	mu      sync.RWMutex
}

// Stats returns cache statistics: hit count, miss count, and current entry count.
// This method is thread-safe.
func (c *MemoryCache) Stats() (hits, misses uint64, count int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.hits, c.misses, len(c.entries)
}

// New creates a new MemoryCache and starts a background cleanup goroutine.
// The cleanup runs every 10 minutes to remove expired entries.
func New() *MemoryCache {
	c := &MemoryCache{
		entries: make(map[string]CacheEntry),
	}
	// Background cleanup worker
	go c.cleanupLoop()
	return c
}

// Get retrieves an entry if it exists and hasn't expired.
// Returns the entry and true if found and valid, nil and false otherwise.
// Increments hit counter on success, miss counter on failure.
func (c *MemoryCache) Get(key string) (*CacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || time.Now().After(entry.Expires) {
		c.misses++
		return nil, false
	}
	c.hits++
	return &entry, true
}

// Set stores an entry with a given TTL (time-to-live).
// The entry will expire after the specified duration.
func (c *MemoryCache) Set(key string, entry CacheEntry, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry.Expires = time.Now().Add(ttl)
	c.entries[key] = entry
}

func (c *MemoryCache) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		toDelete := make([]string, 0)

		// Collect expired keys
		for k, v := range c.entries {
			if now.After(v.Expires) {
				toDelete = append(toDelete, k)
			}
		}

		// Batch delete
		for _, k := range toDelete {
			delete(c.entries, k)
		}
		c.mu.Unlock()

		// Log cleanup activity
		if len(toDelete) > 0 {
			log.Printf("[Cache] Cleaned up %d expired entries", len(toDelete))
		}
	}
}
