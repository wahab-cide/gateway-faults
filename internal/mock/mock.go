// Package mock implements an OpenAI-compatible streaming backend that stands in for vLLM.
//
// It assigns each request an attempt number per nonce, emits self-describing tokens,
// logs every token it produces, and misbehaves according to armed fault rules.
package mock

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/fault"
	"github.com/wahab-cide/gateway-faults/internal/token"
)

// Server is the mock backend.
type Server struct {
	Faults        fault.Set
	TokenDelay    time.Duration // pause between tokens
	DefaultTokens int           // used when the request has no max_tokens
	StallLimit    time.Duration // longest a stall holds the connection

	ev       *event.Writer
	mu       sync.Mutex
	attempts map[string]int
	anon     int
}

// New returns a backend that logs to ev.
func New(ev *event.Writer) *Server {
	return &Server{
		TokenDelay:    5 * time.Millisecond,
		DefaultTokens: 32,
		StallLimit:    2 * time.Minute,
		ev:            ev,
		attempts:      map[string]int{},
	}
}

// Handler serves the OpenAI-compatible API plus /admin endpoints.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/chat/completions", s.chat)
	mux.HandleFunc("GET /v1/models", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"object": "list", "data": []any{map[string]any{"id": "mock", "object": "model", "owned_by": "gateway-faults"}}})
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("POST /admin/faults", func(w http.ResponseWriter, r *http.Request) {
		var rules []fault.Rule
		if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s.Faults.Replace(rules)
		writeJSON(w, s.Faults.List())
	})
	mux.HandleFunc("GET /admin/faults", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Faults.List()) })
	mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, _ *http.Request) {
		s.Reset()
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// Reset clears attempt counters and armed faults.
func (s *Server) Reset() {
	s.mu.Lock()
	s.attempts = map[string]int{}
	s.mu.Unlock()
	s.Faults.Replace(nil)
}

type chatReq struct {
	Model         string `json:"model"`
	Stream        bool   `json:"stream"`
	MaxTokens     int    `json:"max_tokens"`
	MaxCompTokens int    `json:"max_completion_tokens"`
	StreamOptions struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options"`
}

func (s *Server) nextAttempt(nonce string) (string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if nonce == "" {
		s.anon++
		nonce = fmt.Sprintf("anon-%d", s.anon)
	}
	s.attempts[nonce]++
	return nonce, s.attempts[nonce]
}

func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req chatReq
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}
	n := req.MaxTokens
	if n == 0 {
		n = req.MaxCompTokens
	}
	if n <= 0 {
		n = s.DefaultTokens
	}
	nonce, attempt := s.nextAttempt(token.NonceFrom(body))
	rule, armed := s.Faults.Take(nonce, attempt)

	start := map[string]any{"max_tokens": n, "stream": req.Stream, "prompt_bytes": len(body)}
	if armed {
		start["fault"] = rule
	}
	s.ev.Emit(nonce, attempt, "req_start", start)

	st := &stream{s: s, w: w, r: r, nonce: nonce, attempt: attempt, model: req.Model}
	if armed && rule.Immediate() {
		st.fire(rule.Action, 0)
		return
	}
	if !req.Stream {
		st.whole(n, armed, rule)
		return
	}
	st.stream(n, armed, rule, req.StreamOptions.IncludeUsage, promptTokens(body))
}

// promptTokens is a stable stand-in for the prompt's token count.
func promptTokens(body []byte) int { return len(body)/4 + 1 }

type stream struct {
	s       *Server
	w       http.ResponseWriter
	r       *http.Request
	nonce   string
	attempt int
	model   string
	started bool
}

func (st *stream) id() string { return fmt.Sprintf("chatcmpl-%s-%d", st.nonce, st.attempt) }

func (st *stream) chunk(delta map[string]any, finish any, usage map[string]any) map[string]any {
	c := map[string]any{
		"id": st.id(), "object": "chat.completion.chunk", "created": time.Now().Unix(), "model": st.model,
		"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
	}
	if usage != nil {
		c["choices"] = []any{}
		c["usage"] = usage
	}
	return c
}

func (st *stream) send(v any) error {
	b, _ := json.Marshal(v)
	return st.raw("data: " + string(b) + "\n\n")
}

func (st *stream) raw(s string) error {
	if !st.started {
		h := st.w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		st.w.WriteHeader(http.StatusOK)
		st.started = true
	}
	if _, err := io.WriteString(st.w, s); err != nil {
		return err
	}
	if f, ok := st.w.(http.Flusher); ok {
		f.Flush()
	}
	return nil
}

