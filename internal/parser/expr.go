package parser

import (
	"conduit/internal/ast"
	"conduit/internal/diag"
	"conduit/internal/lexer"
)

// expr parses an expression. Precedence, lowest first (SPEC §3.4):
// ??, or, and, not, comparison, + - ++, * / %, unary -, postfix.
func (p *parser) expr() ast.Expr { return p.coalesce() }

func (p *parser) coalesce() ast.Expr {
	x := p.or()
	if t := p.tok(); t.Kind == lexer.QQ {
		p.next()
		return &ast.Binary{X: x, OpPos: t.Pos, Op: "??", Y: p.coalesce()}
	}
	return x
}

func (p *parser) or() ast.Expr {
	x := p.and()
	for t := p.tok(); t.Kind == lexer.KwOr; t = p.tok() {
		p.next()
		x = &ast.Binary{X: x, OpPos: t.Pos, Op: "or", Y: p.and()}
	}
	return x
}

func (p *parser) and() ast.Expr {
	x := p.not()
	for t := p.tok(); t.Kind == lexer.KwAnd; t = p.tok() {
		p.next()
		x = &ast.Binary{X: x, OpPos: t.Pos, Op: "and", Y: p.not()}
	}
	return x
}

func (p *parser) not() ast.Expr {
	if t := p.tok(); t.Kind == lexer.KwNot {
		p.next()
		return &ast.Unary{OpPos: t.Pos, Op: "not", X: p.not()}
	}
	return p.compare()
}

func isCompare(k lexer.Kind) bool {
	switch k {
	case lexer.Eq, lexer.Neq, lexer.Lt, lexer.Le, lexer.Gt, lexer.Ge:
		return true
	}
	return false
}

func (p *parser) compare() ast.Expr {
	x := p.additive()
	t := p.tok()
	if !isCompare(t.Kind) {
		return x
	}
	p.next()
	y := p.additive()
	if u := p.tok(); isCompare(u.Kind) {
		p.fail(diag.ChainedComparison, u, "comparison operators do not chain; use 'and'")
	}
	return &ast.Binary{X: x, OpPos: t.Pos, Op: t.Raw, Y: y}
}

func (p *parser) additive() ast.Expr {
	x := p.multiplicative()
	for {
		t := p.tok()
		if t.Kind != lexer.Plus && t.Kind != lexer.Minus && t.Kind != lexer.Concat {
			return x
		}
		p.next()
		x = &ast.Binary{X: x, OpPos: t.Pos, Op: t.Raw, Y: p.multiplicative()}
	}
}

func (p *parser) multiplicative() ast.Expr {
	x := p.unary()
	for {
		t := p.tok()
		if t.Kind != lexer.Star && t.Kind != lexer.Slash && t.Kind != lexer.Percent {
			return x
		}
		p.next()
		x = &ast.Binary{X: x, OpPos: t.Pos, Op: t.Raw, Y: p.unary()}
	}
}

func (p *parser) unary() ast.Expr {
	if t := p.tok(); t.Kind == lexer.Minus {
		p.next()
		return &ast.Unary{OpPos: t.Pos, Op: "-", X: p.unary()}
	}
	return p.postfix()
}

// sameLine reports whether the current token starts on the line where the
// previous token started. Calls and indexing must not start a new line.
func (p *parser) sameLine() bool {
	return p.i > 0 && p.toks[p.i-1].Pos.Line == p.tok().Pos.Line
}

func (p *parser) postfix() ast.Expr {
	x := p.primary()
	for {
		switch t := p.tok(); {
		case t.Kind == lexer.Dot:
			p.next()
			x = &ast.Selector{X: x, Field: p.ident()}
		case t.Kind == lexer.LParen && p.sameLine():
			p.next()
			c := &ast.Call{Fun: x, LParen: t.Pos}
			c.Args = p.exprList(lexer.RParen)
			x = c
		case t.Kind == lexer.LBrack && p.sameLine():
			p.next()
			ix := &ast.Index{X: x, LBrack: t.Pos, I: p.expr()}
			p.expect(lexer.RBrack)
			x = ix
		default:
			return x
		}
	}
}

