// Package client drives concurrent streaming chat requests and logs exactly what each client receives.
package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/token"
)

// Config describes one load run.
type Config struct {
	URL         string            // full chat completions URL
	Model       string            // model name the gateway routes on
	RunID       string            // prefix for nonces
	Requests    int               // total requests
	Concurrency int               // requests in flight
	MaxTokens   int               // tokens requested per stream
	Timeout     time.Duration     // per-request deadline
	CancelAfter int               // if > 0, cancel each stream after this many content deltas
	Headers     map[string]string // e.g. Authorization
}

// Result summarizes one request as the client saw it.
type Result struct {
	Nonce     string `json:"nonce"`
	Status    int    `json:"status"`
	SawDone   bool   `json:"saw_done"`
	Finish    string `json:"finish_reason,omitempty"`
	Text      string `json:"text"`
	Err       string `json:"err,omitempty"`
	Cancelled bool   `json:"cancelled,omitempty"`
}

// Nonce returns the nonce of request i in a run.
func Nonce(runID string, i int) string { return fmt.Sprintf("%s-%04d", runID, i) }

// Run issues cfg.Requests streaming requests and returns one Result per request.
func Run(ctx context.Context, cfg Config, ev *event.Writer) []Result {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 1
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.Model == "" {
		cfg.Model = "mock"
	}
	hc := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: cfg.Concurrency, DisableCompression: true}}
	results := make([]Result, cfg.Requests)
	sem := make(chan struct{}, cfg.Concurrency)
	var wg sync.WaitGroup
	for i := 0; i < cfg.Requests; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = one(ctx, hc, cfg, Nonce(cfg.RunID, i), ev)
		}(i)
	}
	wg.Wait()
	return results
}

func one(ctx context.Context, hc *http.Client, cfg Config, nonce string, ev *event.Writer) Result {
	res := Result{Nonce: nonce}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	body, _ := json.Marshal(map[string]any{
		"model":          cfg.Model,
		"messages":       []any{map[string]any{"role": "user", "content": token.Prompt(nonce)}},
		"stream":         true,
		"max_tokens":     cfg.MaxTokens,
		"stream_options": map[string]any{"include_usage": true},
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, cfg.URL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}
	ev.Emit(nonce, 0, "req_start", map[string]any{"max_tokens": cfg.MaxTokens})
	defer func() {
		ev.Emit(nonce, 0, "done", map[string]any{"status": res.Status, "saw_done": res.SawDone, "finish_reason": res.Finish, "err": res.Err, "cancelled": res.Cancelled})
	}()

	resp, err := hc.Do(req)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	defer resp.Body.Close()
	res.Status = resp.StatusCode
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		res.Err = fmt.Sprintf("http %d", resp.StatusCode)
		ev.Emit(nonce, 0, "http_error", map[string]any{"status": resp.StatusCode, "body": string(b)})
		return res
	}

	var text strings.Builder
	deltas := 0
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		payload, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		payload = strings.TrimSpace(payload)
		if payload == "[DONE]" {
			res.SawDone = true
			continue
		}
		var c struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage map[string]any  `json:"usage"`
			Error json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal([]byte(payload), &c); err != nil {
			ev.Emit(nonce, 0, "bad_frame", map[string]any{"raw": payload})
			continue
		}
		if len(c.Error) > 0 && string(c.Error) != "null" {
			ev.Emit(nonce, 0, "error_frame", map[string]any{"error": string(c.Error)})
			res.Err = "error frame"
			continue
		}
		for _, ch := range c.Choices {
			if ch.Delta.Content != "" {
				text.WriteString(ch.Delta.Content)
				deltas++
				ev.Emit(nonce, 0, "delta", map[string]any{"text": ch.Delta.Content})
			}
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				res.Finish = *ch.FinishReason
				ev.Emit(nonce, 0, "finish", map[string]any{"reason": res.Finish})
			}
		}
		if c.Usage != nil {
			ev.Emit(nonce, 0, "usage", c.Usage)
		}
		if cfg.CancelAfter > 0 && deltas >= cfg.CancelAfter {
			res.Cancelled = true
			ev.Emit(nonce, 0, "cancel_sent", map[string]any{"after_deltas": deltas})
			cancel()
			break
		}
	}
	if err := sc.Err(); err != nil && !res.Cancelled {
		res.Err = err.Error()
		ev.Emit(nonce, 0, "stream_error", map[string]any{"err": err.Error()})
	}
	res.Text = text.String()
	return res
}
