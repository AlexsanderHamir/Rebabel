package workflow

// Workflow represents a workflow specification
type Workflow struct {
	Steps []Step `yaml:"steps"`
}

// Step represents a single step in a workflow
type Step struct {
	ID    string                 `yaml:"id"`
	Block string                 `yaml:"block"` // format: "name@version"
	Needs []string               `yaml:"needs,omitempty"`
	With  map[string]interface{} `yaml:"with,omitempty"`
}
