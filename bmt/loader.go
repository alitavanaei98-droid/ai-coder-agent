// This file should be at: agentic-tower/bmt/loader.go
package bmt

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"agentic-tower/registry"
	"gopkg.in/yaml.v3"
)

// LoadBlueprint reads and parses a blueprint YAML file from the given path.
func LoadBlueprint(path string) (*Blueprint, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read blueprint file: %w", err)
	}

	var bp Blueprint
	if err := yaml.Unmarshal(data, &bp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal blueprint YAML: %w", err)
	}
	return &bp, nil
}

// LoadRegistryFromFile provides a convenient way to create a registry.Store
// from a single manifest file. This is useful for testing or simple scenarios.
// It works by creating a temporary directory and using the official registry.NewStore.
func LoadRegistryFromFile(manifestPath string) (*registry.Store, error) {
	// Create a temporary directory to hold the single manifest.
	tempDir, err := os.MkdirTemp("", "agentic-tower-registry-")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir for registry: %w", err)
	}
	// Ensure the temporary directory is cleaned up afterward.
	defer os.RemoveAll(tempDir)

	// Open the original manifest file.
	srcFile, err := os.Open(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open source manifest file '%s': %w", manifestPath, err)
	}
	defer srcFile.Close()

	// Create a destination file inside the temporary directory.
	dstPath := filepath.Join(tempDir, filepath.Base(manifestPath))
	dstFile, err := os.Create(dstPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create destination manifest file in temp dir: %w", err)
	}
	defer dstFile.Close()

	// Copy the contents of the original manifest to the new file.
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return nil, fmt.Errorf("failed to copy manifest to temp dir: %w", err)
	}

	// Now, use the official registry.NewStore with the temporary directory.
	store, err := registry.NewStore(tempDir)
	if err != nil {
		return nil, fmt.Errorf("failed to load registry from temp dir: %w", err)
	}

	return store, nil
}
