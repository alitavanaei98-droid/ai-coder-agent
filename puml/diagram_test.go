package puml

import (
	"strings"
	"testing"
)

func TestDiagramRender(t *testing.T) {
	// Test Case 1: A simple component diagram
	t.Run("Simple Component Diagram", func(t *testing.T) {
		// 1. Build the diagram using our fluent API
		d := NewDiagram("My Test System")
		d.AddComponent("WebApp", "User Interface", "Vue.js").
			AddComponent("APIService", "Backend API", "Go").
			AddRelationship("WebApp", "APIService", "Sends requests to")

		// 2. Render the diagram to a string
		result, err := d.Render()
		if err != nil {
			t.Fatalf("Render() returned an unexpected error: %v", err)
		}

		// 3. Define the expected output string
		// Using Contains to avoid issues with subtle whitespace differences
		expectedParts := []string{
			"@startuml",
			"title My Test System",
			`component "User Interface\n<size:10>[Vue.js]</size>" as WebApp`,
			`component "Backend API\n<size:10>[Go]</size>" as APIService`,
			"WebApp --> APIService : Sends requests to",
			"@enduml",
		}

		// 4. Assert that the result contains all the expected parts
		for _, part := range expectedParts {
			if !strings.Contains(result, part) {
				t.Errorf("Rendered output is missing expected part: '%s'\n\nGot:\n%s", part, result)
			}
		}
	})

	// Add more test cases here for other elements, edge cases, etc.
}
