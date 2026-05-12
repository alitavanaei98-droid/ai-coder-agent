package metacoder

import (
	"fmt"
	"log/slog"
	"strings"
)

// Interpreter translates a natural language prompt into structured AgentRequirements.
type Interpreter struct {
	Log *slog.Logger
}

// NewInterpreter creates a new Interpreter.
func NewInterpreter(log *slog.Logger) *Interpreter {
	return &Interpreter{Log: log}
}

// PromptRequest is the expected JSON structure from the canvas.
type PromptRequest struct {
	Prompt string `json:"prompt"`
}

// InterpretPrompt simulates an AI model call to parse the user's request.
// In a real system, this function would call a powerful LLM (like the Gemini API).
// For now, it uses simple keyword extraction to prove the workflow.
func (i *Interpreter) InterpretPrompt(req PromptRequest, outputDir string) (*AgentRequirements, error) {
	i.Log.Info("Interpreting prompt", "prompt", req.Prompt)

	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt cannot be empty")
	}

	// --- AI Simulation Starts Here ---
	// This is a simplified placeholder for a real LLM call.
	// It extracts a name and generates basic fields and methods.

	// A real implementation would involve a much more sophisticated
	// prompt engineering process sent to a dedicated AI model.
	// Example: "Based on the user prompt, identify the core entity,
	// its data fields (with Go types), and its primary actions (as Go methods)."

	agentName := "GeneratedAgent"
	// Try to find a name in the prompt, e.g., "Create a User Validator agent"
	if strings.Contains(req.Prompt, "agent") {
		parts := strings.Split(req.Prompt, " ")
		for i, p := range parts {
			if p == "agent" && i > 0 {
				agentName = strings.Title(parts[i-1])
				break
			}
		}
	}

	// --- AI Simulation Ends Here ---

	// Construct the requirements based on the "AI" analysis.
	packageName := strings.ToLower(agentName)
	agentReqs := &AgentRequirements{
		AgentName:   agentName,
		PackageName: packageName,
		Fields: []string{
			"promptReceived:string",
			"isComplete:bool",
		},
		Methods: []string{
			"Execute() error",
		},
		TargetDir: outputDir,
	}

	i.Log.Info("Successfully interpreted prompt into requirements", "agentName", agentName)
	return agentReqs, nil
}
