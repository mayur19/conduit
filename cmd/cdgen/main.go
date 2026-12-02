// Command cdgen writes the generated inputs (docs/TESTING.md): the suite as
// files, large XML documents, recorded message flows and large programs.
//
//	cdgen suite    -o DIR
//	cdgen xml      -bytes N [-seed S] -o FILE
//	cdgen messages -n N [-seed S] -o FILE
//	cdgen program  -lines N [-seed S] -o FILE
//
// Every generator also writes FILE.summary.json with record counts and a
// SHA-256 of the output.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"conduit/internal/gen"
	"conduit/internal/suite"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	out := fs.String("o", "", "output file or directory")
	seed := fs.Uint64("seed", 1, "seed")
	size := fs.Int64("bytes", 10<<30, "xml: minimum size in bytes (default 10 GiB)")
	n := fs.Int64("n", 10_000_000, "messages: number of messages")
	lines := fs.Int("lines", 100_000, "program: minimum number of lines")
	hand := fs.String("hand", "tests/suite/hand", "suite: hand-written cases")
	fs.Parse(os.Args[2:])
	if *out == "" {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "suite":
		err = writeSuite(*out, *hand)
	case "xml":
		err = withFile(*out, func(f *os.File) (any, error) { return gen.XML(f, *seed, *size) })
	case "messages":
		err = withFile(*out, func(f *os.File) (any, error) { return gen.Messages(f, *seed, *n) })
	case "program":
		err = withFile(*out, func(f *os.File) (any, error) {
			got, err := gen.Program(f, *seed, *lines)
			return map[string]int{"lines": got}, err
		})
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cdgen:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: cdgen suite|xml|messages|program -o OUT [flags]")
	os.Exit(2)
}

func withFile(path string, fn func(*os.File) (any, error)) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	sum, err := fn(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	js, _ := json.MarshalIndent(sum, "", "  ")
	fmt.Println(string(js))
	return os.WriteFile(path+".summary.json", append(js, '\n'), 0o644)
}

func writeSuite(dir, hand string) error {
	cases, err := suite.Build(hand)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, c := range cases {
		if err := os.WriteFile(filepath.Join(dir, c.ID+".cdt"), c.Src, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("wrote %d cases to %s (digest %s)\n", len(cases), dir, suite.Digest(cases))
	return nil
}
