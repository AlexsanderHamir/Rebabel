package config

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/AlexsanderHamir/rebabel/pkg/validator"
)

// TestEndToEnd_ValidateInput demonstrates the complete workflow:
// 1. Load a rebabel.yaml config file
// 2. Find a specific block by name
// 3. Parse and validate input JSON against the block's input_schema
//
// This test shows how all components work together to validate block inputs.
func TestEndToEnd_ValidateInput(t *testing.T) {
	// Step 1: Create a rebabel.yaml config file
	configContent := `id: acme.data
version: 0.1.0
blocks:
  - name: transform
    entrypoint: ./bin/transform
    input_schema:
      type: object
      required: ["values"]
      properties:
        values:
          type: array
          items:
            type: number
        multiplier:
          type: number
      additionalProperties: false

  - name: summarize
    entrypoint: ./bin/summarize
    input_schema:
      type: object
      required: ["values"]
      properties:
        values:
          type: array
          items:
            type: number
      additionalProperties: false
`

	configFile, err := os.CreateTemp("", "rebabel-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}
	defer os.Remove(configFile.Name())

	if _, err := configFile.WriteString(configContent); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}
	configFile.Close()

	// Step 2: Load the config
	cfg, err := LoadConfig(configFile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	t.Logf("Loaded config: id=%s, version=%s, blocks=%d", cfg.ID, cfg.Version, len(cfg.Blocks))

	// Step 3: Find the "transform" block
	block, err := cfg.FindBlock("transform")
	if err != nil {
		t.Fatalf("Failed to find block: %v", err)
	}

	t.Logf("Found block: name=%s, entrypoint=%s", block.Name, block.Entrypoint)

	// Step 4: Test valid input
	t.Run("ValidInput", func(t *testing.T) {
		validInputJSON := `{
			"values": [1, 2, 3],
			"multiplier": 2
		}`

		var inputValue interface{}
		if err := json.Unmarshal([]byte(validInputJSON), &inputValue); err != nil {
			t.Fatalf("Failed to parse input JSON: %v", err)
		}

		// Validate the input against the block's schema
		err := validator.Validate(inputValue, block.InputSchema, "$", "$")
		if err != nil {
			t.Errorf("Expected valid input, but got error: %v", err)
		} else {
			t.Log("✓ Valid input passed validation")
		}
	})

	// Step 5: Test invalid input - missing required property
	t.Run("InvalidInput_MissingRequired", func(t *testing.T) {
		invalidInputJSON := `{
			"multiplier": 2
		}`

		var inputValue interface{}
		if err := json.Unmarshal([]byte(invalidInputJSON), &inputValue); err != nil {
			t.Fatalf("Failed to parse input JSON: %v", err)
		}

		err := validator.Validate(inputValue, block.InputSchema, "$", "$")
		if err == nil {
			t.Error("Expected validation error for missing required property, but got nil")
		} else {
			t.Logf("✓ Correctly detected missing required property: %v", err)
			expectedMsg := "input $: missing required property 'values'"
			if err.Error() != expectedMsg {
				t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
			}
		}
	})

	// Step 6: Test invalid input - wrong type
	t.Run("InvalidInput_WrongType", func(t *testing.T) {
		invalidInputJSON := `{
			"values": "not an array",
			"multiplier": 2
		}`

		var inputValue interface{}
		if err := json.Unmarshal([]byte(invalidInputJSON), &inputValue); err != nil {
			t.Fatalf("Failed to parse input JSON: %v", err)
		}

		err := validator.Validate(inputValue, block.InputSchema, "$", "$")
		if err == nil {
			t.Error("Expected validation error for wrong type, but got nil")
		} else {
			t.Logf("✓ Correctly detected wrong type: %v", err)
			expectedMsg := "input $.values: expected array, got string"
			if err.Error() != expectedMsg {
				t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
			}
		}
	})

	// Step 7: Test invalid input - additional property not allowed
	t.Run("InvalidInput_AdditionalProperty", func(t *testing.T) {
		invalidInputJSON := `{
			"values": [1, 2, 3],
			"multiplier": 2,
			"unknown": "field"
		}`

		var inputValue interface{}
		if err := json.Unmarshal([]byte(invalidInputJSON), &inputValue); err != nil {
			t.Fatalf("Failed to parse input JSON: %v", err)
		}

		err := validator.Validate(inputValue, block.InputSchema, "$", "$")
		if err == nil {
			t.Error("Expected validation error for additional property, but got nil")
		} else {
			t.Logf("✓ Correctly detected additional property: %v", err)
			expectedMsg := "input $.unknown: additional property not allowed"
			if err.Error() != expectedMsg {
				t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
			}
		}
	})

	// Step 8: Test invalid input - array item wrong type
	t.Run("InvalidInput_ArrayItemWrongType", func(t *testing.T) {
		invalidInputJSON := `{
			"values": [1, "two", 3],
			"multiplier": 2
		}`

		var inputValue interface{}
		if err := json.Unmarshal([]byte(invalidInputJSON), &inputValue); err != nil {
			t.Fatalf("Failed to parse input JSON: %v", err)
		}

		err := validator.Validate(inputValue, block.InputSchema, "$", "$")
		if err == nil {
			t.Error("Expected validation error for wrong array item type, but got nil")
		} else {
			t.Logf("✓ Correctly detected wrong array item type: %v", err)
			expectedMsg := "input $.values[1]: expected number, got string"
			if err.Error() != expectedMsg {
				t.Errorf("Expected error message '%s', got '%s'", expectedMsg, err.Error())
			}
		}
	})

	// Step 9: Test with a different block
	t.Run("DifferentBlock", func(t *testing.T) {
		summarizeBlock, err := cfg.FindBlock("summarize")
		if err != nil {
			t.Fatalf("Failed to find summarize block: %v", err)
		}

		validInputJSON := `{
			"values": [10, 20, 30]
		}`

		var inputValue interface{}
		if err := json.Unmarshal([]byte(validInputJSON), &inputValue); err != nil {
			t.Fatalf("Failed to parse input JSON: %v", err)
		}

		err = validator.Validate(inputValue, summarizeBlock.InputSchema, "$", "$")
		if err != nil {
			t.Errorf("Expected valid input for summarize block, but got error: %v", err)
		} else {
			t.Log("✓ Valid input passed validation for summarize block")
		}
	})
}
