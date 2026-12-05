package checker

import (
	"testing"

	"github.com/wahab-cide/gateway-faults/internal/event"
)

func sdkTimeline(nonce string, want int, done map[string]any, fault string) []event.Event {
	tl := []event.Event{{TS: 1, Component: "sdk", Nonce: nonce, Kind: "req_start", Data: map[string]any{"max_tokens": float64(want)}}}
	if fault != "" {
		tl = append(tl, event.Event{TS: 2, Component: "backend", Nonce: nonce, Kind: "fault_fired", Data: map[string]any{"action": fault}})
	}
	return append(tl, event.Event{TS: 3, Component: "sdk", Nonce: nonce, Kind: "done", Data: done})
}

func TestI4(t *testing.T) {
	n := "r-0001"
	full := toks(n, 1, 0, 1, 2, 3)
	part := toks(n, 1, 0, 1)
	cases := []struct {
		name  string
		done  map[string]any
		fault string
		holds bool
	}{
		{"clean success", map[string]any{"ok": true, "text": full}, "", true},
		{"silent truncation", map[string]any{"ok": true, "text": part}, "close_conn", false},
		{"api error mid-stream", map[string]any{"ok": false, "text": part, "exc_type": "APIError", "openai_error": true}, "close_conn", true},
		{"parse crash", map[string]any{"ok": false, "text": part, "exc_type": "JSONDecodeError", "openai_error": false}, "malformed_chunk", false},
		{"502 kept retryable", map[string]any{"ok": false, "exc_type": "InternalServerError", "openai_error": true, "status_code": float64(502)}, "status_502", true},
		{"502 turned into 400", map[string]any{"ok": false, "exc_type": "BadRequestError", "openai_error": true, "status_code": float64(400)}, "status_502", false},
	}
	for _, c := range cases {
		v := ErrorsUsable{}.Check(n, sdkTimeline(n, 4, c.done, c.fault))
		if v.Holds != c.holds {
			t.Errorf("%s: holds=%v want %v (%s)", c.name, v.Holds, c.holds, v.Reason)
		}
	}
}
