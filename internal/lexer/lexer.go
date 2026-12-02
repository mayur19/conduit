package lexer

import (
	"unicode/utf8"

	"conduit/internal/diag"
	"conduit/internal/source"
)

const (
	maxDecimalDigits  = 38
	maxFractionDigits = 18
)

type lexer struct {
	src  []byte
	off  int
	line int
	col  int
}

// Tokenize returns every token of src followed by an EOF token. It stops at
// the first lexical error, which is always the earliest one in the file.
func Tokenize(src []byte) ([]Token, *diag.Diagnostic) {
	l := &lexer{src: src, line: 1, col: 1}
	if len(src) >= 3 && src[0] == 0xEF && src[1] == 0xBB && src[2] == 0xBF {
		l.off = 3
	}
	toks := make([]Token, 0, len(src)/4+1)
	for {
		if d := l.skipTrivia(); d != nil {
			return nil, d
		}
		if l.off >= len(l.src) {
			toks = append(toks, Token{Kind: EOF, Pos: l.pos(), Off: l.off})
			return toks, nil
		}
		t, d := l.token()
		if d != nil {
			return nil, d
		}
		toks = append(toks, t)
	}
}

func (l *lexer) pos() source.Pos { return source.Pos{Line: l.line, Col: l.col} }

// peek decodes the rune at off+ahead bytes. size is 0 at end of input and
// ok is false for an invalid UTF-8 byte.
func (l *lexer) peekAt(at int) (r rune, size int, ok bool) {
	if at >= len(l.src) {
		return 0, 0, true
	}
	r, size = utf8.DecodeRune(l.src[at:])
	if r == utf8.RuneError && size == 1 {
		return r, 1, false
	}
	return r, size, true
}

func (l *lexer) peek() (rune, int, bool) { return l.peekAt(l.off) }

// byteAt returns the byte at off+n, or 0 past the end.
func (l *lexer) byteAt(n int) byte {
	if l.off+n < len(l.src) {
		return l.src[l.off+n]
	}
	return 0
}

// advance consumes one rune (or one CRLF pair) and updates the position.
func (l *lexer) advance(r rune, size int) {
	l.off += size
	switch r {
	case '\n':
		l.line++
		l.col = 1
	case '\r':
		if l.off < len(l.src) && l.src[l.off] == '\n' {
			l.off++
		}
		l.line++
		l.col = 1
	default:
		l.col++
	}
}

func (l *lexer) skipTrivia() *diag.Diagnostic {
	for l.off < len(l.src) {
		c := l.src[l.off]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			l.advance(rune(c), 1)
		case c == '#' || (c == '/' && l.byteAt(1) == '/'):
			if d := l.lineComment(); d != nil {
				return d
			}
		case c == '/' && l.byteAt(1) == '*':
			if d := l.blockComment(); d != nil {
				return d
			}
		default:
			return nil
		}
	}
	return nil
}

func (l *lexer) lineComment() *diag.Diagnostic {
	for {
		r, size, ok := l.peek()
		if size == 0 || r == '\n' || r == '\r' {
			return nil
		}
		if !ok {
			return diag.New(diag.InvalidUTF8, l.pos(), "invalid UTF-8 byte 0x%02X", l.src[l.off])
		}
		l.advance(r, size)
	}
}

