package executor

import (
	"fmt"

	"github.com/AlexsanderHamir/rebabel/internal/storage"
	"github.com/AlexsanderHamir/rebabel/internal/workflow"
)

// Engine orchestrates workflow execution
type Engine struct {
	storage *storage.Storage
}

// NewEngine creates a new execution engine
func NewEngine(storage *storage.Storage) *Engine {
	return &Engine{
		storage: storage,
	}
}

// ExecuteWorkflow executes a workflow
func (e *Engine) ExecuteWorkflow(wf *workflow.Workflow) error {
	// TODO: Implement workflow execution
	// 1. Resolve dependencies
	// 2. Download blocks
	// 3. Execute steps in order
	// 4. Save outputs
	return fmt.Errorf("not implemented")
}
