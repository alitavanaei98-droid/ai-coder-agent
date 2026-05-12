// This file should be created at: agentic-tower/registry/schema.go
package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Manifest defines the structure for an agent's capability description.
// It's the "business card" for an agent, loaded from a .json or .yml file.
type Manifest struct {
	Name            string    `json:"name" yaml:"name"`
	Version         string    `json:"version" yaml:"version"`
	Description     string    `json:"description" yaml:"description"`
	ProtocolVersion string    `json:"protocol_version" yaml:"protocol_version"`
	ActivityName    string    `json:"activity_name" yaml:"activity_name"`
	InputSchema     SchemaDef `json:"input_schema" yaml:"input_schema"`
	OutputSchema    SchemaDef `json:"output_schema" yaml:"output_schema"`
}

// SchemaDef defines the input or output data structure for an agent.
type SchemaDef struct {
	Type       string              `json:"type" yaml:"type"`
	Properties map[string]Property `json:"properties,omitempty" yaml:"properties,omitempty"`
}

// Property defines a single field within a schema.
type Property struct {
	Type string `json:"type" yaml:"type"`
}

// LoadManifest reads a file from the given path and parses it into a Manifest struct.
// It automatically handles both JSON and YAML file formats based on the file extension.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest file '%s': %w", path, err)
	}

	var manifest Manifest
	ext := filepath.Ext(path)

	switch ext {
	case ".json":
		if err := json.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON manifest '%s': %w", path, err)
		}
	case ".yml", ".yaml":
		if err := yaml.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("failed to unmarshal YAML manifest '%s': %w", path, err)
		}
	default:
		return nil, fmt.Errorf("unsupported manifest file extension: '%s'", ext)
	}

	return &manifest, nil
}
