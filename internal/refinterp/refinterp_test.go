package refinterp_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"conduit/internal/parser"
	"conduit/internal/refinterp"
)

type fixtures struct {
	Env   map[string]string `json:"env"`
	Cases []struct {
		Expr string `json:"expr"`
		Want string `json:"want"`
	} `json:"cases"`
}

func eval(t *testing.T, src string, env *refinterp.Env) (string, error) {
	t.Helper()
	x, err := parser.ParseExpr([]byte(src))
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	v, err := refinterp.Eval(x, env)
	if err != nil {
		var re *refinterp.RuntimeError
		if errors.As(err, &re) {
			return "error " + re.Code, nil
		}
		return "", err
	}
	return refinterp.Canonical(v), nil
}

// TestHandWorked checks the reference interpreter against results worked
// out by hand in tests/reference/expressions.json.
func TestHandWorked(t *testing.T) {
	data, err := os.ReadFile("../../tests/reference/expressions.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx fixtures
	if err := json.Unmarshal(data, &fx); err != nil {
		t.Fatal(err)
	}
	env := refinterp.NewEnv(nil)
	for name, src := range fx.Env {
		x, err := parser.ParseExpr([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		v, err := refinterp.Eval(x, refinterp.NewEnv(nil))
		if err != nil {
			t.Fatal(err)
		}
		env.Set(name, v)
	}
	if len(fx.Cases) < 40 {
		t.Fatalf("only %d fixtures", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		got, err := eval(t, c.Expr, env)
		if err != nil {
			t.Errorf("%s: %v", c.Expr, err)
			continue
		}
		if got != c.Want {
			t.Errorf("%s: got %s want %s", c.Expr, got, c.Want)
		}
	}
}

func TestPlannedBuiltin(t *testing.T) {
	_, err := eval(t, "min(1, 2)", refinterp.NewEnv(nil))
	if err == nil {
		t.Fatal("min should be planned, not implemented")
	}
}
