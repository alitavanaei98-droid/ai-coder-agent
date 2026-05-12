package master

import (
	"fmt"
	"time"

	"agentic-tower/bmt"
	"go.temporal.io/sdk/workflow"
)

func OrchestrateBlueprintWorkflow(ctx workflow.Context, command string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)
	logger := workflow.GetLogger(ctx)

	info := workflow.GetInfo(ctx)
	workflowID := info.WorkflowExecution.ID
	runID := info.WorkflowExecution.RunID
	folderName := fmt.Sprintf("project-%s", workflowID)

	// Log the start of the job.
	err := workflow.ExecuteActivity(ctx, "LogJobStartActivity", workflowID, runID, command).Get(ctx, nil)
	if err != nil {
		logger.Error("Failed to log job start", "error", err)
	}

	// Defer the final status update to ensure it runs even if the workflow fails.
	defer func() {
		status := "COMPLETED"
		if err != nil {
			status = "FAILED"
		}
		workflow.ExecuteActivity(ctx, "LogJobCompletionActivity", workflowID, status).Get(ctx, nil)
	}()

	// --- Step 1: NLP Pipeline ---
	var blueprint *bmt.Blueprint
	err = workflow.ExecuteActivity(ctx, "NLPtoBlueprintActivity", command).Get(ctx, &blueprint)
	if err != nil {
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "NLPtoBlueprint", "FAILED", err.Error(), "")
		return "", err
	}
	workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "NLPtoBlueprint", "COMPLETED", "Blueprint generated", "")

	// --- Step 2: AI-Coder ---
	var generatedCode string
	err = workflow.ExecuteActivity(ctx, "GenerateWorkflow", *blueprint).Get(ctx, &generatedCode)
	if err != nil {
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateWorkflow", "FAILED", err.Error(), "")
		return "", err
	}

	// --- Step 3: Save Generated Code ---
	var codeURL string
	err = workflow.ExecuteActivity(ctx, "SaveArtifactActivity", folderName, "workflow.go", "application/x-go", []byte(generatedCode)).Get(ctx, &codeURL)
	if err != nil {
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateWorkflow", "COMPLETED_UNSAVED", "Code generated but failed to save", "")
	} else {
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateWorkflow", "COMPLETED", "Code generated and saved", codeURL)
	}

	// --- Step 4: Diagrammer ---
	var diagrams map[string]string
	err = workflow.ExecuteActivity(ctx, "GenerateAllDiagramsActivity", *blueprint).Get(ctx, &diagrams)
	if err != nil {
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateAllDiagrams", "FAILED", err.Error(), "")
	} else {
		for name, content := range diagrams {
			var diagramURL string
			workflow.ExecuteActivity(ctx, "SaveArtifactActivity", folderName, fmt.Sprintf("%s.puml", name), "text/plain", []byte(content)).Get(ctx, &diagramURL)
			workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateDiagram_"+name, "COMPLETED", "Diagram generated and saved", diagramURL)
		}
	}

	// --- Step 5: Tester Agent ---
	var testFileContent string
	err = workflow.ExecuteActivity(ctx, "GenerateTestHarnessActivity", *blueprint).Get(ctx, &testFileContent)
	if err != nil {
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateTestHarness", "FAILED", err.Error(), "")
	} else {
		var testURL string
		workflow.ExecuteActivity(ctx, "SaveArtifactActivity", folderName, "workflow_test.go", "application/x-go", []byte(testFileContent)).Get(ctx, &testURL)
		workflow.ExecuteActivity(ctx, "LogStepCompletionActivity", workflowID, "GenerateTestHarness", "COMPLETED", "Test file generated and saved", testURL)
	}

	finalMessage := fmt.Sprintf("Project Genesis complete for '%s'. All artifacts saved to folder: %s", blueprint.Name, folderName)
	return finalMessage, nil
}
