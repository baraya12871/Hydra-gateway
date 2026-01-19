package cache

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	c := New()

	if c == nil {
		t.Fatal("Expected cache to be created, got nil")
	}

	if c.entries == nil {
		t.Error("Expected entries map to be initialized")
	}
}

func TestSetAndGet(t *testing.T) {
	c := New()

	entry := CacheEntry{
		Body:       []byte("test response"),
		Headers:    http.Header{"Content-Type": []string{"application/json"}},
		StatusCode: 200,
	}

	c.Set("test-key", entry, 1*time.Hour)

	retrieved, ok := c.Get("test-key")
	if !ok {
		t.Fatal("Expected to retrieve cached entry")
	}

	if string(retrieved.Body) != "test response" {
		t.Errorf("Expected body 'test response', got '%s'", string(retrieved.Body))
	}

	if retrieved.StatusCode != 200 {
		t.Errorf("Expected status code 200, got %d", retrieved.StatusCode)
	}
}

func TestGetNonExistent(t *testing.T) {
	c := New()

	_, ok := c.Get("non-existent-key")
	if ok {
		t.Error("Expected Get to return false for non-existent key")
	}
}

func TestGetExpired(t *testing.T) {
	c := New()

	entry := CacheEntry{
		Body:       []byte("test"),
		StatusCode: 200,
	}

	// Set with very short TTL
	c.Set("test-key", entry, 100*time.Millisecond)

	// Immediately should be available
	_, ok := c.Get("test-key")
	if !ok {
		t.Error("Expected entry to be available immediately")
	}

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	_, ok = c.Get("test-key")
	if ok {
		t.Error("Expected Get to return false for expired entry")
	}
}

func TestStats(t *testing.T) {
	c := New()

	entry := CacheEntry{
		Body:       []byte("test"),
		StatusCode: 200,
	}

	c.Set("key1", entry, 1*time.Hour)

	// First get - should be a hit
	_, ok := c.Get("key1")
	if !ok {
		t.Error("Expected cache hit")
	}

	// Second get - another hit
	c.Get("key1")

	// Get non-existent - should be a miss
	c.Get("key2")

	hits, misses, count := c.Stats()

	if hits != 2 {
		t.Errorf("Expected 2 hits, got %d", hits)
	}

	if misses != 1 {
		t.Errorf("Expected 1 miss, got %d", misses)
	}

	if count != 1 {
		t.Errorf("Expected 1 entry, got %d", count)
	}
}

func TestMultipleEntries(t *testing.T) {
	c := New()

	for i := 0; i < 10; i++ {
		entry := CacheEntry{
			Body:       []byte("test"),
			StatusCode: 200,
		}
		c.Set(string(rune('a'+i)), entry, 1*time.Hour)
	}

	_, _, count := c.Stats()
	if count != 10 {
		t.Errorf("Expected 10 entries, got %d", count)
	}
}

func TestOverwriteEntry(t *testing.T) {
	c := New()

	entry1 := CacheEntry{
		Body:       []byte("first"),
		StatusCode: 200,
	}

	entry2 := CacheEntry{
		Body:       []byte("second"),
		StatusCode: 201,
	}

	c.Set("key", entry1, 1*time.Hour)
	c.Set("key", entry2, 1*time.Hour)

	retrieved, ok := c.Get("key")
	if !ok {
		t.Fatal("Expected to retrieve entry")
	}

	if string(retrieved.Body) != "second" {
		t.Errorf("Expected body 'second', got '%s'", string(retrieved.Body))
	}

	if retrieved.StatusCode != 201 {
		t.Errorf("Expected status code 201, got %d", retrieved.StatusCode)
	}

	_, _, count := c.Stats()
	if count != 1 {
		t.Errorf("Expected 1 entry after overwrite, got %d", count)
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New()
	var wg sync.WaitGroup
	iterations := 100

	entry := CacheEntry{
		Body:       []byte("test"),
		StatusCode: 200,
	}

	// Concurrent Set operations
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := string(rune('a' + (idx % 26)))
			c.Set(key, entry, 1*time.Hour)
		}(i)
	}

	// Concurrent Get operations
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := string(rune('a' + (idx % 26)))
			c.Get(key)
		}(i)
	}

	// Concurrent Stats operations
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Stats()
		}()
	}

	wg.Wait()
}

func TestCleanupLoop(t *testing.T) {
	c := New()

	// Add entries with short TTL
	for i := 0; i < 5; i++ {
		entry := CacheEntry{
			Body:       []byte("test"),
			StatusCode: 200,
		}
		c.Set(string(rune('a'+i)), entry, 100*time.Millisecond)
	}

	_, _, count := c.Stats()
	if count != 5 {
		t.Errorf("Expected 5 entries, got %d", count)
	}

	// Wait for entries to expire
	time.Sleep(150 * time.Millisecond)

	// Manually trigger cleanup (since cleanup loop runs every 10 minutes)
	c.mu.Lock()
	now := time.Now()
	for k, v := range c.entries {
		if now.After(v.Expires) {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()

	_, _, count = c.Stats()
	if count != 0 {
		t.Errorf("Expected 0 entries after cleanup, got %d", count)
	}
}

func TestHeadersPreservation(t *testing.T) {
	c := New()

	headers := http.Header{
		"Content-Type":  []string{"application/json"},
		"Cache-Control": []string{"max-age=3600"},
		"X-Custom":      []string{"value1", "value2"},
	}

	entry := CacheEntry{
		Body:       []byte("test"),
		Headers:    headers,
		StatusCode: 200,
	}

	c.Set("key", entry, 1*time.Hour)

	retrieved, ok := c.Get("key")
	if !ok {
		t.Fatal("Expected to retrieve entry")
	}

	if len(retrieved.Headers["Content-Type"]) != 1 {
		t.Error("Expected Content-Type header to be preserved")
	}

	if retrieved.Headers["Content-Type"][0] != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", retrieved.Headers["Content-Type"][0])
	}

	if len(retrieved.Headers["X-Custom"]) != 2 {
		t.Error("Expected X-Custom header with 2 values")
	}
}

func TestExpiredEntryIncrementsStats(t *testing.T) {
	c := New()

	entry := CacheEntry{
		Body:       []byte("test"),
		StatusCode: 200,
	}

	c.Set("key", entry, 50*time.Millisecond)

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Try to get expired entry
	_, ok := c.Get("key")
	if ok {
		t.Error("Expected Get to return false for expired entry")
	}

	hits, misses, _ := c.Stats()

	if misses != 1 {
		t.Errorf("Expected 1 miss for expired entry, got %d", misses)
	}

	if hits != 0 {
		t.Errorf("Expected 0 hits, got %d", hits)
	}
}
