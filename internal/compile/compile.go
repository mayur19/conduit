// Package compile lowers checked maps and flows to bytecode (docs/SPEC.md
// §7). Planned: CD-601..CD-618.
package compile

import (
	"conduit/internal/ast"
	"conduit/internal/bytecode"
	"conduit/internal/check"
	"conduit/internal/notimpl"
)

// Compile lowers a checked file.
func Compile(f *ast.File, info *check.Info) (*bytecode.Program, error) {
	return nil, notimpl.New("CD-601", "bytecode compiler")
}

// CompileExpr compiles one expression over a single record parameter r.
// The cross-check runner uses it to compare the engine with the reference
// interpreter expression by expression.
func CompileExpr(x ast.Expr, param string) (*bytecode.Program, error) {
	return nil, notimpl.New("CD-605", "expression compilation")
}
