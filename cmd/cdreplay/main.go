// Command cdreplay runs the replay scenarios (docs/TESTING.md §5). R02,
// the 10-million-message run, only runs with -full.
package main

import (
	"context"
	"flag"
	"fmt"

	"conduit/internal/replay"
)

func main() {
	full := flag.Bool("full", false, "also run the full 10M-message scenario")
	data := flag.String("data", "data/replay", "directory for generated inputs and outputs")
	flowPath := flag.String("flow", "bench/flows/replay.cdt", "flow to replay")
	flag.Parse()
	pass, total := 0, 0
	for _, sc := range replay.Scenarios {
		if sc.Full && !*full {
			fmt.Printf("%s  skipped (needs -full)\n", sc.ID)
			continue
		}
		total++
		r := replay.Run(context.Background(), sc, *flowPath, *data)
		status := "FAIL"
		switch {
		case r.Pass:
			status = "PASS"
			pass++
		case r.Blocked != "":
			status = "BLOCKED (" + r.Blocked + ")"
		}
		fmt.Printf("%s  %-16s %s\n", sc.ID, status, r.Detail)
	}
	fmt.Printf("replay: %d/%d scenarios pass\n", pass, total)
}
