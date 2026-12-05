package checker

import (
	"testing"

	"github.com/wahab-cide/gateway-faults/internal/event"
)

func usageTimeline(nonce string, reported any, perAttempt ...int) []event.Event {
	var tl []event.Event
	ts := int64(0)
	for a, n := range perAttempt {
		for i := 0; i < n; i++ {
			ts++
			tl = append(tl, event.Event{TS: ts, Component: "backend", Nonce: nonce, Attempt: a + 1, Kind: "token"})
		}
	}
	if reported != nil {
		tl = append(tl, event.Event{TS: ts + 1, Component: "client", Nonce: nonce, Kind: "usage", Data: map[string]any{"completion_tokens": reported}})
	}
	return tl
}

func TestI2(t *testing.T) {
	n := "r-0001"
	cases := []struct {
		name    string
		tl      []event.Event
		holds   bool
		skipped bool
	}{
		{"exact", usageTimeline(n, float64(20), 20), true, false},
		{"retry counted", usageTimeline(n, float64(27), 7, 20), true, false},
		{"retry undercounted", usageTimeline(n, float64(20), 7, 20), false, false},
		{"overcounted", usageTimeline(n, float64(25), 20), false, false},
		{"no usage", usageTimeline(n, nil, 7), true, true},
	}
	for _, c := range cases {
		v := UsageMatches{}.Check(n, c.tl)
		if v.Holds != c.holds || v.Skipped != c.skipped {
			t.Errorf("%s: holds=%v skipped=%v (%s)", c.name, v.Holds, v.Skipped, v.Reason)
		}
	}
}
