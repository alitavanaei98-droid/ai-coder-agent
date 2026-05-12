package main

import (
	"agentic-tower/metacoder"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	log.Println("--- Starting MetaCoder Integration Test Harness ---")

	// --- 1. Define the MetaBlueprint ---
	// The targetFile will be prepended later.
	metaBlueprintYAML := `
targetFunction: "GenerateWorkflowFromBlueprint"
actions:
  - type: ADD_LOGGING
    level: "Info"
    message: "MetaCoder: Starting blueprint enrichment"
    position: "start_of_function"
  - type: ADD_LOGGING
    level: "Info"
    message: "MetaCoder: Finished blueprint enrichment"
    position: "end_of_function"
`
	log.Println("Step 1: MetaBlueprint defined.")

	// --- 2. Prepare a temporary file for modification ---
	sourceFile := "ai_coder/generator.go"
	tempFile := "ai_coder/generator.go.temp_for_test"

	err := copyFile(sourceFile, tempFile)
	if err != nil {
		log.Fatalf("Failed to create temporary file for test: %v", err)
	}
	defer os.Remove(tempFile)
	log.Printf("Step 2: Created temporary copy of target file at %s\n", tempFile)

	// Prepend the targetFile to the blueprint string to create the final valid YAML.
	modifiedBlueprintYAML := fmt.Sprintf("targetFile: %s\n%s", tempFile, metaBlueprintYAML)

	// --- 3. Execute the Change Planner ---
	planner := metacoder.NewChangePlanner()
	err = planner.Execute([]byte(modifiedBlueprintYAML))
	if err != nil {
		log.Fatalf("ChangePlanner execution failed: %v", err)
	}
	log.Println("Step 3: ChangePlanner executed successfully. Modified code saved.")

	// --- 4. Execute the Test Runner ---
	log.Println("Step 4: Running project test suite to verify changes...")
	// The test harness is run from the project root, so the test directory is "."
	tester := metacoder.NewTestRunner(".")
	testOutput, err := tester.Run()
	if err != nil {
		log.Fatalf("TestRunner failed: %v", err)
	}
	log.Println("Step 4: Test suite passed successfully!")
	fmt.Println("--- Test Output ---")
	fmt.Println(testOutput)

	log.Println("--- MetaCoder Integration Test Harness Finished Successfully ---")
}

// copyFile is a helper function to create a temporary copy of a file.
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
