// Package event defines the single log record every component writes (one JSON object per line).
package event

// Event is one thing that happened at one boundary, for one logical request.
type Event struct {
	TS        int64          `json:"ts"`        // monotonic nanoseconds; all components share one host clock
	Component string         `json:"component"` // client, tapA, gateway, tapB, backend
	Nonce     string         `json:"nonce"`     // correlates one logical request across all logs
	Attempt   int            `json:"attempt"`   // upstream attempt number, assigned by the backend
	Kind      string         `json:"kind"`      // req_start, frame, token, abort_recv, fault_fired, conn_closed, ...
	Data      map[string]any `json:"data,omitempty"`
}
