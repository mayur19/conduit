package suite

import (
	"fmt"
	"unicode/utf8"

	"conduit/internal/source"
)

// builder writes source text and tracks the position the way the lexer
// counts it (one column per code point or invalid byte).
type builder struct {
	buf    []byte
	line   int
	col    int
	crlf   bool
	anchor source.Pos
}

func newBuilder(crlf bool) *builder {
	// Line 1 is the expectation header, written last.
	return &builder{line: 2, col: 1, crlf: crlf}
}

func (b *builder) w(s string) {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == '\n' || r == '\r' {
			panic("builder: line breaks go through nl")
		}
		b.buf = append(b.buf, s[i:i+size]...)
		b.col++
		i += size
	}
}

func (b *builder) wf(format string, args ...any) { b.w(fmt.Sprintf(format, args...)) }

func (b *builder) nl() {
	if b.crlf {
		b.buf = append(b.buf, '\r', '\n')
	} else {
		b.buf = append(b.buf, '\n')
	}
	b.line++
	b.col = 1
}

func (b *builder) rawByte(c byte) {
	b.buf = append(b.buf, c)
	b.col++
}

// mark records the expected diagnostic position at the current point.
func (b *builder) mark() {
	if b.anchor.IsValid() {
		panic("builder: anchor marked twice")
	}
	b.anchor = source.Pos{Line: b.line, Col: b.col}
}
