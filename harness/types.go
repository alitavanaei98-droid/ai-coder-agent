package harness

import (
	"encoding/json"
	"net/http"
)

// Scenario defines a set of mock responses (imposters) for the harness.
type Scenario struct {
	Imposters []Imposter `yaml:"imposters"`
}

// Imposter defines a single request-to-response mapping.
type Imposter struct {
	Name     string         `yaml:"name"`
	Request  RequestMatcher `yaml:"request"`
	Response MockResponse   `yaml:"response"`
}

// RequestMatcher defines the criteria for matching an incoming HTTP request.
type RequestMatcher struct {
	Path        string            `yaml:"path"` // Supports regex
	Method      string            `yaml:"method"`
	QueryParams map[string]string `yaml:"query_params"` // Subset match
	Headers     http.Header       `yaml:"headers"`      // Subset match
	BodyJSON    json.RawMessage   `yaml:"body_json"`    // Deep JSON equality match
}

// MockResponse defines the HTTP response to be sent when a request matches.
type MockResponse struct {
	Status       int         `yaml:"status"`
	Body         string      `yaml:"body"`
	BodyFromFile string      `yaml:"body_from_file"`
	Headers      http.Header `yaml:"headers"`
	Delay        string      `yaml:"delay"` // e.g., "100ms", "1s"
}
