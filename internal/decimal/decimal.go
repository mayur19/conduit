// Package decimal implements the exact decimal type of the language
// (docs/SPEC.md §5.2). A value is coefficient × 10^-scale with
// 0 <= scale <= 18. Scale is preserved and printed: 2.50 stays 2.50.
package decimal

import (
	"errors"
	"math/big"
	"strings"
)

// MaxScale is the largest scale a value may have.
const MaxScale = 18

// DivExtraScale is added to the larger operand scale for division.
const DivExtraScale = 6

// D is an exact decimal. The zero value is 0 with scale 0.
type D struct {
	coef  big.Int
	scale int
}

// ErrDivZero is returned when dividing by zero.
var ErrDivZero = errors.New("division by zero")

var ten = big.NewInt(10)

func pow10(n int) *big.Int { return new(big.Int).Exp(ten, big.NewInt(int64(n)), nil) }

// Parse reads a literal such as "12", "-0.50" or "3.125".
func Parse(s string) (D, error) {
	var d D
	neg := strings.HasPrefix(s, "-")
	body := strings.TrimPrefix(s, "-")
	intPart, frac, hasDot := strings.Cut(body, ".")
	if intPart == "" || (hasDot && frac == "") || len(frac) > MaxScale {
		return D{}, errors.New("bad decimal " + s)
	}
	if _, ok := d.coef.SetString(intPart+frac, 10); !ok {
		return D{}, errors.New("bad decimal " + s)
	}
	if neg {
		d.coef.Neg(&d.coef)
	}
	d.scale = len(frac)
	return d, nil
}

// FromInt returns v with scale 0.
func FromInt(v int64) D {
	var d D
	d.coef.SetInt64(v)
	return d
}

// Scale returns the number of digits after the point.
func (a D) Scale() int { return a.scale }

func (a D) rescaled(scale int) *big.Int {
	c := new(big.Int).Set(&a.coef)
	if scale > a.scale {
		c.Mul(c, pow10(scale-a.scale))
	}
	return c
}

func newD(c *big.Int, scale int) D {
	var d D
	d.coef.Set(c)
	d.scale = scale
	return d
}

// Add returns a+b with scale max(a.scale, b.scale).
func Add(a, b D) D {
	s := max(a.scale, b.scale)
	return newD(new(big.Int).Add(a.rescaled(s), b.rescaled(s)), s)
}

// Sub returns a-b with scale max(a.scale, b.scale).
func Sub(a, b D) D {
	s := max(a.scale, b.scale)
	return newD(new(big.Int).Sub(a.rescaled(s), b.rescaled(s)), s)
}

// Neg returns -a.
func Neg(a D) D { return newD(new(big.Int).Neg(&a.coef), a.scale) }

// Mul returns a*b. The exact scale is a.scale+b.scale; above MaxScale the
// result is rounded half-even to MaxScale.
func Mul(a, b D) D {
	c := new(big.Int).Mul(&a.coef, &b.coef)
	s := a.scale + b.scale
	if s > MaxScale {
		return newD(roundHalfEven(c, s-MaxScale), MaxScale)
	}
	return newD(c, s)
}

// Div returns a/b rounded half-even to scale min(max(a.scale, b.scale)+6, 18).
func Div(a, b D) (D, error) {
	if b.coef.Sign() == 0 {
		return D{}, ErrDivZero
	}
	s := min(max(a.scale, b.scale)+DivExtraScale, MaxScale)
	// a/b = (ca/10^sa) / (cb/10^sb); scaled by 10^s and one guard digit.
	num := new(big.Int).Mul(&a.coef, pow10(s+1+b.scale))
	den := new(big.Int).Mul(&b.coef, pow10(a.scale))
	q := new(big.Int).Quo(num, den)
	rem := new(big.Int).Rem(num, den)
	// q has one guard digit; a non-zero remainder breaks ties upward.
	return newD(roundGuard(q, rem.Sign() != 0), s), nil
}

// Round returns a rounded half-even to places digits (0..18). A value with
// fewer digits is returned with its scale raised to places.
func Round(a D, places int) D {
	if places >= a.scale {
		return newD(a.rescaled(places), places)
	}
	return newD(roundHalfEven(new(big.Int).Set(&a.coef), a.scale-places), places)
}

// roundHalfEven divides c by 10^drop, rounding half to even.
func roundHalfEven(c *big.Int, drop int) *big.Int {
	d := pow10(drop)
	q, r := new(big.Int).QuoRem(c, d, new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(r), big.NewInt(2))
	switch twice.Cmp(d) {
	case 1:
		q.Add(q, big.NewInt(int64(c.Sign())))
	case 0:
		if q.Bit(0) == 1 {
			q.Add(q, big.NewInt(int64(c.Sign())))
		}
	}
	return q
}

// roundGuard drops the last (guard) digit of q, rounding half-even; sticky
// says the true value is slightly past q.
func roundGuard(q *big.Int, sticky bool) *big.Int {
	neg := q.Sign() < 0
	abs := new(big.Int).Abs(q)
	base, digit := new(big.Int).QuoRem(abs, ten, new(big.Int))
	g := digit.Int64()
	if g > 5 || (g == 5 && (sticky || base.Bit(0) == 1)) {
		base.Add(base, big.NewInt(1))
	}
	if neg {
		base.Neg(base)
	}
	return base
}

// Cmp compares a and b numerically (scale is ignored).
func Cmp(a, b D) int {
	s := max(a.scale, b.scale)
	return a.rescaled(s).Cmp(b.rescaled(s))
}

// IsZero reports whether a is zero.
func (a D) IsZero() bool { return a.coef.Sign() == 0 }

// String prints a with exactly a.scale fraction digits. Negative zero is
// printed without a sign.
func (a D) String() string {
	digits := new(big.Int).Abs(&a.coef).String()
	if a.scale > 0 {
		if len(digits) <= a.scale {
			digits = strings.Repeat("0", a.scale-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-a.scale] + "." + digits[len(digits)-a.scale:]
	}
	if a.coef.Sign() < 0 {
		return "-" + digits
	}
	return digits
}
