package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Storage manages run directories and step outputs
type Storage struct {
	baseDir string
}

// NewStorage creates a new storage manager
func NewStorage(baseDir string) *Storage {
	return &Storage{
		baseDir: baseDir,
	}
}

// CreateRun creates a new run directory
func (s *Storage) CreateRun() (string, error) {
	runID := fmt.Sprintf("run-%d", time.Now().Unix())
	runDir := filepath.Join(s.baseDir, runID)
	if err := os.MkdirAll(runDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create run directory: %w", err)
	}
	return runID, nil
}

// SaveStepInput saves step input JSON
func (s *Storage) SaveStepInput(runID, stepID string, input map[string]interface{}) error {
	return s.saveJSON(runID, stepID, "input.json", input)
}

// SaveStepOutput saves step output JSON
func (s *Storage) SaveStepOutput(runID, stepID string, output map[string]interface{}) error {
	return s.saveJSON(runID, stepID, "output.json", output)
}

// SaveStepStderr saves step stderr log
func (s *Storage) SaveStepStderr(runID, stepID string, stderr []byte) error {
	path := s.getStepPath(runID, stepID, "stderr.log")
	return os.WriteFile(path, stderr, 0644)
}

// SaveStepMeta saves step metadata (timings, exit code)
func (s *Storage) SaveStepMeta(runID, stepID string, meta StepMeta) error {
	return s.saveJSON(runID, stepID, "meta.json", meta)
}

func (s *Storage) saveJSON(runID, stepID, filename string, data interface{}) error {
	path := s.getStepPath(runID, stepID, filename)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create step directory: %w", err)
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return os.WriteFile(path, jsonData, 0644)
}

func (s *Storage) getStepPath(runID, stepID, filename string) string {
	return filepath.Join(s.baseDir, runID, "steps", stepID, filename)
}

// StepMeta contains metadata about a step execution
type StepMeta struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Duration  string    `json:"duration"`
	ExitCode  int       `json:"exit_code"`
}
