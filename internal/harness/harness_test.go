package harness

import (
	"context"
	"net/http"
	"testing"

	"github.com/wahab-cide/gateway-faults/internal/refgw"
	"github.com/wahab-cide/gateway-faults/internal/scenario"
)

func byName(t *testing.T, name string) scenario.Scenario {
	for _, s := range scenario.Builtin() {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no scenario %s", name)
	return scenario.Scenario{}
}

func run(t *testing.T, gw string, sc scenario.Scenario) Report {
	t.Helper()
	var f GatewayFunc = refgw.Passthrough
	if gw == "naive-retry" {
		f = func(u string) (http.Handler, error) { return refgw.NaiveRetry(u, 2), nil }
	}
	r, err := RunInProcess(context.Background(), t.TempDir(), gw, f, sc)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The harness must not flag a correct gateway...
func TestPassthroughHoldsI1(t *testing.T) {
	for _, name := range []string{"baseline", "close-mid-stream", "reset-mid-stream", "error-frame-mid-stream"} {
		r := run(t, "passthrough", byName(t, name))
		if v := r.Violations(); len(v) > 0 {
			t.Errorf("%s: unexpected violations: %+v", name, v[0])
		}
		if r.Summary["I1"].Checked == 0 {
			t.Errorf("%s: I1 checked nothing", name)
		}
	}
}

// ...and must catch the replay bug.
func TestNaiveRetryViolatesI1(t *testing.T) {
	r := run(t, "naive-retry", byName(t, "close-mid-stream"))
	if r.Summary["I1"].Violations != byName(t, "close-mid-stream").Requests {
		t.Fatalf("expected every request to violate I1, got %+v", r.Summary["I1"])
	}
}

// Cancellation through a passthrough proxy reaches the backend.
func TestCancelPropagatesThroughPassthrough(t *testing.T) {
	r := run(t, "passthrough", byName(t, "client-cancel"))
	s := r.Summary["I5"]
	if s.Checked == 0 || s.Violations != 0 {
		t.Fatalf("I5: %+v; violations: %+v", s, r.Violations())
	}
}
