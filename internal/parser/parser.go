// Package parser builds the syntax tree (docs/SPEC.md §3). Schema
// declarations and expressions are parsed today; map and flow declarations
// are planned (tasks CD-201 and CD-202). The parser stops at the first
// syntax error, which is always the earliest one in the file.
package parser

import (
	"strconv"

	"conduit/internal/ast"
	"conduit/internal/diag"
	"conduit/internal/lexer"
	"conduit/internal/notimpl"
)

type bailout struct{ err error }

type parser struct {
	toks []lexer.Token
	i    int
	open []lexer.Token // delimiters that are open, innermost last
}

// ParseFile parses a whole file. The error is a *diag.Diagnostic for a
// lexical or syntax error, or a not-implemented error when the file uses a
// construct the parser cannot handle yet.
func ParseFile(src []byte) (f *ast.File, err error) {
	toks, d := lexer.Tokenize(src)
	if d != nil {
		return nil, d
	}
	p := &parser{toks: toks}
	defer p.recover(&err)
	return p.file(), nil
}

// ParseExpr parses a single expression that must span the whole input.
func ParseExpr(src []byte) (e ast.Expr, err error) {
	toks, d := lexer.Tokenize(src)
	if d != nil {
		return nil, d
	}
	p := &parser{toks: toks}
	defer p.recover(&err)
	e = p.expr()
	if p.tok().Kind != lexer.EOF {
		p.fail(diag.UnexpectedToken, p.tok(), "unexpected %s after expression", p.tok().Kind)
	}
	return e, nil
}

func (p *parser) recover(err *error) {
	if r := recover(); r != nil {
		b, ok := r.(bailout)
		if !ok {
			panic(r)
		}
		*err = b.err
	}
}

func (p *parser) tok() lexer.Token { return p.toks[p.i] }

func (p *parser) peekKind(n int) lexer.Kind {
	if p.i+n < len(p.toks) {
		return p.toks[p.i+n].Kind
	}
	return lexer.EOF
}

func (p *parser) next() lexer.Token {
	t := p.toks[p.i]
	switch t.Kind {
	case lexer.LParen, lexer.LBrace, lexer.LBrack:
		p.open = append(p.open, t)
	case lexer.RParen, lexer.RBrace, lexer.RBrack:
		if len(p.open) > 0 {
			p.open = p.open[:len(p.open)-1]
		}
	}
	if t.Kind != lexer.EOF {
		p.i++
	}
	return t
}

// fail stops parsing. Any syntax error found at end of file while a
// delimiter is open is reported as E0105 at the innermost open delimiter.
func (p *parser) fail(code diag.Code, at lexer.Token, format string, args ...any) {
	if at.Kind == lexer.EOF && len(p.open) > 0 {
		o := p.open[len(p.open)-1]
		panic(bailout{diag.New(diag.UnclosedDelimiter, o.Pos, "%s is never closed", o.Kind)})
	}
	panic(bailout{diag.New(code, at.Pos, format, args...)})
}

func (p *parser) unsupported(task, what string) {
	panic(bailout{notimpl.New(task, what)})
}

func (p *parser) expect(k lexer.Kind) lexer.Token {
	t := p.tok()
	if t.Kind != k {
		p.fail(diag.ExpectedToken, t, "expected %s, found %s", k, t.Kind)
	}
	return p.next()
}

func (p *parser) ident() *ast.Ident {
	t := p.tok()
	if t.Kind != lexer.Ident {
		p.fail(diag.ExpectedIdent, t, "expected identifier, found %s", t.Kind)
	}
	p.next()
	return &ast.Ident{Name: t.Raw, NamePos: t.Pos}
}

func (p *parser) file() *ast.File {
	f := &ast.File{}
	for {
		switch t := p.tok(); t.Kind {
		case lexer.EOF:
			return f
		case lexer.KwSchema:
			f.Decls = append(f.Decls, p.schema())
		case lexer.KwMap:
			p.unsupported("CD-201", "map declarations")
		case lexer.KwFlow:
			p.unsupported("CD-202", "flow declarations")
		default:
			p.fail(diag.UnexpectedToken, t, "expected 'schema', 'map' or 'flow', found %s", t.Kind)
		}
	}
}

// Formats are the record formats a schema can use.
var Formats = map[string]bool{"json": true, "xml": true, "csv": true}

func (p *parser) schema() *ast.SchemaDecl {
	d := &ast.SchemaDecl{KwPos: p.next().Pos}
	d.Name = p.ident()
	d.Format = p.ident()
	if !Formats[d.Format.Name] {
		panic(bailout{diag.New(diag.UnknownFormat, d.Format.NamePos, "unknown format %q (want json, xml or csv)", d.Format.Name)})
	}
	if p.tok().Kind == lexer.KwRoot {
		p.next()
		t := p.expect(lexer.String)
		d.Root = &ast.StrLit{LitPos: t.Pos, Val: t.Val}
	}
	d.LBrace = p.expect(lexer.LBrace).Pos
	for p.tok().Kind != lexer.RBrace {
		if p.tok().Kind != lexer.KwField {
			p.fail(diag.ExpectedToken, p.tok(), "expected 'field' or '}', found %s", p.tok().Kind)
		}
		d.Fields = append(d.Fields, p.field())
	}
	p.next()
	return d
}

func (p *parser) field() *ast.FieldDecl {
	f := &ast.FieldDecl{KwPos: p.next().Pos}
	f.Name = p.ident()
	p.expect(lexer.Colon)
	f.Type = p.typeExpr()
	for p.tok().Kind == lexer.At {
		f.Annots = append(f.Annots, p.annotation())
	}
	if p.tok().Kind == lexer.Semi {
		p.next()
	}
	return f
}

func (p *parser) typeExpr() *ast.TypeExpr {
	t := &ast.TypeExpr{Name: p.ident()}
	if p.tok().Kind == lexer.Lt {
		p.next()
		t.Args = append(t.Args, p.typeExpr())
		for p.tok().Kind == lexer.Comma {
			p.next()
			t.Args = append(t.Args, p.typeExpr())
		}
		p.expect(lexer.Gt)
	}
	if p.tok().Kind == lexer.Question {
		p.next()
		t.Optional = true
	}
	return t
}

func (p *parser) annotation() *ast.Annotation {
	a := &ast.Annotation{AtPos: p.next().Pos}
	a.Name = p.ident()
	p.expect(lexer.LParen)
	for p.tok().Kind != lexer.RParen {
		a.Args = append(a.Args, p.literal())
		if p.tok().Kind != lexer.Comma {
			break
		}
		p.next()
	}
	p.expect(lexer.RParen)
	return a
}

func (p *parser) literal() ast.Expr {
	switch t := p.tok(); t.Kind {
	case lexer.Int, lexer.Decimal, lexer.String, lexer.KwTrue, lexer.KwFalse:
		return p.primary()
	default:
		p.fail(diag.ExpectedToken, t, "expected a literal, found %s", t.Kind)
	}
	return nil
}

func parseInt(raw string) int64 {
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		panic("parser: lexer accepted bad integer " + raw)
	}
	return v
}
