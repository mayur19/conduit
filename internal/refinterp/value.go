// Package refinterp is the reference interpreter: a slow tree-walking
// evaluator written to be obviously correct. The bytecode engine is checked
// against it (docs/TESTING.md §3). Today it evaluates expressions; map
// bodies and flows are planned (CD-1301..CD-1306).
package refinterp

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"conduit/internal/ast"
	"conduit/internal/decimal"
)

// Value is a runtime value.
type Value interface{ value() }

type (
	// Int is a 64-bit integer.
	Int int64
	// Dec is an exact decimal.
	Dec struct{ D decimal.D }
	// Str is a UTF-8 string.
	Str string
	// Bool is true or false.
	Bool bool
	// Null is the absent value of an optional.
	Null struct{}
	// List is an ordered list.
	List []Value
	// Record keeps its fields in written order.
	Record struct {
		Keys []string
		Vals map[string]Value
	}
	// Func is a lambda closed over its environment.
	Func struct {
		Params []string
		Body   ast.Expr
		Env    *Env
	}
)

func (Int) value()     {}
func (Dec) value()     {}
func (Str) value()     {}
func (Bool) value()    {}
func (Null) value()    {}
func (List) value()    {}
func (*Record) value() {}
func (*Func) value()   {}

// NewRecord builds a record from keys and values in order.
func NewRecord(keys []string, vals []Value) *Record {
	r := &Record{Keys: keys, Vals: make(map[string]Value, len(keys))}
	for i, k := range keys {
		r.Vals[k] = vals[i]
	}
	return r
}

// Canonical prints v in the canonical form used by fixtures and the
// cross-check runner (docs/TESTING.md §3.2).
func Canonical(v Value) string {
	var b strings.Builder
	writeCanonical(&b, v)
	return b.String()
}

func writeCanonical(b *strings.Builder, v Value) {
	switch v := v.(type) {
	case Int:
		b.WriteString(strconv.FormatInt(int64(v), 10))
	case Dec:
		b.WriteString(v.D.String())
	case Str:
		b.WriteString(Quote(string(v)))
	case Bool:
		b.WriteString(strconv.FormatBool(bool(v)))
	case Null:
		b.WriteString("null")
	case List:
		b.WriteByte('[')
		for i, e := range v {
			if i > 0 {
				b.WriteString(", ")
			}
			writeCanonical(b, e)
		}
		b.WriteByte(']')
	case *Record:
		b.WriteByte('{')
		for i, k := range v.Keys {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(k)
			b.WriteString(": ")
			writeCanonical(b, v.Vals[k])
		}
		b.WriteByte('}')
	case *Func:
		b.WriteString("<lambda>")
	}
}

// Quote writes s as a Conduit string literal: only \" \\ \n \r \t and
// \u{..} for other control characters are escaped.
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7F {
				b.WriteString(`\u{` + strconv.FormatInt(int64(r), 16) + `}`)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func strLen(s string) int { return utf8.RuneCountInString(s) }
