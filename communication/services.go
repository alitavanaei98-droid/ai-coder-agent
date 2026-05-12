// This file should be at: agentic-tower/communication/services.go
package communication

import (
	"encoding/json"
	"net/http"

	"agentic-tower/orchestrator"
	"agentic-tower/registry"
	"github.com/go-chi/chi/v5"
)

// APIService provides the HTTP handlers for the communication logic.
type APIService struct {
	logic *ConnectorLogic
}

// NewAPIService creates a new instance of the communication API service.
func NewAPIService(reg *registry.Store, eng *orchestrator.Engine) *APIService {
	return &APIService{
		logic: NewConnectorLogic(reg, eng),
	}
}

// RegisterRoutes sets up the HTTP routes on a chi router.
func (a *APIService) RegisterRoutes(r chi.Router) {
	r.Post("/v1/chain", a.handleChainedRequest)
}

// handleChainedRequest is the handler for processing a chained agent request.
func (a *APIService) handleChainedRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SourceAgent string                 `json:"source_agent"`
		TargetAgent string                 `json:"target_agent"`
		Input       map[string]interface{} `json:"input"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := a.logic.ProcessChainedRequest(r.Context(), req.SourceAgent, req.TargetAgent, req.Input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
