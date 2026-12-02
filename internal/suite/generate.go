package suite

import (
	"fmt"

	"conduit/internal/diag"
	"conduit/internal/rng"
)

// kindSpec is one way of breaking a program, or "accept".
type kindSpec struct {
	name string
	code diag.Code
	nd   need
}

// Kinds lists every generated reject kind with the code it must produce.
var Kinds = []kindSpec{
	{"lex-char", diag.UnexpectedChar, need{}},
	{"lex-nonascii-ident", diag.UnexpectedChar, need{}},
	{"lex-unterminated-string", diag.UnterminatedString, need{}},
	{"lex-escape", diag.InvalidEscape, need{}},
	{"lex-number", diag.MalformedNumber, need{}},
	{"lex-block-comment", diag.UnterminatedBlock, need{}},
	{"lex-utf8", diag.InvalidUTF8, need{}},

	{"parse-let-name", diag.ExpectedIdent, need{}},
	{"parse-field-name", diag.ExpectedIdent, need{}},
	{"parse-expr", diag.ExpectedExpr, need{}},
	{"parse-field-colon", diag.ExpectedToken, need{}},
	{"parse-map-arrow", diag.ExpectedToken, need{}},
	{"parse-unclosed", diag.UnclosedDelimiter, need{}},
	{"parse-format", diag.UnknownFormat, need{}},
	{"parse-chain", diag.ChainedComparison, need{}},
	{"parse-stray", diag.UnexpectedToken, need{}},

	{"res-dup-decl", diag.DuplicateDecl, need{}},
	{"res-dup-field", diag.DuplicateField, need{}},
	{"res-unknown-type", diag.UnknownType, need{}},
	{"res-unknown-let-type", diag.UnknownType, need{}},
	{"res-unknown-annot", diag.UnknownAnnotation, need{}},
	{"res-annot-format", diag.AnnotationFormat, need{}},
	{"res-path", diag.InvalidPath, need{fmt: "xml"}},
	{"res-csv-list", diag.CSVNotScalar, need{fmt: "csv"}},
	{"res-annot-args", diag.AnnotationArgs, need{}},
	{"res-missing-annot", diag.MissingAnnotation, need{notJSON: true}},

	{"ty-undefined", diag.UndefinedName, need{}},
	{"ty-dup-let", diag.DuplicateBinding, need{}},
	{"ty-let-param", diag.DuplicateBinding, need{}},
	{"ty-let-mismatch", diag.TypeMismatch, need{}},
	{"ty-arg-mismatch", diag.TypeMismatch, need{}},
	{"ty-unknown-field", diag.UnknownField, need{}},
	{"ty-lambda-field", diag.UnknownField, need{items: true}},
	{"ty-argc", diag.ArgCount, need{}},
	{"ty-operands", diag.BadOperands, need{}},
	{"ty-optional", diag.OptionalUse, need{note: true}},
	{"ty-missing-out", diag.MissingOutputField, need{}},
	{"ty-extra-out", diag.ExtraOutputField, need{}},
	{"ty-cond", diag.ConditionNotBool, need{}},
	{"ty-emit-scalar", diag.EmitNotRecord, need{}},
	{"ty-not-list", diag.NotIterable, need{}},
	{"ty-lambda-arity", diag.LambdaArity, need{items: true}},
	{"ty-unknown-fn", diag.UnknownFunction, need{}},
	{"ty-compare", diag.IncomparableTypes, need{}},

	{"fl-unknown-map", diag.UnknownMap, need{}},
	{"fl-apply-mismatch", diag.ApplyMismatch, need{}},
	{"fl-no-read", diag.MissingRead, need{}},
	{"fl-no-write", diag.MissingWrite, need{}},
	{"fl-write-format", diag.WriteFormat, need{}},
	{"fl-parallel", diag.ParallelRange, need{}},
	{"fl-no-each", diag.MissingEach, need{fmt: "xml"}},
	{"fl-read-format", diag.ReadFormat, need{}},
}

