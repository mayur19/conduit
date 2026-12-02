// Package diag defines compiler diagnostics. Every code, its phase and the
// token it is anchored to are listed in docs/SPEC.md §9; the accept/reject
// suite checks code and position exactly.
package diag

import (
	"fmt"

	"conduit/internal/source"
)

// Code identifies a diagnostic.
type Code string

// Phase is the compiler phase that reports a code. The expected diagnostic
// of a program is the earliest one reported by the first phase that fails.
type Phase int

const (
	Lex Phase = iota + 1
	Parse
	Resolve
	Type
)

func (p Phase) String() string {
	switch p {
	case Lex:
		return "lex"
	case Parse:
		return "parse"
	case Resolve:
		return "resolve"
	case Type:
		return "type"
	}
	return "?"
}

// Lexical errors.
const (
	UnexpectedChar     Code = "E0001"
	UnterminatedString Code = "E0002"
	InvalidEscape      Code = "E0003"
	MalformedNumber    Code = "E0004"
	UnterminatedBlock  Code = "E0005"
	InvalidUTF8        Code = "E0006"
)

// Syntax errors.
const (
	UnexpectedToken   Code = "E0101"
	ExpectedIdent     Code = "E0102"
	ExpectedExpr      Code = "E0103"
	ExpectedToken     Code = "E0104"
	UnclosedDelimiter Code = "E0105"
	UnknownFormat     Code = "E0106"
	ChainedComparison Code = "E0108"
)

// Declaration and schema errors (resolve phase).
const (
	DuplicateDecl     Code = "E0201"
	DuplicateField    Code = "E0202"
	UnknownType       Code = "E0203"
	UnknownAnnotation Code = "E0204"
	AnnotationFormat  Code = "E0205"
	InvalidPath       Code = "E0206"
	CSVNotScalar      Code = "E0207"
	AnnotationArgs    Code = "E0208"
	MissingAnnotation Code = "E0209"
)

// Type errors in maps.
const (
	UndefinedName      Code = "E0301"
	DuplicateBinding   Code = "E0302"
	TypeMismatch       Code = "E0303"
	UnknownField       Code = "E0304"
	ArgCount           Code = "E0305"
	BadOperands        Code = "E0306"
	OptionalUse        Code = "E0307"
	MissingOutputField Code = "E0308"
	ExtraOutputField   Code = "E0309"
	ConditionNotBool   Code = "E0310"
	EmitNotRecord      Code = "E0311"
	NotIterable        Code = "E0312"
	LambdaArity        Code = "E0313"
	UnknownFunction    Code = "E0314"
	IncomparableTypes  Code = "E0315"
)

// Flow errors.
const (
	UnknownMap    Code = "E0401"
	ApplyMismatch Code = "E0402"
	MissingRead   Code = "E0403"
	MissingWrite  Code = "E0404"
	WriteFormat   Code = "E0405"
	ParallelRange Code = "E0406"
	MissingEach   Code = "E0407"
	ReadFormat    Code = "E0408"
)

// Info describes a code.
type Info struct {
	Phase Phase
	Title string
}

// Codes lists every defined code.
var Codes = map[Code]Info{
	UnexpectedChar:     {Lex, "unexpected character"},
	UnterminatedString: {Lex, "unterminated string"},
	InvalidEscape:      {Lex, "invalid escape sequence"},
	MalformedNumber:    {Lex, "malformed number"},
	UnterminatedBlock:  {Lex, "unterminated block comment"},
	InvalidUTF8:        {Lex, "invalid UTF-8"},

	UnexpectedToken:   {Parse, "unexpected token"},
	ExpectedIdent:     {Parse, "expected identifier"},
	ExpectedExpr:      {Parse, "expected expression"},
	ExpectedToken:     {Parse, "expected token"},
	UnclosedDelimiter: {Parse, "unclosed delimiter"},
	UnknownFormat:     {Parse, "unknown format"},
	ChainedComparison: {Parse, "comparison operators do not chain"},

	DuplicateDecl:     {Resolve, "duplicate declaration"},
	DuplicateField:    {Resolve, "duplicate field"},
	UnknownType:       {Resolve, "unknown type"},
	UnknownAnnotation: {Resolve, "unknown annotation"},
	AnnotationFormat:  {Resolve, "annotation not allowed for this format"},
	InvalidPath:       {Resolve, "invalid path"},
	CSVNotScalar:      {Resolve, "csv fields must be scalar"},
	AnnotationArgs:    {Resolve, "wrong annotation arguments"},
	MissingAnnotation: {Resolve, "field needs a location annotation"},

	UndefinedName:      {Type, "undefined name"},
	DuplicateBinding:   {Type, "name already bound"},
	TypeMismatch:       {Type, "type mismatch"},
	UnknownField:       {Type, "unknown field"},
	ArgCount:           {Type, "wrong number of arguments"},
	BadOperands:        {Type, "operator not defined for these types"},
	OptionalUse:        {Type, "optional value used where a value is required"},
	MissingOutputField: {Type, "missing output field"},
	ExtraOutputField:   {Type, "field not in output schema"},
	ConditionNotBool:   {Type, "condition is not bool"},
	EmitNotRecord:      {Type, "emit needs a record"},
	NotIterable:        {Type, "value is not a list"},
	LambdaArity:        {Type, "wrong number of lambda parameters"},
	UnknownFunction:    {Type, "unknown function"},
	IncomparableTypes:  {Type, "values cannot be compared"},

	UnknownMap:    {Type, "unknown map"},
	ApplyMismatch: {Type, "map input does not match"},
	MissingRead:   {Type, "flow has no read step"},
	MissingWrite:  {Type, "flow has no write step"},
	WriteFormat:   {Type, "write format does not match output schema"},
	ParallelRange: {Type, "parallel must be between 1 and 64"},
	MissingEach:   {Type, "xml read needs an each clause"},
	ReadFormat:    {Type, "read format does not match schema"},
}

// Diagnostic is one compiler error.
type Diagnostic struct {
	Code Code
	Pos  source.Pos
	Msg  string
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf("%s: %s %s", d.Pos, d.Code, d.Msg)
}

// New builds a diagnostic with a formatted message.
func New(code Code, pos source.Pos, format string, args ...any) *Diagnostic {
	return &Diagnostic{Code: code, Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

// PhaseOf returns the phase of code, or 0 if the code is unknown.
func PhaseOf(c Code) Phase { return Codes[c].Phase }
