package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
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
`

	tmpFile, err := os.CreateTemp("", "rebabel-test-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(configContent); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	tmpFile.Close()

	cfg, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.ID != "acme.data" {
		t.Errorf("Expected ID 'acme.data', got '%s'", cfg.ID)
	}
	if cfg.Version != "0.1.0" {
		t.Errorf("Expected Version '0.1.0', got '%s'", cfg.Version)
	}
	if len(cfg.Blocks) != 1 {
		t.Errorf("Expected 1 block, got %d", len(cfg.Blocks))
	}
}

func TestValidateConfig_MissingID(t *testing.T) {
	configContent := `version: 0.1.0
blocks:
  - name: transform
    entrypoint: ./bin/transform
    input_schema:
      type: object
`

	tmpFile, err := os.CreateTemp("", "rebabel-test-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.WriteString(configContent)
	tmpFile.Close()

	_, err = LoadConfig(tmpFile.Name())
	if err == nil {
		t.Error("Expected error for missing ID, got nil")
	}
}

func TestValidateConfig_DuplicateBlockName(t *testing.T) {
	configContent := `id: acme.data
version: 0.1.0
blocks:
  - name: transform
    entrypoint: ./bin/transform
    input_schema:
      type: object
  - name: transform
    entrypoint: ./bin/transform2
    input_schema:
      type: object
`

	tmpFile, err := os.CreateTemp("", "rebabel-test-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.WriteString(configContent)
	tmpFile.Close()

	_, err = LoadConfig(tmpFile.Name())
	if err == nil {
		t.Error("Expected error for duplicate block name, got nil")
	}
}

func TestFindBlock(t *testing.T) {
	configContent := `id: acme.data
version: 0.1.0
blocks:
  - name: transform
    entrypoint: ./bin/transform
    input_schema:
      type: object
  - name: summarize
    entrypoint: ./bin/summarize
    input_schema:
      type: object
`

	tmpFile, err := os.CreateTemp("", "rebabel-test-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.WriteString(configContent)
	tmpFile.Close()

	cfg, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	block, err := cfg.FindBlock("transform")
	if err != nil {
		t.Fatalf("Failed to find block: %v", err)
	}
	if block.Name != "transform" {
		t.Errorf("Expected block name 'transform', got '%s'", block.Name)
	}

	_, err = cfg.FindBlock("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent block, got nil")
	}
}
