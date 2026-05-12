package main

import (
	"agentic-tower/nlp"
	"agentic-tower/registry"
	"fmt"
	"log"
)

func main() {
	// 1. Define the natural language input.
	inputSentence := "Scrub the data, then in parallel analyze the text and images, then generate a report."
	fmt.Printf("--- Input Sentence ---\n%s\n\n", inputSentence)

	// 2. Create an instance of our Agent Registry API.
	// The matcher needs this to find the correct agents.
	agentRegistry := registry.NewRegistryAPI()

	// 3. Run the full NLP-to-Blueprint pipeline.
	// Step 1: Parse the input into tokens.
	tokens := nlp.Parse(inputSentence)

	// Step 2: Extract intents, entities, and structure.
	extractionResult := nlp.Extract(tokens)

	// Step 3: Match the extracted info to agents in the registry.
	matchedPlan, err := nlp.Match(extractionResult, agentRegistry)
	if err != nil {
		log.Fatalf("Agent Matching failed: %v", err)
	}

	// Step 4: Build the final blueprint.yml text.
	finalBlueprint, err := nlp.Build(matchedPlan)
	if err != nil {
		log.Fatalf("Blueprint Building failed: %v", err)
	}

	// 4. Print the final result.
	fmt.Printf("--- Generated blueprint.yml ---\n%s\n", finalBlueprint)
}
