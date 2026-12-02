package refinterp

import (
	"fmt"
	"strings"

	"conduit/internal/ast"
	"conduit/internal/decimal"
	"conduit/internal/notimpl"
)

type builtin func(args []Value) (Value, error)

// Builtins are the functions the reference interpreter knows. The full list
// with signatures is in docs/SPEC.md §6.2; the rest are task CD-1303.
var builtins map[string]builtin

func init() {
	builtins = map[string]builtin{
		"upper":    strFn(strings.ToUpper),
		"lower":    strFn(strings.ToLower),
		"trim":     strFn(func(s string) string { return strings.Trim(s, " \t\r\n") }),
		"len":      lenFn,
		"str":      strOf,
		"dec":      decOf,
		"round":    roundFn,
		"count":    countFn,
		"sum":      sumFn,
		"contains": containsFn,
	}
}

func evalCall(x *ast.Call, env *Env) (Value, error) {
	name, ok := x.Fun.(*ast.Name)
	if !ok {
		return nil, rtErr(RType, "callee is not a function name")
	}
	fn, ok := builtins[name.Id.Name]
	if !ok {
		if isPlannedBuiltin(name.Id.Name) {
			return nil, notimpl.New("CD-1303", "reference builtin "+name.Id.Name)
		}
		return nil, rtErr(RType, "unknown function %s", name.Id.Name)
	}
	args := make([]Value, len(x.Args))
	for i, a := range x.Args {
		v, err := Eval(a, env)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	return fn(args)
}

var planned = []string{"min", "max", "abs", "substr", "replace", "split", "join",
	"starts_with", "ends_with", "pad_left", "date", "timestamp", "format_date",
	"int", "first", "last", "sort_by", "distinct", "group_by", "concat", "flatten"}

func isPlannedBuiltin(name string) bool {
	for _, p := range planned {
		if p == name {
			return true
		}
	}
	return false
}

func arity(args []Value, n int, name string) error {
	if len(args) != n {
		return rtErr(RArgument, "%s takes %d arguments, got %d", name, n, len(args))
	}
	return nil
}

func strFn(f func(string) string) builtin {
	return func(args []Value) (Value, error) {
		if err := arity(args, 1, "string function"); err != nil {
			return nil, err
		}
		s, ok := args[0].(Str)
		if !ok {
			return nil, rtErr(RType, "want string")
		}
		return Str(f(string(s))), nil
	}
}

func lenFn(args []Value) (Value, error) {
	if err := arity(args, 1, "len"); err != nil {
		return nil, err
	}
	s, ok := args[0].(Str)
	if !ok {
		return nil, rtErr(RType, "len wants string")
	}
	return Int(strLen(string(s))), nil
}

func strOf(args []Value) (Value, error) {
	if err := arity(args, 1, "str"); err != nil {
		return nil, err
	}
	switch v := args[0].(type) {
	case Str:
		return v, nil
	case Int, Dec, Bool:
		return Str(Canonical(v)), nil
	}
	return nil, rtErr(RType, "str wants a scalar")
}

func decOf(args []Value) (Value, error) {
	if err := arity(args, 1, "dec"); err != nil {
		return nil, err
	}
	d, ok := toDec(args[0])
	if !ok {
		return nil, rtErr(RType, "dec wants a number")
	}
	return Dec{d}, nil
}

func roundFn(args []Value) (Value, error) {
	if err := arity(args, 2, "round"); err != nil {
		return nil, err
	}
	d, ok := toDec(args[0])
	places, ok2 := args[1].(Int)
	if !ok || !ok2 {
		return nil, rtErr(RType, "round wants (decimal, int)")
	}
	if places < 0 || places > decimal.MaxScale {
		return nil, rtErr(RArgument, "round places %d outside 0..18", places)
	}
	return Dec{decimal.Round(d, int(places))}, nil
}

func countFn(args []Value) (Value, error) {
	if err := arity(args, 1, "count"); err != nil {
		return nil, err
	}
	l, ok := args[0].(List)
	if !ok {
		return nil, rtErr(RType, "count wants a list")
	}
	return Int(len(l)), nil
}

func sumFn(args []Value) (Value, error) {
	if err := arity(args, 2, "sum"); err != nil {
		return nil, err
	}
	l, ok := args[0].(List)
	f, ok2 := args[1].(*Func)
	if !ok || !ok2 {
		return nil, rtErr(RType, "sum wants (list, lambda)")
	}
	var acc Value = Int(0)
	for _, e := range l {
		v, err := apply(f, e)
		if err != nil {
			return nil, err
		}
		if acc, err = arith("+", acc, v); err != nil {
			return nil, err
		}
	}
	return acc, nil
}

func containsFn(args []Value) (Value, error) {
	if err := arity(args, 2, "contains"); err != nil {
		return nil, err
	}
	s, ok := args[0].(Str)
	sub, ok2 := args[1].(Str)
	if !ok || !ok2 {
		return nil, rtErr(RType, "contains wants (string, string)")
	}
	return Bool(strings.Contains(string(s), string(sub))), nil
}

// String returns a short description, used in runner output.
func String(v Value) string { return fmt.Sprintf("%T %s", v, Canonical(v)) }
