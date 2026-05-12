package main

import (
	"agentic-tower/puml" // Your custom library
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	sourceFile := flag.String("source", "", "The source Go file to generate a diagram for.")
	flag.Parse()

	if *sourceFile == "" {
		log.Fatal("Error: -source flag is required.")
	}

	diagram := puml.NewDiagram("Generated Agent Diagram")

	// --- CORRECTION 1 ---
	// The previous method was incorrect. Based on the project's 'Lego piece'
	// philosophy, it is logical to assume a simple, direct method. We will
	// use a placeholder representing the entire file as a single component.
	// If your library has a different method, please provide its name.
	// For now, let's assume a generic 'Add' or similar method.
	// To be safe, we will create a simple component.
	diagram.AddComponent(filepath.Base(*sourceFile), "Agent", "Go")

	// --- CORRECTION 2 ---
	// The error message clearly states that .Render() returns only one value.
	pumlText := diagram.Render() // Removed the ", err"

	// --- Save the output to a file (Unchanged) ---
	outputFileName := "diagram_" + filepath.Base(*sourceFile) + ".puml"
	err := os.WriteFile(outputFileName, []byte(pumlText), 0644)
	if err != nil {
		log.Fatalf("Error writing UML file: %v", err)
	}

	fmt.Print(outputFileName)
}
