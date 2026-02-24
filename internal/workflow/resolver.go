package workflow

import (
	"fmt"
	"strings"
)

// BlockRef represents a parsed block reference (name@version)
type BlockRef struct {
	Name    string
	Version string
}

// ParseBlockRef parses a block reference string (e.g., "http.get@1.0.0")
func ParseBlockRef(ref string) (*BlockRef, error) {
	parts := strings.Split(ref, "@")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid block reference format: %s (expected name@version)", ref)
	}

	return &BlockRef{
		Name:    parts[0],
		Version: parts[1],
	}, nil
}

// ResolveBlockRefs extracts all block references from a workflow
func ResolveBlockRefs(wf *Workflow) ([]*BlockRef, error) {
	refs := make(map[string]*BlockRef)

	for _, step := range wf.Steps {
		ref, err := ParseBlockRef(step.Block)
		if err != nil {
			return nil, fmt.Errorf("step %s: %w", step.ID, err)
		}
		key := fmt.Sprintf("%s@%s", ref.Name, ref.Version)
		refs[key] = ref
	}

	result := make([]*BlockRef, 0, len(refs))
	for _, ref := range refs {
		result = append(result, ref)
	}

	return result, nil
}
