package msgp

import (
	"math"
	"slices"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	if keys := SortedKeys(map[string]int{"😀": 1, "\ue000": 2, "": 3, "é": 4, "e\u0301": 5}); !slices.Equal(keys, []string{"", "e\u0301", "é", "\ue000", "😀"}) {
		t.Fatal(keys)
	}
	if keys := SortedKeys(map[int64]int{math.MaxInt64: 1, math.MinInt64: 2, -1: 3, 0: 4}); !slices.Equal(keys, []int64{math.MinInt64, -1, 0, math.MaxInt64}) {
		t.Fatal(keys)
	}
}

func TestStrictMapIntegerKeys(t *testing.T) {
	for _, v := range []int64{math.MinInt64, math.MinInt32 - 1, math.MinInt32, -32769, -32768, -129, -128, -33, -32, -1, 0, 127, 128, 32767, 32768, math.MaxInt32, math.MaxInt32 + 1, math.MaxInt64} {
		b := AppendInt64(nil, v)
		got, rest, err := MapKey(NewStrict(b), b, int64(0), false)
		if err != nil || got != v || len(rest) != 0 {
			t.Fatalf("%d: got %d %x %v", v, got, rest, err)
		}
		_, _, err = MapKey(NewStrict(b), b, v, true)
		if strictKindOf(err) != StrictNonCanonical {
			t.Fatalf("repeated %d: %v", v, err)
		}
		_, _, err = MapKey(NewStrict(b), b, int16(0), false)
		if (err == nil) != (v == int64(int16(v))) {
			t.Fatalf("int16 %d: %v", v, err)
		}
	}
	for _, v := range []uint64{0, 127, 128, 255, 256, 65535, 65536, math.MaxUint32, math.MaxUint32 + 1, math.MaxUint64} {
		b := AppendUint64(nil, v)
		got, rest, err := MapKey(NewStrict(b), b, uint64(0), false)
		if err != nil || got != v || len(rest) != 0 {
			t.Fatalf("%d: %d %v", v, got, err)
		}
		_, _, err = MapKey(NewStrict(b), b, uint8(0), false)
		if (err == nil) != (v <= 255) {
			t.Fatalf("uint8 %d: %v", v, err)
		}
	}
}

func TestStrictMapBounds(t *testing.T) {
	b := []byte{0x81, 0, 0}
	s := NewStrict(b)
	s.budget = 0
	if _, _, _, e := MakeMap[map[string]uint8](s, b); strictKindOf(e) != StrictTooLarge {
		t.Fatal(e)
	}
	short := []byte{0xdf, 255, 255, 255, 255}
	if _, _, _, e := MakeMap[map[uint16]string](NewStrict(short), short); strictKindOf(e) != StrictShort {
		t.Fatal(e)
	}
}

func BenchmarkSortedKeys(b *testing.B) {
	m := make(map[uint64]int, 1024)
	for i := range 1024 {
		m[uint64(i)] = i
	}
	b.ReportAllocs()
	for b.Loop() {
		SortedKeys(m)
	}
}
