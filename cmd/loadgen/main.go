// Command loadgen: Drives concurrent streaming requests, one nonce per request, and logs what clients receive.
//
//	loadgen -url http://127.0.0.1:9100/v1/chat/completions -n 20 -c 4 -max-tokens 32 -run r1
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/client"
	"github.com/wahab-cide/gateway-faults/internal/event"
)

type headers map[string]string

func (h headers) String() string { return fmt.Sprint(map[string]string(h)) }
func (h headers) Set(s string) error {
	k, v, ok := strings.Cut(s, ":")
	if !ok {
		return fmt.Errorf("want 'Name: value', got %q", s)
	}
	h[strings.TrimSpace(k)] = strings.TrimSpace(v)
	return nil
}

func main() {
	hs := headers{}
	url := flag.String("url", "http://127.0.0.1:9100/v1/chat/completions", "chat completions URL")
	model := flag.String("model", "mock", "model name")
	run := flag.String("run", fmt.Sprintf("r%d", time.Now().Unix()), "run id (nonce prefix)")
	n := flag.Int("n", 10, "requests")
	c := flag.Int("c", 4, "concurrency")
	maxTokens := flag.Int("max-tokens", 32, "tokens per stream")
	cancelAfter := flag.Int("cancel-after", 0, "cancel each stream after this many deltas (0 = never)")
	timeout := flag.Duration("timeout", 30*time.Second, "per-request timeout")
	events := flag.String("events", "client.jsonl", "event log")
	flag.Var(hs, "H", "extra header 'Name: value' (repeatable)")
	flag.Parse()

	ev, err := event.Open(*events, "client")
	if err != nil {
		log.Fatal(err)
	}
	defer ev.Close()
	res := client.Run(context.Background(), client.Config{
		URL: *url, Model: *model, RunID: *run, Requests: *n, Concurrency: *c,
		MaxTokens: *maxTokens, Timeout: *timeout, CancelAfter: *cancelAfter, Headers: hs,
	}, ev)
	ok := 0
	for _, r := range res {
		if r.Err == "" && r.SawDone {
			ok++
		} else {
			log.Printf("%s: status=%d done=%v finish=%q err=%q cancelled=%v", r.Nonce, r.Status, r.SawDone, r.Finish, r.Err, r.Cancelled)
		}
	}
	log.Printf("run %s: %d/%d completed cleanly, events in %s", *run, ok, len(res), *events)
}
