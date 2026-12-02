package gen

import (
	"bytes"
	"strings"
	"testing"

	"conduit/internal/lexer"
)

// Pinned digests of small generated files. A change here changes every
// recorded input; update deliberately.
const (
	pinnedXML1MiB     = "2c1f4ff5c37e431ee5e63c30316225712561f1b6426b5cb27e47a8301cc9cded"
	pinnedMessages10k = "f373a18264788a8166f85a10a7a98a273cbac5347a659fb2052f731f00263cf5"
)

func TestXMLIsPinned(t *testing.T) {
	var buf bytes.Buffer
	sum, err := XML(&buf, 1, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Bytes < 1<<20 || sum.Bytes != int64(buf.Len()) {
		t.Fatalf("wrote %d bytes, summary says %d", buf.Len(), sum.Bytes)
	}
	if !strings.HasSuffix(buf.String(), "</orders>\n") {
		t.Fatal("document not closed")
	}
	if sum.SHA256 != pinnedXML1MiB {
		t.Fatalf("xml digest %s, pinned %s", sum.SHA256, pinnedXML1MiB)
	}
}

func TestMessagesArePinned(t *testing.T) {
	var buf bytes.Buffer
	sum, err := Messages(&buf, 1, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if got := bytes.Count(buf.Bytes(), []byte{'\n'}); got != 10000 {
		t.Fatalf("%d lines", got)
	}
	if sum.SHA256 != pinnedMessages10k {
		t.Fatalf("messages digest %s, pinned %s", sum.SHA256, pinnedMessages10k)
	}
}

func TestRecordsAreIndependent(t *testing.T) {
	a, _, _ := xmlRecord(nil, 9, 12345)
	var buf bytes.Buffer
	for k := int64(0); k < 12345; k++ {
		xmlRecord(nil, 9, k)
	}
	b, _, _ := xmlRecord(nil, 9, 12345)
	buf.Write(b)
	if !bytes.Equal(a, buf.Bytes()) {
		t.Fatal("record 12345 depends on earlier records")
	}
}

func TestProgramLexes(t *testing.T) {
	var buf bytes.Buffer
	n, err := Program(&buf, 3, 2000)
	if err != nil {
		t.Fatal(err)
	}
	if n < 2000 {
		t.Fatalf("only %d lines", n)
	}
	if _, d := lexer.Tokenize(buf.Bytes()); d != nil {
		t.Fatal(d)
	}
}
