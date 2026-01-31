package valhalla

import (
	"testing"
)

func TestNewActor(t *testing.T) {
	// Test with minimal config - this will fail if no tile data but should create actor
	config := Config{
		"mjolnir": map[string]interface{}{
			"tile_dir": "/nonexistent", // Won't exist but should still create actor
		},
		"loki": map[string]interface{}{
			"actions": []string{"route"},
		},
	}

	actor, err := NewActor(config)
	if err != nil {
		t.Skipf("Skipping test - Valhalla not available or no tile data: %v", err)
		return
	}
	defer actor.Close()

	if actor.ptr == nil {
		t.Error("Actor ptr should not be nil")
	}
}

func TestNewActorWithJSON(t *testing.T) {
	// Test with JSON string config
	configJSON := `{
		"mjolnir": {
			"tile_dir": "/nonexistent"
		},
		"loki": {
			"actions": ["route"]
		}
	}`

	actor, err := NewActor(configJSON)
	if err != nil {
		t.Skipf("Skipping test - Valhalla not available: %v", err)
		return
	}
	defer actor.Close()

	if actor.ptr == nil {
		t.Error("Actor ptr should not be nil")
	}
}

func TestNewActorInvalidConfig(t *testing.T) {
	// Test with invalid config type
	_, err := NewActor(123)
	if err == nil {
		t.Error("Expected error for invalid config type")
	}

	expectedMsg := "config must be JSON string or map[string]interface{}"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message %q, got %q", expectedMsg, err.Error())
	}
}

func TestActorClose(t *testing.T) {
	config := Config{
		"mjolnir": map[string]interface{}{
			"tile_dir": "/nonexistent",
		},
		"loki": map[string]interface{}{
			"actions": []string{"route"},
		},
	}

	actor, err := NewActor(config)
	if err != nil {
		t.Skipf("Skipping test - Valhalla not available: %v", err)
		return
	}

	// Close should work
	err = actor.Close()
	if err != nil {
		t.Errorf("Close() returned error: %v", err)
	}

	// Second close should be safe
	err = actor.Close()
	if err != nil {
		t.Errorf("Second Close() returned error: %v", err)
	}

	// Using closed actor should return error
	_, err = actor.Route(`{"locations": [{"lat": 0, "lon": 0}], "costing": "auto"}`)
	if err == nil {
		t.Error("Expected error when using closed actor")
	}
	if err.Error() != "actor is closed" {
		t.Errorf("Expected 'actor is closed' error, got: %v", err)
	}
}