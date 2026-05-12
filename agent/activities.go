package agent

import (
	"context"
	"fmt"
	"time"

	"agentic-tower/ai_coder"
	"agentic-tower/bmt"
	"agentic-tower/registry"
	"agentic-tower/tester" // Import the new tester package
	"github.com/iancoleman/strcase"
	"go.temporal.io/sdk/activity"
)

// Activities holds dependencies for agent-specific activities.
type Activities struct {
	Registry *registry.Store
}

// GenerateWorkflow is a Temporal activity that uses the AI Coder agent.
func (a *Activities) GenerateWorkflow(ctx context.Context, blueprint bmt.Blueprint) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Starting workflow generation activity.")

	generatedCode, err := ai_coder.Generate(blueprint, a.Registry)
	if err != nil {
		logger.Error("Failed to generate workflow from blueprint.", "Error", err)
		return "", err
	}

	logger.Info("Successfully generated workflow code.")
	return generatedCode, nil
}

// GenerateTestHarnessActivity is a new Temporal activity that uses the Tester Agent.
func (a *Activities) GenerateTestHarnessActivity(ctx context.Context, blueprint bmt.Blueprint) (string, error) {
	logger := activity.GetLogger(ctx)
	logger.Info("Starting test harness generation activity.")

	workflowName := strcase.ToCamel(blueprint.Name)
	artifacts, err := tester.Generate(&blueprint, workflowName)
	if err != nil {
		logger.Error("Failed to generate test harness.", "Error", err)
		return "", err
	}

	logger.Info("Successfully generated test harness Go file.")
	// In a real system, this content would be saved to the Artifact Store (MinIO)
	// and a URL would be returned. For now, we return the content directly.
	return artifacts.GoTestFileContent, nil
}

// Placeholder for another agent's activity
func (a *Activities) AnalyzeData(ctx context.Context, data map[string]interface{}) (string, error) {
	return fmt.Sprintf("Analysis complete at %s", time.Now()), nil
}

// Placeholder for another agent's activity
func (a *Activities) ScrubData(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
	scrubbed := make(map[string]interface{})
	for k, v := range data {
		scrubbed["scrubbed_"+k] = v
	}
	return scrubbed, nil
}
