// Command cddiff cross-checks the engine against the reference interpreter
// on the seeded expression corpus (docs/TESTING.md §3).
package main

import (
	"flag"
	"fmt"
	"os"

	"conduit/internal/xcheck"
)

func main() {
	n := flag.Int("n", xcheck.Count, "number of items")
	show := flag.Int("show", 0, "print the first N items")
	flag.Parse()
	items := xcheck.Items(xcheck.Seed, *n)
	for i := 0; i < *show && i < len(items); i++ {
		it := items[i]
		want, err := xcheck.Reference(it)
		if err != nil {
			want = "BROKEN " + err.Error()
		}
		fmt.Printf("%s %-7s r = %s\n      %s\n      => %s\n", it.ID, it.Type, it.Record, it.Expr, want)
	}
	rep := xcheck.Run(items)
	for _, l := range rep.Lines() {
		fmt.Println(l)
	}
	if len(rep.RefBroken) > 0 {
		os.Exit(1)
	}
}
