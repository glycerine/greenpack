package msgp

import (
	"bytes"
	"testing"
	"unsafe"
)

// With RuntimeConfig.ZeroCopyBytes, a decoded bin value points into the
// input rather than being copied out of it; without it, it is a copy.
func TestZeroCopyBytes(t *testing.T) {
	val := bytes.Repeat([]byte("z"), 1<<20)
	enc := AppendBytes(nil, val)
	within := func(v []byte) bool {
		p := uintptr(unsafe.Pointer(unsafe.SliceData(v)))
		lo := uintptr(unsafe.Pointer(unsafe.SliceData(enc)))
		return p >= lo && p < lo+uintptr(len(enc))
	}

	var zc NilBitsStack
	zc.Init(&RuntimeConfig{ZeroCopyBytes: true})
	v, rest, err := zc.ReadBytesBytes(enc, nil)
	if err != nil || len(rest) != 0 || !bytes.Equal(v, val) {
		t.Fatalf("zero-copy decode: %v, %d left", err, len(rest))
	}
	if !within(v) {
		t.Fatal("ZeroCopyBytes: the value was copied out of the input")
	}

	var cp NilBitsStack
	cp.Init(nil)
	v, _, err = cp.ReadBytesBytes(enc, nil)
	if err != nil || !bytes.Equal(v, val) || within(v) {
		t.Fatalf("default decode must copy: %v, aliased %v", err, within(v))
	}
}
