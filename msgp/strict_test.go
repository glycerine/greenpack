package msgp

import (
	"bytes"
	"errors"
	"testing"
)

func strictKindOf(err error) StrictKind {
	var se *StrictError
	if errors.As(err, &se) {
		return se.Kind
	}
	return 0
}

func TestStrictParseKey(t *testing.T) {
	good := []struct {
		key    string
		hasZid bool
		zid    uint64
	}{
		{"BankID_zid05_ary", true, 5},
		{"A_zid100_u08", true, 100},
		{"My_Field_zid03_u08", true, 3},
		{"X_zid18446744073709551615_u64", true, 1<<64 - 1},
		{"Name__str", false, 0},
	}
	for _, g := range good {
		hasZid, zid, ok := ParseKey([]byte(g.key))
		if !ok || hasZid != g.hasZid || zid != g.zid {
			t.Errorf("%q: got %v %v %v", g.key, hasZid, zid, ok)
		}
	}
	for _, bad := range []string{
		"A_zid5_u08", "A_zid005_u08", "A_zid05_U08", "A_zid05_u8", "_zid05_u08",
		"A-B_zid05_u08", "A_zidx5_u08", "A_zid05", "", "__str", "A_zid18446744073709551616_u64",
	} {
		if _, _, ok := ParseKey([]byte(bad)); ok {
			t.Errorf("%q accepted", bad)
		}
	}
}

// Each length form is accepted only for lengths the next smaller form
// cannot hold (rule 11).
func TestStrictShortestLengths(t *testing.T) {
	type form struct {
		name string
		hdr  []byte
		ok   bool
		read func(s *Strict, b []byte) error
	}
	str := func(s *Strict, b []byte) error { _, _, err := s.strBytes(b); return err }
	bin := func(s *Strict, b []byte) error { _, _, err := s.binBytes(b); return err }
	arr := func(s *Strict, b []byte) error { _, _, err := s.ArrayHeader(b); return err }
	mp := func(s *Strict, b []byte) error { _, _, err := s.MapHeader(b); return err }
	forms := []form{
		{"str8 31", []byte{0xd9, 31}, false, str},
		{"str8 32", []byte{0xd9, 32}, true, str},
		{"str16 255", []byte{0xda, 0, 255}, false, str},
		{"str16 256", []byte{0xda, 1, 0}, true, str},
		{"str32 65535", []byte{0xdb, 0, 0, 255, 255}, false, str},
		{"str32 65536", []byte{0xdb, 0, 1, 0, 0}, true, str},
		{"bin8 0", []byte{0xc4, 0}, true, bin},
		{"bin16 255", []byte{0xc5, 0, 255}, false, bin},
		{"bin16 256", []byte{0xc5, 1, 0}, true, bin},
		{"bin32 65535", []byte{0xc6, 0, 0, 255, 255}, false, bin},
		{"array16 15", []byte{0xdc, 0, 15}, false, arr},
		{"array16 16", []byte{0xdc, 0, 16}, true, arr},
		{"array32 65535", []byte{0xdd, 0, 0, 255, 255}, false, arr},
		{"map16 15", []byte{0xde, 0, 15}, false, mp},
		{"map16 16", []byte{0xde, 0, 16}, true, mp},
		{"map32 65535", []byte{0xdf, 0, 0, 255, 255}, false, mp},
	}
	for _, f := range forms {
		b := append(append([]byte(nil), f.hdr...), make([]byte, 1<<18)...)
		err := f.read(NewStrict(b), b)
		if f.ok && err != nil || !f.ok && strictKindOf(err) != StrictNonCanonical {
			t.Errorf("%s: %v", f.name, err)
		}
	}
	for _, c := range []struct {
		b  []byte
		ok bool
	}{
		{[]byte{0x7f}, true}, {[]byte{0xcc, 0x7f}, false}, {[]byte{0xcc, 0x80}, true},
		{[]byte{0xcd, 0, 0xff}, false}, {[]byte{0xcd, 1, 0}, true},
		{[]byte{0xce, 0, 0, 0xff, 0xff}, false}, {[]byte{0xce, 0, 1, 0, 0}, true},
		{[]byte{0xcf, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0xff}, false}, {[]byte{0xcf, 0, 0, 0, 1, 0, 0, 0, 0}, true},
	} {
		_, _, err := NewStrict(c.b).Uint64(c.b)
		if c.ok != (err == nil) {
			t.Errorf("% x: %v", c.b, err)
		}
	}
}

// Skip checks what it skips: unknown structs must have zid keys in
// order, and nothing inside may break a rule.
func TestStrictSkip(t *testing.T) {
	key := func(b []byte, k string) []byte { return AppendString(b, k) }
	ok := append(key(append(key([]byte{0x82}, "A_zid01_u08"), 1), "B_zid02_str"), 0xa1, 'x')
	if _, err := NewStrict(ok).Skip(ok); err != nil {
		t.Fatal(err)
	}
	swapped := append(key(append(key([]byte{0x82}, "B_zid02_u08"), 1), "A_zid01_str"), 0xa1, 'x')
	if _, err := NewStrict(swapped).Skip(swapped); strictKindOf(err) != StrictNonCanonical {
		t.Fatal(err)
	}
	for _, c := range []struct {
		b    []byte
		kind StrictKind
	}{
		{[]byte{0xc0}, StrictNil},
		{[]byte{0xc1}, StrictInvalidPrefix},
		{[]byte{0xd0, 1}, StrictType},
		{[]byte{0xcb, 0, 0, 0, 0, 0, 0, 0, 0}, StrictType},
		{[]byte{0xd4, 1, 0}, StrictExt},
		{[]byte{0x91, 0xcc, 1}, StrictNonCanonical},
		{[]byte{0xa1, 0xff}, StrictUtf8},
		{append(bytes.Repeat([]byte{0x91}, 64), 1), StrictDepth},
	} {
		if _, err := NewStrict(c.b).Skip(c.b); strictKindOf(err) != c.kind {
			t.Errorf("% x: got %v, want %v", c.b, err, c.kind)
		}
	}
}

func TestStrictMakeSliceBudget(t *testing.T) {
	b := append([]byte{0xdc, 0x10, 0}, make([]byte, 0x1000)...)
	s := NewStrict(b)
	s.budget = 0x1000*8 - 1
	if _, _, err := MakeSlice[[]uint64](s, b); strictKindOf(err) != StrictTooLarge {
		t.Fatal(err)
	}
	s.budget = 0x1000 * 8
	v, _, err := MakeSlice[[]uint64](s, b)
	if err != nil || len(v) != 0x1000 || s.budget != 0 {
		t.Fatal(err, len(v), s.budget)
	}
	if v, _, err := MakeSlice[[]uint64](s, []byte{0x90}); err != nil || v != nil {
		t.Fatal("empty is nil", v, err)
	}
}
