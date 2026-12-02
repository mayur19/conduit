// Package ast holds the syntax tree of a Conduit file (docs/SPEC.md §3).
package ast

import "conduit/internal/source"

// Node is any syntax tree node. Pos is the node's anchor position.
type Node interface{ Pos() source.Pos }

// Ident is a name and where it appears.
type Ident struct {
	Name    string
	NamePos source.Pos
}

func (i *Ident) Pos() source.Pos { return i.NamePos }

// File is a whole source file.
type File struct {
	Decls []Decl
}

// Decl is a top-level declaration.
type Decl interface {
	Node
	declNode()
}

// SchemaDecl declares a record shape and how it is read or written.
type SchemaDecl struct {
	KwPos  source.Pos
	Name   *Ident
	Format *Ident // json, xml or csv
	Root   *StrLit
	LBrace source.Pos
	Fields []*FieldDecl
}

// FieldDecl is one field of a schema.
type FieldDecl struct {
	KwPos  source.Pos
	Name   *Ident
	Type   *TypeExpr
	Annots []*Annotation
}

// TypeExpr names a type: int, list<Item>, string?, ...
type TypeExpr struct {
	Name     *Ident
	Args     []*TypeExpr
	Optional bool
}

func (t *TypeExpr) Pos() source.Pos { return t.Name.NamePos }

// Annotation is @name(args) on a field. Arguments are literals.
type Annotation struct {
	AtPos source.Pos
	Name  *Ident
	Args  []Expr
}

func (a *Annotation) Pos() source.Pos { return a.AtPos }

// MapDecl is a mapping from one record type to another.
type MapDecl struct {
	KwPos  source.Pos
	Name   *Ident
	Params []*Param
	Result *TypeExpr
	Body   *Block
}

// Param is a map parameter.
type Param struct {
	Name *Ident
	Type *TypeExpr
}

// FlowDecl wires a reader, maps and a writer together.
type FlowDecl struct {
	KwPos  source.Pos
	Name   *Ident
	LBrace source.Pos
	Steps  []FlowStep
}

func (d *SchemaDecl) Pos() source.Pos { return d.KwPos }
func (d *MapDecl) Pos() source.Pos    { return d.KwPos }
func (d *FlowDecl) Pos() source.Pos   { return d.KwPos }
func (*SchemaDecl) declNode()         {}
func (*MapDecl) declNode()            {}
func (*FlowDecl) declNode()           {}

// FlowStep is one step of a flow.
type FlowStep interface {
	Node
	stepNode()
}

// ReadStep is: read FORMAT [lines] PATH [each NAME] as SCHEMA.
type ReadStep struct {
	KwPos  source.Pos
	Format *Ident
	Lines  bool
	Path   *StrLit
	Each   *StrLit
	Schema *Ident
}

// ApplyStep is: apply MAP.
type ApplyStep struct {
	KwPos source.Pos
	Map   *Ident
}

// WriteStep is: write FORMAT [lines] PATH.
type WriteStep struct {
	KwPos  source.Pos
	Format *Ident
	Lines  bool
	Path   *StrLit
}

// ParallelStep is: parallel N.
type ParallelStep struct {
	KwPos source.Pos
	N     *IntLit
}

// OrderStep is: order input | order none.
type OrderStep struct {
	KwPos source.Pos
	Mode  *Ident
}

func (s *ReadStep) Pos() source.Pos     { return s.KwPos }
func (s *ApplyStep) Pos() source.Pos    { return s.KwPos }
func (s *WriteStep) Pos() source.Pos    { return s.KwPos }
func (s *ParallelStep) Pos() source.Pos { return s.KwPos }
func (s *OrderStep) Pos() source.Pos    { return s.KwPos }
func (*ReadStep) stepNode()             {}
func (*ApplyStep) stepNode()            {}
func (*WriteStep) stepNode()            {}
func (*ParallelStep) stepNode()         {}
func (*OrderStep) stepNode()            {}

// Block is a braced statement list.
type Block struct {
	LBrace source.Pos
	Stmts  []Stmt
}

// Stmt is a statement inside a map body.
type Stmt interface {
	Node
	stmtNode()
}

// LetStmt binds a name: let NAME [: TYPE] = EXPR.
type LetStmt struct {
	KwPos source.Pos
	Name  *Ident
	Type  *TypeExpr
	Value Expr
}

// EmitStmt produces one output record.
type EmitStmt struct {
	KwPos source.Pos
	Value Expr
}

// IfStmt is if COND BLOCK [else BLOCK|IfStmt].
type IfStmt struct {
	KwPos source.Pos
	Cond  Expr
	Then  *Block
	Else  Stmt // *Block wrapped in BlockStmt, or *IfStmt
}

// BlockStmt wraps a block used as an else branch.
type BlockStmt struct{ Block *Block }

// ForStmt is for NAME in EXPR BLOCK.
type ForStmt struct {
	KwPos source.Pos
	Var   *Ident
	Iter  Expr
	Body  *Block
}

// SkipStmt drops the current input.
type SkipStmt struct{ KwPos source.Pos }

