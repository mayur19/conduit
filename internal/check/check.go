// Package check resolves declarations and type-checks maps and flows
// (docs/SPEC.md §4 and §5). Both phases are planned.
package check

import (
	"conduit/internal/ast"
	"conduit/internal/notimpl"
)

// Info is what later phases need from the checker: resolved schemas, the
// type of every expression and the layout of every record.
type Info struct {
	Schemas map[string]*Schema
	Types   map[ast.Expr]Type
}

// Schema is a resolved schema.
type Schema struct {
	Name   string
	Format string
	Fields []Field
}

// Field is a resolved schema field.
type Field struct {
	Name     string
	Type     Type
	Location string // @path / @attr / @key / @col / @index, normalised
}

// Type is a resolved type.
type Type interface{ String() string }

// Resolve runs the declaration phase: duplicate names, schema fields,
// annotations, paths and every type expression in the file.
func Resolve(f *ast.File) (*Info, error) {
	return nil, notimpl.New("CD-301", "declaration and schema resolution")
}

// TypeCheck runs the type phase over maps and flows.
func TypeCheck(f *ast.File, info *Info) error {
	return notimpl.New("CD-401", "type checking of maps and flows")
}
