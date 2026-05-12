// This file should be at: agentic-tower/bmt/types.go
package bmt

// NodeStatus represents the status of a node in the blueprint.
const (
	NodeStatusProduction = "production"
	NodeStatusTesting    = "testing"
	NodeStatusDisabled   = "disabled"
)

// Blueprint is the top-level structure for a workflow definition.
type Blueprint struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Version     string   `yaml:"version"`
	Workflow    Workflow `yaml:"workflow"`
}

// Workflow defines the execution flow, including inputs and steps.
type Workflow struct {
	Input []Input `yaml:"input"`
	Steps []Step  `yaml:"steps"`
}

// Input defines a single input parameter for the workflow.
type Input struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}

// Step defines a single action in the workflow, executed by an agent.
type Step struct {
	Name    string            `yaml:"name"`
	Agent   string            `yaml:"agent"`
	Inputs  map[string]string `yaml:"inputs"`
	Outputs []Output          `yaml:"outputs"`
	Status  string            `yaml:"status,omitempty"`
}

// Output defines a single output parameter from a step.
type Output struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}
