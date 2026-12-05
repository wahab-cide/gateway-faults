// Adapters: how the harness starts, checks and stops each gateway under test.
//
// Every run gets a fresh gateway instance on its own port, pointed at that run's tapB,
// and stopped when the run ends. Nothing is shared between runs.
package harness

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Gateway is one instance of a gateway under test, owned by a single run.
type Gateway interface {
	Name() string
	Version() string
	// Up starts the gateway forwarding to upstream and returns the URL clients should call.
	Up(ctx context.Context, upstream string) (listenURL string, err error)
	// Ready blocks until the gateway serves requests.
	Ready(ctx context.Context) error
	// Snapshot returns the gateway's own counters and usage records (empty if it exposes none).
	Snapshot(ctx context.Context) (map[string]any, error)
	// Down stops the gateway and releases its port.
	Down(ctx context.Context) error
	// Client returns the model name and headers clients must send.
	Client() (model string, headers map[string]string)
}

// GatewayNames lists the gateways NewGateway knows.
var GatewayNames = []string{"passthrough", "naive-retry", "litellm"}

// NewGateway returns a fresh, not-yet-started instance; dir is the run's directory (for configs and logs).
func NewGateway(name, dir string) (Gateway, error) {
	switch name {
	case "passthrough":
		return &inProcess{name: name, build: Passthrough}, nil
	case "naive-retry":
		return &inProcess{name: name, build: func(u string) (http.Handler, error) { return NaiveRetry(u, 2), nil }}, nil
	case "litellm":
		return &liteLLM{dir: dir}, nil
	}
	return nil, fmt.Errorf("unknown gateway %q (known: %s)", name, strings.Join(GatewayNames, ", "))
}

// freePort asks the kernel for an unused TCP port.
func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// inProcess runs a Go reference gateway inside the harness process.
type inProcess struct {
	name  string
	build func(upstream string) (http.Handler, error)
	url   string
	stop  func()
}

func (g *inProcess) Name() string    { return g.name }
func (g *inProcess) Version() string { return "reference" }
func (g *inProcess) Up(_ context.Context, upstream string) (string, error) {
	h, err := g.build(upstream)
	if err != nil {
		return "", err
	}
	g.url, g.stop, err = serve(h)
	return g.url, err
}
func (g *inProcess) Ready(context.Context) error                      { return nil }
func (g *inProcess) Snapshot(context.Context) (map[string]any, error) { return nil, nil }
func (g *inProcess) Client() (string, map[string]string)              { return "mock", nil }
func (g *inProcess) Down(context.Context) error {
	if g.stop != nil {
		g.stop()
	}
	return nil
}

// liteLLM runs the LiteLLM proxy as a child process with a per-run config.
// Set LITELLM_BIN to override the binary and LITELLM_RETRIES to change num_retries (default 2).
type liteLLM struct {
	dir  string
	port int
	cmd  *exec.Cmd
	done chan error
	log  *os.File
}

const liteLLMKey = "sk-test"

func (g *liteLLM) Name() string { return "litellm" }

func (g *liteLLM) Version() string {
	out, err := exec.Command(liteLLMBin(), "--version").CombinedOutput()
	if err != nil {
		return "unknown"
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	v := strings.TrimSpace(lines[len(lines)-1])
	if _, after, ok := strings.Cut(v, "="); ok {
		v = strings.TrimSpace(after)
	}
	return v
}

func liteLLMBin() string {
	if b := os.Getenv("LITELLM_BIN"); b != "" {
		return b
	}
	return "litellm"
}

func (g *liteLLM) Up(_ context.Context, upstream string) (string, error) {
	retries := os.Getenv("LITELLM_RETRIES")
	if retries == "" {
		retries = "2"
	}
	cfg := fmt.Sprintf(`model_list:
  - model_name: mock
    litellm_params:
      model: openai/mock
      api_base: %s/v1
      api_key: dummy
      stream_timeout: 10
litellm_settings:
  num_retries: %s
  request_timeout: 30
general_settings:
  master_key: %s
`, upstream, retries, liteLLMKey)
	cfgPath := filepath.Join(g.dir, "litellm.yaml")
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		return "", err
	}
	port, err := freePort()
	if err != nil {
		return "", err
	}
	g.port = port
	g.log, err = os.Create(filepath.Join(g.dir, "gateway.log"))
	if err != nil {
		return "", err
	}
	g.cmd = exec.Command(liteLLMBin(), "--config", cfgPath, "--host", "127.0.0.1", "--port", fmt.Sprint(port))
	g.cmd.Stdout, g.cmd.Stderr = g.log, g.log
	g.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so Down can stop its whole process group
	if err := g.cmd.Start(); err != nil {
		return "", err
	}
	g.done = make(chan error, 1)
	go func() { g.done <- g.cmd.Wait() }()
	return fmt.Sprintf("http://127.0.0.1:%d", port), nil
}

func (g *liteLLM) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	url := fmt.Sprintf("http://127.0.0.1:%d/health/liveliness", g.port)
	for {
		select {
		case err := <-g.done:
			return fmt.Errorf("litellm exited during startup (%v); see %s", err, g.log.Name())
		case <-ctx.Done():
			return errors.New("litellm did not become ready in time")
		case <-time.After(500 * time.Millisecond):
		}
		if resp, err := http.Get(url); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
	}
}

func (g *liteLLM) Snapshot(context.Context) (map[string]any, error) { return nil, nil }

func (g *liteLLM) Client() (string, map[string]string) {
	return "mock", map[string]string{"Authorization": "Bearer " + liteLLMKey}
}

func (g *liteLLM) Down(context.Context) error {
	if g.cmd == nil || g.cmd.Process == nil {
		return nil
	}
	pgid := -g.cmd.Process.Pid
	_ = syscall.Kill(pgid, syscall.SIGTERM)
	select {
	case <-g.done:
	case <-time.After(10 * time.Second):
		_ = syscall.Kill(pgid, syscall.SIGKILL)
		<-g.done
	}
	if g.log != nil {
		g.log.Close()
	}
	return nil
}
