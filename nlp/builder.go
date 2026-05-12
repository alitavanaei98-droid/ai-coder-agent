// This file should be at: agentic-tower/nlp/builder.go
package nlp

import (
	"fmt"
	"strings"

	"agentic-tower/bmt" // Corrected import
)

// BuildBlueprint constructs the final blueprint object from a matched plan.
func BuildBlueprint(plan *MatchedPlan) (*bmt.Blueprint, error) { // Corrected return type
	if len(plan.Steps) == 0 {
		return nil, fmt.Errorf("cannot build blueprint from an empty plan")
	}

	// For now, we'll create a simple sequential blueprint.
	// This can be extended to handle parallel steps later.
	bp := &bmt.Blueprint{ // Corrected type
		Name:        fmt.Sprintf("%s Workflow", strings.Title(plan.OverallIntent)),
		Description: fmt.Sprintf("A generated workflow to %s.", plan.OverallIntent),
		Version:     "1.0.0",
		Workflow: bmt.Workflow{
			Input: []bmt.Input{
				{Name: "InitialInput", Type: "string"}, // Placeholder input
			},
		},
	}

	for _, matchedStep := range plan.Steps {
		step := bmt.Step{ // Corrected type
			Name:  strings.Title(strings.ReplaceAll(matchedStep.Intent, "_", " ")),
			Agent: matchedStep.AgentName,
			Inputs: map[string]string{
				"input": "workflow.input.InitialInput", // Placeholder input mapping
			},
			Outputs: []bmt.Output{
				{Name: "result", Type: "interface{}"}, // Placeholder output
			},
		}
		bp.Workflow.Steps = append(bp.Workflow.Steps, step)
	}

	return bp, nil
}
