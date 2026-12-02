package refinterp

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"conduit/internal/ast"
	"conduit/internal/decimal"
	"conduit/internal/notimpl"
)

// RuntimeError is a failure while evaluating a message. Code is one of the
// R-codes in docs/SPEC.md §6.3.
type RuntimeError struct {
	Code string
	Msg  string
}

func (e *RuntimeError) Error() string { return e.Code + ": " + e.Msg }

func rtErr(code, format string, args ...any) error {
	return &RuntimeError{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// Runtime error codes.
const (
	ROverflow  = "R001"
	RDivZero   = "R002"
	RNullField = "R003"
	RIndex     = "R004"
	RType      = "R005" // only reachable for programs the checker rejects
	RArgument  = "R006"
)

// Env is a chain of scopes.
type Env struct {
	vars   map[string]Value
	parent *Env
}

// NewEnv returns an empty scope with an optional parent.
func NewEnv(parent *Env) *Env { return &Env{vars: map[string]Value{}, parent: parent} }

// Set binds name in this scope.
func (e *Env) Set(name string, v Value) { e.vars[name] = v }

// Get looks name up through the scope chain.
func (e *Env) Get(name string) (Value, bool) {
	for s := e; s != nil; s = s.parent {
		if v, ok := s.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

// Eval evaluates x in env.
func Eval(x ast.Expr, env *Env) (Value, error) {
	switch x := x.(type) {
	case *ast.IntLit:
		return Int(x.Val), nil
	case *ast.DecLit:
		d, err := decimal.Parse(x.Raw)
		if err != nil {
			return nil, err
		}
		return Dec{d}, nil
	case *ast.StrLit:
		return Str(x.Val), nil
	case *ast.BoolLit:
		return Bool(x.Val), nil
	case *ast.NullLit:
		return Null{}, nil
	case *ast.Name:
		v, ok := env.Get(x.Id.Name)
		if !ok {
			return nil, rtErr(RType, "undefined name %s", x.Id.Name)
		}
		return v, nil
	case *ast.Unary:
		return evalUnary(x, env)
	case *ast.Binary:
		return evalBinary(x, env)
	case *ast.IfExpr:
		c, err := evalBool(x.Cond, env)
		if err != nil {
			return nil, err
		}
		if c {
			return Eval(x.Then, env)
		}
		return Eval(x.Else, env)
	case *ast.Selector:
		return evalSelector(x, env)
	case *ast.Index:
		return evalIndex(x, env)
	case *ast.ListLit:
		out := make(List, 0, len(x.Elems))
		for _, e := range x.Elems {
			v, err := Eval(e, env)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case *ast.RecordLit:
		keys := make([]string, 0, len(x.Fields))
		vals := make([]Value, 0, len(x.Fields))
		for _, f := range x.Fields {
			v, err := Eval(f.Value, env)
			if err != nil {
				return nil, err
			}
			keys = append(keys, f.Key.Name)
			vals = append(vals, v)
		}
		return NewRecord(keys, vals), nil
	case *ast.Lambda:
		ps := make([]string, len(x.Params))
		for i, p := range x.Params {
			ps[i] = p.Name
		}
		return &Func{Params: ps, Body: x.Body, Env: env}, nil
	case *ast.Comprehension:
		return evalComprehension(x, env)
	case *ast.Call:
		return evalCall(x, env)
	}
	return nil, notimpl.New("CD-1301", fmt.Sprintf("reference evaluation of %T", x))
}

func evalBool(x ast.Expr, env *Env) (bool, error) {
	v, err := Eval(x, env)
	if err != nil {
		return false, err
	}
	b, ok := v.(Bool)
	if !ok {
		return false, rtErr(RType, "condition is %s", Canonical(v))
	}
	return bool(b), nil
}

func evalUnary(x *ast.Unary, env *Env) (Value, error) {
	v, err := Eval(x.X, env)
	if err != nil {
		return nil, err
	}
	switch x.Op {
	case "not":
		b, ok := v.(Bool)
		if !ok {
			return nil, rtErr(RType, "not on %s", Canonical(v))
		}
		return !b, nil
	case "-":
		switch v := v.(type) {
		case Int:
			if v == math.MinInt64 {
				return nil, rtErr(ROverflow, "integer overflow")
			}
			return -v, nil
		case Dec:
			return Dec{decimal.Neg(v.D)}, nil
		}
	}
	return nil, rtErr(RType, "%s on %s", x.Op, Canonical(v))
}

func evalBinary(x *ast.Binary, env *Env) (Value, error) {
	switch x.Op {
	case "and", "or":
		l, err := evalBool(x.X, env)
		if err != nil {
			return nil, err
		}
		if (x.Op == "and" && !l) || (x.Op == "or" && l) {
			return Bool(l), nil
		}
		r, err := evalBool(x.Y, env)
		return Bool(r), err
	case "??":
		l, err := Eval(x.X, env)
		if err != nil {
			return nil, err
		}
		if _, isNull := l.(Null); !isNull {
			return l, nil
		}
		return Eval(x.Y, env)
	}
	l, err := Eval(x.X, env)
	if err != nil {
		return nil, err
	}
	r, err := Eval(x.Y, env)
	if err != nil {
		return nil, err
	}
	switch x.Op {
	case "+", "-", "*", "/", "%":
		return arith(x.Op, l, r)
	case "++":
		ls, ok1 := l.(Str)
		rs, ok2 := r.(Str)
		if !ok1 || !ok2 {
			return nil, rtErr(RType, "++ needs strings")
		}
		return ls + rs, nil
	case "==", "!=":
		eq, err := equal(l, r)
		if err != nil {
			return nil, err
		}
		return Bool(eq == (x.Op == "==")), nil
	case "<", "<=", ">", ">=":
		c, err := order(l, r)
		if err != nil {
			return nil, err
		}
		switch x.Op {
		case "<":
			return Bool(c < 0), nil
		case "<=":
			return Bool(c <= 0), nil
		case ">":
			return Bool(c > 0), nil
		}
		return Bool(c >= 0), nil
	}
	return nil, rtErr(RType, "unknown operator %s", x.Op)
}

func toDec(v Value) (decimal.D, bool) {
	switch v := v.(type) {
	case Int:
		return decimal.FromInt(int64(v)), true
	case Dec:
		return v.D, true
	}
	return decimal.D{}, false
}

func arith(op string, l, r Value) (Value, error) {
	li, lInt := l.(Int)
	ri, rInt := r.(Int)
	if lInt && rInt {
		return intArith(op, int64(li), int64(ri))
	}
	if op == "%" {
		return nil, rtErr(RType, "%% needs integers")
	}
	ld, ok1 := toDec(l)
	rd, ok2 := toDec(r)
	if !ok1 || !ok2 {
		return nil, rtErr(RType, "%s needs numbers", op)
	}
	switch op {
	case "+":
		return Dec{decimal.Add(ld, rd)}, nil
	case "-":
		return Dec{decimal.Sub(ld, rd)}, nil
	case "*":
		return Dec{decimal.Mul(ld, rd)}, nil
	}
	q, err := decimal.Div(ld, rd)
	if errors.Is(err, decimal.ErrDivZero) {
		return nil, rtErr(RDivZero, "division by zero")
	}
	return Dec{q}, err
}

func intArith(op string, a, b int64) (Value, error) {
	overflow := rtErr(ROverflow, "integer overflow")
	switch op {
	case "+":
		s := a + b
		if (s > a) != (b > 0) {
			return nil, overflow
		}
		return Int(s), nil
	case "-":
		s := a - b
		if (s < a) != (b > 0) {
			return nil, overflow
		}
		return Int(s), nil
	case "*":
		if a == 0 || b == 0 {
			return Int(0), nil
		}
		p := a * b
		if p/b != a || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
			return nil, overflow
		}
		return Int(p), nil
	case "/", "%":
		if b == 0 {
			return nil, rtErr(RDivZero, "division by zero")
		}
		if a == math.MinInt64 && b == -1 {
			if op == "%" {
				return Int(0), nil
			}
			return nil, overflow
		}
		if op == "/" {
			return Int(a / b), nil
		}
		return Int(a % b), nil
	}
	return nil, rtErr(RType, "unknown operator %s", op)
}

func equal(l, r Value) (bool, error) {
	_, ln := l.(Null)
	_, rn := r.(Null)
	if ln || rn {
		return ln && rn, nil
	}
	if ld, ok := toDec(l); ok {
		rd, ok := toDec(r)
		if !ok {
			return false, rtErr(RType, "cannot compare")
		}
		return decimal.Cmp(ld, rd) == 0, nil
	}
	switch lv := l.(type) {
	case Str:
		rv, ok := r.(Str)
		return ok && lv == rv, typeErrIf(!ok)
	case Bool:
		rv, ok := r.(Bool)
		return ok && lv == rv, typeErrIf(!ok)
	}
	return false, rtErr(RType, "values cannot be compared")
}

func typeErrIf(bad bool) error {
	if bad {
		return rtErr(RType, "cannot compare")
	}
	return nil
}

func order(l, r Value) (int, error) {
	if ld, ok := toDec(l); ok {
		if rd, ok := toDec(r); ok {
			return decimal.Cmp(ld, rd), nil
		}
	}
	ls, ok1 := l.(Str)
	rs, ok2 := r.(Str)
	if ok1 && ok2 {
		return strings.Compare(string(ls), string(rs)), nil
	}
	return 0, rtErr(RType, "values cannot be ordered")
}

func evalSelector(x *ast.Selector, env *Env) (Value, error) {
	v, err := Eval(x.X, env)
	if err != nil {
		return nil, err
	}
	switch v := v.(type) {
	case *Record:
		f, ok := v.Vals[x.Field.Name]
		if !ok {
			return Null{}, nil // absent optional field
		}
		return f, nil
	case Null:
		return nil, rtErr(RNullField, "field %s of null", x.Field.Name)
	}
	return nil, rtErr(RType, "field %s of %s", x.Field.Name, Canonical(v))
}

func evalIndex(x *ast.Index, env *Env) (Value, error) {
	v, err := Eval(x.X, env)
	if err != nil {
		return nil, err
	}
	i, err := Eval(x.I, env)
	if err != nil {
		return nil, err
	}
	l, ok1 := v.(List)
	n, ok2 := i.(Int)
	if !ok1 || !ok2 {
		return nil, rtErr(RType, "bad index")
	}
	if n < 0 || int(n) >= len(l) {
		return nil, rtErr(RIndex, "index %d out of range [0, %d)", n, len(l))
	}
	return l[n], nil
}

func evalComprehension(x *ast.Comprehension, env *Env) (Value, error) {
	it, err := Eval(x.Iter, env)
	if err != nil {
		return nil, err
	}
	l, ok := it.(List)
	if !ok {
		return nil, rtErr(RType, "not a list")
	}
	out := List{}
	for _, e := range l {
		scope := NewEnv(env)
		scope.Set(x.Var.Name, e)
		if x.Cond != nil {
			keep, err := evalBool(x.Cond, scope)
			if err != nil {
				return nil, err
			}
			if !keep {
				continue
			}
		}
		v, err := Eval(x.Elem, scope)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// apply calls a lambda with args.
func apply(f *Func, args ...Value) (Value, error) {
	if len(args) != len(f.Params) {
		return nil, rtErr(RType, "lambda takes %d arguments", len(f.Params))
	}
	scope := NewEnv(f.Env)
	for i, p := range f.Params {
		scope.Set(p, args[i])
	}
	return Eval(f.Body, scope)
}
