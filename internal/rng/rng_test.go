package rng

import "testing"

// TestStream pins the first values so generated data stays identical
// across platforms and Go versions.
func TestStream(t *testing.T) {
	r := New(1)
	want := []uint64{0x910a2dec89025cc1, 0xbeeb8da1658eec67, 0xf893a2eefb32555e}
	for i, w := range want {
		if got := r.Uint64(); got != w {
			t.Fatalf("value %d: got %#x want %#x", i, got, w)
		}
	}
}
