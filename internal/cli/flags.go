package cli

import "fmt"

// RunFlags holds flags for the run command
type RunFlags struct {
	WorkflowPath string
	InputsPath   string
}

// ParseRunFlags parses command-line flags for the run command
func ParseRunFlags(args []string) (*RunFlags, error) {
	// TODO: Implement flag parsing
	return nil, fmt.Errorf("not implemented")
}