// exprList parses comma-separated expressions up to and including end.
// A trailing comma is allowed.
func (p *parser) exprList(end lexer.Kind) []ast.Expr {
	var xs []ast.Expr
	for p.tok().Kind != end {
		xs = append(xs, p.expr())
		if p.tok().Kind != lexer.Comma {
			break
		}
		p.next()
	}
	p.expect(end)
	return xs
}

func (p *parser) primary() ast.Expr {
	t := p.tok()
	switch t.Kind {
	case lexer.Int:
		p.next()
		return &ast.IntLit{LitPos: t.Pos, Raw: t.Raw, Val: parseInt(t.Raw)}
	case lexer.Decimal:
		p.next()
		return &ast.DecLit{LitPos: t.Pos, Raw: t.Raw}
	case lexer.String:
		p.next()
		return &ast.StrLit{LitPos: t.Pos, Val: t.Val}
	case lexer.KwTrue, lexer.KwFalse:
		p.next()
		return &ast.BoolLit{LitPos: t.Pos, Val: t.Kind == lexer.KwTrue}
	case lexer.KwNull:
		p.next()
		return &ast.NullLit{LitPos: t.Pos}
	case lexer.Ident:
		if p.peekKind(1) == lexer.FatArrow {
			id := p.ident()
			p.next()
			return &ast.Lambda{Start: t.Pos, Params: []*ast.Ident{id}, Body: p.expr()}
		}
		return &ast.Name{Id: p.ident()}
	case lexer.LParen:
		if p.isLambdaParams() {
			return p.lambda()
		}
		p.next()
		x := p.expr()
		p.expect(lexer.RParen)
		return x
	case lexer.LBrack:
		return p.list()
	case lexer.LBrace:
		return p.record()
	case lexer.KwIf:
		p.next()
		e := &ast.IfExpr{KwPos: t.Pos, Cond: p.expr()}
		p.expect(lexer.KwThen)
		e.Then = p.expr()
		p.expect(lexer.KwElse)
		e.Else = p.expr()
		return e
	}
	p.fail(diag.ExpectedExpr, t, "expected expression, found %s", t.Kind)
	return nil
}

// isLambdaParams looks ahead for "( ident {, ident} ) =>".
func (p *parser) isLambdaParams() bool {
	j := p.i + 1
	for {
		if p.toks[j].Kind != lexer.Ident {
			return false
		}
		j++
		switch p.toks[j].Kind {
		case lexer.Comma:
			j++
		case lexer.RParen:
			return j+1 < len(p.toks) && p.toks[j+1].Kind == lexer.FatArrow
		default:
			return false
		}
	}
}

func (p *parser) lambda() ast.Expr {
	l := &ast.Lambda{Start: p.next().Pos}
	for {
		l.Params = append(l.Params, p.ident())
		if p.tok().Kind != lexer.Comma {
			break
		}
		p.next()
	}
	p.expect(lexer.RParen)
	p.expect(lexer.FatArrow)
	l.Body = p.expr()
	return l
}

func (p *parser) list() ast.Expr {
	lb := p.next().Pos
	if p.tok().Kind == lexer.RBrack {
		p.next()
		return &ast.ListLit{LBrack: lb}
	}
	first := p.expr()
	if p.tok().Kind == lexer.KwFor {
		p.next()
		c := &ast.Comprehension{LBrack: lb, Elem: first, Var: p.ident()}
		p.expect(lexer.KwIn)
		c.Iter = p.expr()
		if p.tok().Kind == lexer.KwIf {
			p.next()
			c.Cond = p.expr()
		}
		p.expect(lexer.RBrack)
		return c
	}
	l := &ast.ListLit{LBrack: lb, Elems: []ast.Expr{first}}
	if p.tok().Kind == lexer.Comma {
		p.next()
		l.Elems = append(l.Elems, p.exprList(lexer.RBrack)...)
		return l
	}
	p.expect(lexer.RBrack)
	return l
}

func (p *parser) record() ast.Expr {
	r := &ast.RecordLit{LBrace: p.next().Pos}
	for p.tok().Kind != lexer.RBrace {
		f := &ast.RecordField{Key: p.ident()}
		p.expect(lexer.Colon)
		f.Value = p.expr()
		r.Fields = append(r.Fields, f)
		if p.tok().Kind != lexer.Comma {
			break
		}
		p.next()
	}
	p.expect(lexer.RBrace)
	return r
}
