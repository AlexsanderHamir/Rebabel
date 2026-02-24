package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the top-level rebabel.yaml structure
type Config struct {
	ID      string  `yaml:"id"`
	Version string  `yaml:"version"`
	Blocks  []Block `yaml:"blocks"`
}

// Block represents a single block definition
type Block struct {
	Name         string                 `yaml:"name"`
	Entrypoint   string                 `yaml:"entrypoint"`
	InputSchema  map[string]interface{} `yaml:"input_schema"`
	OutputSchema map[string]interface{} `yaml:"output_schema,omitempty"`
}

// LoadConfig loads and validates a rebabel.yaml file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// validateConfig validates the config structure
func validateConfig(config *Config) error {
	if config.ID == "" {
		return fmt.Errorf("config: missing required field 'id'")
	}
	if config.Version == "" {
		return fmt.Errorf("config: missing required field 'version'")
	}
	if len(config.Blocks) == 0 {
		return fmt.Errorf("config: 'blocks' must be non-empty")
	}

	// Check for unique block names
	names := make(map[string]bool)
	for _, block := range config.Blocks {
		if block.Name == "" {
			return fmt.Errorf("config: block missing required field 'name'")
		}
		if block.Entrypoint == "" {
			return fmt.Errorf("config: block '%s' missing required field 'entrypoint'", block.Name)
		}
		if block.InputSchema == nil {
			return fmt.Errorf("config: block '%s' missing required field 'input_schema'", block.Name)
		}
		if names[block.Name] {
			return fmt.Errorf("config: duplicate block name '%s'", block.Name)
		}
		names[block.Name] = true
	}

	return nil
}

// FindBlock finds a block by name
func (c *Config) FindBlock(name string) (*Block, error) {
	for i := range c.Blocks {
		if c.Blocks[i].Name == name {
			return &c.Blocks[i], nil
		}
	}
	return nil, fmt.Errorf("block '%s' not found", name)
}
