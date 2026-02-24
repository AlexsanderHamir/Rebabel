package executor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

// BlockExecutor executes a single block
type BlockExecutor struct {
	binaryPath string
}

// NewBlockExecutor creates a new block executor
func NewBlockExecutor(binaryPath string) *BlockExecutor {
	return &BlockExecutor{
		binaryPath: binaryPath,
	}
}

// Execute runs a block with the given input
func (be *BlockExecutor) Execute(input map[string]interface{}) (map[string]interface{}, []byte, error) {
	// Marshal input to JSON
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal input: %w", err)
	}

	// Execute block
	cmd := exec.Command(be.binaryPath)
	cmd.Stdin = bytes.NewReader(inputJSON)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	exitCode := cmd.ProcessState.ExitCode()

	// Parse output
	var output map[string]interface{}
	if stdout.Len() > 0 {
		if err := json.Unmarshal(stdout.Bytes(), &output); err != nil {
			return nil, stderr.Bytes(), fmt.Errorf("failed to parse block output: %w", err)
		}
	}

	if exitCode != 0 {
		return output, stderr.Bytes(), fmt.Errorf("block exited with code %d", exitCode)
	}

	return output, stderr.Bytes(), nil
}
