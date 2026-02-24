package cli

import (
	"fmt"
	"os"
)

// Execute runs the CLI application
func Execute() error {
	// TODO: Implement CLI command parsing
	// For MVP: `rebabel run workflow.yaml --inputs inputs.json`
	
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: rebabel run <workflow.yaml> [--inputs <inputs.json>]")
	}

	command := os.Args[1]
	
	switch command {
	case "run":
		return handleRun()
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func handleRun() error {
	// TODO: Parse flags and execute workflow
	return fmt.Errorf("not implemented")
}
