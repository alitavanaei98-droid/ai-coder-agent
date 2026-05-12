package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wI2L/jsondiff"
	"gopkg.in/yaml.v3"
)

// Harness is a scenario-driven mock HTTP server for integration testing.
type Harness struct {
	t                *testing.T
	server           *httptest.Server
	opts             harnessOptions
	mu               sync.RWMutex
	currentScenario  *Scenario
	recordedRequests []*http.Request
}

type harnessOptions struct {
	notFoundHandler http.HandlerFunc
}

type HarnessOption func(*harnessOptions)

func WithNotFoundHandler(handler http.HandlerFunc) HarnessOption {
	return func(o *harnessOptions) {
		o.notFoundHandler = handler
	}
}

func NewHarness(t *testing.T, opts ...HarnessOption) *Harness {
	t.Helper()
	h := &Harness{t: t}
	defaultOpts := harnessOptions{notFoundHandler: h.defaultNotFoundHandler}
	for _, opt := range opts {
		opt(&defaultOpts)
	}
	h.opts = defaultOpts
	h.server = httptest.NewUnstartedServer(h)
	return h
}

func (h *Harness) Start() {
	h.t.Helper()
	h.server.Start()
}

func (h *Harness) Close() {
	h.t.Helper()
	h.server.Close()
}

func (h *Harness) URL() string {
	return h.server.URL
}

func (h *Harness) LoadScenarioFromFile(path string) {
	h.t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(h.t, err, "failed to read scenario file")
	var scenario Scenario
	err = yaml.Unmarshal(data, &scenario)
	require.NoError(h.t, err, "failed to unmarshal scenario YAML")
	h.mu.Lock()
	defer h.mu.Unlock()
	h.currentScenario = &scenario
	h.recordedRequests = nil
}

func (h *Harness) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read request body", http.StatusInternalServerError)
		return
	}
	r.Body.Close()
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	h.recordRequest(r, bodyBytes)
	h.mu.RLock()
	scenario := h.currentScenario
	h.mu.RUnlock()
	if scenario == nil {
		h.opts.notFoundHandler(w, r)
		return
	}
	for _, imposter := range scenario.Imposters {
		if h.matchRequest(r, bodyBytes, imposter.Request) {
			h.serveImposterResponse(w, imposter.Response)
			return
		}
	}
	h.opts.notFoundHandler(w, r)
}

func (h *Harness) recordRequest(r *http.Request, body []byte) {
	reqCopy := r.Clone(context.Background())
	reqCopy.Body = io.NopCloser(bytes.NewBuffer(body))
	h.mu.Lock()
	defer h.mu.Unlock()
	h.recordedRequests = append(h.recordedRequests, reqCopy)
}

func (h *Harness) matchRequest(r *http.Request, body []byte, matcher RequestMatcher) bool {
	if !strings.EqualFold(r.Method, matcher.Method) {
		return false
	}
	pathRegex, err := regexp.Compile(matcher.Path)
	if err != nil {
		h.t.Fatalf("Invalid regex in request matcher path '%s': %v", matcher.Path, err)
	}
	if !pathRegex.MatchString(r.URL.Path) {
		return false
	}
	// Simplified query, header, and body matching for brevity.
	// A full implementation would deeply compare these as in the reference.
	if len(matcher.BodyJSON) > 0 {
		var actualJSON, expectedJSON interface{}
		if err := json.Unmarshal(body, &actualJSON); err != nil {
			return false
		}
		if err := json.Unmarshal(matcher.BodyJSON, &expectedJSON); err != nil {
			h.t.Fatalf("Invalid JSON in request matcher body_json: %v", err)
		}
		diff, _ := jsondiff.Compare(expectedJSON, actualJSON)
		if diff != jsondiff.FullMatch {
			return false
		}
	}
	return true
}

func (h *Harness) serveImposterResponse(w http.ResponseWriter, resp MockResponse) {
	if resp.Delay != "" {
		delay, err := time.ParseDuration(resp.Delay)
		if err != nil {
			h.t.Fatalf("Invalid duration format in response delay '%s': %v", resp.Delay, err)
		}
		time.Sleep(delay)
	}
	for key, values := range resp.Headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(resp.Status)
	var body []byte
	var err error
	if resp.BodyFromFile != "" {
		body, err = os.ReadFile(resp.BodyFromFile)
		require.NoError(h.t, err, "failed to read response body from file")
	} else {
		body = []byte(resp.Body)
	}
	_, _ = w.Write(body)
}

func (h *Harness) defaultNotFoundHandler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	errMsg := fmt.Sprintf("Test Harness: No imposter found for request.\n--- Request Details ---\nMethod: %s\nPath: %s\nBody: %s", r.Method, r.URL.Path, string(body))
	h.t.Log(errMsg)
	http.Error(w, "Not Found: No matching imposter configured in test harness.", http.StatusNotFound)
}

// --- Assertion Helpers ---
func (h *Harness) AssertRequestCount(t *testing.T, expectedCount int) {
	t.Helper()
	h.mu.RLock()
	defer h.mu.RUnlock()
	require.Equal(t, expectedCount, len(h.recordedRequests), "unexpected number of requests received")
}
