// Package xmlr is the streaming XML reader (docs/SPEC.md §8.1). It is
// written from scratch rather than on encoding/xml, which allocates per
// token and cannot hold the throughput and memory budgets. Planned:
// CD-801..CD-812.
package xmlr

import (
	"io"

	"conduit/internal/notimpl"
)

// Reader yields one record subtree for each element named by a flow's
// each clause, never holding more than one record in memory.
type Reader struct{ r io.Reader }

// NewReader starts reading XML from r, splitting at elements named each.
func NewReader(r io.Reader, each string) (*Reader, error) {
	return nil, notimpl.New("CD-801", "streaming XML reader")
}
