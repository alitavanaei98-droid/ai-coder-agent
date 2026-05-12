package orchestrator

import (
	"agentic-tower/registry"
	"bytes"
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
)

// Activities now includes the Ledger for database interactions.
type Activities struct {
	RegistryStore *registry.Store
	MinioClient   *minio.Client
	MinioBucket   string
	Ledger        *Ledger // The new Ledger dependency
}

// LogJobStartActivity creates a new job record in the ledger.
func (a *Activities) LogJobStartActivity(ctx context.Context, workflowID, runID, command string) error {
	job := Job{
		WorkflowID: workflowID,
		RunID:      runID,
		Command:    command,
		Status:     "RUNNING",
	}
	return a.Ledger.CreateJob(job)
}

// LogJobCompletionActivity updates a job's final status in the ledger.
func (a *Activities) LogJobCompletionActivity(ctx context.Context, workflowID, status string) error {
	return a.Ledger.UpdateJobStatus(workflowID, status)
}

// LogStepCompletionActivity creates a record for a completed step.
func (a *Activities) LogStepCompletionActivity(ctx context.Context, workflowID, stepName, status, details, artifactURL string) error {
	step := JobStep{
		WorkflowID:  workflowID,
		StepName:    stepName,
		Status:      status,
		Details:     details,
		ArtifactURL: artifactURL,
	}
	return a.Ledger.CreateJobStep(step)
}

// SaveArtifactActivity saves content to MinIO and now returns the object name for logging.
func (a *Activities) SaveArtifactActivity(ctx context.Context, folderName, fileName, contentType string, content []byte) (string, error) {
	objectName := fmt.Sprintf("%s/%s", folderName, fileName)
	reader := bytes.NewReader(content)
	_, err := a.MinioClient.PutObject(ctx, a.MinioBucket, objectName, reader, int64(len(content)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}
	return objectName, nil
}
