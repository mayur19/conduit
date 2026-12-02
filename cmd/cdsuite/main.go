// Command cdsuite runs the 5,000-program accept/reject suite
// (docs/TESTING.md §2). It reports pass/total and exits 0 unless -strict
// is given, because the suite measures progress rather than gating builds.
package main

import (
	"flag"
	"fmt"
	"os"

	"conduit/internal/suite"
)

func main() {
	hand := flag.String("hand", "tests/suite/hand", "directory of hand-written cases")
	verbose := flag.Bool("v", false, "list kinds and unblocked failures")
	strict := flag.Bool("strict", false, "exit 1 unless every case passes")
	kind := flag.String("kind", "", "run only cases of this kind")
	flag.Parse()

	cases, err := suite.Build(*hand)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cdsuite:", err)
		os.Exit(2)
	}
	if *kind != "" {
		var sel []suite.Case
		for _, c := range cases {
			if c.Kind == *kind {
				sel = append(sel, c)
			}
		}
		cases = sel
	}
	rep := suite.Run(cases)
	rep.Print(os.Stdout, *verbose)
	fmt.Printf("\nsuite digest %s\n", suite.Digest(cases))
	if *strict && rep.Pass != rep.Total {
		os.Exit(1)
	}
}
