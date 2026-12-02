// Command mockbackend: OpenAI-compatible mock LLM backend: streams self-describing tokens and fails on command.
//
//	mockbackend -addr 127.0.0.1:9000 -events runs/backend.jsonl
//
// Faults are armed with POST /admin/faults (a JSON list of rules) or -faults file.json.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/fault"
	"github.com/wahab-cide/gateway-faults/internal/mock"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "listen address")
	events := flag.String("events", "backend.jsonl", "event log (JSON lines, appended)")
	delay := flag.Duration("delay", 5*time.Millisecond, "pause between tokens")
	tokens := flag.Int("tokens", 32, "tokens per stream when max_tokens is unset")
	faults := flag.String("faults", "", "optional JSON file with fault rules to arm at start")
	flag.Parse()

	ev, err := event.Open(*events, "backend")
	if err != nil {
		log.Fatal(err)
	}
	defer ev.Close()
	s := mock.New(ev)
	s.TokenDelay, s.DefaultTokens = *delay, *tokens
	if *faults != "" {
		b, err := os.ReadFile(*faults)
		if err != nil {
			log.Fatal(err)
		}
		var rules []fault.Rule
		if err := json.Unmarshal(b, &rules); err != nil {
			log.Fatal(err)
		}
		s.Faults.Replace(rules)
	}
	log.Printf("mockbackend listening on %s, logging to %s", *addr, *events)
	log.Fatal(http.ListenAndServe(*addr, s.Handler()))
}
