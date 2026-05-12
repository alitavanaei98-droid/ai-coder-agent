package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

type BMTEntry struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type BlueprintEntry struct {
	ID          string `yaml:"id"`
	Floor       string `yaml:"floor"`
	Description string `yaml:"description"`
}

type Manifest struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

func main() {
	bmtPath := "bmt/bmt.yaml"
	blueprintPath := "blueprint.yml"
	manifestsDir := "manifests/"

	// Load BMT
	bmtEntries, err := loadBMT(bmtPath)
	if err != nil {
		fmt.Printf("Error loading BMT: %v\n", err)
		os.Exit(1)
	}

	// Load Blueprint
	blueprintEntries, err := loadBlueprint(blueprintPath)
	if err != nil {
		fmt.Printf("Error loading blueprint: %v\n", err)
		os.Exit(1)
	}

	// Find all manifests
	manifests, err := findManifests(manifestsDir)
	if err != nil {
		fmt.Printf("Error finding manifests: %v\n", err)
		os.Exit(1)
	}

	// Audit
	audit(bmtEntries, blueprintEntries, manifests)
}

func loadBMT(path string) (map[string]BMTEntry, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []BMTEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	entryMap := make(map[string]BMTEntry)
	for _, entry := range entries {
		entryMap[entry.ID] = entry
	}
	return entryMap, nil
}

func loadBlueprint(path string) (map[string]BlueprintEntry, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []BlueprintEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	entryMap := make(map[string]BlueprintEntry)
	for _, entry := range entries {
		entryMap[entry.ID] = entry
	}
	return entryMap, nil
}

func findManifests(dir string) ([]Manifest, error) {
	var manifests []Manifest
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Name() == "manifest.yaml" {
			data, err := ioutil.ReadFile(path)
			if err != nil {
				return err
			}
			var manifest Manifest
			if err := yaml.Unmarshal(data, &manifest); err != nil {
				return err
			}
			manifests = append(manifests, manifest)
		}
		return nil
	})
	return manifests, err
}

func audit(bmt map[string]BMTEntry, blueprint map[string]BlueprintEntry, manifests []Manifest) {
	fmt.Println("Starting BMT Audit...")
	errorCount := 0

	manifestIDs := make(map[string]bool)

	for _, manifest := range manifests {
		manifestIDs[manifest.ID] = true
		// Check if manifest ID exists in BMT
		if _, ok := bmt[manifest.ID]; !ok {
			fmt.Printf("ERROR: Agent '%s' from manifest is MISSING in bmt.yaml\n", manifest.ID)
			errorCount++
		}
		// Check if manifest ID exists in Blueprint
		if _, ok := blueprint[manifest.ID]; !ok {
			fmt.Printf("ERROR: Agent '%s' from manifest is MISSING in blueprint.yml\n", manifest.ID)
			errorCount++
		}
	}

	for id := range bmt {
		if _, ok := manifestIDs[id]; !ok {
			fmt.Printf("ERROR: Agent '%s' from bmt.yaml has NO corresponding manifest file.\n", id)
			errorCount++
		}
	}

	for id := range blueprint {
		if _, ok := manifestIDs[id]; !ok {
			fmt.Printf("ERROR: Agent '%s' from blueprint.yml has NO corresponding manifest file.\n", id)
			errorCount++
		}
	}

	if errorCount == 0 {
		fmt.Println("Audit complete. All checks passed!")
	} else {
		fmt.Printf("\nAudit complete. Found %d errors.\n", errorCount)
	}
}
