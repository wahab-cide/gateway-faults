// Package scenario defines one fault-injection experiment: which faults to arm and how to drive load.
package scenario

import (
	"encoding/json"
	"os"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/fault"
)

// Scenario is one experiment.
type Scenario struct {
	Name        string       `json:"name"`
	Faults      []fault.Rule `json:"faults"`
	Requests    int          `json:"requests"`
	Concurrency int          `json:"concurrency"`
	MaxTokens   int          `json:"max_tokens"`
	CancelAfter int          `json:"cancel_after,omitempty"` // client cancels after this many deltas
	TimeoutMS   int          `json:"timeout_ms,omitempty"`
	DrainMS     int          `json:"drain_ms,omitempty"` // wait after load before collecting logs
}

// Load reads a scenario from a JSON file.
func Load(path string) (Scenario, error) {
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

// Builtin returns the scenarios used by the self-test.
func Builtin() []Scenario {
	any := fault.Match{}
	first := fault.Match{Attempt: 1}
	return []Scenario{
		{Name: "baseline", Requests: 8, Concurrency: 4, MaxTokens: 20},
		{Name: "close-mid-stream", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []fault.Rule{{Match: first, Trigger: fault.Trigger{AfterTokens: 7}, Action: fault.CloseConn, Repeat: true}}},
		{Name: "reset-mid-stream", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []fault.Rule{{Match: first, Trigger: fault.Trigger{AfterTokens: 3}, Action: fault.ResetConn, Repeat: true}}},
		{Name: "502-before-first-byte", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []fault.Rule{{Match: first, Action: fault.Status502, Repeat: true}}},
		{Name: "error-frame-mid-stream", Requests: 8, Concurrency: 4, MaxTokens: 20,
			Faults: []fault.Rule{{Match: first, Trigger: fault.Trigger{AfterTokens: 5}, Action: fault.Status502, Repeat: true}}},
		{Name: "client-cancel", Requests: 8, Concurrency: 4, MaxTokens: 200, CancelAfter: 5, DrainMS: 1500},
		{Name: "malformed-chunk", Requests: 4, Concurrency: 4, MaxTokens: 20,
			Faults: []fault.Rule{{Match: any, Trigger: fault.Trigger{AfterTokens: 4}, Action: fault.MalformedChunk, Repeat: true}}},
	}
}
