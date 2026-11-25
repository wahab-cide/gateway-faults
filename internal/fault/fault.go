// Package fault describes when and how the mock backend misbehaves.
package fault

// Rule fires Action on the first request matching Match once Trigger is reached.
type Rule struct {
	Match   Match   `json:"match"`
	Trigger Trigger `json:"trigger"`
	Action  Action  `json:"action"`
}

// Match selects a request; an empty Nonce matches any request, Attempt 0 matches any attempt.
type Match struct {
	Nonce   string `json:"nonce,omitempty"`
	Attempt int    `json:"attempt,omitempty"`
}

// Trigger says when to fire: before the first byte, after N tokens, or after N milliseconds.
type Trigger struct {
	AfterTokens int `json:"after_tokens,omitempty"`
	AfterMS     int `json:"after_ms,omitempty"`
}

// Action is what the backend does when the rule fires.
type Action string

const (
	CloseConn      Action = "close_conn"
	ResetConn      Action = "reset_conn"
	Stall          Action = "stall"
	Status502      Action = "status_502"
	Status429      Action = "status_429"
	MalformedChunk Action = "malformed_chunk"
)
