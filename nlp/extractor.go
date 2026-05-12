// This file should be at: agentic-tower/nlp/extractor.go
package nlp

import (
	"fmt"
)

// Extract analyzes a slice of tokens to identify the user's primary intent
// and any associated entities or sub-intents.
// This version correctly returns two values: the plan and a potential error.
func Extract(tokens []string) (*ExtractedPlan, error) {
	if len(tokens) == 0 {
		return nil, fmt.Errorf("cannot extract plan from empty token list")
	}

	// This is a simplified extraction logic. A real implementation would use
	// more sophisticated NLP techniques (e.g., NER, dependency parsing).
	// For now, we assume a simple structure like "build a workflow to do X and then Y".
	plan := &ExtractedPlan{
		Entities: make(map[string]string),
	}

	// Simple keyword-based intent extraction.
	var intents []string
	for _, token := range tokens {
		// This is a placeholder for real intent extraction logic.
		if token == "build" || token == "create" || token == "generate" || token == "design" {
			intents = append(intents, "create_workflow")
		}
		if token == "analyze" || token == "process" {
			intents = append(intents, "analyze_data")
		}
		if token == "scrub" || token == "clean" {
			intents = append(intents, "scrub_data")
		}
	}

	if len(intents) > 0 {
		plan.OverallIntent = intents[0]
		plan.Intents = intents
	} else {
		plan.OverallIntent = "unknown"
	}

	return plan, nil
}
