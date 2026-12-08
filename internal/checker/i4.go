package checker

import (
	"fmt"
	"strings"

	"github.com/wahab-cide/gateway-faults/internal/event"
)

// ErrorsUsable is I4, spec sections 4.1-4.3: when a request fails, a real client (the official OpenAI Python
// SDK) must be able to tell. Specifically:
//   - the SDK never reports success for a stream that is missing output;
//   - a failure surfaces as an OpenAI error type, not a parsing crash;
//   - a transient backend failure is not turned into a non-retryable 4xx status.
type ErrorsUsable struct{}

func (ErrorsUsable) Name() string { return "I4" }

func (ErrorsUsable) Check(nonce string, tl []event.Event) Verdict {
	v := Verdict{Invariant: "I4", Nonce: nonce, Holds: true}
	sdk := filter(tl, "sdk")
	start, ok := first(sdk, "req_start")
	if !ok {
		v.Skipped, v.Reason = true, "no SDK request"
		return v
	}
	done, ok := first(sdk, "done")
	if !ok {
		v.Holds, v.Reason = false, "SDK client never finished"
		return v
	}
	want, _ := start.Num("max_tokens")

	seen := map[int]int{}
	for _, t := range event.ParseTokens(done.Str("text")) {
		if t.Nonce == nonce {
			seen[t.Index]++
		}
	}
	dups := 0
	for _, c := range seen {
		if c > 1 {
			dups++
		}
	}
	complete := len(seen) == want && dups == 0

	var problems []string
	if done.Bool("ok") && !complete {
		problems = append(problems, fmt.Sprintf("SDK reported success but output is wrong: %d of %d positions, %d duplicated", len(seen), want, dups))
	}
	if !done.Bool("ok") {
		if !done.Bool("openai_error") {
			problems = append(problems, fmt.Sprintf("SDK raised %s, not an OpenAI error: %s", done.Str("exc_type"), done.Str("message")))
		}
		if code, ok := done.Num("status_code"); ok && code >= 400 && code < 500 && code != 408 && code != 409 && code != 429 && transientFault(tl) {
			problems = append(problems, fmt.Sprintf("transient backend failure surfaced as non-retryable HTTP %d", code))
		}
	}
	if len(problems) > 0 {
		v.Holds = false
		v.Reason = strings.Join(problems, "; ")
		v.Evidence = append(evidence(tl, "backend", "fault_fired"), done)
	}
	return v
}

// transientFault reports whether the backend injected a fault a client should be allowed to retry.
func transientFault(tl []event.Event) bool {
	for _, e := range tl {
		if e.Component == "backend" && e.Kind == "fault_fired" {
			switch e.Str("action") {
			case "close_conn", "reset_conn", "stall", "status_502", "status_429":
				return true
			}
		}
	}
	return false
}