func (l *lexer) blockComment() *diag.Diagnostic {
	start := l.pos()
	l.advance('/', 1)
	l.advance('*', 1)
	for {
		r, size, ok := l.peek()
		if size == 0 {
			return diag.New(diag.UnterminatedBlock, start, "block comment is never closed")
		}
		if !ok {
			return diag.New(diag.InvalidUTF8, l.pos(), "invalid UTF-8 byte 0x%02X", l.src[l.off])
		}
		if r == '*' && l.byteAt(1) == '/' {
			l.advance('*', 1)
			l.advance('/', 1)
			return nil
		}
		l.advance(r, size)
	}
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool { return isIdentStart(c) || isDigit(c) }

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func (l *lexer) token() (Token, *diag.Diagnostic) {
	start, off := l.pos(), l.off
	r, size, ok := l.peek()
	if !ok {
		return Token{}, diag.New(diag.InvalidUTF8, start, "invalid UTF-8 byte 0x%02X", l.src[l.off])
	}
	c := l.src[l.off]
	switch {
	case size == 1 && isIdentStart(c):
		for l.off < len(l.src) && isIdentPart(l.src[l.off]) {
			l.advance(rune(l.src[l.off]), 1)
		}
		raw := string(l.src[off:l.off])
		kind := Ident
		if k, ok := keywords[raw]; ok {
			kind = k
		}
		return Token{Kind: kind, Raw: raw, Val: raw, Pos: start, Off: off}, nil
	case size == 1 && isDigit(c):
		return l.number(start, off)
	case c == '"':
		return l.str(start, off)
	}
	if kind, n := punct(c, l.byteAt(1)); n > 0 {
		for i := 0; i < n; i++ {
			l.advance(rune(l.src[l.off]), 1)
		}
		raw := string(l.src[off:l.off])
		return Token{Kind: kind, Raw: raw, Val: raw, Pos: start, Off: off}, nil
	}
	return Token{}, diag.New(diag.UnexpectedChar, start, "unexpected character %q", r)
}

var twoCharPunct = map[[2]byte]Kind{
	{'?', '?'}: QQ, {'-', '>'}: Arrow, {'=', '>'}: FatArrow, {'+', '+'}: Concat,
	{'=', '='}: Eq, {'!', '='}: Neq, {'<', '='}: Le, {'>', '='}: Ge,
}

var oneCharPunct = map[byte]Kind{
	'(': LParen, ')': RParen, '{': LBrace, '}': RBrace, '[': LBrack, ']': RBrack,
	',': Comma, ':': Colon, ';': Semi, '.': Dot, '@': At, '?': Question,
	'+': Plus, '-': Minus, '*': Star, '/': Slash, '%': Percent, '<': Lt,
	'>': Gt, '=': Assign,
}

func punct(c, next byte) (Kind, int) {
	if k, ok := twoCharPunct[[2]byte{c, next}]; ok {
		return k, 2
	}
	if k, ok := oneCharPunct[c]; ok {
		return k, 1
	}
	return 0, 0
}

func (l *lexer) digits() int {
	n := 0
	for l.off < len(l.src) && isDigit(l.src[l.off]) {
		l.advance(rune(l.src[l.off]), 1)
		n++
	}
	return n
}

func (l *lexer) number(start source.Pos, off int) (Token, *diag.Diagnostic) {
	bad := func(why string) (Token, *diag.Diagnostic) {
		return Token{}, diag.New(diag.MalformedNumber, start, "malformed number: %s", why)
	}
	leadingZero := l.src[l.off] == '0'
	intDigits := l.digits()
	if leadingZero && intDigits > 1 {
		return bad("leading zero")
	}
	kind, fracDigits := Int, 0
	if l.byteAt(0) == '.' {
		if !isDigit(l.byteAt(1)) {
			return bad("'.' must be followed by a digit")
		}
		l.advance('.', 1)
		fracDigits = l.digits()
		kind = Decimal
	}
	if c := l.byteAt(0); l.off < len(l.src) && (isIdentPart(c) || c == '.') {
		return bad("unexpected character after number")
	}
	raw := string(l.src[off:l.off])
	if kind == Int && !fitsInt64(raw) {
		return bad("integer out of range")
	}
	if kind == Decimal && (fracDigits > maxFractionDigits || intDigits+fracDigits > maxDecimalDigits) {
		return bad("too many digits")
	}
	return Token{Kind: kind, Raw: raw, Val: raw, Pos: start, Off: off}, nil
}

func fitsInt64(digits string) bool {
	const max = "9223372036854775807"
	if len(digits) != len(max) {
		return len(digits) < len(max)
	}
	return digits <= max
}

func (l *lexer) str(start source.Pos, off int) (Token, *diag.Diagnostic) {
	l.advance('"', 1)
	var val []byte
	for {
		r, size, ok := l.peek()
		switch {
		case size == 0 || r == '\n' || r == '\r':
			return Token{}, diag.New(diag.UnterminatedString, start, "string is not closed on this line")
		case !ok:
			return Token{}, diag.New(diag.InvalidUTF8, l.pos(), "invalid UTF-8 byte 0x%02X", l.src[l.off])
		case r == '"':
			l.advance(r, size)
			return Token{Kind: String, Raw: string(l.src[off:l.off]), Val: string(val), Pos: start, Off: off}, nil
		case r == '\\':
			dec, d := l.escape()
			if d != nil {
				return Token{}, d
			}
			val = utf8.AppendRune(val, dec)
		case r < 0x20 && r != '\t':
			return Token{}, diag.New(diag.UnexpectedChar, l.pos(), "control character %U in string", r)
		default:
			val = append(val, l.src[l.off:l.off+size]...)
			l.advance(r, size)
		}
	}
}

func (l *lexer) escape() (rune, *diag.Diagnostic) {
	at := l.pos()
	bad := diag.New(diag.InvalidEscape, at, "invalid escape sequence")
	l.advance('\\', 1)
	switch l.byteAt(0) {
	case '"':
		l.advance('"', 1)
		return '"', nil
	case '\\':
		l.advance('\\', 1)
		return '\\', nil
	case 'n':
		l.advance('n', 1)
		return '\n', nil
	case 't':
		l.advance('t', 1)
		return '\t', nil
	case 'r':
		l.advance('r', 1)
		return '\r', nil
	case 'u':
		if l.byteAt(1) != '{' {
			return 0, bad
		}
		var v rune
		n := 0
		for n < 7 && isHex(l.byteAt(2+n)) {
			v = v*16 + hexVal(l.byteAt(2+n))
			n++
		}
		if n == 0 || n > 6 || l.byteAt(2+n) != '}' || v > 0x10FFFF || (v >= 0xD800 && v <= 0xDFFF) {
			return 0, bad
		}
		for i := 0; i < n+3; i++ {
			l.advance(rune(l.src[l.off]), 1)
		}
		return v, nil
	}
	return 0, bad
}

func isHex(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func hexVal(c byte) rune {
	switch {
	case isDigit(c):
		return rune(c - '0')
	case c >= 'a':
		return rune(c-'a') + 10
	}
	return rune(c-'A') + 10
}
