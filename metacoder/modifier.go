package metacoder

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// Modifier writes a code plan to a file.
type Modifier struct {
	Log *slog.Logger
}

// NewModifier creates a new Modifier.
func NewModifier(log *slog.Logger) *Modifier {
	return &Modifier{Log: log}
}

// WriteAgentFile writes the agent's Go file to disk.
func (m *Modifier) WriteAgentFile(plan *CodePlan) error {
	if plan == nil || plan.Content == "" {
		m.Log.Error("Modifier received an empty or nil code plan")
		return fmt.Errorf("code plan is empty, cannot write file")
	}

	dir := filepath.Dir(plan.TargetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		m.Log.Error("Failed to create directory", "directory", dir, "error", err)
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	if err := os.WriteFile(plan.TargetPath, []byte(plan.Content), 0644); err != nil {
		m.Log.Error("Failed to write agent file", "path", plan.TargetPath, "error", err)
		return fmt.Errorf("failed to write agent file: %w", err)
	}

	m.Log.Info("Successfully wrote agent file", "path", plan.TargetPath)
	return nil
}
