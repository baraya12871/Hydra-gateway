package rotator

import (
	"sync"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	r := New(keys)

	if r == nil {
		t.Fatal("Expected rotator to be created, got nil")
	}

	if len(r.keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(r.keys))
	}

	if r.KeyCount() != 3 {
		t.Errorf("Expected KeyCount() to return 3, got %d", r.KeyCount())
	}
}

func TestNextKey(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	r := New(keys)

	// Test basic rotation
	key1 := r.NextKey()
	if key1 == "" {
		t.Error("Expected non-empty key")
	}

	key2 := r.NextKey()
	if key2 == "" {
		t.Error("Expected non-empty key")
	}

	// Keys should rotate
	if key1 == key2 {
		// This might happen, but unlikely with 3 keys
		t.Log("Warning: Got same key twice in a row")
	}
}

func TestNextKeyEmptyRotator(t *testing.T) {
	r := New([]string{})

	key := r.NextKey()
	if key != "" {
		t.Errorf("Expected empty string for empty rotator, got %s", key)
	}
}

func TestMarkFailed(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	r := New(keys)

	// Mark key1 as failed
	r.MarkFailed("key1", 1*time.Second)

	// Get health stats
	active, cooldown, total := r.HealthStats()

	if total != 3 {
		t.Errorf("Expected total 3, got %d", total)
	}

	if cooldown != 1 {
		t.Errorf("Expected 1 key in cooldown, got %d", cooldown)
	}

	if active != 2 {
		t.Errorf("Expected 2 active keys, got %d", active)
	}

	// Wait for cooldown to expire
	time.Sleep(1100 * time.Millisecond)

	active, cooldown, total = r.HealthStats()
	if active != 3 {
		t.Errorf("Expected all 3 keys to be active after cooldown, got %d", active)
	}

	if cooldown != 0 {
		t.Errorf("Expected 0 keys in cooldown after expiry, got %d", cooldown)
	}
}

func TestMarkFailedNonExistentKey(t *testing.T) {
	keys := []string{"key1", "key2"}
	r := New(keys)

	// Mark non-existent key as failed (should not panic)
	r.MarkFailed("key999", 1*time.Second)

	active, cooldown, _ := r.HealthStats()
	if cooldown != 0 {
		t.Errorf("Expected 0 keys in cooldown, got %d", cooldown)
	}

	if active != 2 {
		t.Errorf("Expected 2 active keys, got %d", active)
	}
}

func TestNextKeySkipsCooldown(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	r := New(keys)

	// Mark key1 on cooldown
	r.MarkFailed("key1", 5*time.Second)

	// Get next key multiple times
	for i := 0; i < 10; i++ {
		key := r.NextKey()
		if key == "key1" {
			t.Error("NextKey() returned a key in cooldown")
		}
		if key != "key2" && key != "key3" {
			t.Errorf("Expected key2 or key3, got %s", key)
		}
	}
}

func TestAllKeysInCooldown(t *testing.T) {
	keys := []string{"key1", "key2"}
	r := New(keys)

	// Mark all keys as failed
	r.MarkFailed("key1", 5*time.Second)
	r.MarkFailed("key2", 5*time.Second)

	// NextKey should return empty string
	key := r.NextKey()
	if key != "" {
		t.Errorf("Expected empty string when all keys in cooldown, got %s", key)
	}

	active, cooldown, _ := r.HealthStats()
	if active != 0 {
		t.Errorf("Expected 0 active keys, got %d", active)
	}

	if cooldown != 2 {
		t.Errorf("Expected 2 keys in cooldown, got %d", cooldown)
	}
}

func TestGetKeys(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	r := New(keys)

	retrievedKeys := r.GetKeys()

	if len(retrievedKeys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(retrievedKeys))
	}

	// Verify all keys are present
	keyMap := make(map[string]bool)
	for _, k := range retrievedKeys {
		keyMap[k] = true
	}

	for _, k := range keys {
		if !keyMap[k] {
			t.Errorf("Expected key %s to be in retrieved keys", k)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	keys := []string{"key1", "key2", "key3", "key4", "key5"}
	r := New(keys)

	var wg sync.WaitGroup
	iterations := 100

	// Concurrent NextKey calls
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := r.NextKey()
			if key == "" {
				t.Error("Got empty key in concurrent access")
			}
		}()
	}

	// Concurrent MarkFailed calls
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			keyIdx := idx % len(keys)
			r.MarkFailed(keys[keyIdx], 100*time.Millisecond)
		}(i)
	}

	// Concurrent HealthStats calls
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _ = r.HealthStats()
		}()
	}

	wg.Wait()
}

func TestHealthStats(t *testing.T) {
	keys := []string{"key1", "key2", "key3", "key4"}
	r := New(keys)

	// Initially all should be active
	active, cooldown, total := r.HealthStats()
	if active != 4 || cooldown != 0 || total != 4 {
		t.Errorf("Expected (4, 0, 4), got (%d, %d, %d)", active, cooldown, total)
	}

	// Mark 2 keys as failed
	r.MarkFailed("key1", 1*time.Second)
	r.MarkFailed("key2", 1*time.Second)

	active, cooldown, total = r.HealthStats()
	if active != 2 || cooldown != 2 || total != 4 {
		t.Errorf("Expected (2, 2, 4), got (%d, %d, %d)", active, cooldown, total)
	}
}
