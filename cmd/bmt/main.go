package main

import (
	"agentic-tower-client/bmt" // Assumes the BMT code is in a 'bmt' package
	"fmt"
	"log"
)

func main() {
	fmt.Println("--- Loading Blueprint Mapping Table (BMT) ---")

	// Load the registry from our YAML file.
	registry, err := bmt.LoadRegistryFromFile("bmt.yaml")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Successfully loaded %d nodes into the registry.\n\n", len(registry.GetAllNodes()))

	// --- AI Coder Use Case: Query for a specific node ---
	nodeIDToFind := "NEWS_BIAS-F2-B1"
	fmt.Printf("--- Querying for NodeID: %s ---\n", nodeIDToFind)

	node, found := registry.GetNodeByID(nodeIDToFind)
	if !found {
		fmt.Printf("Node with ID '%s' not found.\n", nodeIDToFind)
	} else {
		fmt.Println("Node Found!")
		fmt.Printf("  Display Name: %s\n", node.DisplayName)
		fmt.Printf("  Description:  %s\n", node.Description)
		fmt.Printf("  DCM Dossier:  %s\n", node.DCMDossierURL)
		fmt.Printf("  Code Repo:    %s\n", node.ImplementationRepoURL)
		fmt.Printf("  Status:       %s\n", node.Status)
	}

	// --- Team Dashboard Use Case: Find all nodes currently in implementation ---
	fmt.Println("\n--- Querying for all nodes in IMPLEMENTATION status ---")
	implementationNodes := registry.FindNodesByStatus(bmt.StatusImplementation)
	for _, n := range implementationNodes {
		fmt.Printf("- %s (%s)\n", n.DisplayName, n.NodeID)
	}
}
