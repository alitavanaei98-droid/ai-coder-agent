// This file should be at: agentic-tower/orchestrator/ledger.go
package orchestrator

import (
	"fmt"
	"time"

	"agentic-tower/config"
	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
	"github.com/jmoiron/sqlx"
)

// Ledger provides an interface to the persistent job store (PostgreSQL).
type Ledger struct {
	db *sqlx.DB
}

// NewLedger creates a new Ledger instance and connects to the database.
func NewLedger(cfg config.LedgerConfig) (*Ledger, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)

	db, err := sqlx.Connect("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ledger database: %w", err)
	}

	db.SetConnMaxLifetime(time.Minute * 5)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	return &Ledger{db: db}, nil
}

// Job represents a single master workflow execution.
type Job struct {
	WorkflowID string    `db:"workflow_id"`
	RunID      string    `db:"run_id"`
	Command    string    `db:"command"`
	Status     string    `db:"status"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

// JobStep represents a single activity or logical step within a job.
type JobStep struct {
	ID          int       `db:"id"`
	WorkflowID  string    `db:"workflow_id"`
	StepName    string    `db:"step_name"`
	Status      string    `db:"status"`
	Details     string    `db:"details"`
	ArtifactURL string    `db:"artifact_url"`
	CreatedAt   time.Time `db:"created_at"`
}

// CreateJob inserts a new job record into the ledger.
func (l *Ledger) CreateJob(job Job) error {
	query := `INSERT INTO jobs (workflow_id, run_id, command, status) VALUES ($1, $2, $3, $4)`
	_, err := l.db.Exec(query, job.WorkflowID, job.RunID, job.Command, job.Status)
	return err
}

// UpdateJobStatus updates the status of an existing job.
func (l *Ledger) UpdateJobStatus(workflowID, status string) error {
	query := `UPDATE jobs SET status = $1, updated_at = NOW() WHERE workflow_id = $2`
	_, err := l.db.Exec(query, status, workflowID)
	return err
}

// CreateJobStep inserts a new record for a step within a job.
func (l *Ledger) CreateJobStep(step JobStep) error {
	query := `INSERT INTO job_steps (workflow_id, step_name, status, details, artifact_url) VALUES ($1, $2, $3, $4, $5)`
	_, err := l.db.Exec(query, step.WorkflowID, step.StepName, step.Status, step.Details, step.ArtifactURL)
	return err
}
