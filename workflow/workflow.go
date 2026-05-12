package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// AgentWorkflow is the Temporal Workflow definition.
// It orchestrates the execution of a single agent job.
func AgentWorkflow(ctx workflow.Context, jobID string) (string, error) {
	// Set a timeout for the activity
	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 5,
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	var result string
	// Execute the agent activity, passing the jobID
	err := workflow.ExecuteActivity(ctx, "agent.ExecuteAgentJob", jobID).Get(ctx, &result)
	if err != nil {
		workflow.GetLogger(ctx).Error("Agent Activity failed.", "Error", err.Error())
		return "", err
	}

	workflow.GetLogger(ctx).Info("Agent Workflow completed.", "Result", result)

	return result, nil
}
