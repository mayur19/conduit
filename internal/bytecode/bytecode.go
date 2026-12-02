// Package bytecode defines the instruction set of the streaming engine
// (docs/SPEC.md §7). The encoding is planned (CD-601).
package bytecode

// Op is one instruction opcode.
type Op uint8

// Program is a compiled flow: one function per map plus the reader and
// writer plans that feed and drain it.
type Program struct {
	Version   uint16
	Consts    []byte
	Functions []Function
}

// Function is the code of one map or lambda.
type Function struct {
	Name      string
	NumLocals int
	Code      []byte
	Lines     []LineEntry // pc to source position, for runtime errors
}

// LineEntry maps a pc to a source line and column.
type LineEntry struct {
	PC        int
	Line, Col int
}
