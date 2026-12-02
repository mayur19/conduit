package suite

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"sort"

	"conduit/internal/frontend"
	"conduit/internal/notimpl"
)

// Outcome is the result of one case.
type Outcome struct {
	Case    Case
	Pass    bool
	Got     string // what the compiler reported
	Blocked string // task that blocked the case, if any
}

// Report summarises a run.
type Report struct {
	Total, Pass int
	ByPhase     map[string][2]int // phase -> {pass, total}
	ByKind      map[string][2]int
	Blocked     map[string]int // task -> cases it blocks
	Outcomes    []Outcome
}

// RunCase checks one case.
func RunCase(c Case) Outcome {
	res, err := frontend.Check(c.Src)
	if err != nil {
		o := Outcome{Case: c, Got: err.Error()}
		if notimpl.Is(err) {
			o.Blocked = notimpl.Task(err)
		}
		return o
	}
	got := Expect{Accept: true}
	if res.Diag != nil {
		got = Expect{Code: res.Diag.Code, Pos: res.Diag.Pos}
	}
	return Outcome{Case: c, Pass: got == c.Expect, Got: got.String()}
}

// Run checks every case.
func Run(cases []Case) Report {
	rep := Report{ByPhase: map[string][2]int{}, ByKind: map[string][2]int{}, Blocked: map[string]int{}}
	for _, c := range cases {
		o := RunCase(c)
		rep.Outcomes = append(rep.Outcomes, o)
		rep.Total++
		ph, kd := rep.ByPhase[c.Expect.Phase()], rep.ByKind[c.Kind]
		ph[1]++
		kd[1]++
		if o.Pass {
			rep.Pass++
			ph[0]++
			kd[0]++
		}
		rep.ByPhase[c.Expect.Phase()], rep.ByKind[c.Kind] = ph, kd
		if o.Blocked != "" {
			rep.Blocked[o.Blocked]++
		}
	}
	return rep
}

// Print writes a human-readable summary.
func (r Report) Print(w io.Writer, verbose bool) {
	fmt.Fprintf(w, "accept/reject suite: %d/%d pass\n\n", r.Pass, r.Total)
	fmt.Fprintf(w, "%-10s %s\n", "expected", "pass/total")
	for _, ph := range []string{"accept", "lex", "parse", "resolve", "type"} {
		v := r.ByPhase[ph]
		fmt.Fprintf(w, "%-10s %d/%d\n", ph, v[0], v[1])
	}
	if len(r.Blocked) > 0 {
		fmt.Fprintf(w, "\nblocked by unfinished tasks:\n")
		tasks := make([]string, 0, len(r.Blocked))
		for t := range r.Blocked {
			tasks = append(tasks, t)
		}
		sort.Slice(tasks, func(i, j int) bool { return r.Blocked[tasks[i]] > r.Blocked[tasks[j]] })
		for _, t := range tasks {
			fmt.Fprintf(w, "  %-8s %d cases\n", t, r.Blocked[t])
		}
	}
	if verbose {
		fmt.Fprintf(w, "\n%-24s pass/total\n", "kind")
		kinds := make([]string, 0, len(r.ByKind))
		for k := range r.ByKind {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		for _, k := range kinds {
			v := r.ByKind[k]
			fmt.Fprintf(w, "%-24s %d/%d\n", k, v[0], v[1])
		}
		fmt.Fprintf(w, "\nfailures (not blocked):\n")
		for _, o := range r.Outcomes {
			if !o.Pass && o.Blocked == "" {
				fmt.Fprintf(w, "  %s %-22s want %-22s got %s\n", o.Case.ID, o.Case.Kind, o.Case.Expect, o.Got)
			}
		}
	}
}

// Digest fingerprints the suite: ids, expectations and sources.
func Digest(cases []Case) string {
	h := sha256.New()
	for _, c := range cases {
		fmt.Fprintf(h, "%s\x00%s\x00%d\x00", c.ID, c.Expect, len(c.Src))
		h.Write(c.Src)
	}
	return hex.EncodeToString(h.Sum(nil))
}
