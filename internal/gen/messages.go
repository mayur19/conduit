package gen

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strconv"

	"conduit/internal/rng"
)

var currencies = []string{"EUR", "USD", "GBP", "JPY", "CHF", "SEK"}

// Messages writes n JSON messages, one per line: the recorded flow that
// bench/flows/replay.cdt replays. Numbers carry exact decimals, strings
// carry escapes and non-ASCII text, and some fields are absent or null.
func Messages(w io.Writer, seed uint64, n int64) (Summary, error) {
	cw := &countingWriter{w: w, h: sha256.New()}
	bw := bufio.NewWriterSize(cw, 1<<20)
	sum := Summary{Kind: "messages", Seed: seed}
	var buf []byte
	for k := int64(0); k < n; k++ {
		var items, qty int64
		buf, items, qty = message(buf[:0], seed, k)
		bw.Write(buf)
		sum.Records++
		sum.ItemsTotal += items
		sum.QtyTotal += qty
	}
	if err := bw.Flush(); err != nil {
		return sum, err
	}
	sum.Bytes = cw.n
	sum.SHA256 = hex.EncodeToString(cw.h.Sum(nil))
	return sum, nil
}

func message(b []byte, seed uint64, k int64) ([]byte, int64, int64) {
	r := rng.Derive(seed^0xC0FFEE, uint64(k))
	b = append(b, `{"seq":`...)
	b = strconv.AppendInt(b, k+1, 10)
	b = append(b, `,"account":"AC-`...)
	b = strconv.AppendInt(b, int64(r.Range(1000000, 9999999)), 10)
	b = append(b, `","currency":"`...)
	b = append(b, rng.Pick(r, currencies)...)
	b = append(b, `","amount":`...)
	if r.Chance(3) {
		b = append(b, '-')
	}
	b = strconv.AppendInt(b, int64(r.Range(0, 250000)), 10)
	b = append(b, '.')
	b = strconv.AppendInt(b, int64(r.Range(10, 99)), 10)
	if r.Chance(10) {
		b = append(b, "e0"...)
	}
	b = append(b, `,"memo":`...)
	switch r.Intn(5) {
	case 0:
		b = append(b, "null"...)
	case 1:
		b = append(b, `"café \"quoted\" \\ path"`...)
	case 2:
		b = append(b, `"line\nbreak\ttab"`...)
	default:
		b = append(b, '"')
		b = append(b, rng.Pick(r, words)...)
		b = append(b, ` order`...)
		b = append(b, '"')
	}
	b = append(b, `,"lines":[`...)
	var items, qty int64
	for i, n := 0, r.Range(0, 4); i < n; i++ {
		if i > 0 {
			b = append(b, ',')
		}
		q := int64(r.Range(1, 50))
		items++
		qty += q
		b = append(b, `{"sku":"SKU-`...)
		b = strconv.AppendInt(b, int64(r.Range(100000, 999999)), 10)
		b = append(b, `","qty":`...)
		b = strconv.AppendInt(b, q, 10)
		b = append(b, `,"unit":`...)
		b = strconv.AppendInt(b, int64(r.Range(0, 999)), 10)
		b = append(b, `.`...)
		b = strconv.AppendInt(b, int64(r.Range(100, 999)), 10)
		b = append(b, '}')
	}
	b = append(b, ']')
	if r.Chance(30) {
		b = append(b, `,"tags":["`...)
		b = append(b, rng.Pick(r, words)...)
		b = append(b, `","`...)
		b = append(b, rng.Pick(r, regions)...)
		b = append(b, `"]`...)
	}
	b = append(b, "}\n"...)
	return b, items, qty
}
