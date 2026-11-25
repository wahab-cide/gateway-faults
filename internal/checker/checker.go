// Package checker evaluates the six invariants over a run's merged event timelines.
package checker

import "github.com/wahab-cide/gateway-faults/internal/event"

// Verdict is the result of one invariant for one request.
type Verdict struct {
	Invariant string        `json:"invariant"` // I1..I6
	Nonce     string        `json:"nonce"`
	Holds     bool          `json:"holds"`
	Evidence  []event.Event `json:"evidence,omitempty"`
}

// Invariant checks one property over one request's timeline (events sorted by TS).
type Invariant interface {
	Name() string
	Check(nonce string, timeline []event.Event) Verdict
}
