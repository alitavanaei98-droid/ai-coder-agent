// This file should be at: agentic-tower/registry/api.go
package registry

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// API provides the HTTP handlers for interacting with the agent registry.
type API struct {
	store *Store
}

// NewAPI creates a new API instance with a given manifest store.
func NewAPI(manifestsDir string) (*API, error) {
	// Initialize the store by loading all manifests from the specified directory.
	store, err := NewStore(manifestsDir)
	if err != nil {
		return nil, err
	}
	return &API{store: store}, nil
}

// RegisterRoutes sets up the HTTP routes for the registry API on a chi router.
func (a *API) RegisterRoutes(r chi.Router) {
	r.Get("/agents", a.handleListManifests)
	r.Get("/agents/{agentName}", a.handleGetManifest)
}

// handleListManifests is the HTTP handler for listing all registered agents.
func (a *API) handleListManifests(w http.ResponseWriter, r *http.Request) {
	manifests := a.store.ListManifests()
	respondWithJSON(w, http.StatusOK, manifests)
}

// handleGetManifest is the HTTP handler for retrieving a single agent's manifest.
func (a *API) handleGetManifest(w http.ResponseWriter, r *http.Request) {
	agentName := chi.URLParam(r, "agentName")
	manifest, ok := a.store.GetManifest(agentName)
	if !ok {
		respondWithError(w, http.StatusNotFound, "agent not found")
		return
	}
	respondWithJSON(w, http.StatusOK, manifest)
}

// respondWithJSON is a helper function to write a JSON response.
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to marshal JSON response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// respondWithError is a helper function to write a JSON error response.
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}
