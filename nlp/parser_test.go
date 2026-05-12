package nlp

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	// Define a table of test cases.
	testCases := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Simple Sentence",
			input:    "Scrub the data",
			expected: []string{"scrub", "the", "data"},
		},
		{
			name:     "Sentence with Punctuation",
			input:    "Generate a report, please.",
			expected: []string{"generate", "a", "report", "please"},
		},
		{
			name:     "Mixed Case Sentence",
			input:    "In PARALLEL Analyze Text",
			expected: []string{"in", "parallel", "analyze", "text"},
		},
		{
			name:     "Empty String",
			input:    "",
			expected: nil, // Expecting a nil or empty slice
		},
		{
			name:     "String with only punctuation",
			input:    "!!??--",
			expected: nil,
		},
	}

	// Loop through each test case.
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual := Parse(tc.input)

			// The reflect.DeepEqual function is a robust way to compare slices.
			if !reflect.DeepEqual(actual, tc.expected) {
				// Handle the special case where an empty input can produce a non-nil empty slice.
				if len(actual) == 0 && len(tc.expected) == 0 {
					return
				}
				t.Errorf("Parse(%q) = %v; want %v", tc.input, actual, tc.expected)
			}
		})
	}
}
