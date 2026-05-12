package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

func AICoderHarnessWorkflow(ctx workflow.Context, blueprintURL string) (string, error) {
	activityOptions := workflow.ActivityOptions{
		TaskQueue:           "AI_CODER_TASK_QUEUE",
		StartToCloseTimeout: time.Minute * 2,
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	var resultURL string
	// FIX: Use the correct struct.method name for the activity.
	err := workflow.ExecuteActivity(ctx, "Activities.AICoderActivity", blueprintURL).Get(ctx, &resultURL)
	if err != nil {
		workflow.GetLogger(ctx).Error("AICoderActivity failed in harness.", "Error", err)
		return "", err
	}

	return resultURL, nil
}
