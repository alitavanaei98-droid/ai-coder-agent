// This file should be at: agentic-tower/diagrammer/generator.go
package diagrammer

import (
	"fmt"

	"agentic-tower/bmt"
	"agentic-tower/puml"
)

// GenerateDiagram creates a PlantUML diagram string from a blueprint.
func GenerateDiagram(bp *bmt.Blueprint, diagramType string) (string, error) {
	var diagram string
	switch diagramType {
	case "component":
		diagram = generateComponentDiagram(bp)
	case "sequence":
		diagram = generateSequenceDiagram(bp)
	case "activity":
		diagram = generateActivityDiagram(bp)
	case "usecase":
		diagram = generateUseCaseDiagram(bp)
	case "state":
		diagram = generateStateDiagram(bp)
	case "class":
		diagram = generateClassDiagram(bp)
	case "deployment":
		diagram = generateDeploymentDiagram(bp)
	case "timing":
		diagram = generateTimingDiagram(bp)
	case "mindmap":
		diagram = generateMindMap(bp)
	default:
		return "", fmt.Errorf("unknown diagram type: %s", diagramType)
	}
	return diagram, nil
}

// All generator functions now use the clean puml.Diagram API.
func generateComponentDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Component Diagram: " + bp.Name)
	d.AddLine("actor User")
	d.AddLine("rectangle \"%s\" as Workflow", bp.Name)
	d.AddLine("User --> Workflow : Triggers")

	for _, step := range bp.Workflow.Steps {
		d.AddLine("rectangle \"%s\" as %s", step.Agent, step.Agent)
		d.AddLine("Workflow --> %s : Delegates to", step.Agent)
	}
	return d.Render()
}

func generateSequenceDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Sequence Diagram: " + bp.Name)
	d.AddLine("actor User")
	d.AddLine("participant Workflow as \"%s\"", bp.Name)

	d.AddLine("User -> Workflow: Start")
	d.AddLine("activate Workflow")

	for _, step := range bp.Workflow.Steps {
		d.AddLine("participant %s as \"%s\"", step.Agent, step.Agent)
		d.AddLine("Workflow -> %s: Execute", step.Agent)
		d.AddLine("activate %s", step.Agent)
		d.AddLine("%s --> Workflow: Result", step.Agent)
		d.AddLine("deactivate %s", step.Agent)
	}

	d.AddLine("Workflow --> User: Final Result")
	d.AddLine("deactivate Workflow")
	return d.Render()
}

// Other diagram generators follow the same corrected pattern...
func generateActivityDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Activity Diagram: " + bp.Name)
	d.AddLine("start")
	for _, step := range bp.Workflow.Steps {
		d.AddLine(":%s;", step.Name)
	}
	d.AddLine("stop")
	return d.Render()
}

func generateUseCaseDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Use Case Diagram: " + bp.Name)
	d.AddLine("left to right direction")
	d.AddLine("actor User")
	d.AddLine("rectangle \"%s\" {", bp.Name)
	for _, step := range bp.Workflow.Steps {
		d.AddLine("  usecase (%s) as UC_%s", step.Name, step.Name)
	}
	d.AddLine("}")
	d.AddLine("User -- (UC_%s)", bp.Workflow.Steps[0].Name)
	return d.Render()
}

func generateStateDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("State Diagram: " + bp.Name)
	d.AddLine("[*] --> Idle")
	prevState := "Idle"
	for _, step := range bp.Workflow.Steps {
		d.AddLine("%s --> %s : do/%s", prevState, step.Name, step.Agent)
		prevState = step.Name
	}
	d.AddLine("%s --> [*]", prevState)
	return d.Render()
}

func generateClassDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Class Diagram: " + bp.Name)
	d.AddLine("class %s {", bp.Name)
	for _, input := range bp.Workflow.Input {
		d.AddLine("  +%s: %s", input.Name, input.Type)
	}
	d.AddLine("}")
	for _, step := range bp.Workflow.Steps {
		d.AddLine("class %s {}", step.Agent)
		d.AddLine("%s ..> %s : uses", bp.Name, step.Agent)
	}
	return d.Render()
}

func generateDeploymentDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Deployment Diagram: " + bp.Name)
	d.AddLine("node \"Temporal Cluster\" {")
	d.AddLine("  artifact \"Workflow: %s\" as WF", bp.Name)
	d.AddLine("}")
	d.AddLine("node \"Agent Workers\" {")
	for _, step := range bp.Workflow.Steps {
		d.AddLine("  artifact \"Agent: %s\" as %s", step.Agent, step.Agent)
	}
	d.AddLine("}")
	return d.Render()
}

func generateTimingDiagram(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Timing Diagram: " + bp.Name)
	d.AddLine("robust \"User\" as U")
	d.AddLine("robust \"Workflow\" as W")
	d.AddLine("@U")
	d.AddLine("U is Idle")
	d.AddLine("@W")
	d.AddLine("W is Idle")
	d.AddLine("@U")
	d.AddLine("U -> W : Start")
	d.AddLine("W is Processing")
	d.AddLine("W -> U : Done")
	d.AddLine("U is Idle")
	return d.Render()
}

func generateMindMap(bp *bmt.Blueprint) string {
	d := puml.NewDiagram("Mind Map: " + bp.Name)
	d.AddLine("<style>")
	d.AddLine("mindmapDiagram {")
	d.AddLine("  node {")
	d.AddLine("    BackgroundColor lightblue")
	d.AddLine("  }")
	d.AddLine("}")
	d.AddLine("</style>")
	d.AddLine("* %s", bp.Name)
	for _, step := range bp.Workflow.Steps {
		d.AddLine("** %s (Agent: %s)", step.Name, step.Agent)
	}
	return d.Render()
}
