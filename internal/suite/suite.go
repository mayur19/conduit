// Package suite builds and runs the accept/reject suite: 5,000 programs,
// each either accepted or rejected with one exact diagnostic code and
// position (docs/TESTING.md §2). Most cases are generated from a fixed seed;
// the hand-written ones live in tests/suite/hand.
package suite

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"conduit/internal/diag"
	"conduit/internal/source"
)

// Seed fixes the generated part of the suite. Changing it changes every
// generated case and the pinned digest.
const Seed = 20261202

// Total is the size of the suite, hand-written cases included.
const Total = 5000

// Expect is what the compiler must report for one case.
type Expect struct {
	Accept bool
	Code   diag.Code
	Pos    source.Pos
}

func (e Expect) String() string {
	if e.Accept {
		return "accept"
	}
	return fmt.Sprintf("reject %s %s", e.Code, e.Pos)
}

// Phase is the phase that must fail, or "accept".
func (e Expect) Phase() string {
	if e.Accept {
		return "accept"
	}
	return diag.PhaseOf(e.Code).String()
}

// Case is one suite program.
type Case struct {
	ID     string
	Kind   string // generator kind, or "hand"
	Src    []byte // full source, header included
	Expect Expect
}

const headerPrefix = "# expect: "

// ParseHeader reads the expectation from the first line of src, after an
// optional byte-order mark: "# expect: accept" or
// "# expect: reject E0303 7:15".
func ParseHeader(src []byte) (Expect, error) {
	src = bytes.TrimPrefix(src, []byte{0xEF, 0xBB, 0xBF})
	line, _, _ := bytes.Cut(src, []byte{'\n'})
	s := strings.TrimRight(string(line), "\r")
	if !strings.HasPrefix(s, headerPrefix) {
		return Expect{}, fmt.Errorf("first line must start with %q", headerPrefix)
	}
	f := strings.Fields(strings.TrimPrefix(s, headerPrefix))
	switch {
	case len(f) == 1 && f[0] == "accept":
		return Expect{Accept: true}, nil
	case len(f) == 3 && f[0] == "reject":
		code := diag.Code(f[1])
		if _, ok := diag.Codes[code]; !ok {
			return Expect{}, fmt.Errorf("unknown code %s", code)
		}
		p, err := source.Parse(f[2])
		if err != nil {
			return Expect{}, err
		}
		return Expect{Code: code, Pos: p}, nil
	}
	return Expect{}, fmt.Errorf("bad expectation %q", s)
}

// LoadHand reads the hand-written cases from dir, sorted by file name.
func LoadHand(dir string) ([]Case, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.cdt"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	cases := make([]Case, 0, len(paths))
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		exp, err := ParseHeader(src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		id := "h-" + strings.TrimSuffix(filepath.Base(p), ".cdt")
		cases = append(cases, Case{ID: id, Kind: "hand", Src: src, Expect: exp})
	}
	return cases, nil
}

// Build returns the whole suite: hand-written cases first, then generated
// cases up to Total.
func Build(handDir string) ([]Case, error) {
	hand, err := LoadHand(handDir)
	if err != nil {
		return nil, err
	}
	if len(hand) >= Total {
		return nil, fmt.Errorf("%d hand cases leave no room for generated ones", len(hand))
	}
	return append(hand, Generate(Seed, Total-len(hand))...), nil
}
