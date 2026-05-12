// This file should be at: agentic-tower/bmt/query.go
package bmt

// FindNodeByName searches for a step (node) by its name within a blueprint.
func FindNodeByName(bp *Blueprint, name string) (*Step, bool) {
	for i := range bp.Workflow.Steps {
		if bp.Workflow.Steps[i].Name == name {
			return &bp.Workflow.Steps[i], true
		}
	}
	return nil, false
}

// GetAllNodes returns all steps (nodes) from a blueprint.
func GetAllNodes(bp *Blueprint) []Step {
	return bp.Workflow.Steps
}

// FindNodesByStatus filters steps (nodes) by their status field.
func FindNodesByStatus(bp *Blueprint, status string) []Step {
	var filtered []Step
	for _, step := range bp.Workflow.Steps {
		if step.Status == status {
			filtered = append(filtered, step)
		}
	}
	return filtered
}
