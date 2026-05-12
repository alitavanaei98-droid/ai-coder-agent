// This file should be at: agentic-tower/orchestrator/engine.go
package orchestrator

import (
	"context"
	"fmt"
	"log/slog" // Import the structured logging package

	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

// JobRequest defines a generic request to start any workflow.
type JobRequest struct {
	WorkflowName string
	Input        interface{}
}

// Engine is responsible for starting and managing workflow executions.
// It now includes a logger for operational excellence.
type Engine struct {
	temporalClient client.Client
	taskQueue      string
	logger         *slog.Logger
}

// NewEngine creates a new orchestration engine.
// It now correctly accepts a logger as a dependency.
func NewEngine(c client.Client, taskQueue string, logger *slog.Logger) *Engine {
	return &Engine{
		temporalClient: c,
		taskQueue:      taskQueue,
		logger:         logger,
	}
}

// StartJob kicks off a new workflow execution and returns its IDs.
func (e *Engine) StartJob(ctx context.Context, req JobRequest) (string, string, error) {
	workflowID := fmt.Sprintf("agentic-tower-job-%s", uuid.New().String())
	workflowOptions := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: e.taskQueue,
	}

	e.logger.Info("Starting workflow", "WorkflowName", req.WorkflowName, "WorkflowID", workflowID)

	we, err := e.temporalClient.ExecuteWorkflow(ctx, workflowOptions, req.WorkflowName, req.Input)
	if err != nil {
		e.logger.Error("Unable to execute workflow", "error", err)
		return "", "", err
	}

	e.logger.Info("Started workflow successfully", "WorkflowID", we.GetID(), "RunID", we.GetRunID())
	return we.GetID(), we.GetRunID(), nil
}
