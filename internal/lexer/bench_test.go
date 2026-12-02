package lexer

import (
	"os"
	"testing"
)

// BenchmarkTokenize reports lexer throughput on a large generated program
// (set CONDUIT_BENCH_PROGRAM; cdgen program writes one).
func BenchmarkTokenize(b *testing.B) {
	path := os.Getenv("CONDUIT_BENCH_PROGRAM")
	if path == "" {
		b.Skip("CONDUIT_BENCH_PROGRAM not set")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, d := Tokenize(src); d != nil {
			b.Fatal(d)
		}
	}
}
