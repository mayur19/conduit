package suite

import (
	"bytes"
	"strings"
	"testing"

	"conduit/internal/diag"
	"conduit/internal/lexer"
	"conduit/internal/parser"
)

const handDir = "../../tests/suite/hand"

// pinnedDigest fixes the whole suite. If a change to the generator is
// intended, update it in the same commit and say why.
const pinnedDigest = "3bb14430599e5b58e3ee49f5b65080eb7b0cc3faac92846e3f979413dbdf83ce"

func TestSuiteIsPinned(t *testing.T) {
	cases, err := Build(handDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != Total {
		t.Fatalf("suite has %d cases, want %d", len(cases), Total)
	}
	if got := Digest(cases); got != pinnedDigest {
		t.Fatalf("suite digest %s, pinned %s", got, pinnedDigest)
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	a := Generate(Seed, 300)
	b := Generate(Seed, 300)
	for i := range a {
		if !bytes.Equal(a[i].Src, b[i].Src) || a[i].Expect != b[i].Expect {
			t.Fatalf("case %d differs between runs", i)
		}
	}
}

func TestHeadersMatchExpectations(t *testing.T) {
	cases, err := Build(handDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		exp, err := ParseHeader(c.Src)
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		if exp != c.Expect {
			t.Fatalf("%s: header says %s, case says %s", c.ID, exp, c.Expect)
		}
	}
}

func TestEveryKindIsCovered(t *testing.T) {
	counts := map[string]int{}
	codes := map[diag.Code]bool{}
	for _, c := range Generate(Seed, Total) {
		counts[c.Kind]++
		if !c.Expect.Accept {
			codes[c.Expect.Code] = true
		}
	}
	for _, k := range Kinds {
		if counts[k.name] < 50 {
			t.Errorf("kind %s has only %d cases", k.name, counts[k.name])
		}
	}
	for code := range diag.Codes {
		if !codes[code] {
			t.Errorf("code %s never expected by a generated case", code)
		}
	}
}

// TestNonLexicalCasesLex checks that only lexical kinds contain lexical
// errors, so later phases see exactly one injected problem.
func TestNonLexicalCasesLex(t *testing.T) {
	for _, c := range Generate(Seed, Total) {
		_, d := lexer.Tokenize(c.Src)
		lexKind := strings.HasPrefix(c.Kind, "lex-")
		if lexKind && d == nil {
			t.Errorf("%s (%s): expected a lexical error", c.ID, c.Kind)
		}
		if !lexKind && d != nil {
			t.Errorf("%s (%s): unexpected lexical error %v", c.ID, c.Kind, d)
		}
	}
}

// TestGeneratedExpressionsParse parses every let value and emitted field
// of accepted cases with the expression parser, which is complete today.
func TestGeneratedExpressionsParse(t *testing.T) {
	n := 0
	for _, c := range Generate(Seed, Total) {
		if c.Kind != "accept" {
			continue
		}
		for _, line := range strings.Split(strings.ReplaceAll(string(c.Src), "\r", ""), "\n") {
			s := strings.TrimSpace(line)
			var expr string
			switch {
			case strings.HasPrefix(s, "let "):
				_, expr, _ = strings.Cut(s, " = ")
			case strings.HasSuffix(s, ",") && strings.Contains(s, ": ") && !strings.HasPrefix(s, "field"):
				_, expr, _ = strings.Cut(strings.TrimSuffix(s, ","), ": ")
			case strings.HasPrefix(s, "if ") && strings.HasSuffix(s, " {"):
				expr = strings.TrimSuffix(strings.TrimPrefix(s, "if "), " {")
			default:
				continue
			}
			if _, err := parser.ParseExpr([]byte(expr)); err != nil {
				t.Fatalf("%s: %q: %v", c.ID, expr, err)
			}
			n++
		}
	}
	if n < 5000 {
		t.Fatalf("only %d expressions checked", n)
	}
}