func (st *stream) stream(n int, armed bool, rule fault.Rule, includeUsage bool, prompt int) {
	begin := time.Now()
	if err := st.send(st.chunk(map[string]any{"role": "assistant", "content": ""}, nil, nil)); err != nil {
		return
	}
	for i := 0; i < n; i++ {
		if armed && st.due(rule, i, begin) {
			armed = false
			if st.fire(rule.Action, i) {
				return
			}
		}
		select {
		case <-st.r.Context().Done():
			st.s.ev.Emit(st.nonce, st.attempt, "abort_recv", map[string]any{"after_tokens": i})
			return
		default:
		}
		text := token.Format(st.nonce, st.attempt, i)
		if err := st.send(st.chunk(map[string]any{"content": text}, nil, nil)); err != nil {
			st.s.ev.Emit(st.nonce, st.attempt, "abort_recv", map[string]any{"after_tokens": i, "err": err.Error()})
			return
		}
		st.s.ev.Emit(st.nonce, st.attempt, "token", map[string]any{"index": i})
		if st.s.TokenDelay > 0 {
			time.Sleep(st.s.TokenDelay)
		}
	}
	_ = st.send(st.chunk(map[string]any{}, "length", nil))
	usage := map[string]any{"prompt_tokens": prompt, "completion_tokens": n, "total_tokens": prompt + n}
	if includeUsage {
		_ = st.send(st.chunk(nil, nil, usage))
	}
	_ = st.raw("data: [DONE]\n\n")
	st.s.ev.Emit(st.nonce, st.attempt, "done", map[string]any{"completion_tokens": n, "prompt_tokens": prompt})
}

func (st *stream) due(rule fault.Rule, sent int, begin time.Time) bool {
	if rule.Trigger.AfterTokens > 0 && sent >= rule.Trigger.AfterTokens {
		return true
	}
	if rule.Trigger.AfterMS > 0 && time.Since(begin) >= time.Duration(rule.Trigger.AfterMS)*time.Millisecond {
		return true
	}
	return false
}

// fire performs the fault; it reports whether the response is over.
func (st *stream) fire(a fault.Action, sent int) bool {
	st.s.ev.Emit(st.nonce, st.attempt, "fault_fired", map[string]any{"action": string(a), "after_tokens": sent})
	switch a {
	case fault.CloseConn, fault.ResetConn:
		st.kill(a == fault.ResetConn)
		return true
	case fault.Stall:
		select {
		case <-st.r.Context().Done():
			st.s.ev.Emit(st.nonce, st.attempt, "abort_recv", map[string]any{"after_tokens": sent, "during": "stall"})
		case <-time.After(st.s.StallLimit):
			st.kill(false)
		}
		return true
	case fault.Status502, fault.Status429:
		code, typ := http.StatusBadGateway, "server_error"
		if a == fault.Status429 {
			code, typ = http.StatusTooManyRequests, "rate_limit_error"
		}
		e := map[string]any{"error": map[string]any{"message": "injected " + string(a), "type": typ, "code": code}}
		if !st.started {
			if code == http.StatusTooManyRequests {
				st.w.Header().Set("Retry-After", "1")
			}
			st.w.Header().Set("Content-Type", "application/json")
			st.w.WriteHeader(code)
			_ = json.NewEncoder(st.w).Encode(e)
			return true
		}
		_ = st.send(e)
		return true
	case fault.MalformedChunk:
		_ = st.raw(`data: {"id":"` + st.id() + `","choices":[{"delta":{"content":` + "\n\n")
		return false
	}
	return false
}

// kill drops the connection without finishing the HTTP response.
func (st *stream) kill(reset bool) {
	hj, ok := st.w.(http.Hijacker)
	if !ok {
		panic(http.ErrAbortHandler)
	}
	conn, buf, err := hj.Hijack()
	if err != nil {
		panic(http.ErrAbortHandler)
	}
	_ = buf.Flush()
	if tc, ok := conn.(*net.TCPConn); ok && reset {
		_ = tc.SetLinger(0)
	}
	_ = conn.Close()
}

func (st *stream) whole(n int, armed bool, rule fault.Rule) {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(token.Format(st.nonce, st.attempt, i))
	}
	if armed {
		st.fire(rule.Action, 0)
		return
	}
	writeJSON(st.w, map[string]any{
		"id": st.id(), "object": "chat.completion", "created": time.Now().Unix(), "model": st.model,
		"choices": []any{map[string]any{"index": 0, "message": map[string]any{"role": "assistant", "content": b.String()}, "finish_reason": "length"}},
		"usage":   map[string]any{"completion_tokens": n},
	})
	st.s.ev.Emit(st.nonce, st.attempt, "done", map[string]any{"completion_tokens": n})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
