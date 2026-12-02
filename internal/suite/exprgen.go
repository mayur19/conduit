package suite

import (
	"fmt"
	"strings"

	"conduit/internal/rng"
)

// ExprGen generates well-typed expressions over the input record r and the
// let bindings made so far. Every compound expression is parenthesised, so
// the text never depends on operator precedence.
type ExprGen struct {
	r      *rng.R
	m      *Model
	byType map[string][]string
	// Diff is set by the cross-check runner: expressions there must not
	// depend on lets and must not divide.
	Diff bool
}

func newExprGen(r *rng.R, m *Model) *ExprGen {
	g := &ExprGen{r: r, m: m, byType: map[string][]string{}}
	for _, f := range m.InFields {
		switch f.typ {
		case "int", "decimal", "string", "bool":
			g.byType[f.typ] = append(g.byType[f.typ], "r."+f.name)
		}
	}
	return g
}

func (g *ExprGen) bind(name, typ string) { g.byType[typ] = append(g.byType[typ], name) }

var stringLits = []string{`"north"`, `"a-b"`, `"café"`, `"tab\tsep"`, `"q\"uote"`,
	`"x"`, `""`, `"line\nbreak"`, `"\u{e9}t\u{e9}"`, `"Zone 7"`, `"  padded  "`, `"ünï"`}

func (g *ExprGen) leaf(t string) string {
	if vs := g.byType[t]; len(vs) > 0 && g.r.Chance(60) {
		return rng.Pick(g.r, vs)
	}
	switch t {
	case "int":
		if g.Diff && g.r.Chance(8) {
			// Large values so the corpus also covers integer overflow.
			return rng.Pick(g.r, []string{"9223372036854775807", "4611686018427387904", "3037000500"})
		}
		return fmt.Sprint(g.r.Range(0, 500))
	case "decimal":
		return fmt.Sprintf("%d.%02d", g.r.Range(0, 999), g.r.Intn(100))
	case "string":
		return rng.Pick(g.r, stringLits)
	}
	return rng.Pick(g.r, []string{"true", "false"})
}

// Expr returns an expression of type t ("int", "decimal", "string" or "bool").
func (g *ExprGen) Expr(t string, depth int) string {
	if depth <= 0 || g.r.Chance(30) {
		return g.leaf(t)
	}
	d := depth - 1
	m := g.m
	switch t {
	case "int":
		opts := []func() string{
			func() string { return fmt.Sprintf("(%s + %s)", g.Expr("int", d), g.Expr("int", d)) },
			func() string { return fmt.Sprintf("(%s - %s)", g.Expr("int", d), g.Expr("int", d)) },
			func() string { return fmt.Sprintf("(%s * %s)", g.Expr("int", d), g.Expr("int", d)) },
			func() string { return fmt.Sprintf("(%s %% 7)", g.Expr("int", d)) },
			func() string { return fmt.Sprintf("len(%s)", g.Expr("string", d)) },
			func() string {
				return fmt.Sprintf("(if %s then %s else %s)", g.Expr("bool", d), g.Expr("int", d), g.Expr("int", d))
			},
		}
		if m.HasItems {
			opts = append(opts, func() string { return "count(r.items)" },
				func() string { return "sum(r.items, i => i.qty)" })
		}
		if m.HasTags {
			opts = append(opts, func() string { return "count(r.tags)" })
		}
		return rng.Pick(g.r, opts)()
	case "decimal":
		opts := []func() string{
			func() string { return fmt.Sprintf("(%s + %s)", g.Expr("decimal", d), g.Expr("decimal", d)) },
			func() string { return fmt.Sprintf("(%s - %s)", g.Expr("decimal", d), g.Expr("int", d)) },
			func() string { return fmt.Sprintf("(%s * %s)", g.Expr("decimal", d), g.Expr("int", d)) },
			func() string { return fmt.Sprintf("round(%s, %d)", g.Expr("decimal", d), g.r.Range(0, 3)) },
			func() string { return fmt.Sprintf("dec(%s)", g.Expr("int", d)) },
		}
		if !g.Diff {
			opts = append(opts, func() string { return fmt.Sprintf("(%s / 4)", g.Expr("decimal", d)) })
		}
		if m.HasItems {
			opts = append(opts, func() string { return "sum(r.items, i => (i.price * i.qty))" })
		}
		return rng.Pick(g.r, opts)()
	case "string":
		opts := []func() string{
			func() string { return fmt.Sprintf("(%s ++ %s)", g.Expr("string", d), g.Expr("string", d)) },
			func() string { return fmt.Sprintf("upper(%s)", g.Expr("string", d)) },
			func() string { return fmt.Sprintf("lower(%s)", g.Expr("string", d)) },
			func() string { return fmt.Sprintf("trim(%s)", g.Expr("string", d)) },
			func() string { return fmt.Sprintf("str(%s)", g.Expr("int", d)) },
			func() string { return fmt.Sprintf("str(%s)", g.Expr("decimal", d)) },
		}
		if m.HasNote {
			opts = append(opts, func() string { return `(r.note ?? "none")` })
		}
		return rng.Pick(g.r, opts)()
	}
	opts := []func() string{
		func() string { return fmt.Sprintf("(%s < %s)", g.Expr("int", d), g.Expr("int", d)) },
		func() string { return fmt.Sprintf("(%s >= %s)", g.Expr("decimal", d), g.Expr("int", d)) },
		func() string { return fmt.Sprintf("(%s == %s)", g.Expr("string", d), g.Expr("string", d)) },
		func() string { return fmt.Sprintf("(%s and %s)", g.Expr("bool", d), g.Expr("bool", d)) },
		func() string { return fmt.Sprintf("(%s or %s)", g.Expr("bool", d), g.Expr("bool", d)) },
		func() string { return fmt.Sprintf("(not %s)", g.Expr("bool", d)) },
		func() string { return fmt.Sprintf("contains(%s, %q)", g.Expr("string", d), "a") },
	}
	return rng.Pick(g.r, opts)()
}

