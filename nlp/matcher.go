// This file should be at: agentic-tower/nlp/matcher.go
package nlp

import (
	"agentic-tower/registry"
	"github.com/adrg/strutil"
	"github.com/adrg/strutil/metrics"
)

// Matcher finds the best-fitting agent for a given intent.
type Matcher struct {
	registryStore *registry.Store // Corrected dependency
	metric        *metrics.JaroWinkler
}

// NewMatcher creates a new matcher with a given agent registry store.
func NewMatcher(store *registry.Store) *Matcher { // Corrected dependency
	return &Matcher{
		registryStore: store,
		metric:        metrics.NewJaroWinkler(),
	}
}

// MatchPlan finds the best agent for each step in an extracted plan.
func (m *Matcher) MatchPlan(plan *ExtractedPlan) (*MatchedPlan, error) {
	matchedPlan := &MatchedPlan{
		OverallIntent: plan.OverallIntent,
	}

	// Get all available agents from the store.
	availableAgents := m.registryStore.ListManifests() // Corrected method call

	for _, intent := range plan.Intents {
		bestMatch := struct {
			agentName string
			score     float64
		}{"", 0.0}

		for _, agent := range availableAgents {
			// Compare the intent with the agent's name and description.
			nameScore := strutil.Similarity(intent, agent.Name, m.metric)
			descScore := strutil.Similarity(intent, agent.Description, m.metric)

			// Simple scoring: take the higher of the two scores.
			score := nameScore
			if descScore > score {
				score = descScore
			}

			if score > bestMatch.score {
				bestMatch.score = score
				bestMatch.agentName = agent.Name // Corrected field access
			}
		}

		if bestMatch.agentName != "" {
			matchedPlan.Steps = append(matchedPlan.Steps, MatchedStep{
				Intent:    intent,
				AgentName: bestMatch.agentName,
				Score:     bestMatch.score,
			})
		}
	}

	return matchedPlan, nil
}
