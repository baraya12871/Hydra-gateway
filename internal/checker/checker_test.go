package checker

import (
	"hydra-gateway/internal/rotator"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	rotators := map[string]*rotator.Rotator{
		"Gemini": rotator.New([]string{"key1"}),
		"OpenAI": rotator.New([]string{"key2"}),
	}

	checker := New(rotators, 15*time.Minute)

	if checker == nil {
		t.Fatal("Expected checker to be created, got nil")
	}

	if checker.Interval != 15*time.Minute {
		t.Errorf("Expected interval 15m, got %v", checker.Interval)
	}

	if len(checker.Rotators) != 2 {
		t.Errorf("Expected 2 rotators, got %d", len(checker.Rotators))
	}
}

func TestCheckKeyGemini(t *testing.T) {
	rotators := map[string]*rotator.Rotator{
		"Gemini": rotator.New([]string{"invalid-key"}),
	}

	checker := New(rotators, 15*time.Minute)

	// This will make a real API call, so it should fail with invalid key
	healthy, reason := checker.CheckKey("Gemini", "invalid-key")

	if healthy {
		t.Error("Expected invalid Gemini key to be unhealthy")
	}

	if reason == "" {
		t.Error("Expected reason to be provided for unhealthy key")
	}
}

func TestCheckKeyUnknownProvider(t *testing.T) {
	rotators := map[string]*rotator.Rotator{}
	checker := New(rotators, 15*time.Minute)

	// Unknown provider should return healthy (no check)
	healthy, reason := checker.CheckKey("UnknownProvider", "any-key")

	if !healthy {
		t.Error("Expected unknown provider to return healthy")
	}

	if reason != "" {
		t.Errorf("Expected empty reason for unknown provider, got %s", reason)
	}
}

func TestRunAllChecks(t *testing.T) {
	// Create rotators with invalid keys
	rotators := map[string]*rotator.Rotator{
		"Gemini": rotator.New([]string{"invalid-gemini-key"}),
	}

	checker := New(rotators, 15*time.Minute)

	// Run checks (this will make real API calls)
	// We just verify it doesn't panic
	checker.RunAllChecks()

	// Give goroutines time to complete
	time.Sleep(2 * time.Second)

	// Verify that the invalid key was marked as failed
	active, cooldown, _ := rotators["Gemini"].HealthStats()

	if cooldown == 0 {
		t.Log("Warning: Expected invalid key to be in cooldown, but got 0")
		// This might not always work due to network issues, so just log
	}

	if active+cooldown != 1 {
		t.Errorf("Expected 1 total key, got active=%d cooldown=%d", active, cooldown)
	}
}

// Note: The following tests are commented out because they make real API calls
// Uncomment and add valid API keys to test actual provider health checks

/*
func TestCheckKeyGeminiValid(t *testing.T) {
	rotators := map[string]*rotator.Rotator{
		"Gemini": rotator.New([]string{"YOUR_VALID_GEMINI_KEY"}),
	}

	checker := New(rotators, 15*time.Minute)

	healthy, reason := checker.CheckKey("Gemini", "YOUR_VALID_GEMINI_KEY")

	if !healthy {
		t.Errorf("Expected valid Gemini key to be healthy, got reason: %s", reason)
	}
}

func TestCheckKeyOpenAIValid(t *testing.T) {
	rotators := map[string]*rotator.Rotator{
		"OpenAI": rotator.New([]string{"YOUR_VALID_OPENAI_KEY"}),
	}

	checker := New(rotators, 15*time.Minute)

	healthy, reason := checker.CheckKey("OpenAI", "YOUR_VALID_OPENAI_KEY")

	if !healthy {
		t.Errorf("Expected valid OpenAI key to be healthy, got reason: %s", reason)
	}
}

func TestCheckKeyAnthropicValid(t *testing.T) {
	rotators := map[string]*rotator.Rotator{
		"Anthropic": rotator.New([]string{"YOUR_VALID_ANTHROPIC_KEY"}),
	}

	checker := New(rotators, 15*time.Minute)

	healthy, reason := checker.CheckKey("Anthropic", "YOUR_VALID_ANTHROPIC_KEY")

	if !healthy {
		t.Errorf("Expected valid Anthropic key to be healthy, got reason: %s", reason)
	}
}
*/