// RejectShare is the fraction (in percent) of generated cases that are
// rejects; the rest are accepted programs.
const RejectShare = 68

// Generate returns n generated cases for seed. Case i depends only on
// (seed, i, its kind), so any case can be regenerated alone.
func Generate(seed uint64, n int) []Case {
	perKind := n * RejectShare / 100 / len(Kinds)
	plan := make([]string, 0, n)
	for _, k := range Kinds {
		for j := 0; j < perKind; j++ {
			plan = append(plan, k.name)
		}
	}
	for len(plan) < n {
		plan = append(plan, "accept")
	}
	rng.Shuffle(rng.New(seed), plan)
	cases := make([]Case, n)
	for i, k := range plan {
		cases[i] = generateOne(seed, i, k)
	}
	return cases
}

func specOf(kind string) kindSpec {
	for _, k := range Kinds {
		if k.name == kind {
			return k
		}
	}
	return kindSpec{name: "accept"}
}

type gen struct {
	r    *rng.R
	kind string
	m    *Model
	b    *builder
	eg   *ExprGen
	lets []string
}

func generateOne(seed uint64, i int, kind string) Case {
	r := rng.Derive(seed, uint64(i))
	spec := specOf(kind)
	m := newModel(r, i+1, spec.nd)
	g := &gen{r: r, kind: kind, m: m, b: newBuilder(m.CRLF), eg: newExprGen(r, m)}
	g.render()
	exp := Expect{Accept: true}
	if kind != "accept" {
		if !g.b.anchor.IsValid() {
			panic("suite: kind " + kind + " did not mark a position")
		}
		exp = Expect{Code: spec.code, Pos: g.b.anchor}
	}
	var src []byte
	if m.BOM {
		src = append(src, 0xEF, 0xBB, 0xBF)
	}
	src = append(src, headerPrefix+exp.String()...)
	if m.CRLF {
		src = append(src, '\r')
	}
	src = append(src, '\n')
	src = append(src, g.b.buf...)
	return Case{ID: fmt.Sprintf("g%04d", i+1), Kind: kind, Src: src, Expect: exp}
}

func (g *gen) is(kind string) bool { return g.kind == kind }

func (g *gen) pick(xs ...string) string { return rng.Pick(g.r, xs) }

func (g *gen) render() {
	b, m := g.b, g.m
	b.wf("# generated case %d", m.N)
	if g.is("lex-utf8") && g.r.Chance(50) {
		b.w(" note ")
		b.mark()
		b.rawByte(g.pick("\xff", "\xc0", "\xfe")[0])
		b.w(" end")
		g.kind = "lex-utf8-done"
	}
	b.nl()
	g.schemaIn()
	if g.is("parse-stray") {
		b.mark()
		b.w(g.pick("}", "let x = 1", "emit", "field x: int", "scheme X json {}"))
		b.nl()
	}
	if m.HasItems {
		g.schemaItem()
	}
	g.schemaOut()
	if g.is("res-dup-decl") {
		b.w("schema ")
		b.mark()
		b.w(m.Out + " json {")
		b.nl()
		b.w(m.Indent + "field z: int")
		b.nl()
		b.w("}")
		b.nl()
	}
	if m.Comments {
		b.w(g.pick("# mapping", "// maps one input record", "/* block comment */", "# café ünïcode"))
		b.nl()
	}
	g.mapDecl()
	g.flowDecl()
	if g.is("lex-block-comment") {
		b.mark()
		b.w("/* unfinished note")
		b.nl()
		b.w("still inside")
		b.nl()
	}
}

