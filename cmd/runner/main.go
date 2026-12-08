// Command runner runs fault-injection experiments against LLM gateways.
//
//	runner run      -gateway litellm -scenario scenarios/close-mid-stream.json
//	runner campaign -gateway litellm -scenarios scenarios -reps 3 -parallel 4
//	runner replay   runs/litellm/<run-id>
//	runner check    runs/litellm/<run-id>
//	runner selftest
//
// Every run gets its own backend, taps and gateway instance on fresh ports and its own
// directory under -out; campaigns run many such runs in parallel.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wahab-cide/gateway-faults/internal/checker"
	"github.com/wahab-cide/gateway-faults/internal/harness"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: runner run | campaign | replay | check | selftest  (-h for flags)")
		os.Exit(2)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "run":
		runCmd(args)
	case "campaign":
		campaignCmd(args)
	case "replay":
		replayCmd(args)
	case "check":
		checkCmd(args)
	case "selftest":
		selftestCmd(args)
	default:
		log.Fatalf("unknown command %q", os.Args[1])
	}
}

func runCmd(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	gw := fs.String("gateway", "litellm", "gateway: "+strings.Join(harness.GatewayNames, ", "))
	path := fs.String("scenario", "", "scenario JSON file")
	out := fs.String("out", "runs", "output directory")
	fs.Parse(args)
	sc, err := harness.LoadScenario(*path)
	if err != nil {
		log.Fatal(err)
	}
	r, err := harness.Run(context.Background(), filepath.Join(*out, *gw), *gw, sc)
	if err != nil {
		log.Fatal(err)
	}
	printReport(r)
}

func campaignCmd(args []string) {
	fs := flag.NewFlagSet("campaign", flag.ExitOnError)
	gws := fs.String("gateway", "litellm", "comma-separated gateways")
	dir := fs.String("scenarios", "scenarios", "directory of scenario JSON files")
	reps := fs.Int("reps", 3, "repetitions per scenario")
	par := fs.Int("parallel", 4, "runs at once")
	out := fs.String("out", "runs", "output directory")
	fs.Parse(args)

	scs, err := loadDir(*dir)
	if err != nil {
		log.Fatal(err)
	}
	campaign(strings.Split(*gws, ","), scs, *reps, *par, filepath.Join(*out, "campaign-"+harness.Stamp()))
}

func selftestCmd(args []string) {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	reps := fs.Int("reps", 2, "repetitions per scenario")
	par := fs.Int("parallel", 8, "runs at once")
	out := fs.String("out", "runs", "output directory")
	fs.Parse(args)
	campaign([]string{"passthrough", "naive-retry"}, harness.BuiltinScenarios(), *reps, *par, filepath.Join(*out, "selftest-"+harness.Stamp()))
}

func campaign(gws []string, scs []harness.Scenario, reps, par int, out string) {
	jobs := harness.Jobs(gws, scs, reps)
	log.Printf("%d runs (%d gateways × %d scenarios × %d reps), %d at a time → %s", len(jobs), len(gws), len(scs), reps, par, out)
	n := 0
	res := harness.Campaign(context.Background(), out, jobs, par, func(r harness.Result) {
		n++
		status := "ok"
		if r.Err != nil {
			status = "ERROR: " + r.Err.Error()
		}
		log.Printf("[%d/%d] %s %s #%d %s", n, len(jobs), r.Job.Gateway, r.Job.Scenario.Name, r.Job.Rep, status)
	})
	rows := harness.Summarize(res)
	b, _ := json.MarshalIndent(rows, "", "  ")
	os.WriteFile(filepath.Join(out, "campaign.json"), b, 0o644)

	fmt.Printf("\n%-12s %-24s %-5s %-12s %-12s %-12s %-12s %s\n", "gateway", "scenario", "runs", "I1 (§1)", "I2 (§2.1)", "I3 (§3.1)", "I4 (§4)", "consistent")
	for _, r := range rows {
		runs := fmt.Sprint(r.Runs)
		if r.Failed > 0 {
			runs = fmt.Sprintf("%d (%d err)", r.Runs, r.Failed)
		}
		fmt.Printf("%-12s %-24s %-5s %-12s %-12s %-12s %-12s %v\n", r.Gateway, r.Scenario, runs, ratio(r, "I1"), ratio(r, "I2"), ratio(r, "I3"), ratio(r, "I4"), r.Consistent)
	}
	fmt.Println("results:", filepath.Join(out, "campaign.json"))
}

func ratio(r harness.Row, inv string) string {
	if r.Checked[inv] == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d", r.Violations[inv], r.Checked[inv])
}

func replayCmd(args []string) {
	if len(args) != 1 {
		log.Fatal("usage: runner replay <run-dir>")
	}
	r, err := harness.Replay(context.Background(), args[0])
	if err != nil {
		log.Fatal(err)
	}
	printReport(r)
}

func checkCmd(args []string) {
	if len(args) != 1 {
		log.Fatal("usage: runner check <run-dir>")
	}
	r, err := harness.Check(args[0])
	if err != nil {
		log.Fatal(err)
	}
	printReport(r)
}

func printReport(r harness.Report) {
	fmt.Printf("%s on %s %s → %s (SDK: %s)\n", r.Meta.Scenario, r.Meta.Gateway, r.Meta.GatewayVersion, r.Dir, r.Meta.SDK)
	for _, inv := range []string{"I1", "I2", "I3", "I4"} {
		if s, ok := r.Summary[inv]; ok {
			fmt.Printf("  %s (spec %s): %d violations / %d checked (%d skipped)\n", inv, checker.Sections[inv], s.Violations, s.Checked, s.Skipped)
		}
	}
	for i, v := range r.Violations() {
		if i == 10 {
			fmt.Println("  ... see report.json")
			break
		}
		fmt.Printf("  %s (spec %s) %s: %s\n", v.Invariant, v.Section, v.Nonce, v.Reason)
	}
}

func loadDir(dir string) ([]harness.Scenario, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var out []harness.Scenario
	for _, p := range paths {
		s, err := harness.LoadScenario(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		out = append(out, s)
	}
	return out, nil
}
