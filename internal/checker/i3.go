package checker

import (
	"fmt"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/event"
)

// CancelPropagates is I3, spec section 3.1 (Bound is B): once a client cancels, the backend stops generating for that
// request within Bound (it either logs the abort or simply has no tokens after the bound).
type CancelPropagates struct {
	Bound time.Duration
}

func (CancelPropagates) Name() string { return "I3" }

func (c CancelPropagates) Check(nonce string, tl []event.Event) Verdict {
	v := Verdict{Invariant: "I3", Nonce: nonce, Holds: true}
	cancel, ok := first(filter(tl, "client"), "cancel_sent")
	if !ok {
		v.Skipped, v.Reason = true, "client did not cancel"
		return v
	}
	deadline := cancel.TS + int64(c.Bound)
	var lastTok event.Event
	late := 0
	for _, e := range filter(tl, "backend") {
		if e.Kind == "token" && e.TS > deadline {
			late++
			lastTok = e
		}
	}
	if late > 0 {
		v.Holds = false
		v.Reason = fmt.Sprintf("backend generated %d tokens more than %s after cancel (last at +%s, attempt %d)",
			late, c.Bound, time.Duration(lastTok.TS-cancel.TS).Round(time.Millisecond), lastTok.Attempt)
		v.Evidence = append([]event.Event{cancel}, lastTok)
	}
	return v
}
