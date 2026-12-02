// Package rng is a small seeded generator (splitmix64). Generated data must
// be identical across Go versions and platforms, so nothing here depends on
// math/rand.
package rng

// R is a deterministic random source.
type R struct{ s uint64 }

// New returns a generator for seed.
func New(seed uint64) *R { return &R{s: seed} }

// Derive returns a generator for one item (a record, a case) that does not
// depend on how many values were drawn for earlier items.
func Derive(seed, item uint64) *R {
	r := New(seed ^ (item * 0x9E3779B97F4A7C15))
	r.Uint64()
	return r
}

// Uint64 returns the next value.
func (r *R) Uint64() uint64 {
	r.s += 0x9E3779B97F4A7C15
	z := r.s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Intn returns a value in [0, n).
func (r *R) Intn(n int) int {
	if n <= 0 {
		panic("rng: Intn with n <= 0")
	}
	return int(r.Uint64() % uint64(n))
}

// Range returns a value in [lo, hi].
func (r *R) Range(lo, hi int) int { return lo + r.Intn(hi-lo+1) }

// Chance returns true with probability pct/100.
func (r *R) Chance(pct int) bool { return r.Intn(100) < pct }

// Pick returns one element of xs.
func Pick[T any](r *R, xs []T) T { return xs[r.Intn(len(xs))] }

// Shuffle permutes xs in place.
func Shuffle[T any](r *R, xs []T) {
	for i := len(xs) - 1; i > 0; i-- {
		j := r.Intn(i + 1)
		xs[i], xs[j] = xs[j], xs[i]
	}
}
