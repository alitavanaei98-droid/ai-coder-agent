package metacoder

import (
	"bytes"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModifier_AddLogging(t *testing.T) {
	// Define test cases in a table-driven manner. This is a Go best practice.
	testCases := []struct {
		name              string
		inputFile         string
		goldenFile        string
		expectedFunctions []string
	}{
		{
			name:              "Add logging to a simple function",
			inputFile:         "simple_function.input.go",
			goldenFile:        "simple_function.golden.go",
			expectedFunctions: []string{"MyFunction"},
		},
		{
			name:              "Add logging to multiple functions in a file",
			inputFile:         "multiple_functions.input.go",
			goldenFile:        "multiple_functions.golden.go",
			expectedFunctions: []string{"FunctionOne", "FunctionTwo"},
		},
	}

	for _, tc := range testCases {
		// Capture the range variable to make the test safe for parallel execution.
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel() // Mark this test as safe to run in parallel.

			// --- Setup ---
			// Read the input source code for the test case.
			inputPath := filepath.Join("testdata", tc.inputFile)

			// Create a new Modifier instance.
			modifier := NewModifier()

			// --- Execution ---
			// Run the core logic of the MetaCoder's modifier.
			modifiedSource, err := modifier.AddLogging(inputPath, tc.expectedFunctions)
			require.NoError(t, err)

			// --- Assertion ---
			// Read the "golden file" which contains the expected correct output.
			goldenPath := filepath.join("testdata", tc.goldenFile)
			expectedSource, err := os.ReadFile(goldenPath)
			require.NoError(t, err)

			// Format both the actual and expected code to ensure the comparison
			// is not affected by whitespace or formatting differences.
			formattedActual, err := format.Source(modifiedSource)
			require.NoError(t, err, "failed to format actual modified source")

			formattedExpected, err := format.Source(expectedSource)
			require.NoError(t, err, "failed to format expected golden source")

			// The core assertion: does the modified code match our target?
			require.Equal(t, string(formattedExpected), string(formattedActual))
		})
	}
}

// Example of how to test an HTTP handler for the modifier if it were exposed via API.
func TestModifier_HTTPHandler(t *testing.T) {
	// For this test, we'll imagine an HTTP handler that wraps our modifier.
	// This demonstrates how you would test the API layer of an agent.

	// --- Setup ---
	modifier := NewModifier()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A simple handler that expects a file path and function names.
		// In a real app, this would be more robust (e.g., parsing JSON).
		filePath := r.URL.Query().Get("file")
		functions := r.URL.Query()["func"]

		modified, err := modifier.AddLogging(filePath, functions)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write(modified)
	})

	// Create an in-process server for our handler.
	server := httptest.NewServer(handler)
	defer server.Close()

	// --- Execution & Assertion ---
	inputPath := filepath.Join("testdata", "simple_function.input.go")
	reqURL := fmt.Sprintf("%s/modify?file=%s&func=MyFunction", server.URL, inputPath)
	resp, err := http.Get(reqURL)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Read the response body.
	actualBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	// Compare against the golden file.
	expectedSource, err := os.ReadFile(filepath.Join("testdata", "simple_function.golden.go"))
	require.NoError(t, err)

	formattedActual, err := format.Source(actualBody)
	require.NoError(t, err)
	formattedExpected, err := format.Source(expectedSource)
	require.NoError(t, err)

	require.Equal(t, string(formattedExpected), string(formattedActual))
}

// ========================================================================
// 2. Test Data Files
// ========================================================================
// These files should be created inside a `testdata` directory
// within the `agentic-tower/metacoder/` directory.

// FOLDER STRUCTURE:
// agentic-tower/
// └── metacoder/
//     ├── modifier.go
//     ├── modifier_test.go (This file)
//     └── testdata/
//         ├── simple_function.input.go
//         ├── simple_function.golden.go
//         ├── multiple_functions.input.go
//         └── multiple_functions.golden.go

// FILE: agentic-tower/metacoder/testdata/simple_function.input.go
/*
package main

import "fmt"

func MyFunction(x int) int {
	y := x * 2
	return y
}
*/

// FILE: agentic-tower/metacoder/testdata/simple_function.golden.go
/*
package main

import (
	"fmt"
	"log"
)

func MyFunction(x int) int {
	log.Println("Entering MyFunction")
	defer log.Println("Exiting MyFunction")
	y := x * 2
	return y
}
*/

// FILE: agentic-tower/metacoder/testdata/multiple_functions.input.go
/*
package main

func FunctionOne() {
	// Do something
}

func FunctionTwo(s string) string {
	return "Hello, " + s
}
*/

// FILE: agentic-tower/metacoder/testdata/multiple_functions.golden.go
/*
package main

import "log"

func FunctionOne() {
	log.Println("Entering FunctionOne")
	defer log.Println("Exiting FunctionOne")
	// Do something
}

func FunctionTwo(s string) string {
	log.Println("Entering FunctionTwo")
	defer log.Println("Exiting FunctionTwo")
	return "Hello, " + s
}
*/
