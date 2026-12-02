package replay

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"conduit/internal/compile"
	"conduit/internal/flow"
	"conduit/internal/frontend"
	"conduit/internal/gen"
	"conduit/internal/notimpl"
)

// Scenario is one replay check.
type Scenario struct {
	ID       string
	Messages int64
	Workers  []int // one run per entry
	Full     bool  // counts for the bar only at full scale
}

// Scenarios are the replay checks. R01 is the quick development check;
// R02 is the bar from the approval: 10 million messages.
var Scenarios = []Scenario{
	{ID: "R01", Messages: 200_000, Workers: []int{1, 2, 4}},
	{ID: "R02", Messages: 10_000_000, Workers: []int{1, 2, 4}, Full: true},
}

// Seed fixes the recorded messages.
const Seed = 1

// Result is the outcome of one scenario.
type Result struct {
	ID      string
	Pass    bool
	Blocked string
	Detail  string
}

// Run executes a scenario. dataDir holds generated inputs and outputs.
func Run(ctx context.Context, sc Scenario, flowPath, dataDir string) Result {
	res := Result{ID: sc.ID}
	fail := func(err error) Result {
		if notimpl.Is(err) {
			res.Blocked = notimpl.Task(err)
		}
		res.Detail = err.Error()
		return res
	}
	src, err := os.ReadFile(flowPath)
	if err != nil {
		return fail(err)
	}
	checked, err := frontend.Check(src)
	if err != nil {
		return fail(err)
	}
	if checked.Diag != nil {
		return fail(fmt.Errorf("%s: %v", flowPath, checked.Diag))
	}
	prog, err := compile.Compile(checked.File, checked.Info)
	if err != nil {
		return fail(err)
	}
	input, err := ensureMessages(dataDir, sc.Messages)
	if err != nil {
		return fail(err)
	}
	var first Fingerprint
	for i, w := range sc.Workers {
		out := filepath.Join(dataDir, fmt.Sprintf("%s-run%d.csv", sc.ID, i+1))
		if _, err := flow.Run(ctx, prog, flow.Options{Input: input, Output: out, Workers: w}); err != nil {
			return fail(err)
		}
		f, err := os.Open(out)
		if err != nil {
			return fail(err)
		}
		fp, err := Compute(f, ChunkSize)
		f.Close()
		if err != nil {
			return fail(err)
		}
		if i == 0 {
			first = fp
			continue
		}
		if d := FirstDifference(first, fp); d >= 0 {
			res.Detail = fmt.Sprintf("run %d (workers=%d) differs from run 1 in chunk %d", i+1, w, d)
			return res
		}
	}
	res.Pass = true
	res.Detail = fmt.Sprintf("%d runs identical, %d bytes, sha256 %s", len(sc.Workers), first.Bytes, first.Total)
	return res
}

// ensureMessages generates the recorded messages unless a file with a
// matching summary is already there.
func ensureMessages(dir string, n int64) (string, error) {
	path := filepath.Join(dir, fmt.Sprintf("messages-%d.ndjson", n))
	if data, err := os.ReadFile(path + ".summary.json"); err == nil {
		var s gen.Summary
		if json.Unmarshal(data, &s) == nil && s.Records == n && s.Seed == Seed {
			return path, nil
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	sum, err := gen.Messages(f, Seed, n)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	js, _ := json.Marshal(sum)
	return path, os.WriteFile(path+".summary.json", js, 0o644)
}
