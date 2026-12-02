package parser

import (
	"fmt"
	"strings"

	"conduit/internal/ast"
)

// show prints an expression fully parenthesised, for shape tests.
func show(x ast.Expr) string {
	switch x := x.(type) {
	case *ast.IntLit:
		return x.Raw
	case *ast.DecLit:
		return x.Raw
	case *ast.StrLit:
		return fmt.Sprintf("%q", x.Val)
	case *ast.BoolLit:
		return fmt.Sprint(x.Val)
	case *ast.NullLit:
		return "null"
	case *ast.Name:
		return x.Id.Name
	case *ast.Unary:
		if x.Op == "not" {
			return "(not " + show(x.X) + ")"
		}
		return "(" + x.Op + show(x.X) + ")"
	case *ast.Binary:
		return "(" + show(x.X) + " " + x.Op + " " + show(x.Y) + ")"
	case *ast.Call:
		return show(x.Fun) + "(" + list(x.Args) + ")"
	case *ast.Selector:
		return show(x.X) + "." + x.Field.Name
	case *ast.Index:
		return show(x.X) + "[" + show(x.I) + "]"
	case *ast.IfExpr:
		return "(if " + show(x.Cond) + " then " + show(x.Then) + " else " + show(x.Else) + ")"
	case *ast.ListLit:
		return "[" + list(x.Elems) + "]"
	case *ast.Comprehension:
		s := "[" + show(x.Elem) + " for " + x.Var.Name + " in " + show(x.Iter)
		if x.Cond != nil {
			s += " if " + show(x.Cond)
		}
		return s + "]"
	case *ast.RecordLit:
		parts := make([]string, len(x.Fields))
		for i, f := range x.Fields {
			parts[i] = f.Key.Name + ": " + show(f.Value)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case *ast.Lambda:
		ps := make([]string, len(x.Params))
		for i, p := range x.Params {
			ps[i] = p.Name
		}
		return "((" + strings.Join(ps, ", ") + ") => " + show(x.Body) + ")"
	}
	return fmt.Sprintf("<%T>", x)
}

func list(xs []ast.Expr) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = show(x)
	}
	return strings.Join(parts, ", ")
}
