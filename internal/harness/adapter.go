// Adapters: how the harness starts, checks and stops each gateway under test.
//
// Every run gets a fresh gateway instance on its own port, pointed at that run's tapB,
// and stopped when the run ends. Nothing is shared between runs.
package harness

import (
	"context"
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
var GatewayNames = []string{"passthrough", "naive-retry", "litellm", "vllm-router"}

// NewGateway returns a fresh, not-yet-started instance; dir is the run's directory (for configs and logs).
func NewGateway(name, dir string) (Gateway, error) {
	switch name {
	case "passthrough":
		return &inProcess{name: name, build: Passthrough}, nil
	case "naive-retry":
		return &inProcess{name: name, build: func(u string) (http.Handler, error) { return NaiveRetry(u, 2), nil }}, nil
	case "litellm":
		return newLiteLLM(dir), nil
	case "vllm-router":
		return newVLLMRouter(dir), nil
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

// process runs a gateway as a child process on a fresh port with a per-run config.
type process struct {
	name      string
	dir       string
	bin       string
	readyPath string
	headers   map[string]string
	version   func() string
	// args returns the command line for a gateway listening on port and forwarding to upstream.
	args func(dir string, port int, upstream string) ([]string, error)

	port    int
	cmd     *exec.Cmd
	done    chan struct{} // closed when the process exits
	waitErr error         // set before done is closed
	log     *os.File
}

func (g *process) Name() string    { return g.name }
func (g *process) Version() string { return g.version() }
func (g *process) Client() (string, map[string]string) {
	return "mock", g.headers
}
func (g *process) Snapshot(context.Context) (map[string]any, error) { return nil, nil }

func (g *process) Up(_ context.Context, upstream string) (string, error) {
	port, err := freePort()
	if err != nil {
		return "", err
	}
	g.port = port
	args, err := g.args(g.dir, port, upstream)
	if err != nil {
		return "", err
	}
	g.log, err = os.Create(filepath.Join(g.dir, "gateway.log"))
	if err != nil {
		return "", err
	}
	g.cmd = exec.Command(g.bin, args...)
	g.cmd.Stdout, g.cmd.Stderr = g.log, g.log
	g.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so Down can stop its whole process group
	if err := g.cmd.Start(); err != nil {
		return "", err
	}
	g.done = make(chan struct{})
	go func() {
		g.waitErr = g.cmd.Wait()
		close(g.done)
	}()
	return fmt.Sprintf("http://127.0.0.1:%d", port), nil
}

func (g *process) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	url := fmt.Sprintf("http://127.0.0.1:%d%s", g.port, g.readyPath)
	for {
		select {
		case <-g.done:
			return fmt.Errorf("%s exited during startup (%v); see %s", g.name, g.waitErr, g.log.Name())
		case <-ctx.Done():
			return fmt.Errorf("%s did not become ready in time", g.name)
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

func (g *process) Down(context.Context) error {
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

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

const liteLLMKey = "sk-test"

// newLiteLLM runs the LiteLLM proxy. LITELLM_BIN overrides the binary, LITELLM_RETRIES sets num_retries (default 2).
func newLiteLLM(dir string) *process {
	bin := env("LITELLM_BIN", "litellm")
	return &process{
		name: "litellm", dir: dir, bin: bin, readyPath: "/health/liveliness",
		headers: map[string]string{"Authorization": "Bearer " + liteLLMKey},
		version: func() string {
			out, err := exec.Command(bin, "--version").CombinedOutput()
			if err != nil {
				return "unknown"
			}
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			v := strings.TrimSpace(lines[len(lines)-1])
			if _, after, ok := strings.Cut(v, "="); ok {
				v = strings.TrimSpace(after)
			}
			return v
		},
		args: func(dir string, port int, upstream string) ([]string, error) {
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
`, upstream, env("LITELLM_RETRIES", "2"), liteLLMKey)
			path := filepath.Join(dir, "litellm.yaml")
			if err := os.WriteFile(path, []byte(cfg), 0o644); err != nil {
				return nil, err
			}
			return []string{"--config", path, "--host", "127.0.0.1", "--port", fmt.Sprint(port)}, nil
		},
	}
}

// newVLLMRouter runs vLLM Router with one worker (the run's tapB). VLLM_ROUTER_BIN overrides the
// binary; VLLM_ROUTER_ARGS adds flags (e.g. "--disable-retries").
func newVLLMRouter(dir string) *process {
	bin := env("VLLM_ROUTER_BIN", "vllm-router")
	return &process{
		name: "vllm-router", dir: dir, bin: bin, readyPath: "/readiness",
		version: func() string {
			out, err := exec.Command(env("GF_PYTHON", "python3"), "-c", "import importlib.metadata as m; print(m.version('vllm-router'))").Output()
			if err != nil {
				return "unknown"
			}
			return strings.TrimSpace(string(out))
		},
		args: func(_ string, port int, upstream string) ([]string, error) {
			metrics, err := freePort() // its metrics listener must not collide with parallel runs
			if err != nil {
				return nil, err
			}
			args := []string{"--host", "127.0.0.1", "--port", fmt.Sprint(port), "--worker-urls", upstream, "--policy", "round_robin",
				"--prometheus-host", "127.0.0.1", "--prometheus-port", fmt.Sprint(metrics)}
			if extra := os.Getenv("VLLM_ROUTER_ARGS"); extra != "" {
				args = append(args, strings.Fields(extra)...)
			}
			return args, nil
		},
	}
}
