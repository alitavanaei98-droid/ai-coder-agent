// This file should be created at: agentic-tower/nlp/types.go
package nlp

// ExtractedPlan represents the initial, unstructured plan derived from user input.
type ExtractedPlan struct {
	OverallIntent string
	Intents       []string
	Entities      map[string]string
}

// MatchedStep represents a single step in the plan after it has been
// matched to a specific, available agent in the registry.
type MatchedStep struct {
	Intent    string
	AgentName string
	Score     float64
}

// MatchedPlan represents the final, structured plan where each step
// has been successfully matched to an agent.
type MatchedPlan struct {
	OverallIntent string
	Steps         []MatchedStep
}
