-- This file should be created at: agentic-tower/schema/init.sql
-- This script initializes the database schema for the Job Ledger.

CREATE TABLE IF NOT EXISTS jobs (
                                    workflow_id VARCHAR(255) PRIMARY KEY,
    run_id VARCHAR(255) NOT NULL,
    command TEXT NOT NULL,
    status VARCHAR(50) NOT NULL, -- e.g., 'RUNNING', 'COMPLETED', 'FAILED'
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
    );

CREATE TABLE IF NOT EXISTS job_steps (
                                         id SERIAL PRIMARY KEY,
                                         workflow_id VARCHAR(255) NOT NULL REFERENCES jobs(workflow_id) ON DELETE CASCADE,
    step_name VARCHAR(255) NOT NULL, -- e.g., 'NLPtoBlueprint', 'GenerateAllDiagrams'
    status VARCHAR(50) NOT NULL, -- e.g., 'COMPLETED', 'FAILED'
    details TEXT,
    artifact_url VARCHAR(1024),
    created_at TIMESTAMPTZ DEFAULT NOW()
    );

CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_job_steps_workflow_id ON job_steps(workflow_id);

