// Package bench measures the budgets in bench/budgets.json
// (docs/TESTING.md §6). A budget counts only when measured at full scale.
package bench

import (
	"encoding/json"
	"fmt"
	"os"

	"conduit/internal/notimpl"
)

// Budget is one entry of bench/budgets.json.
type Budget struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Metric  string  `json:"metric"`
	Op      string  `json:"op"`
	Target  float64 `json:"target"`
	Unit    string  `json:"unit"`
	Scale   string  `json:"scale"`
	Measure string  `json:"measure"`
}

type file struct {
	Machine string   `json:"machine"`
	Rule    string   `json:"rule"`
	Budgets []Budget `json:"budgets"`
}

// Load reads the budgets file.
func Load(path string) ([]Budget, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	for _, b := range f.Budgets {
		if _, ok := measures[b.Measure]; !ok {
			return nil, fmt.Errorf("%s: unknown measure %q", b.ID, b.Measure)
		}
		if b.Op != "<=" && b.Op != ">=" {
			return nil, fmt.Errorf("%s: bad op %q", b.ID, b.Op)
		}
	}
	return f.Budgets, nil
}

// Env controls a run.
type Env struct {
	Full    bool   // measure at the stated scale
	DataDir string // generated inputs
	Root    string // repository root
}

// Measurement is what a measure function returns.
type Measurement struct {
	Value    float64
	Eligible bool // measured at the stated scale
	Note     string
}

// Result is one measured budget.
type Result struct {
	Budget
	Measurement
	Measured bool
	Met      bool
	Blocked  string
	Err      string
}

// Status is a short label for the result.
func (r Result) Status() string {
	switch {
	case r.Blocked != "":
		return "BLOCKED (" + r.Blocked + ")"
	case r.Err != "":
		return "ERROR"
	case !r.Eligible:
		return "NOT ELIGIBLE"
	case r.Met:
		return "MET"
	}
	return "MISSED"
}

// Run measures every budget.
func Run(budgets []Budget, env Env) []Result {
	out := make([]Result, 0, len(budgets))
	for _, b := range budgets {
		r := Result{Budget: b}
		m, err := measures[b.Measure](env)
		switch {
		case notimpl.Is(err):
			r.Blocked = notimpl.Task(err)
		case err != nil:
			r.Err = err.Error()
		default:
			r.Measurement, r.Measured = m, true
			ok := m.Value <= b.Target
			if b.Op == ">=" {
				ok = m.Value >= b.Target
			}
			r.Met = ok && m.Eligible
		}
		out = append(out, r)
	}
	return out
}
