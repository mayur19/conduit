// Command cdbench measures the budgets in bench/budgets.json. Without
// -full it runs at development scale and every result is NOT ELIGIBLE.
package main

import (
	"flag"
	"fmt"
	"os"

	"conduit/internal/bench"
)

func main() {
	full := flag.Bool("full", false, "measure at the stated scale (needs the 4-core target machine)")
	path := flag.String("budgets", "bench/budgets.json", "budgets file")
	data := flag.String("data", "data/bench", "directory for generated inputs")
	flag.Parse()
	budgets, err := bench.Load(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cdbench:", err)
		os.Exit(2)
	}
	results := bench.Run(budgets, bench.Env{Full: *full, DataDir: *data, Root: "."})
	met := 0
	fmt.Printf("%-4s %-36s %-14s %-16s %s\n", "id", "budget", "target", "measured", "status")
	for _, r := range results {
		measured := "-"
		if r.Measured {
			measured = fmt.Sprintf("%.3g %s", r.Value, r.Unit)
		}
		fmt.Printf("%-4s %-36s %-14s %-16s %s %s\n", r.ID, r.Title, fmt.Sprintf("%s %g %s", r.Op, r.Target, r.Unit), measured, r.Status(), r.Note)
		if r.Met {
			met++
		}
	}
	fmt.Printf("budgets met: %d/%d\n", met, len(results))
}