// valueOf returns an expression of the output field type t.
func (g *ExprGen) valueOf(t string, depth int) string {
	switch t {
	case "decimal":
		if g.r.Chance(20) {
			return g.Expr("int", depth) // int widens to decimal
		}
	case "list<string>":
		if g.r.Chance(50) {
			return "[i.sku for i in r.items if (i.qty > 1)]"
		}
		return "[i.sku for i in r.items]"
	case "string?":
		if g.r.Chance(30) {
			return "null"
		}
		return g.Expr("string", depth)
	}
	return g.Expr(t, depth)
}

// Record returns an input record literal matching the model, used as the
// value of r by the cross-check runner.
func (g *ExprGen) Record() string {
	var parts []string
	for _, f := range g.m.InFields {
		parts = append(parts, f.name+": "+g.valueLit(f.typ))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func (g *ExprGen) valueLit(t string) string {
	switch t {
	case "int":
		return fmt.Sprint(g.r.Range(0, 100000))
	case "decimal":
		return fmt.Sprintf("%d.%02d", g.r.Range(0, 99999), g.r.Intn(100))
	case "string":
		return rng.Pick(g.r, stringLits)
	case "bool":
		return rng.Pick(g.r, []string{"true", "false"})
	case "string?":
		if g.r.Chance(40) {
			return "null"
		}
		return rng.Pick(g.r, stringLits)
	case "list<string>":
		n := g.r.Range(0, 4)
		xs := make([]string, n)
		for i := range xs {
			xs[i] = rng.Pick(g.r, stringLits)
		}
		return "[" + strings.Join(xs, ", ") + "]"
	}
	// list<Item>
	n := g.r.Range(0, 5)
	xs := make([]string, n)
	for i := range xs {
		xs[i] = fmt.Sprintf("{sku: \"S%03d\", qty: %d, price: %d.%02d}", g.r.Intn(1000), g.r.Range(0, 9), g.r.Range(0, 99), g.r.Intn(100))
	}
	return "[" + strings.Join(xs, ", ") + "]"
}

// NewDiffGen returns the model and expression generator for cross-check
// item i: a random input schema (no lets) and a generator that never
// divides, so every expression has a defined result or a runtime error that
// both evaluators must agree on.
func NewDiffGen(seed uint64, i int) (*Model, *ExprGen) {
	r := rng.Derive(seed, uint64(i))
	m := newModel(r, i+1, need{})
	g := newExprGen(r, m)
	g.Diff = true
	return m, g
}

// Rand exposes the generator's random source to callers that need to make
// further choices for the same item.
func (g *ExprGen) Rand() *rng.R { return g.r }
