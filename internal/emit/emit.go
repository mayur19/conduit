// Package emit writes output records in canonical JSON, XML or CSV
// (docs/SPEC.md §8.4). Output must be byte-identical across runs, thread
// counts and platforms. Planned: CD-901..CD-910.
package emit

import (
	"io"

	"conduit/internal/notimpl"
)

// Writer encodes records to w.
type Writer struct{ w io.Writer }

// NewWriter returns a writer for format ("json", "xml" or "csv").
func NewWriter(w io.Writer, format string, lines bool) (*Writer, error) {
	return nil, notimpl.New("CD-901", "canonical "+format+" writer")
}
