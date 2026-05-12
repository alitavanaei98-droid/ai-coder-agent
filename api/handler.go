package api

import (
	"encoding/json"
	"log/slog" // Import the structured logging package
	"net/http"

	"agentic-tower/orchestrator"
	"github.com/go-chi/chi/v5"
)

// Handler holds the dependencies for the API endpoints.
type Handler struct {
	OrchestratorEngine *orchestrator.Engine
	logger             *slog.Logger
}

// NewHandler creates a new API handler.
// It now correctly accepts a logger as a dependency.
func NewHandler(engine *orchestrator.Engine, logger *slog.Logger) *Handler {
	return &Handler{
		OrchestratorEngine: engine,
		logger:             logger,
	}
}

// RegisterRoutes sets up the API routes on a chi router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/v1/projects", h.handleCreateProject)
}

// handleCreateProject is the HTTP handler for receiving a user command.
func (h *Handler) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Command string `json:"command"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode request body", "error", err)
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.Command == "" {
		http.Error(w, "Field 'command' cannot be empty", http.StatusBadRequest)
		return
	}

	h.logger.Info("Received new project genesis command", "command", req.Command)

	jobReq := orchestrator.JobRequest{
		WorkflowName: "OrchestrateBlueprintWorkflow",
		Input:        req.Command,
	}

	workflowID, runID, err := h.OrchestratorEngine.StartJob(r.Context(), jobReq)
	if err != nil {
		h.logger.Error("Failed to start project genesis workflow", "error", err)
		http.Error(w, "Failed to start project genesis workflow: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"message":     "Project Genesis workflow started successfully.",
		"workflow_id": workflowID,
		"run_id":      runID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(response)
}
