// This file should be at: agentic-tower/registry/store.go
package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store holds a thread-safe collection of all available agent manifests.
// It acts as the central registry for agent discovery.
type Store struct {
	mu        sync.RWMutex
	manifests map[string]Manifest
}

// NewStore creates and initializes a new agent registry by loading all
// manifest files from the provided directory path.
func NewStore(manifestsDir string) (*Store, error) {
	s := &Store{
		manifests: make(map[string]Manifest),
	}

	files, err := os.ReadDir(manifestsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifests directory '%s': %w", manifestsDir, err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// Support both .json and .yml/.yaml manifests
		ext := filepath.Ext(file.Name())
		if ext != ".json" && ext != ".yml" && ext != ".yaml" {
			continue
		}

		manifestPath := filepath.Join(manifestsDir, file.Name())
		manifest, err := LoadManifest(manifestPath)
		if err != nil {
			// Instead of failing on a single bad manifest, we could log a warning.
			// For now, we fail fast to ensure a clean startup.
			return nil, fmt.Errorf("failed to load manifest '%s': %w", manifestPath, err)
		}

		// Use the agent's name as the key in the registry.
		if manifest.Name == "" {
			return nil, fmt.Errorf("manifest '%s' is missing a name", manifestPath)
		}
		s.manifests[manifest.Name] = *manifest
	}

	if len(s.manifests) == 0 {
		return nil, fmt.Errorf("no valid manifests found in directory '%s'", manifestsDir)
	}

	return s, nil
}

// GetManifest safely retrieves a manifest by agent name.
// It returns the manifest and a boolean indicating if it was found.
func (s *Store) GetManifest(name string) (Manifest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	manifest, ok := s.manifests[name]
	return manifest, ok
}

// ListManifests returns a slice of all loaded manifests.
func (s *Store) ListManifests() []Manifest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]Manifest, 0, len(s.manifests))
	for _, m := range s.manifests {
		list = append(list, m)
	}
	return list
}
