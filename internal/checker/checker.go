// Package checker evaluates the four invariants over a run's merged event timelines.
package checker

import (
	"sort"

	"github.com/wahab-cide/gateway-faults/internal/event"
)

// Verdict is the result of one invariant for one request.
type Verdict struct {
	Invariant string        `json:"invariant"` // I1..I4
	Nonce     string        `json:"nonce"`
	Holds     bool          `json:"holds"`
	Skipped   bool          `json:"skipped,omitempty"` // invariant does not apply to this request
	Reason    string        `json:"reason,omitempty"`
	Evidence  []event.Event `json:"evidence,omitempty"`
}

// Invariant checks one property over one request's timeline (events sorted by TS).
type Invariant interface {
	Name() string
	Check(nonce string, timeline []event.Event) Verdict
}

// CheckAll runs every invariant over every request.
func CheckAll(invs []Invariant, byNonce map[string][]event.Event) []Verdict {
	nonces := make([]string, 0, len(byNonce))
	for n := range byNonce {
		nonces = append(nonces, n)
	}
	sort.Strings(nonces)
	var out []Verdict
	for _, n := range nonces {
		for _, inv := range invs {
			out = append(out, inv.Check(n, byNonce[n]))
		}
	}
	return out
}

// Summary counts verdicts per invariant.
type Summary struct {
	Checked    int `json:"checked"`
	Violations int `json:"violations"`
	Skipped    int `json:"skipped"`
}

// Summarize tallies verdicts by invariant name.
func Summarize(vs []Verdict) map[string]Summary {
	m := map[string]Summary{}
	for _, v := range vs {
		s := m[v.Invariant]
		switch {
		case v.Skipped:
			s.Skipped++
		case v.Holds:
			s.Checked++
		default:
			s.Checked++
			s.Violations++
		}
		m[v.Invariant] = s
	}
	return m
}

func filter(tl []event.Event, component string) []event.Event {
	var out []event.Event
	for _, e := range tl {
		if e.Component == component {
			out = append(out, e)
		}
	}
	return out
}

func first(tl []event.Event, kind string) (event.Event, bool) {
	for _, e := range tl {
		if e.Kind == kind {
			return e, true
		}
	}
	return event.Event{}, false
}
