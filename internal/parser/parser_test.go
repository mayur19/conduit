package parser

import (
	"errors"
	"testing"

	"conduit/internal/ast"
	"conduit/internal/diag"
	"conduit/internal/notimpl"
	"conduit/internal/source"
)

func TestSchema(t *testing.T) {
	f, err := ParseFile([]byte(`schema Order xml root "order" {
  field id: int @attr("id")
  field entries: list<Line>? @path("lines/line");
  field note: string
}`))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Decls[0].(*ast.SchemaDecl)
	if s.Name.Name != "Order" || s.Format.Name != "xml" || s.Root.Val != "order" || len(s.Fields) != 3 {
		t.Fatalf("bad schema %+v", s)
	}
	e := s.Fields[1]
	if e.Type.Name.Name != "list" || e.Type.Args[0].Name.Name != "Line" || !e.Type.Optional {
		t.Fatalf("bad type %+v", e.Type)
	}
	if e.Annots[0].Name.Name != "path" || e.Annots[0].Args[0].(*ast.StrLit).Val != "lines/line" {
		t.Fatalf("bad annotation %+v", e.Annots[0])
	}
}

func TestMapIsPlanned(t *testing.T) {
	_, err := ParseFile([]byte("schema A json { field id: int }\nmap m(a: A) -> A { emit a }"))
	if notimpl.Task(err) != "CD-201" {
		t.Fatalf("got %v", err)
	}
}

func TestSyntaxErrors(t *testing.T) {
	cases := []struct {
		src  string
		code diag.Code
		pos  source.Pos
	}{
		{"schema A yaml {}", diag.UnknownFormat, source.Pos{Line: 1, Col: 10}},
		{"schema A json { field x int }", diag.ExpectedToken, source.Pos{Line: 1, Col: 25}},
		{"schema A json { field : int }", diag.ExpectedIdent, source.Pos{Line: 1, Col: 23}},
		{"schema A json { let x = 1 }", diag.ExpectedToken, source.Pos{Line: 1, Col: 17}},
		{"schema A json {\n  field x: int", diag.UnclosedDelimiter, source.Pos{Line: 1, Col: 15}},
		{"schema A json { field x: int @path(\"a\" }", diag.ExpectedToken, source.Pos{Line: 1, Col: 40}},
		{"emit x", diag.UnexpectedToken, source.Pos{Line: 1, Col: 1}},
		{"schema A json { field order: int }", diag.ExpectedIdent, source.Pos{Line: 1, Col: 23}},
	}
	for _, c := range cases {
		_, err := ParseFile([]byte(c.src))
		var d *diag.Diagnostic
		if !errors.As(err, &d) {
			t.Errorf("%q: got %v", c.src, err)
			continue
		}
		if d.Code != c.code || d.Pos != c.pos {
			t.Errorf("%q: got %s %s want %s %s", c.src, d.Code, d.Pos, c.code, c.pos)
		}
	}
}

func TestExprShapes(t *testing.T) {
	cases := map[string]string{
		"1 + 2 * 3":            "(1 + (2 * 3))",
		"a ?? b ?? c":          "(a ?? (b ?? c))",
		"not a == b":           "(not (a == b))",
		"a or b and c":         "(a or (b and c))",
		"-x.y[0]":              "(-x.y[0])",
		"f(a, b,)":             "f(a, b)",
		"[x for x in xs if x]": "[x for x in xs if x]",
		"{a: 1, b: [1, 2]}":    "{a: 1, b: [1, 2]}",
		"(a, b) => a + b":      "((a, b) => (a + b))",
		"i => i.qty":           "((i) => i.qty)",
		"if a then 1 else 2":   "(if a then 1 else 2)",
		"a ++ b ++ c":          "((a ++ b) ++ c)",
		"(1)":                  "1",
	}
	for src, want := range cases {
		x, err := ParseExpr([]byte(src))
		if err != nil {
			t.Errorf("%q: %v", src, err)
			continue
		}
		if got := show(x); got != want {
			t.Errorf("%q: got %s want %s", src, got, want)
		}
	}
}

func TestExprErrors(t *testing.T) {
	cases := []struct {
		src  string
		code diag.Code
		pos  source.Pos
	}{
		{"1 < 2 < 3", diag.ChainedComparison, source.Pos{Line: 1, Col: 7}},
		{"* 2", diag.ExpectedExpr, source.Pos{Line: 1, Col: 1}},
		{"(1 + 2", diag.UnclosedDelimiter, source.Pos{Line: 1, Col: 1}},
		{"f(1,\n2", diag.UnclosedDelimiter, source.Pos{Line: 1, Col: 2}},
		{"a.1", diag.ExpectedIdent, source.Pos{Line: 1, Col: 3}},
		{"if a then b", diag.ExpectedToken, source.Pos{Line: 1, Col: 12}},
	}
	for _, c := range cases {
		_, err := ParseExpr([]byte(c.src))
		var d *diag.Diagnostic
		if !errors.As(err, &d) {
			t.Errorf("%q: got %v", c.src, err)
			continue
		}
		if d.Code != c.code || d.Pos != c.pos {
			t.Errorf("%q: got %s %s want %s %s", c.src, d.Code, d.Pos, c.code, c.pos)
		}
	}
}

func TestCallMustStayOnLine(t *testing.T) {
	_, err := ParseExpr([]byte("f\n(1)"))
	var d *diag.Diagnostic
	if !errors.As(err, &d) || d.Code != diag.UnexpectedToken || d.Pos != (source.Pos{Line: 2, Col: 1}) {
		t.Fatalf("got %v", err)
	}
}
