// This file should be at: agentic-tower/master/activities.go
package master

import (
	"context"
	"fmt"

	"agentic-tower/bmt"
	"agentic-tower/diagrammer"
	"agentic-tower/nlp"
	"go.temporal.io/sdk/activity"
)

// Activities holds the dependencies for the master workflow's activities.
type Activities struct {
	Parser  *nlp.Parser
	Matcher *nlp.Matcher
}

// NLPtoBlueprintActivity takes a raw user command, processes it through the full NLP pipeline,
// and returns a structured blueprint.
func (a *Activities) NLPtoBlueprintActivity(ctx context.Context, command string) (*bmt.Blueprint, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Starting NLP to Blueprint activity", "Command", command)

	// 1. Parse the command
	tokens := a.Parser.Parse(command)

	// 2. Extract intents and entities
	extractedPlan, err := nlp.Extract(tokens)
	if err != nil {
		return nil, fmt.Errorf("NLP extraction failed: %w", err)
	}

	// 3. Match plan to available agents
	matchedPlan, err := a.Matcher.MatchPlan(extractedPlan)
	if err != nil {
		return nil, fmt.Errorf("NLP matching failed: %w", err)
	}

	// 4. Build the final blueprint from the matched plan
	blueprint, err := nlp.BuildBlueprint(matchedPlan)
	if err != nil {
		return nil, fmt.Errorf("blueprint building failed: %w", err)
	}

	logger.Info("Successfully generated blueprint from NLP.")
	return blueprint, nil
}

// GenerateAllDiagramsActivity takes a blueprint and generates all 9 types of UML diagrams.
func (a *Activities) GenerateAllDiagramsActivity(ctx context.Context, blueprint bmt.Blueprint) (map[string]string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Starting diagram generation activity.")

	diagramTypes := []string{
		"component", "sequence", "activity", "usecase", "state",
		"class", "deployment", "timing", "mindmap",
	}
	generatedDiagrams := make(map[string]string)

	for _, diagramType := range diagramTypes {
		// Corrected the function call to pass the blueprint by reference (&blueprint)
		// to match the expected pointer type *bmt.Blueprint.
		puml, err := diagrammer.GenerateDiagram(&blueprint, diagramType)
		if err != nil {
			logger.Warn("Failed to generate diagram", "Type", diagramType, "Error", err)
			continue // Continue even if one diagram fails
		}
		generatedDiagrams[diagramType] = puml
	}

	logger.Info("Successfully generated diagrams.", "Count", len(generatedDiagrams))
	return generatedDiagrams, nil
}
