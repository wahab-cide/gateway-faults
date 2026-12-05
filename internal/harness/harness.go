// Package harness runs one isolated experiment and checks it.
//
//	client ──▶ tapA ──▶ gateway ──▶ tapB ──▶ mock backend
//
// Every run starts its own backend, taps and gateway instance on fresh ports, uses its
// own nonce prefix, writes everything to its own directory, and tears it all down at the
// end. Runs therefore never share state and can execute in parallel (see Campaign), and
// any run can be replayed from the scenario and metadata it saved (see Replay).
package harness

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wahab-cide/gateway-faults/internal/checker"
	"github.com/wahab-cide/gateway-faults/internal/client"
	"github.com/wahab-cide/gateway-faults/internal/event"
	"github.com/wahab-cide/gateway-faults/internal/mock"
	"github.com/wahab-cide/gateway-faults/internal/tap"
)

// Invariants returns the invariants implemented so far.
func Invariants() []checker.Invariant {
	return []checker.Invariant{checker.NoDupNoLoss{}, checker.UsageMatches{}, checker.CancelPropagates{Bound: 500 * time.Millisecond}, checker.ErrorsUsable{}}
}

// Meta is saved as run.json so a run can be identified and replayed.
type Meta struct {
	RunID          string    `json:"run_id"`
	Scenario       string    `json:"scenario"`
	Gateway        string    `json:"gateway"`
	GatewayVersion string    `json:"gateway_version"`
	SDK            string    `json:"sdk"` // OpenAI SDK used for I4, or why it was skipped
	ReplayOf       string    `json:"replay_of,omitempty"`
	Started        time.Time `json:"started"`
	Finished       time.Time `json:"finished"`
	Err            string    `json:"error,omitempty"`
}

