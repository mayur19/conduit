// Package vm runs bytecode over a stream of messages in constant memory
// (docs/SPEC.md §7, §8). Planned: CD-701..CD-716.
package vm

import (
	"conduit/internal/bytecode"
	"conduit/internal/notimpl"
)

// Machine executes one program. Each worker thread owns one machine.
type Machine struct {
	prog *bytecode.Program
}

// New prepares a machine for prog.
func New(prog *bytecode.Program) (*Machine, error) {
	return nil, notimpl.New("CD-701", "bytecode interpreter")
}

// EvalCanonical runs an expression program against one input record given
// in canonical form and returns the result in canonical form.
func (m *Machine) EvalCanonical(input string) (string, error) {
	return "", notimpl.New("CD-702", "expression evaluation in the engine")
}
