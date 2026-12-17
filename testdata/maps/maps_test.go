package mapcases

import (
	"bytes"
	"fmt"
	"github.com/glycerine/greenpack/msgp"
	"os"
	"testing"
)

func TestMaps(t *testing.T) {
	var lines bytes.Buffer
	record := func(b []byte) {
		var l, s Table
		fmt.Fprintf(&lines, "mapcases.Table %x ", b)
		if rest, err := l.UnmarshalMsg(b); err != nil {
			lines.WriteString("err")
		} else {
			re, e := l.MarshalMsg(nil)
			if e != nil {
				t.Fatal(e)
			}
			fmt.Fprintf(&lines, "ok %d %x", len(rest), re)
		}
		if err := s.UnmarshalMsgStrict(b); err != nil {
			e := err.(*msgp.StrictError)
			fmt.Fprintf(&lines, "|err %s %d\n", e.Kind, e.Offset)
		} else {
			re, e := s.MarshalMsg(nil)
			if e != nil {
				t.Fatal(e)
			}
			if bytes.Equal(re, b) {
				lines.WriteString("|ok =\n")
			} else {
				fmt.Fprintf(&lines, "|ok %x\n", re)
			}
		}
	}
	full := Table{
		Counts: map[string]uint64{"": 0, "a": 128, "aa": 2, "\x00": 1, "é": 3, "e\u0301": 4, "\ue000": 5, "😀": 6},
		Names:  map[int64]string{-1 << 63: "min", -33: "b", -32: "a", 0: "", 127: "x", 128: "y", 32768: "z", 1<<63 - 1: "max"},
		Flags:  map[uint64]bool{0: false, 1 << 63: true, 1<<64 - 1: false},
		Groups: map[string]map[int32][]Entry{"b": {}, "a": {-1: {{Label: "z", N: 1}}, 2: {}}},
		Rows:   []map[uint16]Entry{{4: {N: 1}, 2: {Label: "y"}}, {}},
		Small:  map[int8]uint8{-128: 0, 127: 1}, Bytes: map[byte][]byte{255: {1, 2}},
	}
	golden, err := full.MarshalMsg(nil)
	if err != nil {
		t.Fatal(err)
	}
	for range 30 {
		var w bytes.Buffer
		if err = msgp.Encode(&w, &full); err != nil || !bytes.Equal(w.Bytes(), golden) {
			t.Fatalf("stream mismatch %v\n%x\n%x", err, w.Bytes(), golden)
		}
		var back Table
		if err = back.UnmarshalMsgStrict(golden); err != nil {
			t.Fatal(err)
		}
		if re, _ := back.MarshalMsg(nil); !bytes.Equal(re, golden) {
			t.Fatal("unstable order")
		}
	}
	record(golden)
	for i := 1; i < len(golden); i++ {
		record(golden[:i])
	}
	field := func(k string, v []byte) []byte { return append(msgp.AppendString([]byte{0x81}, k), v...) }
	for _, key := range []string{"Counts_zid00_map", "Future_zid07_map"} {
		for _, v := range [][]byte{
			{0x82, 0xa1, 'a', 1, 0xa1, 'b', 2}, {0x82, 0xa1, 'b', 1, 0xa1, 'a', 2},
			{0x82, 0xa1, 'a', 1, 0xa1, 'a', 2}, {0x81, 0xa0, 0xcc, 1}, {0x81, 0xc0, 1},
			{0x81, 0xa1, 'x', 0xc0}, {0x81, 0xa0, 0}, {0x80}, {0xc0}, {0xde, 0, 1, 0xa0, 1},
			{0x82, 0, 0, 1, 1}, {0x82, 1, 0, 0, 1}, {0x82, 1, 0, 1, 1},
			{0x82, 0xff, 0, 0, 1}, {0x82, 0xff, 0, 0xcc, 128, 1},
			{0x81, 0xa0, 0x82, 0, 1, 1, 2}, {0x81, 0xa0, 0x82, 1, 1, 0, 2},
		} {
			record(field(key, v))
		}
		v := msgp.AppendString([]byte{0x82}, "A_zid09_str")
		v = msgp.AppendString(append(v, 0), "B_zid01_str")
		record(field(key, append(v, 1)))
	}
	for _, v := range [][]byte{{0x82, 1, 1, 0xff, 2}, {0x82, 1, 1, 1, 2}, {0x81, 0xd0, 1, 1}, {0x81, 0xd1, 0, 128, 1}, {0x81, 0xcc, 128, 1}, {0x81, 0xff, 0}} {
		record(field("Small_zid05_map", v))
	}
	for _, v := range [][]byte{{0x81, 0xcc, 0x80, 0xc2}, {0x81, 0xcd, 0, 1, 0xc3}, {0x82, 1, 0xc2, 0, 0xc3}, {0x82, 1, 0xc2, 1, 0xc3}} {
		record(field("Flags_zid02_map", v))
	}
	for _, n := range []int{15, 16, 256} {
		x := Table{Counts: make(map[string]uint64)}
		for i := range n {
			x.Counts[fmt.Sprint(i)] = uint64(i)
		}
		b, _ := x.MarshalMsg(nil)
		record(b)
	}
	if out := os.Getenv("GREENPACK_MAP_VECTORS"); out != "" {
		if err := os.WriteFile(out, lines.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
	} else if want, err := os.ReadFile("vectors.txt"); err != nil || !bytes.Equal(want, lines.Bytes()) {
		t.Fatal("map vectors changed", err)
	}
}
