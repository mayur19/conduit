// Package source holds source positions. Lines and columns are 1-based.
// Columns count Unicode code points; a tab is one column and an invalid
// UTF-8 byte is one column. CR, LF and CRLF each end a line. A byte-order
// mark at the very start of a file is not counted.
package source

import "fmt"

// Pos is a position in a source file.
type Pos struct {
	Line int
	Col  int
}

func (p Pos) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Col) }

// Less reports whether p comes before q.
func (p Pos) Less(q Pos) bool {
	if p.Line != q.Line {
		return p.Line < q.Line
	}
	return p.Col < q.Col
}

// IsValid reports whether p was set.
func (p Pos) IsValid() bool { return p.Line > 0 && p.Col > 0 }

// Parse reads "line:col".
func Parse(s string) (Pos, error) {
	var p Pos
	if _, err := fmt.Sscanf(s, "%d:%d", &p.Line, &p.Col); err != nil || !p.IsValid() {
		return Pos{}, fmt.Errorf("bad position %q", s)
	}
	return p, nil
}
