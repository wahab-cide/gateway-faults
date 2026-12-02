package checker

import (
	"fmt"
	"strings"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/token"
)

// NoDupNoLoss is I1: the text a client receives never repeats or reorders a token
// position, never contains another request's tokens, and if the stream ends as a
// success it contains every position exactly once.
type NoDupNoLoss struct{}

func (NoDupNoLoss) Name() string { return "I1" }

func (NoDupNoLoss) Check(nonce string, tl []event.Event) Verdict {
	v := Verdict{Invariant: "I1", Nonce: nonce, Holds: true}
	cl := filter(tl, "client")
	start, ok := first(cl, "req_start")
	if !ok {
		v.Skipped, v.Reason = true, "no client request"
		return v
	}
	want, _ := start.Num("max_tokens")
	done, _ := first(cl, "done")
	if done.Bool("cancelled") {
		v.Skipped, v.Reason = true, "client cancelled"
		return v
	}

	var text strings.Builder
	var deltas []event.Event
	for _, e := range cl {
		if e.Kind == "delta" {
			text.WriteString(e.Str("text"))
			deltas = append(deltas, e)
		}
	}
	toks := token.Parse(text.String())

	seen := map[int]int{}
	last := -1
	var problems []string
	for _, t := range toks {
		if t.Nonce != nonce {
			problems = append(problems, fmt.Sprintf("foreign token from %s", t.Nonce))
			continue
		}
		seen[t.Index]++
		if seen[t.Index] == 2 {
			problems = append(problems, fmt.Sprintf("position %d delivered twice (attempt %d)", t.Index, t.Attempt))
		}
		if t.Index < last && seen[t.Index] == 1 {
			problems = append(problems, fmt.Sprintf("position %d after %d", t.Index, last))
		}
		last = t.Index
	}

	// A stream that ends as a success (finish reason + [DONE], no error) must be complete.
	success := done.Bool("saw_done") && done.Str("finish_reason") != "" && done.Str("err") == ""
	if success {
		var missing []int
		for i := 0; i < want; i++ {
			if seen[i] == 0 {
				missing = append(missing, i)
			}
		}
		if len(missing) > 0 {
			problems = append(problems, fmt.Sprintf("reported success but %d of %d positions missing (first %d)", len(missing), want, missing[0]))
		}
	}

	if len(problems) > 0 {
		v.Holds = false
		if len(problems) > 5 {
			problems = append(problems[:5], fmt.Sprintf("... %d more", len(problems)-5))
		}
		v.Reason = strings.Join(problems, "; ")
		v.Evidence = append(evidence(tl, "backend", "fault_fired", "req_start"), done)
	}
	return v
}

// evidence picks the given kinds from one component's events.
func evidence(tl []event.Event, component string, kinds ...string) []event.Event {
	var out []event.Event
	for _, e := range tl {
		if e.Component != component {
			continue
		}
		for _, k := range kinds {
			if e.Kind == k {
				out = append(out, e)
			}
		}
	}
	return out
}