// Report is what a run writes to report.json.
type Report struct {
	Meta     Meta                       `json:"meta"`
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

// NewRunID returns a unique run id for a scenario (also the nonce prefix).
func NewRunID(scenario string) string {
	b := make([]byte, 3)
	rand.Read(b)
	return fmt.Sprintf("%s-%s-%s", scenario, time.Now().Format("150405"), hex.EncodeToString(b))
}

// Run executes one scenario against a fresh instance of the named gateway in dir/<run-id>.
func Run(ctx context.Context, outDir, gatewayName string, sc Scenario) (Report, error) {
	return run(ctx, outDir, gatewayName, sc, "")
}

// Replay re-runs a saved run with the same scenario and gateway; faults fire at the same token positions.
func Replay(ctx context.Context, runDir string) (Report, error) {
	runDir = filepath.Clean(runDir)
	var m Meta
	b, err := os.ReadFile(filepath.Join(runDir, "run.json"))
	if err != nil {
		return Report{}, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return Report{}, err
	}
	sc, err := LoadScenario(filepath.Join(runDir, "scenario.json"))
	if err != nil {
		return Report{}, err
	}
	return run(ctx, filepath.Dir(runDir), m.Gateway, sc, m.RunID)
}

func run(ctx context.Context, outDir, gatewayName string, sc Scenario, replayOf string) (rep Report, err error) {
	m := Meta{RunID: NewRunID(sc.Name), Scenario: sc.Name, Gateway: gatewayName, ReplayOf: replayOf, Started: time.Now()}
	dir := filepath.Join(outDir, m.RunID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Report{}, err
	}
	defer func() {
		m.Finished = time.Now()
		if err != nil {
			m.Err = err.Error()
		}
		rep.Meta = m
		writeJSON(filepath.Join(dir, "run.json"), m)
		if err == nil {
			writeJSON(filepath.Join(dir, "report.json"), rep)
		}
	}()
	writeJSON(filepath.Join(dir, "scenario.json"), sc)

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

	gw, err := NewGateway(gatewayName, dir)
	if err != nil {
		return Report{}, err
	}
	m.GatewayVersion = gw.Version()
	gURL, err := gw.Up(ctx, tbURL)
	defer gw.Down(context.Background())
	if err != nil {
		return Report{}, fmt.Errorf("start %s: %w", gatewayName, err)
	}
	if err := gw.Ready(ctx); err != nil {
		return Report{}, err
	}

	ta, _ := tap.New(gURL, writers["tapA"])
	taURL, stopTA, err := serve(ta)
	if err != nil {
		return Report{}, err
	}
	defer stopTA()

	model, headers := gw.Client()
	client.Run(ctx, client.Config{
		URL: taURL + "/v1/chat/completions", Model: model, Headers: headers, RunID: m.RunID,
		Requests: sc.Requests, Concurrency: sc.Concurrency, MaxTokens: sc.MaxTokens,
		Timeout: sc.Timeout(), CancelAfter: sc.CancelAfter,
	}, writers["client"])
	m.SDK = runSDK(ctx, dir, taURL, model, headers, m.RunID+"-sdk", sc)
	time.Sleep(sc.Drain())

	if snap, _ := gw.Snapshot(ctx); snap != nil {
		writeJSON(filepath.Join(dir, "gateway_snapshot.json"), snap)
	}
	return check(dir, m.RunID, files(dir, "backend", "tapB", "tapA", "client", "sdk"))
}

//go:embed sdkclient.py
var sdkClient []byte

// runSDK drives the same scenario through the official OpenAI Python SDK (for I4).
// Set GF_PYTHON to choose the interpreter; the SDK must be installed (pip install openai).
func runSDK(ctx context.Context, dir, baseURL, model string, headers map[string]string, runID string, sc Scenario) string {
	py := os.Getenv("GF_PYTHON")
	if py == "" {
		py = "python3"
	}
	ver, err := exec.Command(py, "-c", "import openai; print(openai.__version__)").Output()
	if err != nil {
		return "skipped: python with the openai package not found"
	}
	script := filepath.Join(dir, "sdkclient.py")
	if err := os.WriteFile(script, sdkClient, 0o644); err != nil {
		return "skipped: " + err.Error()
	}
	key := strings.TrimPrefix(headers["Authorization"], "Bearer ")
	if key == "" {
		key = "none"
	}
	n := sc.SDKRequests
	if n == 0 {
		n = sc.Requests
	}
	waves := (n + sc.Concurrency - 1) / max(sc.Concurrency, 1)
	ctx, cancel := context.WithTimeout(ctx, time.Duration(waves+1)*sc.Timeout()+30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, py, script, "--base-url", baseURL+"/v1", "--api-key", key, "--model", model,
		"--run", runID, "--n", fmt.Sprint(n), "--concurrency", fmt.Sprint(max(sc.Concurrency, 1)),
		"--max-tokens", fmt.Sprint(sc.MaxTokens), "--timeout", fmt.Sprint(sc.Timeout().Seconds()),
		"--out", filepath.Join(dir, "sdk.jsonl"))
	if out, err := cmd.CombinedOutput(); err != nil {
		os.WriteFile(filepath.Join(dir, "sdk.log"), out, 0o644)
		return "failed: " + err.Error()
	}
	return "openai-python " + strings.TrimSpace(string(ver))
}

// Check re-evaluates the invariants over a finished run directory.
func Check(runDir string) (Report, error) {
	var m Meta
	b, err := os.ReadFile(filepath.Join(runDir, "run.json"))
	if err != nil {
		return Report{}, err
	}
	json.Unmarshal(b, &m)
	r, err := check(runDir, m.RunID, files(runDir, "backend", "tapB", "tapA", "client", "sdk"))
	r.Meta = m
	return r, err
}

func check(dir, runID string, eventFiles []string) (Report, error) {
	evs, err := event.ReadFiles(eventFiles...)
	if err != nil {
		return Report{}, err
	}
	vs := checker.CheckAll(Invariants(), event.ByNonce(onlyRun(evs, runID)))
	return Report{Dir: dir, Summary: checker.Summarize(vs), Verdicts: vs}, nil
}

// onlyRun keeps events whose nonce was generated for this run (prefix "<run>-").
func onlyRun(evs []event.Event, run string) []event.Event {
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

func writeJSON(path string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	_ = os.WriteFile(path, b, 0o644)
}

// serve starts h on a fresh loopback port.
func serve(h http.Handler) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: h}
	go srv.Serve(ln)
	return fmt.Sprintf("http://%s", ln.Addr()), func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}, nil
}