// FailStmt routes the input to the error output: fail "reason".
type FailStmt struct {
	KwPos  source.Pos
	Reason *StrLit
}

func (s *LetStmt) Pos() source.Pos   { return s.KwPos }
func (s *EmitStmt) Pos() source.Pos  { return s.KwPos }
func (s *IfStmt) Pos() source.Pos    { return s.KwPos }
func (s *BlockStmt) Pos() source.Pos { return s.Block.LBrace }
func (s *ForStmt) Pos() source.Pos   { return s.KwPos }
func (s *SkipStmt) Pos() source.Pos  { return s.KwPos }
func (s *FailStmt) Pos() source.Pos  { return s.KwPos }
func (*LetStmt) stmtNode()           {}
func (*EmitStmt) stmtNode()          {}
func (*IfStmt) stmtNode()            {}
func (*BlockStmt) stmtNode()         {}
func (*ForStmt) stmtNode()           {}
func (*SkipStmt) stmtNode()          {}
func (*FailStmt) stmtNode()          {}

// Expr is an expression.
type Expr interface {
	Node
	exprNode()
}

type (
	// IntLit is an integer literal.
	IntLit struct {
		LitPos source.Pos
		Raw    string
		Val    int64
	}
	// DecLit is a decimal literal; Raw keeps its scale.
	DecLit struct {
		LitPos source.Pos
		Raw    string
	}
	// StrLit is a string literal with its decoded value.
	StrLit struct {
		LitPos source.Pos
		Val    string
	}
	// BoolLit is true or false.
	BoolLit struct {
		LitPos source.Pos
		Val    bool
	}
	// NullLit is null.
	NullLit struct{ LitPos source.Pos }
	// Name is a reference to a binding.
	Name struct{ Id *Ident }
	// Unary is -X or not X.
	Unary struct {
		OpPos source.Pos
		Op    string
		X     Expr
	}
	// Binary is X op Y.
	Binary struct {
		X     Expr
		OpPos source.Pos
		Op    string
		Y     Expr
	}
	// Call is F(args).
	Call struct {
		Fun    Expr
		LParen source.Pos
		Args   []Expr
	}
	// Selector is X.Field.
	Selector struct {
		X     Expr
		Field *Ident
	}
	// Index is X[I].
	Index struct {
		X      Expr
		LBrack source.Pos
		I      Expr
	}
	// IfExpr is if C then A else B.
	IfExpr struct {
		KwPos            source.Pos
		Cond, Then, Else Expr
	}
	// ListLit is [a, b, c].
	ListLit struct {
		LBrack source.Pos
		Elems  []Expr
	}
	// Comprehension is [E for V in L if C].
	Comprehension struct {
		LBrack source.Pos
		Elem   Expr
		Var    *Ident
		Iter   Expr
		Cond   Expr // may be nil
	}
	// RecordLit is { k: v, ... }.
	RecordLit struct {
		LBrace source.Pos
		Fields []*RecordField
	}
	// RecordField is one k: v entry.
	RecordField struct {
		Key   *Ident
		Value Expr
	}
	// Lambda is x => e or (x, y) => e.
	Lambda struct {
		Start  source.Pos
		Params []*Ident
		Body   Expr
	}
)

func (e *IntLit) Pos() source.Pos        { return e.LitPos }
func (e *DecLit) Pos() source.Pos        { return e.LitPos }
func (e *StrLit) Pos() source.Pos        { return e.LitPos }
func (e *BoolLit) Pos() source.Pos       { return e.LitPos }
func (e *NullLit) Pos() source.Pos       { return e.LitPos }
func (e *Name) Pos() source.Pos          { return e.Id.NamePos }
func (e *Unary) Pos() source.Pos         { return e.OpPos }
func (e *Binary) Pos() source.Pos        { return e.X.Pos() }
func (e *Call) Pos() source.Pos          { return e.Fun.Pos() }
func (e *Selector) Pos() source.Pos      { return e.X.Pos() }
func (e *Index) Pos() source.Pos         { return e.X.Pos() }
func (e *IfExpr) Pos() source.Pos        { return e.KwPos }
func (e *ListLit) Pos() source.Pos       { return e.LBrack }
func (e *Comprehension) Pos() source.Pos { return e.LBrack }
func (e *RecordLit) Pos() source.Pos     { return e.LBrace }
func (e *Lambda) Pos() source.Pos        { return e.Start }
func (*IntLit) exprNode()                {}
func (*DecLit) exprNode()                {}
func (*StrLit) exprNode()                {}
func (*BoolLit) exprNode()               {}
func (*NullLit) exprNode()               {}
func (*Name) exprNode()                  {}
func (*Unary) exprNode()                 {}
func (*Binary) exprNode()                {}
func (*Call) exprNode()                  {}
func (*Selector) exprNode()              {}
func (*Index) exprNode()                 {}
func (*IfExpr) exprNode()                {}
func (*ListLit) exprNode()               {}
func (*Comprehension) exprNode()         {}
func (*RecordLit) exprNode()             {}
func (*Lambda) exprNode()                {}
