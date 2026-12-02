package gen

import (
	"fmt"
	"io"
	"strings"

	"conduit/internal/rng"
	"conduit/internal/suite"
)

// Program writes one large, valid program of at least lines lines, built
// from accepted suite programs with their names made unique. It feeds the
// checker budget (B06) and the editor round-trip budget (B13).
func Program(w io.Writer, seed uint64, lines int) (int, error) {
	written := 0
	r := rng.New(seed)
	for i := 0; written < lines; i++ {
		c := suite.Generate(seed+uint64(i), 64)
		for _, cs := range c {
			if cs.Kind != "accept" || written >= lines {
				continue
			}
			src := strings.ReplaceAll(string(cs.Src), "\r", "")
			src = strings.TrimPrefix(src, "\xEF\xBB\xBF")
			_, body, _ := strings.Cut(src, "\n") // drop the expectation header
			body = renameDecls(body, fmt.Sprintf("_%d_%d", i, r.Intn(1<<30)))
			if _, err := io.WriteString(w, body); err != nil {
				return written, err
			}
			written += strings.Count(body, "\n")
		}
	}
	return written, nil
}

// renameDecls appends suffix to the generated declaration names
// (InN, ItemN, OutN, mN, fN) so concatenated programs do not collide.
func renameDecls(body, suffix string) string {
	var out strings.Builder
	i := 0
	for i < len(body) {
		j := i
		for j < len(body) && isWordByte(body[j]) {
			j++
		}
		if j > i {
			w := body[i:j]
			out.WriteString(w)
			if isGeneratedName(w) && (i == 0 || body[i-1] != '.') {
				out.WriteString(suffix)
			}
			i = j
			continue
		}
		out.WriteByte(body[i])
		i++
	}
	return out.String()
}

func isWordByte(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func isGeneratedName(w string) bool {
	for _, p := range []string{"Item", "In", "Out", "m", "f"} {
		if strings.HasPrefix(w, p) && len(w) > len(p) && allDigits(w[len(p):]) {
			return true
		}
	}
	return false
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
