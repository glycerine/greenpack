package msgp

import (
	"bytes"
	"testing"
)

// ReadExactBytes must reject input that declares N bytes but holds fewer.
// Before the fix it copied what was there, left the rest of `into`
// untouched (zero in a fresh struct), and returned no error.
func TestReadExactBytesTruncated(t *testing.T) {
	for _, n := range []int{32, 300, 70000} { // bin8, bin16, bin32 prefixes
		src := bytes.Repeat([]byte{0xAA}, n)
		enc := AppendBytes(nil, src)

		into := make([]byte, n)
		rest, err := (*NilBitsStack)(nil).ReadExactBytes(enc, into)
		if err != nil || len(rest) != 0 || !bytes.Equal(into, src) {
			t.Fatalf("n=%d: full input: err=%v rest=%d", n, err, len(rest))
		}

		for _, cut := range []int{1, n / 2, n} {
			short := enc[:len(enc)-cut]
			into := make([]byte, n)
			_, err := (*NilBitsStack)(nil).ReadExactBytes(short, into)
			if err == nil {
				t.Errorf("n=%d cut=%d: truncated input accepted", n, cut)
			}
		}
	}
}

// Nil still decodes as all zeros.
func TestReadExactBytesNil(t *testing.T) {
	into := []byte{1, 2, 3}
	rest, err := (*NilBitsStack)(nil).ReadExactBytes([]byte{mnil}, into)
	if err != nil || len(rest) != 0 || !bytes.Equal(into, []byte{0, 0, 0}) {
		t.Fatalf("nil: err=%v rest=%d into=%v", err, len(rest), into)
	}
}
