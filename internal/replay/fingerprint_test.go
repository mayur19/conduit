package replay

import (
	"bytes"
	"strings"
	"testing"
)

func TestFingerprintLocatesDifference(t *testing.T) {
	a := bytes.Repeat([]byte("0123456789"), 1000)
	b := append([]byte(nil), a...)
	b[7_345] = 'x'
	fa, err := Compute(bytes.NewReader(a), 1000)
	if err != nil {
		t.Fatal(err)
	}
	fb, _ := Compute(bytes.NewReader(b), 1000)
	if len(fa.Chunks) != 10 {
		t.Fatalf("%d chunks", len(fa.Chunks))
	}
	if d := FirstDifference(fa, fb); d != 7 {
		t.Fatalf("first difference %d, want 7", d)
	}
	same, _ := Compute(strings.NewReader(string(a)), 1000)
	if FirstDifference(fa, same) != -1 {
		t.Fatal("identical output reported as different")
	}
}

func TestTruncatedOutputDiffers(t *testing.T) {
	a := bytes.Repeat([]byte("ab"), 1500)
	fa, _ := Compute(bytes.NewReader(a), 1000)
	fb, _ := Compute(bytes.NewReader(a[:2000]), 1000)
	if d := FirstDifference(fa, fb); d != 2 {
		t.Fatalf("got %d, want 2", d)
	}
}