func (g *gen) schemaIn() {
	b, m := g.b, g.m
	b.w("schema " + m.In + " ")
	if g.is("parse-format") {
		b.mark()
		b.w(g.pick("yaml", "toml", "JSON", "text", "csv2", "html"))
	} else {
		b.w(m.InFmt)
	}
	if m.InFmt == "xml" {
		b.w(` root "rec"`)
	}
	b.w(" {")
	b.nl()
	for i, f := range m.InFields {
		g.inField(i == 1, f)
		if i == 1 && g.is("res-dup-field") {
			dup := field{name: f.name, typ: g.pick("int", "string", "decimal"), annot: dupLoc(m.InFmt, f.name)}
			b.w(m.Indent + "field ")
			b.mark()
			b.w(dup.name + ": " + dup.typ)
			if dup.annot != "" {
				b.w(" " + dup.annot)
			}
			b.nl()
		}
	}
	if g.is("res-csv-list") {
		b.w(m.Indent + "field tags: ")
		b.mark()
		b.w(`list<string> @col("tags")`)
		b.nl()
	}
	if g.is("res-missing-annot") {
		b.w(m.Indent + "field ")
		b.mark()
		b.w("extra_v: " + g.pick("int", "string", "decimal", "bool"))
		b.nl()
	}
	b.w("}")
	b.nl()
}

func dupLoc(format, name string) string {
	switch format {
	case "xml":
		return fmt.Sprintf("@path(%q)", name+"x")
	case "csv":
		return fmt.Sprintf("@col(%q)", name+"2")
	}
	return ""
}

// inField writes one input field; target is the field that kinds aimed at
// a schema field break.
func (g *gen) inField(target bool, f field) {
	b, m := g.b, g.m
	b.w(m.Indent + "field ")
	if target && g.is("parse-field-name") {
		b.mark()
		b.w(": " + f.typ)
		g.writeAnnots(target, f)
		b.nl()
		return
	}
	b.w(f.name)
	switch {
	case target && g.is("parse-field-colon"):
		b.w(" ")
		b.mark()
		b.w(f.typ)
	case target && g.is("res-unknown-type"):
		b.w(": ")
		b.mark()
		b.w(g.pick("integer", "text", "money", "String", "float", "number", "datetime", "Int"))
	default:
		b.w(": " + f.typ)
	}
	g.writeAnnots(target, f)
	if g.r.Chance(15) {
		b.w(";")
	}
	b.nl()
}

func (g *gen) writeAnnots(target bool, f field) {
	b, m := g.b, g.m
	switch {
	case target && g.is("res-annot-args"):
		b.w(" ")
		b.mark()
		switch m.InFmt {
		case "xml":
			b.w(g.pick("@path(3)", "@path()", `@path("a", "b")`, "@path(true)"))
		case "json":
			b.w(g.pick("@key(1)", "@key()", "@key(2.5)"))
		default:
			b.w(g.pick("@col()", `@index("a")`, "@index(1.5)", "@col(1)"))
		}
		return
	case target && g.is("res-path"):
		b.w(" @path(")
		b.mark()
		b.w(g.pick(`""`, `"/rec/x"`, `"a//b"`, `"a b"`, `"tags/"`, `"1abc"`))
		b.w(")")
		return
	}
	if f.annot != "" {
		b.w(" " + f.annot)
	}
	if target && g.is("res-unknown-annot") {
		b.w(" ")
		b.mark()
		b.w(g.pick(`@colum("x")`, `@pth("x")`, `@keyname("x")`, `@xpath("x")`))
	}
	if target && g.is("res-annot-format") {
		b.w(" ")
		b.mark()
		switch m.InFmt {
		case "json":
			b.w(g.pick(`@attr("x")`, `@col("x")`, `@path("x")`))
		case "xml":
			b.w(g.pick(`@col("x")`, `@key("x")`, `@index(0)`))
		default:
			b.w(g.pick(`@path("x")`, `@attr("x")`, `@key("x")`))
		}
	}
}

func (g *gen) schemaItem() {
	b, m := g.b, g.m
	b.w("schema " + m.Item + " " + m.InFmt + " {")
	b.nl()
	for _, f := range m.ItemFields {
		b.w(m.Indent + "field " + f.name + ": " + f.typ)
		if f.annot != "" {
			b.w(" " + f.annot)
		}
		b.nl()
	}
	b.w("}")
	b.nl()
}

