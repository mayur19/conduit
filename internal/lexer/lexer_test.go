package lexer

import (
	"testing"

	"conduit/internal/diag"
	"conduit/internal/source"
)

func kinds(t *testing.T, src string) []Kind {
	t.Helper()
	toks, d := Tokenize([]byte(src))
	if d != nil {
		t.Fatalf("%q: %v", src, d)
	}
	ks := make([]Kind, len(toks))
	for i, tk := range toks {
		ks[i] = tk.Kind
	}
	return ks
}

func TestTokens(t *testing.T) {
	got := kinds(t, `schema A json { field x: list<int>? @path("a/b") }`)
	want := []Kind{KwSchema, Ident, Ident, LBrace, KwField, Ident, Colon, Ident, Lt, Ident, Gt, Question, At, Ident, LParen, String, RParen, RBrace, EOF}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: got %v want %v", i, got[i], want[i])
		}
	}
}

func TestOperators(t *testing.T) {
	got := kinds(t, "a ?? b -> => ++ == != <= >= < > = + - * / %")
	want := []Kind{Ident, QQ, Ident, Arrow, FatArrow, Concat, Eq, Neq, Le, Ge, Lt, Gt, Assign, Plus, Minus, Star, Slash, Percent, EOF}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d: got %v want %v", i, got[i], want[i])
		}
	}
}

func TestPositions(t *testing.T) {
	src := "\xEF\xBB\xBFlet\r\n\tx = \"é\" # c\r  y"
	toks, d := Tokenize([]byte(src))
	if d != nil {
		t.Fatal(d)
	}
	want := []source.Pos{{Line: 1, Col: 1}, {Line: 2, Col: 2}, {Line: 2, Col: 4}, {Line: 2, Col: 6}, {Line: 3, Col: 3}}
	for i, p := range want {
		if toks[i].Pos != p {
			t.Errorf("token %d (%s): pos %v want %v", i, toks[i].Raw, toks[i].Pos, p)
		}
	}
	if toks[3].Val != "é" {
		t.Errorf("string value %q", toks[3].Val)
	}
}

func TestStringEscapes(t *testing.T) {
	toks, d := Tokenize([]byte(`"a\"b\\c\n\t\r\u{1F600}\u{e9}"`))
	if d != nil {
		t.Fatal(d)
	}
	if want := "a\"b\\c\n\t\r\U0001F600é"; toks[0].Val != want {
		t.Fatalf("got %q want %q", toks[0].Val, want)
	}
}

func TestNumbers(t *testing.T) {
	for _, ok := range []string{"0", "7", "0.5", "12.50", "9223372036854775807", "0.123456789012345678"} {
		toks, d := Tokenize([]byte(ok))
		if d != nil || toks[0].Raw != ok {
			t.Errorf("%s: %v", ok, d)
		}
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		src  string
		code diag.Code
		pos  source.Pos
	}{
		{"let x = $", diag.UnexpectedChar, source.Pos{Line: 1, Col: 9}},
		{"x\n  é", diag.UnexpectedChar, source.Pos{Line: 2, Col: 3}},
		{"a \"open\nb", diag.UnterminatedString, source.Pos{Line: 1, Col: 3}},
		{`"ab\q"`, diag.InvalidEscape, source.Pos{Line: 1, Col: 4}},
		{`"\u{D800}"`, diag.InvalidEscape, source.Pos{Line: 1, Col: 2}},
		{`"\u{110000}"`, diag.InvalidEscape, source.Pos{Line: 1, Col: 2}},
		{`"\u{}"`, diag.InvalidEscape, source.Pos{Line: 1, Col: 2}},
		{"x 12.", diag.MalformedNumber, source.Pos{Line: 1, Col: 3}},
		{"007", diag.MalformedNumber, source.Pos{Line: 1, Col: 1}},
		{"12ab", diag.MalformedNumber, source.Pos{Line: 1, Col: 1}},
		{"1.2.3", diag.MalformedNumber, source.Pos{Line: 1, Col: 1}},
		{"9223372036854775808", diag.MalformedNumber, source.Pos{Line: 1, Col: 1}},
		{"0.1234567890123456789", diag.MalformedNumber, source.Pos{Line: 1, Col: 1}},
		{"a /* never", diag.UnterminatedBlock, source.Pos{Line: 1, Col: 3}},
		{"# ok\n# bad \xff", diag.InvalidUTF8, source.Pos{Line: 2, Col: 7}},
		{"\"ab\xfe\"", diag.InvalidUTF8, source.Pos{Line: 1, Col: 4}},
		{"a\xEF\xBB\xBF", diag.UnexpectedChar, source.Pos{Line: 1, Col: 2}},
		{"\"a\x01\"", diag.UnexpectedChar, source.Pos{Line: 1, Col: 3}},
	}
	for _, c := range cases {
		_, d := Tokenize([]byte(c.src))
		if d == nil {
			t.Errorf("%q: no error", c.src)
			continue
		}
		if d.Code != c.code || d.Pos != c.pos {
			t.Errorf("%q: got %s %s want %s %s", c.src, d.Code, d.Pos, c.code, c.pos)
		}
	}
}
