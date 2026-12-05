// Scenarios: which faults to arm and how to drive load.
package harness

import (
	"encoding/json"
	"os"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/mock"
)

// Scenario is one experiment.
type Scenario struct {
	Name        string      `json:"name"`
	Faults      []mock.Rule `json:"faults"`
	Requests    int         `json:"requests"`
	Concurrency int         `json:"concurrency"`
	MaxTokens   int         `json:"max_tokens"`
	CancelAfter int         `json:"cancel_after,omitempty"` // client cancels after this many deltas
	SDKRequests int         `json:"sdk_requests,omitempty"` // requests sent through the OpenAI Python SDK for I4 (default: requests)
	TimeoutMS   int         `json:"timeout_ms,omitempty"`
	DrainMS     int         `json:"drain_ms,omitempty"` // wait after load before collecting logs
}

// LoadScenario reads a scenario from a JSON file.
func LoadScenario(path string) (Scenario, error) {
	var s Scenario
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

// Timeout returns the per-request deadline.
func (s Scenario) Timeout() time.Duration {
	if s.TimeoutMS > 0 {
		return time.Duration(s.TimeoutMS) * time.Millisecond
	}
	return 30 * time.Second
}

// Drain returns how long to wait for in-flight work to settle.
func (s Scenario) Drain() time.Duration {
	if s.DrainMS > 0 {
		return time.Duration(s.DrainMS) * time.Millisecond
	}
	return 500 * time.Millisecond
}

// BuiltinScenarios returns the scenarios used by the self-test.
func BuiltinScenarios() []Scenario {
	any := mock.Match{}
	first := mock.Match{Attempt: 1}
	return []Scenario{
		{Name: "baseline", Requests: 8, Concurrency: 4, MaxTokens: 20},
		{Name: "close-mid-stream", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []mock.Rule{{Match: first, Trigger: mock.Trigger{AfterTokens: 7}, Action: mock.CloseConn, Repeat: true}}},
		{Name: "reset-mid-stream", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []mock.Rule{{Match: first, Trigger: mock.Trigger{AfterTokens: 3}, Action: mock.ResetConn, Repeat: true}}},
		{Name: "502-before-first-byte", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []mock.Rule{{Match: first, Action: mock.Status502, Repeat: true}}},
		{Name: "error-frame-mid-stream", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []mock.Rule{{Match: first, Trigger: mock.Trigger{AfterTokens: 5}, Action: mock.Status502, Repeat: true}}},
		{Name: "client-cancel", Requests: 8, Concurrency: 4, MaxTokens: 200, CancelAfter: 5, DrainMS: 1500},
		{Name: "malformed-chunk", Requests: 4, Concurrency: 4, MaxTokens: 20,
			Faults: []mock.Rule{{Match: any, Trigger: mock.Trigger{AfterTokens: 4}, Action: mock.MalformedChunk, Repeat: true}}},
	}
}
