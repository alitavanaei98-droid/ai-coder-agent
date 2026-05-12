// This file should be at: agentic-tower/ai_coder/generator.go
package ai_coder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"log"
	"net/http"
	"strings"
	"time"

	"agentic-tower/bmt"
	"agentic-tower/registry"

	"gopkg.in/yaml.v3"
)

// --- Gemini API Request/Response Structs ---

type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

type Content struct {
	Role  string `json:"role"`
	Parts []Part `json:"parts"`
}

type Part struct {
	Text string `json:"text"`
}

type GeminiResponse struct {
	Candidates []Candidate `json:"candidates"`
}

type Candidate struct {
	Content Content `json:"content"`
}

// Generate creates the full Go source code for a Temporal workflow
// by prompting an LLM with a detailed specification derived from the blueprint.
func Generate(blueprint bmt.Blueprint, reg *registry.Store) (string, error) {
	enrichedBlueprint, err := enrichBlueprint(blueprint, reg)
	if err != nil {
		return "", fmt.Errorf("failed to enrich blueprint: %w", err)
	}

	prompt, err := buildLLMPrompt(enrichedBlueprint)
	if err != nil {
		return "", fmt.Errorf("failed to build LLM prompt: %w", err)
	}

	log.Println("Sending prompt to LLM for code generation...")
	generatedCode, err := callGeminiAPI(prompt)
	if err != nil {
		return "", fmt.Errorf("Gemini API call failed: %w", err)
	}
	log.Println("Received generated code from LLM.")

	formatted, err := format.Source([]byte(generatedCode))
	if err != nil {
		log.Printf("Failed to format LLM-generated code, returning raw. Error: %v", err)
		log.Printf("Raw Code:\n%s", generatedCode)
		return generatedCode, nil
	}

	return string(formatted), nil
}

// callGeminiAPI sends the prompt to the Gemini API and returns the generated code.
func callGeminiAPI(prompt string) (string, error) {
	// In a production system, the API key should be loaded from the config.
	apiKey := "" // This will be provided by the environment.
	apiURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent?key=%s", apiKey)

	reqPayload := GeminiRequest{
		Contents: []Content{
			{
				Role: "user",
				Parts: []Part{
					{Text: prompt},
				},
			},
		},
	}

	reqBody, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request payload: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request to Gemini API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gemini API returned non-200 status: %s", resp.Status)
	}

	var respPayload GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&respPayload); err != nil {
		return "", fmt.Errorf("failed to decode Gemini API response: %w", err)
	}

	if len(respPayload.Candidates) > 0 && len(respPayload.Candidates[0].Content.Parts) > 0 {
		rawCode := respPayload.Candidates[0].Content.Parts[0].Text
		// The LLM often wraps the code in ```go ... ```, so we need to clean it.
		generatedCode := strings.TrimSpace(rawCode)
		if strings.HasPrefix(generatedCode, "```go") {
			generatedCode = strings.TrimPrefix(generatedCode, "```go")
			generatedCode = strings.TrimSuffix(generatedCode, "```")
			generatedCode = strings.TrimSpace(generatedCode)
		}
		return generatedCode, nil
	}

	return "", fmt.Errorf("LLM returned no content or unexpected response structure")
}

// EnrichedStep contains all information about a single workflow step for code generation.
type EnrichedStep struct {
	bmt.Step
	Manifest registry.Manifest `json:"manifest"`
}

// buildLLMPrompt constructs the prompt to be sent to the LLM.
func buildLLMPrompt(enrichedBlueprint []EnrichedStep) (string, error) {
	blueprintYAML, err := yaml.Marshal(enrichedBlueprint)
	if err != nil {
		return "", err
	}

	var promptBuilder strings.Builder
	promptBuilder.WriteString("You are an expert Go developer specializing in the Temporal.io framework. Your task is to generate a complete, runnable Go file containing a single Temporal workflow function based on the provided specification in YAML format.\n\n")
	promptBuilder.WriteString("### INSTRUCTIONS:\n")
	promptBuilder.WriteString("1.  The generated file must contain all necessary Go package and import statements.\n")
	promptBuilder.WriteString("2.  The workflow function name must be the CamelCase version of the blueprint's name.\n")
	promptBuilder.WriteString("3.  Create an input struct for the workflow named `{WorkflowName}Input` with fields corresponding to the `workflow.input` section of the blueprint.\n")
	promptBuilder.WriteString("4.  The workflow logic must execute the steps sequentially as defined in the blueprint.\n")
	promptBuilder.WriteString("5.  For each step, call `workflow.ExecuteActivity` with the `activity_name` from the step's manifest.\n")
	promptBuilder.WriteString("6.  Crucially, you must handle dynamic input mapping. The `inputs` map for each step specifies the source of its arguments. \n")
	promptBuilder.WriteString("    - A mapping like `workflow.input.some_field` means you should use `input.SomeField`.\n")
	promptBuilder.WriteString("    - A mapping like `steps.PreviousStepName.output_field` means you should use the result from the previous step. Store all step results in a `map[string]interface{}` named `results` and access them like `results[\"PreviousStepName\"]`.\n")
	promptBuilder.WriteString("7.  The final return value of the workflow should be the result of the *last* step in the blueprint.\n")
	promptBuilder.WriteString("8.  Do not include any explanation or commentary in your response. Output only the raw Go code.\n\n")
	promptBuilder.WriteString("### BLUEPRINT SPECIFICATION (YAML):\n")
	promptBuilder.WriteString("---\n")
	promptBuilder.WriteString(string(blueprintYAML))

	return promptBuilder.String(), nil
}

// enrichBlueprint processes the raw blueprint and combines it with information
// from the agent registry to create a data structure suitable for the LLM prompt.
func enrichBlueprint(blueprint bmt.Blueprint, reg *registry.Store) ([]EnrichedStep, error) {
	var enrichedSteps []EnrichedStep

	for _, step := range blueprint.Workflow.Steps {
		manifest, ok := reg.GetManifest(step.Agent)
		if !ok {
			return nil, fmt.Errorf("agent '%s' not found in registry for step '%s'", step.Agent, step.Name)
		}
		enrichedSteps = append(enrichedSteps, EnrichedStep{
			Step:     step,
			Manifest: manifest,
		})
	}

	return enrichedSteps, nil
}
