// Package xcheck cross-checks the bytecode engine against the reference
// interpreter on seeded random expressions (docs/TESTING.md §3). Each item
// is an input record r and an expression over it; both evaluators must
// produce the same canonical value or the same runtime error code.
package xcheck

import (
	"errors"
	"fmt"
	"sort"

	"conduit/internal/compile"
	"conduit/internal/notimpl"
	"conduit/internal/parser"
	"conduit/internal/refinterp"
	"conduit/internal/rng"
	"conduit/internal/suite"
	"conduit/internal/vm"
)

// Seed and Count fix the cross-check corpus.
const (
	Seed  = 4104
	Count = 3000
)

// Item is one cross-check case.
type Item struct {
	ID     string
	Type   string // static type of Expr
	Record string // value of r as a record literal
	Expr   string
}

// Items returns the corpus.
func Items(seed uint64, n int) []Item {
	items := make([]Item, n)
	types := []string{"int", "decimal", "string", "bool"}
	for i := range items {
		_, g := suite.NewDiffGen(seed, i)
		t := rng.Pick(g.Rand(), types)
		items[i] = Item{
			ID:     fmt.Sprintf("x%04d", i+1),
			Type:   t,
			Record: g.Record(),
			Expr:   g.Expr(t, g.Rand().Range(3, 5)),
		}
	}
	return items
}

// Reference evaluates an item with the reference interpreter and returns
// the canonical result: a value, or "error R00x".
func Reference(it Item) (string, error) {
	rec, err := parser.ParseExpr([]byte(it.Record))
	if err != nil {
		return "", fmt.Errorf("%s: record: %w", it.ID, err)
	}
	x, err := parser.ParseExpr([]byte(it.Expr))
	if err != nil {
		return "", fmt.Errorf("%s: expr: %w", it.ID, err)
	}
	env := refinterp.NewEnv(nil)
	rv, err := refinterp.Eval(rec, env)
	if err != nil {
		return "", fmt.Errorf("%s: record: %w", it.ID, err)
	}
	env.Set("r", rv)
	v, err := refinterp.Eval(x, env)
	if err != nil {
		var re *refinterp.RuntimeError
		if errors.As(err, &re) && re.Code != refinterp.RType {
			return "error " + re.Code, nil
		}
		return "", fmt.Errorf("%s: %w", it.ID, err)
	}
	return refinterp.Canonical(v), nil
}

// Engine evaluates an item with the compiler and bytecode machine.
func Engine(it Item) (string, error) {
	x, err := parser.ParseExpr([]byte(it.Expr))
	if err != nil {
		return "", err
	}
	prog, err := compile.CompileExpr(x, "r")
	if err != nil {
		return "", err
	}
	m, err := vm.New(prog)
	if err != nil {
		return "", err
	}
	return m.EvalCanonical(it.Record)
}

// Report summarises a run.
type Report struct {
	Total         int
	RefValues     int // reference produced a value
	RefRuntimeErr int // reference produced a runtime error code
	RefBroken     []string
	Pass          int
	Mismatch      []string
	Blocked       map[string]int
}

// Run evaluates every item with both evaluators.
func Run(items []Item) Report {
	rep := Report{Blocked: map[string]int{}}
	for _, it := range items {
		rep.Total++
		want, err := Reference(it)
		if err != nil {
			rep.RefBroken = append(rep.RefBroken, err.Error())
			continue
		}
		if len(want) > 6 && want[:6] == "error " {
			rep.RefRuntimeErr++
		} else {
			rep.RefValues++
		}
		got, err := Engine(it)
		switch {
		case notimpl.Is(err):
			rep.Blocked[notimpl.Task(err)]++
		case err != nil:
			rep.Mismatch = append(rep.Mismatch, fmt.Sprintf("%s: engine error %v", it.ID, err))
		case got != want:
			rep.Mismatch = append(rep.Mismatch, fmt.Sprintf("%s: want %s got %s", it.ID, want, got))
		default:
			rep.Pass++
		}
	}
	return rep
}

// Lines returns the report as printable lines.
func (r Report) Lines() []string {
	out := []string{
		fmt.Sprintf("cross-check (engine vs reference): %d/%d pass", r.Pass, r.Total),
		fmt.Sprintf("reference: %d values, %d runtime errors, %d broken", r.RefValues, r.RefRuntimeErr, len(r.RefBroken)),
	}
	tasks := make([]string, 0, len(r.Blocked))
	for t := range r.Blocked {
		tasks = append(tasks, t)
	}
	sort.Strings(tasks)
	for _, t := range tasks {
		out = append(out, fmt.Sprintf("blocked by %s: %d items", t, r.Blocked[t]))
	}
	for i, m := range r.Mismatch {
		if i == 20 {
			out = append(out, fmt.Sprintf("... %d more mismatches", len(r.Mismatch)-20))
			break
		}
		out = append(out, "mismatch "+m)
	}
	for _, b := range r.RefBroken {
		out = append(out, "reference broken: "+b)
	}
	return out
}
