package harness

import (
	"context"
	"testing"
)

func byName(t *testing.T, name string) Scenario {
	for _, s := range BuiltinScenarios() {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no scenario %s", name)
	return Scenario{}
}

func mustRun(t *testing.T, gw string, sc Scenario) Report {
	t.Helper()
	r, err := Run(context.Background(), t.TempDir(), gw, sc)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The harness must not flag a correct gateway...
func TestPassthroughHoldsI1(t *testing.T) {
	for _, name := range []string{"baseline", "close-mid-stream", "reset-mid-stream", "error-frame-mid-stream"} {
		r := mustRun(t, "passthrough", byName(t, name))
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
	sc := byName(t, "close-mid-stream")
	r := mustRun(t, "naive-retry", sc)
	if r.Summary["I1"].Violations != sc.Requests {
		t.Fatalf("expected every request to violate I1, got %+v", r.Summary["I1"])
	}
}

// Cancellation through a passthrough proxy reaches the backend.
func TestCancelPropagatesThroughPassthrough(t *testing.T) {
	r := mustRun(t, "passthrough", byName(t, "client-cancel"))
	s := r.Summary["I3"]
	if s.Checked == 0 || s.Violations != 0 {
		t.Fatalf("I3: %+v; violations: %+v", s, r.Violations())
	}
}

// Parallel runs must not leak into each other: a correct gateway running next to a
// buggy one still passes, and repeated runs give the same verdicts.
func TestCampaignRunsInParallelWithoutCrossTalk(t *testing.T) {
	sc := byName(t, "close-mid-stream")
	res := Campaign(context.Background(), t.TempDir(), Jobs([]string{"passthrough", "naive-retry"}, []Scenario{sc}, 3), 6, nil)
	for _, row := range Summarize(res) {
		if row.Failed > 0 {
			t.Fatalf("%s: %d runs failed", row.Gateway, row.Failed)
		}
		if !row.Consistent {
			t.Errorf("%s: repetitions disagree", row.Gateway)
		}
		want := 0
		if row.Gateway == "naive-retry" {
			want = 3 * sc.Requests
		}
		if row.Violations["I1"] != want {
			t.Errorf("%s: I1 violations %d, want %d", row.Gateway, row.Violations["I1"], want)
		}
	}
}

// Replaying a run re-arms the same faults and reproduces the verdicts.
func TestReplayReproducesVerdicts(t *testing.T) {
	dir := t.TempDir()
	orig, err := Run(context.Background(), dir, "naive-retry", byName(t, "reset-mid-stream"))
	if err != nil {
		t.Fatal(err)
	}
	again, err := Replay(context.Background(), orig.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if again.Meta.ReplayOf != orig.Meta.RunID {
		t.Errorf("replay_of = %q, want %q", again.Meta.ReplayOf, orig.Meta.RunID)
	}
	if again.Summary["I1"] != orig.Summary["I1"] {
		t.Errorf("replay I1 %+v, original %+v", again.Summary["I1"], orig.Summary["I1"])
	}
}
