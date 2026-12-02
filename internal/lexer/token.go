// Package lexer turns Conduit source into tokens (docs/SPEC.md §2).
package lexer

import "conduit/internal/source"

// Kind is a token kind.
type Kind int

const (
	EOF Kind = iota
	Ident
	Int
	Decimal
	String

	LParen
	RParen
	LBrace
	RBrace
	LBrack
	RBrack
	Comma
	Colon
	Semi
	Dot
	At
	Question
	QQ       // ??
	Arrow    // ->
	FatArrow // =>
	Plus
	Minus
	Star
	Slash
	Percent
	Concat // ++
	Eq     // ==
	Neq    // !=
	Lt
	Le
	Gt
	Ge
	Assign

	keywordStart
	KwSchema
	KwMap
	KwFlow
	KwField
	KwRoot
	KwLet
	KwEmit
	KwIf
	KwThen
	KwElse
	KwFor
	KwIn
	KwRead
	KwWrite
	KwApply
	KwEach
	KwAs
	KwLines
	KwParallel
	KwOrder
	KwSkip
	KwFail
	KwAnd
	KwOr
	KwNot
	KwTrue
	KwFalse
	KwNull
	keywordEnd
)

var keywords = map[string]Kind{
	"schema": KwSchema, "map": KwMap, "flow": KwFlow, "field": KwField,
	"root": KwRoot, "let": KwLet, "emit": KwEmit, "if": KwIf, "then": KwThen,
	"else": KwElse, "for": KwFor, "in": KwIn, "read": KwRead, "write": KwWrite,
	"apply": KwApply, "each": KwEach, "as": KwAs, "lines": KwLines,
	"parallel": KwParallel, "order": KwOrder, "skip": KwSkip, "fail": KwFail,
	"and": KwAnd, "or": KwOr, "not": KwNot, "true": KwTrue, "false": KwFalse,
	"null": KwNull,
}

var names = map[Kind]string{
	EOF: "end of file", Ident: "identifier", Int: "integer", Decimal: "decimal",
	String: "string", LParen: "'('", RParen: "')'", LBrace: "'{'", RBrace: "'}'",
	LBrack: "'['", RBrack: "']'", Comma: "','", Colon: "':'", Semi: "';'",
	Dot: "'.'", At: "'@'", Question: "'?'", QQ: "'??'", Arrow: "'->'",
	FatArrow: "'=>'", Plus: "'+'", Minus: "'-'", Star: "'*'", Slash: "'/'",
	Percent: "'%'", Concat: "'++'", Eq: "'=='", Neq: "'!='", Lt: "'<'",
	Le: "'<='", Gt: "'>'", Ge: "'>='", Assign: "'='",
}

func (k Kind) String() string {
	if n, ok := names[k]; ok {
		return n
	}
	for w, kk := range keywords {
		if kk == k {
			return "'" + w + "'"
		}
	}
	return "?"
}

// IsKeyword reports whether k is a reserved word.
func (k Kind) IsKeyword() bool { return k > keywordStart && k < keywordEnd }

// Keyword returns the kind for word and whether it is reserved.
func Keyword(word string) (Kind, bool) {
	k, ok := keywords[word]
	return k, ok
}

// Token is one lexical token.
type Token struct {
	Kind Kind
	Raw  string // exact source text
	Val  string // decoded value for strings; Raw otherwise
	Pos  source.Pos
	Off  int // byte offset of the first byte
}
