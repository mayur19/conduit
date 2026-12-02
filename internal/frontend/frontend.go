// Package frontend runs the compiler phases in order and reports the
// expected diagnostic of a program: the earliest error of the first phase
// that fails (docs/SPEC.md §9.1).
package frontend

import (
	"errors"

	"conduit/internal/ast"
	"conduit/internal/check"
	"conduit/internal/diag"
	"conduit/internal/parser"
)

// Result is the outcome of checking one program.
type Result struct {
	File *ast.File
	Info *check.Info
	Diag *diag.Diagnostic // nil if the program is accepted
}

// Check runs lex, parse, resolve and type phases. It returns a non-nil
// error only when a phase is not implemented yet.
func Check(src []byte) (Result, error) {
	f, err := parser.ParseFile(src)
	if err != nil {
		var d *diag.Diagnostic
		if errors.As(err, &d) {
			return Result{Diag: d}, nil
		}
		return Result{}, err
	}
	info, err := check.Resolve(f)
	if err != nil {
		var d *diag.Diagnostic
		if errors.As(err, &d) {
			return Result{File: f, Diag: d}, nil
		}
		return Result{}, err
	}
	if err := check.TypeCheck(f, info); err != nil {
		var d *diag.Diagnostic
		if errors.As(err, &d) {
			return Result{File: f, Info: info, Diag: d}, nil
		}
		return Result{}, err
	}
	return Result{File: f, Info: info}, nil
}
