package workflow

import (
	"strings"
	"time"

	"go.temporal.io/sdk/workflow"
)

func ChainedAgentWorkflow(ctx workflow.Context, jobID string) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("Chained workflow started", "JobID", jobID)

	// Step 1: Execute the Scrubber Agent
	scrubberOptions := workflow.ActivityOptions{
		TaskQueue: "SCRUBBER_TASK_QUEUE", StartToCloseTimeout: time.Minute * 2,
	}
	ctx1 := workflow.WithActivityOptions(ctx, scrubberOptions)
	var scrubbedDataURL string
	err := workflow.ExecuteActivity(ctx1, "agent.ScrubDataActivity", jobID).Get(ctx1, &scrubbedDataURL)
	if err != nil {
		logger.Error("Scrubber Activity failed.", "Error", err)
		return "", err
	}

	nextInputURL := scrubbedDataURL

	// Step 2: Insert Connector if needed
	if !strings.HasSuffix(scrubbedDataURL, ".csv") {
		logger.Info("Mismatched gates detected. Inserting Connector Agent.")
		connectorOptions := workflow.ActivityOptions{
			TaskQueue: "CONNECTOR_TASK_QUEUE", StartToCloseTimeout: time.Minute,
		}
		ctxConnector := workflow.WithActivityOptions(ctx, connectorOptions)
		var transformedURL string
		err := workflow.ExecuteActivity(ctxConnector, "agent.ConnectorAgentActivity", scrubbedDataURL, "JSON_TO_CSV").Get(ctxConnector, &transformedURL)
		if err != nil {
			logger.Error("Connector Activity failed.", "Error", err)
			return "", err
		}
		nextInputURL = transformedURL
	}

	// Step 3: Execute the Analyzer Agent
	analyzerOptions := workflow.ActivityOptions{
		TaskQueue: "ANALYZER_TASK_QUEUE", StartToCloseTimeout: time.Minute * 2,
	}
	ctx2 := workflow.WithActivityOptions(ctx, analyzerOptions)
	var analysisURL string
	err = workflow.ExecuteActivity(ctx2, "agent.AnalyzeDataActivity", nextInputURL).Get(ctx2, &analysisURL)
	if err != nil {
		logger.Error("Analyzer Activity failed.", "Error", err)
		return "", err
	}

	return analysisURL, nil
}
