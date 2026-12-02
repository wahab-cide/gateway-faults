package checker

import (
	"testing"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/token"
)

func timeline(nonce string, maxTokens int, deltas []string, done map[string]any) []event.Event {
	ts := int64(0)
	ev := func(kind string, d map[string]any) event.Event {
		ts++
		return event.Event{TS: ts, Component: "client", Nonce: nonce, Kind: kind, Data: d}
	}
	tl := []event.Event{ev("req_start", map[string]any{"max_tokens": float64(maxTokens)})}
	for _, d := range deltas {
		tl = append(tl, ev("delta", map[string]any{"text": d}))
	}
	return append(tl, ev("done", done))
}

var success = map[string]any{"saw_done": true, "finish_reason": "length", "err": ""}

func toks(nonce string, attempt int, idx ...int) string {
	s := ""
	for _, i := range idx {
		s += token.Format(nonce, attempt, i)
	}
	return s
}

func TestI1(t *testing.T) {
	n := "r-0001"
	full := toks(n, 1, 0, 1, 2, 3)
	cases := []struct {
		name   string
		deltas []string
		done   map[string]any
		holds  bool
	}{
		{"complete", []string{full}, success, true},
		{"rechunked mid-token", []string{full[:5], full[5:17], full[17:]}, success, true},
		{"resumed from attempt 2 without replay", []string{toks(n, 1, 0, 1), toks(n, 2, 2, 3)}, success, true},
		{"replayed prefix", []string{toks(n, 1, 0, 1), toks(n, 2, 0, 1, 2, 3)}, success, false},
		{"silent loss", []string{toks(n, 1, 0, 1, 3)}, success, false},
		{"visible truncation", []string{toks(n, 1, 0, 1)}, map[string]any{"saw_done": false, "err": "unexpected EOF"}, true},
		{"cross-talk", []string{toks(n, 1, 0, 1) + toks("r-0002", 1, 2) + toks(n, 1, 2, 3)}, success, false},
	}
	for _, c := range cases {
		v := NoDupNoLoss{}.Check(n, timeline(n, 4, c.deltas, c.done))
		if v.Holds != c.holds {
			t.Errorf("%s: holds=%v want %v (%s)", c.name, v.Holds, c.holds, v.Reason)
		}
	}
}
