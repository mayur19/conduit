// Package csvr is the streaming CSV reader (docs/SPEC.md §8.3), RFC 4180
// with the extensions listed there. Planned: CD-841..CD-848.
package csvr

import (
	"io"

	"conduit/internal/notimpl"
)

// Reader yields one record per row.
type Reader struct{ r io.Reader }

// NewReader starts reading CSV from r.
func NewReader(r io.Reader) (*Reader, error) {
	return nil, notimpl.New("CD-841", "streaming CSV reader")
}
