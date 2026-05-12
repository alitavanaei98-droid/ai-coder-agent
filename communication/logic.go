// This file should be at: agentic-tower/communication/logic.go
package communication

import (
	"context"
	"fmt"
	"log"

	"agentic-tower/orchestrator"
	"agentic-tower/registry"
)

// ConnectorLogic handles the business logic for agent communication,
// including the insertion of "connector" agents when needed.
type ConnectorLogic struct {
	registry *registry.Store
	engine   *orchestrator.Engine
}

// NewConnectorLogic creates a new instance of the communication logic handler.
func NewConnectorLogic(reg *registry.Store, eng *orchestrator.Engine) *ConnectorLogic {
	return &ConnectorLogic{
		registry: reg,
		engine:   eng,
	}
}

// ProcessChainedRequest handles a request that may require chaining multiple agents.
func (cl *ConnectorLogic) ProcessChainedRequest(ctx context.Context, sourceAgentID, targetAgentID string, inputData map[string]interface{}) (interface{}, error) {
	sourceManifest, ok := cl.registry.GetManifest(sourceAgentID)
	if !ok {
		return nil, fmt.Errorf("source agent '%s' not found", sourceAgentID)
	}

	targetManifest, ok := cl.registry.GetManifest(targetAgentID)
	if !ok {
		return nil, fmt.Errorf("target agent '%s' not found", targetAgentID)
	}

	// Check if the output of the source is compatible with the input of the target.
	if sourceManifest.OutputSchema.Type == targetManifest.InputSchema.Type {
		// Direct execution if compatible.
		log.Printf("Direct execution: %s -> %s", sourceAgentID, targetAgentID)
		// This is a simplified flow. A real implementation would execute the source
		// agent first, then the target agent with the result.
		jobReq := orchestrator.JobRequest{
			BlueprintID: targetAgentID, // Using agentID as a stand-in for a real blueprint
			Input:       inputData,
		}
		return cl.engine.StartJob(ctx, jobReq)
	}

	// If not compatible, find and insert a connector agent.
	log.Printf("Incompatible types. Finding connector for %s -> %s", sourceManifest.OutputSchema.Type, targetManifest.InputSchema.Type)
	connector, err := findConnector(cl.registry, sourceManifest.OutputSchema.Type, targetManifest.InputSchema.Type)
	if err != nil {
		return nil, err
	}

	log.Printf("Found connector: %s. Chaining execution.", connector.Name)
	// This is a simplified flow. A real implementation would be a multi-step workflow.
	jobReq := orchestrator.JobRequest{
		BlueprintID: connector.Name,
		Input:       inputData,
	}
	return cl.engine.StartJob(ctx, jobReq)
}

// findConnector searches the registry for a connector agent that can bridge two types.
func findConnector(reg *registry.Store, sourceType, targetType string) (*registry.Manifest, error) {
	for _, manifest := range reg.ListManifests() {
		// Assuming connector agents have "connector" in their name for now.
		if manifest.InputSchema.Type == sourceType && manifest.OutputSchema.Type == targetType {
			return &manifest, nil
		}
	}
	return nil, fmt.Errorf("no suitable connector found to convert %s to %s", sourceType, targetType)
}