func (g *gen) schemaOut() {
	b, m := g.b, g.m
	b.w("schema " + m.Out + " " + m.OutFmt + " {")
	b.nl()
	for _, f := range m.OutFields {
		b.w(m.Indent + "field " + f.name + ": " + f.typ)
		if f.annot != "" {
			b.w(" " + f.annot)
		}
		b.nl()
	}
	b.w("}")
	b.nl()
}

func (g *gen) mapDecl() {
	b, m := g.b, g.m
	b.wf("map %s(r: %s) ", m.Map, m.In)
	if g.is("parse-map-arrow") {
		b.mark()
		b.w(m.Out)
	} else {
		b.w("-> " + m.Out)
	}
	b.w(" {")
	b.nl()
	n := g.r.Range(1, 4)
	for k := 1; k <= n; k++ {
		t := rng.Pick(g.r, scalarTypes)
		name := fmt.Sprintf("a%d", k)
		e := g.eg.Expr(t, g.r.Range(1, 3))
		b.w(m.Indent + "let " + name)
		if g.r.Chance(25) {
			b.w(": " + t)
		}
		b.w(" = " + e)
		b.nl()
		g.eg.bind(name, t)
		g.lets = append(g.lets, name)
	}
	g.injectLet()
	g.emit()
	b.w("}")
	b.nl()
}

