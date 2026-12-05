// Fault rules: when and how the mock backend misbehaves.
package mock

import "sync"

// Rule fires Action on the first request matching Match once Trigger is reached.
// A rule fires at most once unless Repeat is set.
type Rule struct {
	Match   Match   `json:"match"`
	Trigger Trigger `json:"trigger"`
	Action  Action  `json:"action"`
	Repeat  bool    `json:"repeat,omitempty"`
}

// Match selects a request; an empty Nonce matches any request, Attempt 0 matches any attempt.
type Match struct {
	Nonce   string `json:"nonce,omitempty"`
	Attempt int    `json:"attempt,omitempty"`
}

// Trigger says when to fire: before the first byte (both zero), after N tokens, or after N milliseconds.
type Trigger struct {
	AfterTokens int `json:"after_tokens,omitempty"`
	AfterMS     int `json:"after_ms,omitempty"`
}

// Action is what the backend does when the rule fires.
type Action string

const (
	CloseConn      Action = "close_conn"      // close the TCP connection mid-response
	ResetConn      Action = "reset_conn"      // RST the TCP connection
	Stall          Action = "stall"           // stop sending, keep the connection open
	Status502      Action = "status_502"      // 502 before first byte, or an SSE error frame mid-stream
	Status429      Action = "status_429"      // 429 before first byte, or an SSE error frame mid-stream
	MalformedChunk Action = "malformed_chunk" // emit one unparseable SSE frame, then continue
)

// Matches reports whether the rule applies to this request.
func (r Rule) Matches(nonce string, attempt int) bool {
	if r.Match.Nonce != "" && r.Match.Nonce != nonce {
		return false
	}
	if r.Match.Attempt != 0 && r.Match.Attempt != attempt {
		return false
	}
	return true
}

// Immediate reports whether the rule fires before any response bytes.
func (r Rule) Immediate() bool { return r.Trigger.AfterTokens == 0 && r.Trigger.AfterMS == 0 }

// FaultSet is a concurrency-safe list of armed rules.
type FaultSet struct {
	mu    sync.Mutex
	rules []Rule
}

// Replace arms a new rule list.
func (s *FaultSet) Replace(rules []Rule) {
	s.mu.Lock()
	s.rules = append([]Rule(nil), rules...)
	s.mu.Unlock()
}

// List returns the currently armed rules.
func (s *FaultSet) List() []Rule {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Rule(nil), s.rules...)
}

// Take returns the first rule matching the request, consuming it unless it repeats.
func (s *FaultSet) Take(nonce string, attempt int) (Rule, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, r := range s.rules {
		if r.Matches(nonce, attempt) {
			if !r.Repeat {
				s.rules = append(s.rules[:i], s.rules[i+1:]...)
			}
			return r, true
		}
	}
	return Rule{}, false
}
