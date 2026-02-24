package contract

// BlockInput represents the standard input contract for blocks
// Blocks receive JSON input via stdin
type BlockInput map[string]interface{}

// BlockOutput represents the standard output contract for blocks
// Blocks output JSON via stdout
type BlockOutput map[string]interface{}

// BlockContract defines the standard contract all blocks must follow:
// - stdin: JSON input
// - stdout: JSON output
// - stderr: logs
// - exit code: 0 = success, != 0 = failure
