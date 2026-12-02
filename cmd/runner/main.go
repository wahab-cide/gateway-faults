// Command runner: Runs fault-injection campaigns and checks the invariants.
//
//	runner selftest                  run built-in scenarios against in-process reference gateways
//	runner run -scenario s.json ...  arm faults on a running mockbackend, drive a real gateway, check
//	runner check -run ID f1.jsonl... check existing event logs
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/client"
	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/harness"
	"github.com/wahab-cide/gateway-faults/internal/refgw"
	"github.com/wahab-cide/gateway-faults/internal/scenario"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: runner selftest | run | check  (-h for flags)")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "selftest":
		selftest(os.Args[2:])
	case "run":
		runExternal(os.Args[2:])
	case "check":
		check(os.Args[2:])
	default:
		log.Fatalf("unknown command %q", os.Args[1])
	}
}

func stamp() string { return time.Now().Format("20060102-150405") }

func selftest(args []string) {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	out := fs.String("out", "runs", "output directory")
	fs.Parse(args)

	gws := []struct {
		name string
		f    harness.GatewayFunc
	}{
		{"passthrough", refgw.Passthrough},
		{"naive-retry", func(u string) (http.Handler, error) { return refgw.NaiveRetry(u, 2), nil }},
	}
	root := filepath.Join(*out, "selftest-"+stamp())
	fmt.Printf("%-14s %-24s %s\n", "gateway", "scenario", "I1 (viol/checked)   I5 (viol/checked)")
	for _, g := range gws {
		for _, sc := range scenario.Builtin() {
			r, err := harness.RunInProcess(context.Background(), filepath.Join(root, g.name, sc.Name), g.name, g.f, sc)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%-14s %-24s %-19s %s\n", g.name, sc.Name, ratio(r, "I1"), ratio(r, "I5"))
		}
	}
	fmt.Println("reports:", root)
}

func ratio(r harness.Report, inv string) string {
	s := r.Summary[inv]
	if s.Checked == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d", s.Violations, s.Checked)
}

func runExternal(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	scPath := fs.String("scenario", "", "scenario JSON file")
	backend := fs.String("backend", "http://127.0.0.1:9000", "mockbackend base URL (for /admin)")
	target := fs.String("target", "http://127.0.0.1:9100/v1/chat/completions", "URL the clients call (tapA in front of the gateway)")
	model := fs.String("model", "mock", "model name the gateway routes on")
	gw := fs.String("gateway", "unknown", "gateway name for the report")
	logs := fs.String("events", "backend.jsonl,tapB.jsonl,tapA.jsonl", "comma-separated event logs written by the other processes")
	out := fs.String("out", "runs", "output directory")
	var hdr string
	fs.StringVar(&hdr, "H", "", "extra header 'Name: value'")
	fs.Parse(args)

	sc, err := scenario.Load(*scPath)
	if err != nil {
		log.Fatal(err)
	}
	runID := fmt.Sprintf("%s-%d", sc.Name, time.Now().Unix())
	dir := filepath.Join(*out, *gw, runID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := post(*backend+"/admin/reset", nil); err != nil {
		log.Fatal("reset backend: ", err)
	}
	if err := post(*backend+"/admin/faults", sc.Faults); err != nil {
		log.Fatal("arm faults: ", err)
	}

	ev, err := event.Open(filepath.Join(dir, "client.jsonl"), "client")
	if err != nil {
		log.Fatal(err)
	}
	hs := map[string]string{}
	if k, v, ok := strings.Cut(hdr, ":"); ok {
		hs[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	client.Run(context.Background(), client.Config{
		URL: *target, Model: *model, RunID: runID, Requests: sc.Requests, Concurrency: sc.Concurrency,
		MaxTokens: sc.MaxTokens, Timeout: sc.Timeout(), CancelAfter: sc.CancelAfter, Headers: hs,
	}, ev)
	ev.Close()
	time.Sleep(sc.Drain())
	_ = post(*backend+"/admin/faults", []any{})

	files := append(strings.Split(*logs, ","), filepath.Join(dir, "client.jsonl"))
	r, err := harness.Check(dir, runID, sc.Name, *gw, files)
	if err != nil {
		log.Fatal(err)
	}
	report(r)
}

func check(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	run := fs.String("run", "", "run id (nonce prefix) to check; empty = all")
	out := fs.String("out", ".", "where to write report.json")
	fs.Parse(args)
	r, err := harness.Check(*out, *run, *run, "", fs.Args())
	if err != nil {
		log.Fatal(err)
	}
	report(r)
}

func report(r harness.Report) {
	for inv, s := range r.Summary {
		fmt.Printf("%s: %d violations / %d checked (%d skipped)\n", inv, s.Violations, s.Checked, s.Skipped)
	}
	for i, v := range r.Violations() {
		if i == 10 {
			fmt.Printf("... see %s/report.json\n", r.Dir)
			break
		}
		fmt.Printf("  %s %s: %s\n", v.Invariant, v.Nonce, v.Reason)
	}
}

func post(url string, v any) error {
	var body bytes.Buffer
	if v != nil {
		json.NewEncoder(&body).Encode(v)
	}
	resp, err := http.Post(url, "application/json", &body)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return nil
}
