// Campaigns: many isolated runs executed in parallel.
package harness

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Job is one (gateway, scenario, repetition) to run.
type Job struct {
	Gateway  string
	Scenario Scenario
	Rep      int
}

// Result is one finished job.
type Result struct {
	Job    Job
	Report Report
	Err    error
}

// Campaign runs every job in its own isolated run, at most parallel at a time, under outDir.
func Campaign(ctx context.Context, outDir string, jobs []Job, parallel int, progress func(Result)) []Result {
	if parallel < 1 {
		parallel = 1
	}
	results := make([]Result, len(jobs))
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j Job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r, err := Run(ctx, filepath.Join(outDir, j.Gateway), j.Gateway, j.Scenario)
			results[i] = Result{Job: j, Report: r, Err: err}
			if progress != nil {
				mu.Lock()
				progress(results[i])
				mu.Unlock()
			}
		}(i, j)
	}
	wg.Wait()
	return results
}

// Jobs builds the cross product of gateways, scenarios and repetitions.
func Jobs(gateways []string, scenarios []Scenario, reps int) []Job {
	var out []Job
	for _, g := range gateways {
		for _, s := range scenarios {
			for r := 1; r <= reps; r++ {
				out = append(out, Job{Gateway: g, Scenario: s, Rep: r})
			}
		}
	}
	return out
}

// Row summarizes all repetitions of one (gateway, scenario).
type Row struct {
	Gateway    string         `json:"gateway"`
	Scenario   string         `json:"scenario"`
	Runs       int            `json:"runs"`
	Failed     int            `json:"failed_runs"` // runs that errored before checking
	Violations map[string]int `json:"violations"`  // summed over runs
	Checked    map[string]int `json:"checked"`
	Consistent bool           `json:"consistent"` // every run produced the same violation counts
	RunIDs     []string       `json:"run_ids"`
}

// Summarize groups results into one row per (gateway, scenario).
func Summarize(results []Result) []Row {
	idx := map[string]*Row{}
	first := map[string]string{}
	var keys []string
	for _, r := range results {
		k := r.Job.Gateway + "\x00" + r.Job.Scenario.Name
		row, ok := idx[k]
		if !ok {
			row = &Row{Gateway: r.Job.Gateway, Scenario: r.Job.Scenario.Name, Violations: map[string]int{}, Checked: map[string]int{}, Consistent: true}
			idx[k] = row
			keys = append(keys, k)
		}
		row.Runs++
		if r.Err != nil {
			row.Failed++
			continue
		}
		row.RunIDs = append(row.RunIDs, r.Report.Meta.RunID)
		sig := ""
		for _, inv := range sortedKeys(r.Report.Summary) {
			s := r.Report.Summary[inv]
			row.Violations[inv] += s.Violations
			row.Checked[inv] += s.Checked
			sig += fmt.Sprintf("%s:%d/%d;", inv, s.Violations, s.Checked)
		}
		if f, ok := first[k]; !ok {
			first[k] = sig
		} else if f != sig {
			row.Consistent = false
		}
	}
	out := make([]Row, 0, len(keys))
	for _, k := range keys {
		out = append(out, *idx[k])
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Stamp names a campaign directory.
func Stamp() string { return time.Now().Format("20060102-150405") }
