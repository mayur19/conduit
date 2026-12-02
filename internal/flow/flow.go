// Package flow runs a compiled flow end to end: reader, worker pool,
// ordered merge and writer (docs/SPEC.md §8.5). Planned: CD-1001..CD-1012.
package flow

import (
	"context"

	"conduit/internal/bytecode"
	"conduit/internal/notimpl"
)

// Options control one run.
type Options struct {
	Input, Output string
	Workers       int // 0 means the flow's parallel setting
	ErrorOutput   string
}

// Stats summarise a run.
type Stats struct {
	Messages, Emitted, Failed int64
	PeakRSSBytes              int64
}

// Run executes prog.
func Run(ctx context.Context, prog *bytecode.Program, opt Options) (Stats, error) {
	return Stats{}, notimpl.New("CD-1001", "flow runtime")
}
