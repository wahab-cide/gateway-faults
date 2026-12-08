package checker

import (
	"fmt"

	"github.com/wahab-cide/gateway-faults/internal/event"
)

// UsageMatches is I2, spec section 2.1: the completion_tokens a gateway reports to the client equals the
// number of tokens the backend actually generated for that request, summed over every
// upstream attempt. Requests where no usage was reported are skipped.
type UsageMatches struct{}

func (UsageMatches) Name() string { return "I2" }

func (UsageMatches) Check(nonce string, tl []event.Event) Verdict {
	v := Verdict{Invariant: "I2", Nonce: nonce, Holds: true}
	usage, ok := first(filter(tl, "client"), "usage")
	if !ok {
		v.Skipped, v.Reason = true, "no usage reported"
		return v
	}
	reported, ok := usage.Num("completion_tokens")
	if !ok {
		v.Holds, v.Reason = false, "usage reported without completion_tokens"
		v.Evidence = []event.Event{usage}
		return v
	}
	produced := 0
	attempts := map[int]int{}
	for _, e := range filter(tl, "backend") {
		if e.Kind == "token" {
			produced++
			attempts[e.Attempt]++
		}
	}
	if reported != produced {
		v.Holds = false
		v.Reason = fmt.Sprintf("reported %d completion tokens, backend generated %d over %d attempt(s) %v", reported, produced, len(attempts), attempts)
		v.Evidence = []event.Event{usage}
	}
	return v
}
