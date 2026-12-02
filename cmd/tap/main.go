// Command tap: SSE-aware reverse proxy that records every frame crossing a link.
//
//	tap -name tapB -listen 127.0.0.1:9001 -upstream http://127.0.0.1:9000 -events runs/tapB.jsonl
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/tap"
)

func main() {
	name := flag.String("name", "tapB", "component name in the event log (tapA or tapB)")
	listen := flag.String("listen", "127.0.0.1:9001", "listen address")
	upstream := flag.String("upstream", "http://127.0.0.1:9000", "where to forward")
	events := flag.String("events", "", "event log (default <name>.jsonl)")
	flag.Parse()
	if *events == "" {
		*events = *name + ".jsonl"
	}

	ev, err := event.Open(*events, *name)
	if err != nil {
		log.Fatal(err)
	}
	defer ev.Close()
	h, err := tap.New(*upstream, ev)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%s: %s -> %s, logging to %s", *name, *listen, *upstream, *events)
	log.Fatal(http.ListenAndServe(*listen, h))
}
