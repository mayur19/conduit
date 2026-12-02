// Package replay runs the recorded-flow bar: the same 10 million messages
// through the same flow, three times at different thread counts, must give
// byte-identical output (docs/TESTING.md §5).
package replay

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
)

// ChunkSize is the span of output covered by one checkpoint hash. When two
// runs differ, the first differing chunk says where to look.
const ChunkSize = 16 << 20

// Fingerprint is a whole-output hash plus one hash per chunk.
type Fingerprint struct {
	Bytes  int64
	Total  string
	Chunks []string
}

// Compute reads r to the end.
func Compute(r io.Reader, chunk int) (Fingerprint, error) {
	var fp Fingerprint
	total := sha256.New()
	part := sha256.New()
	inPart := 0
	buf := make([]byte, 1<<20)
	for {
		n, err := r.Read(buf)
		b := buf[:n]
		for len(b) > 0 {
			take := min(len(b), chunk-inPart)
			total.Write(b[:take])
			part.Write(b[:take])
			inPart += take
			fp.Bytes += int64(take)
			b = b[take:]
			if inPart == chunk {
				fp.Chunks = append(fp.Chunks, hex.EncodeToString(part.Sum(nil)))
				part.Reset()
				inPart = 0
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fp, err
		}
	}
	if inPart > 0 {
		fp.Chunks = append(fp.Chunks, hex.EncodeToString(part.Sum(nil)))
	}
	fp.Total = hex.EncodeToString(total.Sum(nil))
	return fp, nil
}

// FirstDifference returns the index of the first chunk that differs, or -1
// if the fingerprints are identical.
func FirstDifference(a, b Fingerprint) int {
	if a.Total == b.Total && a.Bytes == b.Bytes {
		return -1
	}
	for i := 0; i < len(a.Chunks) && i < len(b.Chunks); i++ {
		if a.Chunks[i] != b.Chunks[i] {
			return i
		}
	}
	return min(len(a.Chunks), len(b.Chunks))
}
