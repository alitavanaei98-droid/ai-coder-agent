// This file should be at: agentic-tower/puml/diagram.go
package puml

import (
	"fmt"
	"strings"
)

// Diagram represents a single PlantUML diagram.
type Diagram struct {
	builder strings.Builder
}

// NewDiagram creates a new diagram with a given title.
func NewDiagram(title string) *Diagram {
	d := &Diagram{}
	d.builder.WriteString("@startuml\n")
	if title != "" {
		d.builder.WriteString(fmt.Sprintf("title %s\n\n", title))
	}
	return d
}

// --- NEW: AddComponent Method ---
// This method adds a component to the diagram and returns the diagram
// to allow for fluent chaining (e.g., d.AddComponent(...).AddComponent(...))
func (d *Diagram) AddComponent(name, label, tech string) *Diagram {
	line := fmt.Sprintf("component [%s] as %s <<%s>>\n", label, name, tech)
	d.builder.WriteString(line)
	return d
}

// --- NEW: AddRelationship Method ---
// This method adds a relationship between two components.
func (d *Diagram) AddRelationship(from, to, label string) *Diagram {
	line := fmt.Sprintf("%s --> %s : %s\n", from, to, label)
	d.builder.WriteString(line)
	return d
}

// AddLine adds a raw line of PlantUML syntax to the diagram.
func (d *Diagram) AddLine(format string, args ...interface{}) {
	d.builder.WriteString(fmt.Sprintf(format, args...))
	d.builder.WriteString("\n")
}

// Render finalizes the diagram and returns the complete PlantUML string.
// This now returns two values to match your original generator code.
func (d *Diagram) Render() (string, error) {
	d.builder.WriteString("@enduml\n")
	return d.builder.String(), nil
}
