// Package harness wires backend, taps, a gateway and clients together for one run and checks the result.
//
//	client ──▶ tapA ──▶ gateway ──▶ tapB ──▶ mock backend
//
// In-process mode (used by tests and `runner selftest`) runs everything inside one
// process with a Go gateway. Real gateways run as separate processes and are driven
// through `runner run`.
package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/checker"
	"github.com/wahab-cide/gateway-faults/internal/client"
	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/mock"
	"github.com/wahab-cide/gateway-faults/internal/scenario"
	"github.com/wahab-cide/gateway-faults/internal/tap"
)

// GatewayFunc builds an in-process gateway that forwards to upstream.
type GatewayFunc func(upstream string) (http.Handler, error)

// Invariants returns the invariants implemented so far.
func Invariants() []checker.Invariant {
	return []checker.Invariant{checker.NoDupNoLoss{}, checker.CancelPropagates{Bound: 500 * time.Millisecond}}
}

// Report is what a run writes to report.json.
type Report struct {
	Scenario string                     `json:"scenario"`
	Gateway  string                     `json:"gateway"`
	Dir      string                     `json:"dir"`
	Summary  map[string]checker.Summary `json:"summary"`
	Verdicts []checker.Verdict          `json:"verdicts"`
}

// Violations returns only the failing verdicts.
func (r Report) Violations() []checker.Verdict {
	var out []checker.Verdict
	for _, v := range r.Verdicts {
		if !v.Holds && !v.Skipped {
			out = append(out, v)
		}
	}
	return out
}

// RunInProcess runs one scenario against an in-process gateway and writes logs and a report to dir.
func RunInProcess(ctx context.Context, dir, gwName string, gw GatewayFunc, sc scenario.Scenario) (Report, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Report{}, err
	}
	writers := map[string]*event.Writer{}
	for _, c := range []string{"backend", "tapB", "tapA", "client"} {
		w, err := event.Open(filepath.Join(dir, c+".jsonl"), c)
		if err != nil {
			return Report{}, err
		}
		writers[c] = w
		defer w.Close()
	}

	be := mock.New(writers["backend"])
	be.Faults.Replace(sc.Faults)
	beURL, stopBE, err := serve(be.Handler())
	if err != nil {
		return Report{}, err
	}
	defer stopBE()

	tb, _ := tap.New(beURL, writers["tapB"])
	tbURL, stopTB, err := serve(tb)
	if err != nil {
		return Report{}, err
	}
	defer stopTB()

	g, err := gw(tbURL)
	if err != nil {
		return Report{}, err
	}
	gURL, stopG, err := serve(g)
	if err != nil {
		return Report{}, err
	}
	defer stopG()

	ta, _ := tap.New(gURL, writers["tapA"])
	taURL, stopTA, err := serve(ta)
	if err != nil {
		return Report{}, err
	}
	defer stopTA()

	client.Run(ctx, client.Config{
		URL: taURL + "/v1/chat/completions", RunID: sc.Name, Requests: sc.Requests,
		Concurrency: sc.Concurrency, MaxTokens: sc.MaxTokens, Timeout: sc.Timeout(), CancelAfter: sc.CancelAfter,
	}, writers["client"])
	time.Sleep(sc.Drain())

	return Check(dir, sc.Name, sc.Name, gwName, files(dir, "backend", "tapB", "tapA", "client"))
}

// Check reads event files, keeps the events of runID, evaluates the invariants and writes dir/report.json.
func Check(dir, runID, scenarioName, gwName string, eventFiles []string) (Report, error) {
	evs, err := event.ReadFiles(eventFiles...)
	if err != nil {
		return Report{}, err
	}
	vs := checker.CheckAll(Invariants(), event.ByNonce(onlyRun(evs, runID)))
	r := Report{Scenario: scenarioName, Gateway: gwName, Dir: dir, Summary: checker.Summarize(vs), Verdicts: vs}
	b, _ := json.MarshalIndent(r, "", "  ")
	return r, os.WriteFile(filepath.Join(dir, "report.json"), b, 0o644)
}

// onlyRun keeps events whose nonce was generated for this run (prefix "<run>-").
func onlyRun(evs []event.Event, run string) []event.Event {
	if run == "" {
		return evs
	}
	var out []event.Event
	p := run + "-"
	for _, e := range evs {
		if len(e.Nonce) > len(p) && e.Nonce[:len(p)] == p {
			out = append(out, e)
		}
	}
	return out
}

func files(dir string, names ...string) []string {
	var out []string
	for _, n := range names {
		out = append(out, filepath.Join(dir, n+".jsonl"))
	}
	return out
}

func serve(h http.Handler) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: h, ErrorLog: nil}
	go srv.Serve(ln)
	return fmt.Sprintf("http://%s", ln.Addr()), func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}, nil
}
