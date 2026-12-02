// Package jsonr is the streaming JSON reader (docs/SPEC.md §8.2). Numbers
// are read as exact decimals. Planned: CD-821..CD-830.
package jsonr

import (
	"io"

	"conduit/internal/notimpl"
)

// Reader yields one value per line (json lines) or per array element.
type Reader struct{ r io.Reader }

// NewReader starts reading JSON from r.
func NewReader(r io.Reader, lines bool) (*Reader, error) {
	return nil, notimpl.New("CD-821", "streaming JSON reader")
}
