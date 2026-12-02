package decimal

import "testing"

func mustParse(t *testing.T, s string) D {
	t.Helper()
	d, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestStringKeepsScale(t *testing.T) {
	for _, s := range []string{"0", "2.50", "-0.05", "123.000", "0.000000000000000001"} {
		if got := mustParse(t, s).String(); got != s {
			t.Errorf("%s printed as %s", s, got)
		}
	}
	if got := mustParse(t, "-0.00").String(); got != "0.00" {
		t.Errorf("negative zero printed as %s", got)
	}
}

func TestDivRounding(t *testing.T) {
	cases := []struct{ a, b, want string }{
		{"1", "3", "0.333333"},
		{"2", "3", "0.666667"},
		{"1", "8", "0.125000"},
		{"0.0000005", "1", "0.0000005000000"},
		{"1", "-3", "-0.333333"},
		{"5", "2", "2.500000"},
		{"0.0000000000000000025", "1", ""},
	}
	for _, c := range cases {
		a, err := Parse(c.a)
		if err != nil {
			if c.want == "" {
				continue // more than 18 fraction digits is rejected
			}
			t.Fatal(err)
		}
		q, err := Div(a, mustParse(t, c.b))
		if err != nil {
			t.Fatal(err)
		}
		if q.String() != c.want {
			t.Errorf("%s/%s = %s want %s", c.a, c.b, q, c.want)
		}
	}
	if _, err := Div(mustParse(t, "1"), mustParse(t, "0.00")); err != ErrDivZero {
		t.Errorf("division by zero: %v", err)
	}
}

func TestHalfEvenAtTie(t *testing.T) {
	// 0.5000005 / 1 at scale 13 is exact; 1/2 at scale 6 is exact. Ties
	// only arise in Round and Mul.
	if got := Round(mustParse(t, "0.125"), 2).String(); got != "0.12" {
		t.Errorf("round 0.125 -> %s", got)
	}
	if got := Round(mustParse(t, "0.135"), 2).String(); got != "0.14" {
		t.Errorf("round 0.135 -> %s", got)
	}
	if got := Mul(mustParse(t, "0.000000005"), mustParse(t, "0.0000000005")).String(); got != "0.000000000000000002" {
		t.Errorf("mul tie -> %s", got)
	}
}
