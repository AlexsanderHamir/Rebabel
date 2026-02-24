package workflow

import (
	"fmt"
)

// DAG represents a directed acyclic graph of workflow steps
type DAG struct {
	steps map[string]*Step
	edges map[string][]string // step ID -> dependent step IDs
}

// NewDAG creates a DAG from workflow steps
func NewDAG(steps []Step) (*DAG, error) {
	dag := &DAG{
		steps: make(map[string]*Step),
		edges: make(map[string][]string),
	}

	// Build step map
	for i := range steps {
		step := &steps[i]
		if _, exists := dag.steps[step.ID]; exists {
			return nil, fmt.Errorf("duplicate step ID: %s", step.ID)
		}
		dag.steps[step.ID] = step
	}

	// Build dependency edges
	for _, step := range dag.steps {
		for _, dep := range step.Needs {
			if _, exists := dag.steps[dep]; !exists {
				return nil, fmt.Errorf("step %s depends on unknown step: %s", step.ID, dep)
			}
			dag.edges[dep] = append(dag.edges[dep], step.ID)
		}
	}

	// TODO: Check for cycles

	return dag, nil
}

// TopologicalSort returns steps in execution order
func (d *DAG) TopologicalSort() ([]*Step, error) {
	// TODO: Implement topological sort (Kahn's algorithm)
	return nil, fmt.Errorf("not implemented")
}
