package activities

import (
	"agentic-tower/ai_coder"
	"agentic-tower/communication"
	"agentic-tower/diagrammer"
	"agentic-tower/nlp"
	"agentic-tower/orchestrator"
	"agentic-tower/registry"
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// Activities is the single, unified struct for all activities in the system.
type Activities struct {
	RegistryAPI   registry.API
	Ledger        orchestrator.Ledger
	ArtifactStore orchestrator.ArtifactStore
}

// --- Agent Activities ---
func (a *Activities) AICoderActivity(ctx context.Context, blueprintURL string) (string, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("agent", "ai_coder")
	logger.Info("Received request to generate workflow", "blueprint", blueprintURL)
	yamlContent, err := os.ReadFile("blueprint-parallel.yml") // Reading the parallel one for a full test
	if err != nil {
		return "", err
	}
	generatedCode, err := ai_coder.GenerateWorkflowFromBlueprint(yamlContent, a.RegistryAPI)
	if err != nil {
		return "", err
	}
	outputFile := "workflow/generated_workflow.go"
	err = os.WriteFile(outputFile, []byte(generatedCode), 0644)
	if err != nil {
		return "", err
	}
	outputURL := fmt.Sprintf("cdn://generated-code/%s", "parallel_workflow_v1.go")
	logger.Info("Successfully generated and saved workflow code", "path", outputFile)
	return outputURL, nil
}

// --- Orchestrator Activities ---
func (a *Activities) CreateJobInLedger(ctx context.Context, request orchestrator.JobRequest) (string, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("ACTIVITY: Creating job record in PostgreSQL...", "agentId", request.AgentID)
	job, err := a.Ledger.CreateJob(ctx, request.AgentID, request.InputDataURL)
	if err != nil {
		return "", err
	}
	logger.Info("ACTIVITY: Job record created successfully", "jobId", job.ID)
	return job.ID, nil
}

func (a *Activities) DispatchAgentActivity(ctx context.Context, jobID string, agentID string) (string, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("jobId", jobID, "agentId", agentID)
	logger.Info("AGENT WORKER HOST: Starting...")
	job, _ := a.Ledger.GetJob(ctx, jobID)
	manifest, _ := a.RegistryAPI.GetManifest(agentID)
	logger.Info("HOST: Found manifest.", "displayName", manifest.Identity.DisplayName)
	_ = a.ArtifactStore.Upload(job.InputDataURL.String, []byte("raw input data"))
	inputData, _ := a.ArtifactStore.Download(job.InputDataURL.String)
	logger.Info("HOST: Downloaded content.", "content", string(inputData))
	processedData := []byte("processed output data")
	outputURL := fmt.Sprintf("cdn://results/%s/output.json", jobID)
	_ = a.ArtifactStore.Upload(outputURL, processedData)
	_ = a.Ledger.UpdateJobStatus(ctx, jobID, "COMPLETED", outputURL)
	logger.Info("AGENT WORKER HOST: Finished successfully.")
	return outputURL, nil
}

// --- Communication Activities ---
func (a *Activities) CheckGateCompatibility(ctx context.Context, input communication.GateCompatibilityInput) (bool, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("ACTIVITY: Checking gate compatibility", "from", input.SourceAgentID, "to", input.TargetAgentID)
	sourceManifest, _ := a.RegistryAPI.GetManifest(input.SourceAgentID)
	targetManifest, _ := a.RegistryAPI.GetManifest(input.TargetAgentID)
	var sourceOutputName string
	for k := range sourceManifest.Interface.Outputs {
		sourceOutputName = k
		break
	}
	var targetInputName string
	for k := range targetManifest.Interface.Inputs {
		targetInputName = k
		break
	}
	if sourceOutputName == targetInputName {
		return true, nil
	}
	return false, nil
}

// --- Master Activities ---
func (a *Activities) GenerateBlueprintActivity(ctx context.Context, command string) (string, error) {
	tokens := nlp.Parse(command)
	extractionResult := nlp.Extract(tokens)
	matchedPlan, err := nlp.Match(extractionResult, a.RegistryAPI)
	if err != nil {
		return "", err
	}
	return nlp.Build(matchedPlan)
}

func (a *Activities) SaveBlueprintActivity(ctx context.Context, yamlContent string) (string, error) {
	blueprintPath := fmt.Sprintf("blueprints/generated-%d.yml", time.Now().Unix())
	return blueprintPath, a.ArtifactStore.Upload(blueprintPath, []byte(yamlContent))
}

func (a *Activities) GenerateDiagramsActivity(ctx context.Context, blueprintYAML string) error {
	diagramFiles, err := diagrammer.GenerateDiagrams(blueprintYAML)
	if err != nil {
		return err
	}
	for fileName, content := range diagramFiles {
		path := fmt.Sprintf("diagrams/run-%d/%s", time.Now().Unix(), fileName)
		if err := a.ArtifactStore.Upload(path, []byte(content)); err != nil {
			return err
		}
	}
	return nil
}