// injectLet writes the extra, broken let line used by most body kinds.
func (g *gen) injectLet() {
	b, m := g.b, g.m
	start := func(s string) { b.w(m.Indent + s) }
	switch g.kind {
	case "lex-char":
		start("let v9 = ")
		b.mark()
		b.w(g.pick("$", "`", "~", "!", "&", "|", "^", "'", `\`) + "1")
	case "lex-nonascii-ident":
		start("let v")
		b.mark()
		b.w(g.pick("é", "ß", "π", "ж", "ñ") + " = 1")
	case "lex-unterminated-string":
		start("let v9 = ")
		b.mark()
		b.w(`"open text`)
	case "lex-escape":
		start(`let v9 = "ab`)
		b.mark()
		b.w(g.pick(`\q"`, `\x41"`, `\u{110000}"`, `\u{D800}"`, `\u41"`, `\u{}"`, `\'"`, `\u{1234567}"`))
	case "lex-number":
		start("let v9 = ")
		b.mark()
		b.w(g.pick("12.", "007", "12ab", "1.2.3", "3.x", "99999999999999999999", "0.1234567890123456789"))
	case "lex-utf8":
		start(`let v9 = "ab`)
		b.mark()
		b.rawByte(0xFE)
		b.w(`"`)
	case "parse-let-name":
		start("let ")
		b.mark()
		b.w("= 5")
	case "parse-expr":
		start("let v9 = ")
		b.mark()
		b.w(g.pick("* 2", ")", ", 3", "]", "=> 1"))
	case "parse-chain":
		start("let v9 = ")
		switch g.r.Intn(3) {
		case 0:
			b.w("(1 < 2 ")
			b.mark()
			b.w("< 3)")
		case 1:
			b.w("(r.id == 1 ")
			b.mark()
			b.w("== 2)")
		default:
			b.w("(1 <= 2 ")
			b.mark()
			b.w(">= 0)")
		}
	case "res-unknown-let-type":
		start("let v9: ")
		b.mark()
		b.w(g.pick("number", "Int", "float", "money") + " = 1")
	case "ty-undefined":
		start("let v9 = ")
		switch g.r.Intn(4) {
		case 0:
			b.w("(")
			b.mark()
			b.w("missing_total + 1)")
		case 1:
			b.mark()
			b.w("rr.id")
		case 2:
			b.w("upper(")
			b.mark()
			b.w("nam)")
		default:
			b.mark()
			b.w(m.InFields[1].name)
		}
	case "ty-dup-let":
		start("let ")
		b.mark()
		b.w(rng.Pick(g.r, g.lets) + " = 1")
	case "ty-let-param":
		start("let ")
		b.mark()
		b.w("r = 1")
	case "ty-let-mismatch":
		switch g.r.Intn(4) {
		case 0:
			start("let v9: int = ")
			b.mark()
			b.w(`"text"`)
		case 1:
			start("let v9: string = ")
			b.mark()
			b.w("12")
		case 2:
			start("let v9: bool = ")
			b.mark()
			b.w("1.5")
		default:
			start("let v9: int = ")
			b.mark()
			b.w("2.5")
		}
	case "ty-arg-mismatch":
		start("let v9 = ")
		switch g.r.Intn(5) {
		case 0:
			b.w("upper(")
			b.mark()
			b.w("42)")
		case 1:
			b.w("len(")
			b.mark()
			b.w("true)")
		case 2:
			b.w("round(")
			b.mark()
			b.w(`"x", 2)`)
		case 3:
			b.w(`contains("abc", `)
			b.mark()
			b.w("5)")
		default:
			b.w("count(")
			b.mark()
			b.w("r.id)")
		}
	case "ty-unknown-field":
		start("let v9 = r.")
		b.mark()
		b.w(g.pick("nosuch", "Id", "amount_x", "items2"))
	case "ty-lambda-field":
		start("let v9 = sum(r.items, i => i.")
		b.mark()
		b.w(g.pick("weightx", "cost", "SKU") + ")")
	case "ty-argc":
		start("let v9 = ")
		b.mark()
		b.w(g.pick(`upper("a", "b")`, "round(1.5)", "count()", "len()", `trim("a", "b")`))
	case "ty-operands":
		start("let v9 = ")
		switch g.r.Intn(6) {
		case 0:
			b.w(`("a" `)
			b.mark()
			b.w("* 2)")
		case 1:
			b.w("(true ")
			b.mark()
			b.w("+ 1)")
		case 2:
			b.w("(1 ")
			b.mark()
			b.w("++ 2)")
		case 3:
			b.w("(1.5 ")
			b.mark()
			b.w("% 2)")
		case 4:
			b.w("(")
			b.mark()
			b.w(`-"x")`)
		default:
			b.w("(1 ")
			b.mark()
			b.w("and true)")
		}
	case "ty-optional":
		start("let v9 = ")
		switch g.r.Intn(4) {
		case 0:
			b.w("upper(")
			b.mark()
			b.w("r.note)")
		case 1:
			b.w("len(")
			b.mark()
			b.w("r.note)")
		case 2:
			b.w("(")
			b.mark()
			b.w(`r.note ++ "x")`)
		default:
			b.w(`("x" ++ `)
			b.mark()
			b.w("r.note)")
		}
	case "ty-cond":
		start("let v9 = (if ")
		b.mark()
		b.w(g.pick("5", `"yes"`, "r.id", "2.5") + " then 1 else 2)")
	case "ty-not-list":
		start("let v9 = ")
		switch g.r.Intn(3) {
		case 0:
			b.w("[x for x in ")
			b.mark()
			b.w("r.id]")
		case 1:
			b.w("[x for x in ")
			b.mark()
			b.w(`"abc"]`)
		default:
			b.w("count([x for x in ")
			b.mark()
			b.w("r.id])")
		}
	case "ty-lambda-arity":
		start("let v9 = sum(r.items, ")
		b.mark()
		b.w(g.pick("(a, b) => a.qty)", "(a, b, c) => 1)"))
	case "ty-unknown-fn":
		start("let v9 = ")
		b.mark()
		b.w(g.pick("frobnicate(1)", `uppercase("a")`, "Sum(1)", `size("x")`))
	case "ty-compare":
		start("let v9 = ")
		switch g.r.Intn(4) {
		case 0:
			b.w("(r.id ")
			b.mark()
			b.w(`== "7")`)
		case 1:
			b.w(`("a" `)
			b.mark()
			b.w("< 3)")
		case 2:
			b.w("(true ")
			b.mark()
			b.w("> false)")
		default:
			b.w("(1.5 ")
			b.mark()
			b.w(`!= "x")`)
		}
	default:
		return
	}
	b.nl()
}

func (g *gen) emit() {
	b, m := g.b, g.m
	ind := m.Indent
	if m.IfSkip {
		b.w(ind + "if " + g.eg.Expr("bool", 2) + " {")
		b.nl()
		ind += m.Indent
	}
	b.w(ind + "emit ")
	if g.is("ty-emit-scalar") {
		b.mark()
		b.w(g.pick("42", `"done"`, "r.id", "[1, 2]", "true"))
		b.nl()
	} else {
		g.record(ind)
	}
	if m.IfSkip {
		b.w(m.Indent + "} else {")
		b.nl()
		b.w(m.Indent + m.Indent + "skip")
		b.nl()
		b.w(m.Indent + "}")
		b.nl()
	}
}

func (g *gen) record(ind string) {
	b, m := g.b, g.m
	drop, extraAt := -1, -1
	if g.is("ty-missing-out") {
		var required []int
		for j, f := range m.OutFields {
			if f.typ != "string?" {
				required = append(required, j)
			}
		}
		drop = rng.Pick(g.r, required)
		b.mark()
	}
	if g.is("ty-extra-out") {
		extraAt = g.r.Intn(len(m.OutFields))
	}
	b.w("{")
	b.nl()
	for j, f := range m.OutFields {
		if j == extraAt {
			b.w(ind + m.Indent)
			b.mark()
			b.w(g.pick("extra", "bonus", "Id", "lbl", "ident") + ": 1,")
			b.nl()
		}
		if j == drop || (f.typ == "string?" && g.r.Chance(40)) {
			continue
		}
		b.w(ind + m.Indent + f.name + ": " + g.eg.valueOf(f.typ, 2) + ",")
		b.nl()
	}
	b.w(ind + "}")
	b.nl()
}

func (g *gen) flowDecl() {
	b, m := g.b, g.m
	ind := m.Indent
	b.w("flow ")
	if g.is("fl-no-read") || g.is("fl-no-write") {
		b.mark()
	}
	b.w(m.Flow + " ")
	if g.is("parse-unclosed") {
		b.mark()
	}
	b.w("{")
	b.nl()
	if !g.is("fl-no-read") {
		g.readStep(ind)
	}
	if m.Parallel > 0 || g.is("fl-parallel") {
		b.w(ind + "parallel ")
		if g.is("fl-parallel") {
			b.mark()
			b.w(g.pick("0", "65", "100", "1000"))
		} else {
			b.wf("%d", m.Parallel)
		}
		b.nl()
	}
	b.w(ind + "apply ")
	if g.is("fl-unknown-map") {
		b.mark()
		b.w(m.Map + "x")
	} else {
		b.w(m.Map)
	}
	b.nl()
	if g.is("fl-apply-mismatch") {
		b.w(ind + "apply ")
		b.mark()
		b.w(m.Map)
		b.nl()
	}
	if !g.is("fl-no-write") {
		f := m.OutFmt
		b.w(ind + "write ")
		if g.is("fl-write-format") {
			b.mark()
			f = map[string]string{"json": "csv", "csv": "json"}[f]
		}
		if f == "json" {
			b.w(`json lines "out.ndjson"`)
		} else {
			b.w(`csv "out.csv"`)
		}
		b.nl()
	}
	if !g.is("parse-unclosed") {
		b.w("}")
		b.nl()
	}
}

func (g *gen) readStep(ind string) {
	b, m := g.b, g.m
	f := m.InFmt
	if g.is("fl-read-format") {
		var others []string
		for _, o := range []string{"json", "xml", "csv"} {
			if o != f {
				others = append(others, o)
			}
		}
		f = rng.Pick(g.r, others)
	}
	b.w(ind)
	if g.is("fl-no-each") {
		b.mark()
	}
	b.w("read ")
	if g.is("fl-read-format") {
		b.mark()
	}
	switch f {
	case "json":
		b.w(`json lines "in.ndjson"`)
	case "xml":
		b.w(`xml "in.xml"`)
		if !g.is("fl-no-each") {
			b.w(` each "rec"`)
		}
	default:
		b.w(`csv "in.csv"`)
	}
	b.w(" as " + m.In)
	b.nl()
}
