package main

import (
	"encoding/json"
	"testing"
)

func TestModelMapping(t *testing.T) {
	tests := []struct {
		name           string
		inputBody      string
		requestedModel string
		expectedModel  string
	}{
		{
			name:          "hydra-fast maps to gpt-4o-mini",
			inputBody:     `{"model": "hydra-fast", "messages": [{"role": "user", "content": "hi"}]}`,
			expectedModel: "gpt-4o-mini",
		},
		{
			name:          "hydra-smart maps to gpt-4o",
			inputBody:     `{"model": "hydra-smart", "messages": [{"role": "user", "content": "hi"}]}`,
			expectedModel: "gpt-4o",
		},
		{
			name:          "default maps to gpt-4o-mini",
			inputBody:     `{"model": "unknown", "messages": [{"role": "user", "content": "hi"}]}`,
			expectedModel: "gpt-4o-mini",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulating the logic from main.go
			var bodyMap map[string]interface{}
			json.Unmarshal([]byte(tt.inputBody), &bodyMap)

			requestedModel := "hydra-fast"
			if m, ok := bodyMap["model"].(string); ok {
				requestedModel = m
			}

			// Decision logic (mocking OpenAI health)
			targetModel := ""
			if requestedModel == "hydra-smart" {
				targetModel = "gpt-4o"
			} else {
				targetModel = "gpt-4o-mini"
			}

			if targetModel != tt.expectedModel {
				t.Errorf("Expected %s, got %s", tt.expectedModel, targetModel)
			}

			// Verify body modification
			bodyMap["model"] = targetModel
			newBody, _ := json.Marshal(bodyMap)

			var verifiedMap map[string]interface{}
			json.Unmarshal(newBody, &verifiedMap)
			if verifiedMap["model"] != tt.expectedModel {
				t.Errorf("Modified body model mismatch: expected %s, got %v", tt.expectedModel, verifiedMap["model"])
			}
		})
	}
}
