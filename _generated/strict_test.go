package _generated

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/glycerine/greenpack/msgp"
)

// Tests of the -strict decoders (msgp/strict.go), one or more inputs per
// rule, each checked against the error kind it must produce. These match
// greenpack-rs's compat/tests/strict_rules.rs, kind for kind.

type strictMsg interface {
	MarshalMsg([]byte) ([]byte, error)
	UnmarshalMsg([]byte) ([]byte, error)
	UnmarshalMsgStrict([]byte) error
}

// m builds a map of (key, raw value bytes) entries.
func m(entries ...any) []byte {
	b := msgp.AppendMapHeader(nil, uint32(len(entries)/2))
	for i := 0; i < len(entries); i += 2 {
		b = msgp.AppendString(b, entries[i].(string))
		b = append(b, entries[i+1].([]byte)...)
	}
	return b
}

func strictKind(t *testing.T, v strictMsg, b []byte) msgp.StrictKind {
	t.Helper()
	err := v.UnmarshalMsgStrict(b)
	if err == nil {
		t.Fatalf("strict accepted % x", b)
	}
	var se *msgp.StrictError
	if !errors.As(err, &se) {
		t.Fatalf("not a StrictError: %v", err)
	}
	return se.Kind
}

func wantKind(t *testing.T, v strictMsg, b []byte, want msgp.StrictKind) {
	t.Helper()
	if got := strictKind(t, v, b); got != want {
		t.Fatalf("% x: got %v, want %v", b, got, want)
	}
}

func lenientOK(t *testing.T, v strictMsg, b []byte) {
	t.Helper()
	if _, err := v.UnmarshalMsg(b); err != nil {
		t.Fatalf("lenient rejected % x: %v", b, err)
	}
}

const (
	kA = "A_zid00_u08"
	kS = "S_zid01_str"
)

func TestStrictCanonicalAccepted(t *testing.T) {
	p := StrictPair{A: 5, S: "hi"}
	b, _ := p.MarshalMsg(nil)
	if !bytes.Equal(b, m(kA, []byte{5}, kS, []byte("\xa2hi"))) {
		t.Fatalf("% x", b)
	}
	var q StrictPair
	if err := q.UnmarshalMsgStrict(b); err != nil || q != p {
		t.Fatal(q, err)
	}
}

func TestStrictRule01Trailing(t *testing.T) {
	b := append(m(kA, []byte{5}), 0)
	wantKind(t, &StrictPair{}, b, msgp.StrictTrailing)
	var p StrictPair
	if rest, err := p.UnmarshalMsg(b); err != nil || len(rest) != 1 {
		t.Fatal(rest, err)
	}
}

func TestStrictRule02Keys(t *testing.T) {
	for _, k := range []string{"A_zid0_u08", "A_zid000_u08", "A_zid00_U08", "_zid00_u08", "A-b_zid00_u08", "", "A__u08"} {
		wantKind(t, &StrictPair{}, m(k, []byte{5}), msgp.StrictBadKey)
	}
	// A bin key, and an integer key.
	b := append([]byte{0x81, 0xc4, 11}, kA...)
	wantKind(t, &StrictPair{}, append(b, 5), msgp.StrictBadKey)
	wantKind(t, &StrictPair{}, []byte{0x81, 0x01, 0x05}, msgp.StrictBadKey)
	// Names may contain underscores; zids may be wide.
	if err := (&StrictPair{}).UnmarshalMsgStrict(m("My_New_zid18446744073709551615_u08", []byte{1})); err != nil {
		t.Fatal(err)
	}
	wantKind(t, &StrictPair{}, m("X_zid18446744073709551616_u08", []byte{1}), msgp.StrictBadKey)
}

func TestStrictRule03ZidOrder(t *testing.T) {
	dup := m(kA, []byte{5}, kA, []byte{7})
	wantKind(t, &StrictPair{}, dup, msgp.StrictNonCanonical)
	var p StrictPair
	lenientOK(t, &p, dup)
	if p.A != 7 {
		t.Fatal("lenient: last wins")
	}
	wantKind(t, &StrictPair{}, m(kS, []byte("\xa1x"), kA, []byte{5}), msgp.StrictNonCanonical)
	wantKind(t, &StrictPair{}, m(kA, []byte{5}, "B_zid00_u08", []byte{7}), msgp.StrictNonCanonical)
}

func TestStrictRule04KnownZidOtherKey(t *testing.T) {
	for _, k := range []string{"B_zid00_u08", "A_zid00_u16"} {
		b := m(k, []byte{5})
		wantKind(t, &StrictPair{}, b, msgp.StrictKeyMismatch)
		lenientOK(t, &StrictPair{}, b)
	}
}

func TestStrictRule05Nil(t *testing.T) {
	wantKind(t, &StrictPair{}, []byte{0xc0}, msgp.StrictNil)
	lenientOK(t, &StrictPair{}, []byte{0xc0})
	wantKind(t, &StrictPair{}, m(kA, []byte{0xc0}), msgp.StrictNil)
	wantKind(t, &StrictTimes{}, m("At_zid00_tim", []byte{0xc0}), msgp.StrictNil)
}

func TestStrictRule06FixedArrays(t *testing.T) {
	short := append([]byte{0xc4, 31}, make([]byte, 31)...)
	wantKind(t, &StrictEvery{}, m("Fix_zid10_ary", short), msgp.StrictArrayLength)
	cut := append([]byte{0xc4, 32}, make([]byte, 20)...)
	wantKind(t, &StrictEvery{}, m("Fix_zid10_ary", cut), msgp.StrictShort)
}

func TestStrictRule07Integers(t *testing.T) {
	wantKind(t, &StrictPair{}, m(kA, []byte{0xd0, 5}), msgp.StrictType)
	wantKind(t, &StrictPair{}, m(kA, []byte{0xff}), msgp.StrictType)
	wantKind(t, &StrictPair{}, m(kA, []byte{0xcd, 1, 0x2c}), msgp.StrictOverflow)
}

func TestStrictRule08Utf8(t *testing.T) {
	b := m(kS, []byte{0xa1, 0xff})
	wantKind(t, &StrictPair{}, b, msgp.StrictUtf8)
	lenientOK(t, &StrictPair{}, b)
}

func TestStrictRule09TypesAndExtensions(t *testing.T) {
	wantKind(t, &StrictPair{}, m(kA, []byte{0xca, 0x40, 0xa0, 0, 0}), msgp.StrictType)
	wantKind(t, &StrictPair{}, m(kA, []byte{0xc3}), msgp.StrictType)
	wantKind(t, &StrictPair{}, m(kS, []byte{0xc4, 1, 'x'}), msgp.StrictType)
	// Unknown fields are checked too.
	wantKind(t, &StrictPair{}, m("X_zid05_f64", append([]byte{0xcb}, make([]byte, 8)...)), msgp.StrictType)
	wantKind(t, &StrictPair{}, m("X_zid05_i64", []byte{0xd0, 0xff}), msgp.StrictType)
	wantKind(t, &StrictPair{}, m("X_zid05_ext", []byte{0xd4, 9, 0}), msgp.StrictExt)
	wantKind(t, &StrictTimes{}, m("At_zid00_tim", []byte{0xd6, 0xff, 0, 0, 0, 1}), msgp.StrictShort)
}

func TestStrictRule10Limits(t *testing.T) {
	v := append(bytes.Repeat([]byte{0x91}, 65), 1)
	wantKind(t, &StrictPair{}, m("X_zid05_slc", v), msgp.StrictDepth)
	lenientOK(t, &StrictPair{}, m("X_zid05_slc", v))
	// No limit on the input's size.
	big := m("X_zid05_bin", append([]byte{0xc6, 0, 0x20, 0, 0}, make([]byte, 2<<20)...))
	if err := (&StrictPair{}).UnmarshalMsgStrict(big); err != nil {
		t.Fatal(err)
	}
	wantKind(t, &StrictEvery{}, m("Ps_zid16_slc", []byte{0xdd, 0xff, 0xff, 0xff, 0xff}), msgp.StrictShort)
	// Many elements, one byte each on the wire but large in memory: the
	// allocation budget, not the input size, stops them.
	many := append([]byte{0xdd, 0, 0x03, 0x0d, 0x40}, bytes.Repeat([]byte{0x80}, 200000)...)
	wantKind(t, &StrictOuter{}, m("Es_zid01_slc", many), msgp.StrictTooLarge)
}

func TestStrictRule11ShortestForms(t *testing.T) {
	for _, v := range [][]byte{{0xcc, 5}, {0xcd, 0, 5}, {0xce, 0, 0, 0, 5}, {0xcf, 0, 0, 0, 0, 0, 0, 0, 5}} {
		wantKind(t, &StrictPair{}, m(kA, v), msgp.StrictNonCanonical)
		var p StrictPair
		lenientOK(t, &p, m(kA, v))
		if p.A != 5 {
			t.Fatal(p)
		}
	}
	wantKind(t, &StrictPair{}, m(kS, []byte("\xd9\x01x")), msgp.StrictNonCanonical)
	wantKind(t, &StrictEvery{}, m("Bin_zid09_bin", []byte{0xc5, 0, 1, 7}), msgp.StrictNonCanonical)
	b := append(msgp.AppendString([]byte{0xde, 0, 1}, kA), 5)
	wantKind(t, &StrictPair{}, b, msgp.StrictNonCanonical)
	wantKind(t, &StrictEvery{}, m("U64s_zid21_slc", []byte{0xdc, 0, 1, 5}), msgp.StrictNonCanonical)
}

func TestStrictRule12TimeAndDuration(t *testing.T) {
	tm := func(sec int64, ns uint32) []byte {
		v := []byte{0xc7, 12, 5}
		v = binary.BigEndian.AppendUint64(v, uint64(sec))
		v = binary.BigEndian.AppendUint32(v, ns)
		return m("At_zid00_tim", v)
	}
	if err := (&StrictTimes{}).UnmarshalMsgStrict(tm(1, 999_999_999)); err != nil {
		t.Fatal(err)
	}
	wantKind(t, &StrictTimes{}, tm(1, 1_000_000_000), msgp.StrictNonCanonical)
	var lt StrictTimes
	lenientOK(t, &lt, tm(1, 1_000_000_000))
	if lt.At.Unix() != 2 || lt.At.Nanosecond() != 0 {
		t.Fatal("lenient normalizes", lt.At)
	}
	for _, v := range [][]byte{{0xc7, 1, 7, 5}, {0xc7, 2, 7, 0xd0, 5}, {0xc7, 9, 7, 5, 1, 2, 3, 4, 5, 6, 7, 8}} {
		wantKind(t, &StrictTimes{}, m("Dur_zid01_dur", v), msgp.StrictNonCanonical)
		var d StrictTimes
		lenientOK(t, &d, m("Dur_zid01_dur", v))
		if d.Dur != 5 {
			t.Fatal(d.Dur)
		}
	}
}

func TestStrictRule13PresentButEmpty(t *testing.T) {
	wantKind(t, &StrictPair{}, m(kA, []byte{0}), msgp.StrictNonCanonical)
	wantKind(t, &StrictPair{}, m(kS, []byte{0xa0}), msgp.StrictNonCanonical)
	wantKind(t, &StrictEvery{}, m("Ps_zid16_slc", []byte{0x90}), msgp.StrictNonCanonical)
	var zt time.Time
	b := msgp.AppendTime(nil, zt)
	wantKind(t, &StrictTimes{}, m("At_zid00_tim", b), msgp.StrictNonCanonical)
	// Always-written fields may hold their zero value.
	zero := m("Dur_zid01_dur", []byte{0xc7, 9, 7, 0xd3, 0, 0, 0, 0, 0, 0, 0, 0})
	if err := (&StrictTimes{}).UnmarshalMsgStrict(zero); err != nil {
		t.Fatal(err)
	}
}

func TestStrictEvolution(t *testing.T) {
	var p StrictPair
	if err := p.UnmarshalMsgStrict(m(kA, []byte{5}, kS, []byte("\xa1x"), "New_zid02_u64", []byte{9})); err != nil || p != (StrictPair{A: 5, S: "x"}) {
		t.Fatal(p, err)
	}
	e := StrictEvery{Critical: []uint16{31}}
	b, _ := e.MarshalMsg(nil)
	if err := (&StrictEvery{}).UnmarshalMsgStrict(b); err != nil {
		t.Fatal(err)
	}
	e.Critical = []uint16{32}
	b, _ = e.MarshalMsg(nil)
	wantKind(t, &StrictEvery{}, b, msgp.StrictVersion)
	if err := p.UnmarshalMsgStrict(m(kS, []byte("\xa1x"))); err != nil || p.A != 0 {
		t.Fatal("a missing field is zero", p, err)
	}
	wantKind(t, &StrictNoZids{}, m("Q__u08", []byte{1}), msgp.StrictBadKey)
	if err := (&StrictNoZids{}).UnmarshalMsgStrict(m("A__u08", []byte{1})); err != nil {
		t.Fatal(err)
	}
	// The retired struct{} field and the msg:"-" field are not read.
	if err := (&StrictEvery{}).UnmarshalMsgStrict(m("Retired_zid25_rct", []byte{0x80})); err != nil {
		t.Fatal(err)
	}
}

// Random values: MarshalMsg's output is accepted, decodes to a value that
// re-encodes to the same bytes, and no truncation of it is accepted.
func TestStrictRandomRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 300; i++ {
		o := StrictOuter{E: randEvery(rng, 0), T: StrictTimes{At: randTime(rng), Dur: time.Duration(rng.Int63() - rng.Int63())}}
		for j := rng.Intn(3); j > 0; j-- {
			o.Es = append(o.Es, randEvery(rng, 1))
		}
		b, err := o.MarshalMsg(nil)
		if err != nil {
			t.Fatal(err)
		}
		var back StrictOuter
		if err := back.UnmarshalMsgStrict(b); err != nil {
			t.Fatalf("%d: %v\n% x", i, err, b)
		}
		re, _ := back.MarshalMsg(nil)
		if !bytes.Equal(re, b) {
			t.Fatalf("%d: re-encoding differs", i)
		}
		for n := 0; n < 20; n++ {
			if back.UnmarshalMsgStrict(b[:rng.Intn(len(b))]) == nil {
				t.Fatalf("%d: a truncation was accepted", i)
			}
		}
	}
}

// Mutations of valid encodings: what strict accepts, it accepts in the
// form the writer would produce for the value it decoded.
func TestStrictMutationsCanonical(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	accepted := 0
	for i := 0; i < 20000; i++ {
		e := randEvery(rng, 1)
		b, _ := e.MarshalMsg(nil)
		b = mutate(rng, b)
		var got StrictEvery
		if got.UnmarshalMsgStrict(b) != nil {
			continue
		}
		accepted++
		re, _ := got.MarshalMsg(nil)
		var again StrictEvery
		if err := again.UnmarshalMsgStrict(re); err != nil {
			t.Fatalf("re-encoding rejected: %v", err)
		}
		re2, _ := again.MarshalMsg(nil)
		if !bytes.Equal(re, re2) {
			t.Fatal("not idempotent")
		}
	}
	t.Logf("%d mutations accepted", accepted)
}

func mutate(rng *rand.Rand, b []byte) []byte {
	b = append([]byte(nil), b...)
	i := rng.Intn(len(b))
	switch rng.Intn(4) {
	case 0:
		b[i] ^= 1 << rng.Intn(8)
	case 1:
		b[i] = byte(rng.Intn(256))
	case 2:
		b = append(b[:i], b[i+1:]...)
	default:
		b = append(b[:i], append([]byte{byte(rng.Intn(256))}, b[i:]...)...)
	}
	return b
}

var interestingUints = []uint64{0, 1, 127, 128, 255, 256, 65535, 65536, 1<<32 - 1, 1 << 32, 1<<64 - 1}

func randUint(rng *rand.Rand) uint64 {
	if rng.Intn(2) == 0 {
		return interestingUints[rng.Intn(len(interestingUints))]
	}
	return rng.Uint64()
}

func randStr(rng *rand.Rand) string {
	n := []int{0, 1, 5, 31, 32, 255, 256}[rng.Intn(7)]
	r := []rune("abcXYZ019_ -é€😀")
	var s []rune
	for len(string(s)) < n {
		s = append(s, r[rng.Intn(len(r))])
	}
	return string(s)
}

func randBin(rng *rand.Rand) []byte {
	n := []int{0, 1, 5, 32, 255, 256, 300}[rng.Intn(7)]
	if n == 0 {
		return nil
	}
	b := make([]byte, n)
	rng.Read(b)
	return b
}

func randTime(rng *rand.Rand) time.Time {
	if rng.Intn(4) == 0 {
		return time.Time{}
	}
	return time.Unix(rng.Int63()-rng.Int63(), int64(rng.Intn(1e9))).Local()
}

func randEvery(rng *rand.Rand, depth int) StrictEvery {
	var e StrictEvery
	for z := 0; z < 32; z++ {
		if rng.Intn(4) == 0 {
			e.Critical = append(e.Critical, uint16(z))
		}
	}
	e.Kind = StrictKind(randUint(rng))
	e.U8, e.U16, e.U32, e.U64 = uint8(randUint(rng)), uint16(randUint(rng)), uint32(randUint(rng)), randUint(rng)
	e.By, e.B, e.S, e.Bin = byte(randUint(rng)), rng.Intn(2) == 0, randStr(rng), randBin(rng)
	rng.Read(e.Fix[:])
	rng.Read(e.Big[:])
	e.At, e.Dur = randTime(rng), time.Duration(rng.Int63()-rng.Int63())
	e.P = StrictPair{A: uint8(randUint(rng)), S: randStr(rng)}
	n := func() int { return rng.Intn(3) }
	for i := n(); i > 0; i-- {
		e.Ps = append(e.Ps, StrictPair{A: uint8(randUint(rng)), S: randStr(rng)})
		e.Bins = append(e.Bins, randBin(rng))
		var h [32]byte
		rng.Read(h[:])
		e.Hashes = append(e.Hashes, h)
		e.Strs = append(e.Strs, randStr(rng))
		e.Bools = append(e.Bools, rng.Intn(2) == 0)
		e.U64s = append(e.U64s, randUint(rng))
		e.Ats = append(e.Ats, randTime(rng))
		e.Durs = append(e.Durs, time.Duration(rng.Int63()))
		e.Nested = append(e.Nested, []uint16{uint16(randUint(rng))})
		e.Kinds = append(e.Kinds, StrictKind(randUint(rng)))
		e.Z = append(e.Z, uint16(randUint(rng)))
	}
	e.Renamed, e.L, e.Bl = uint32(randUint(rng)), StrictLabel(randStr(rng)), StrictBlob(randBin(rng))
	rng.Read(e.H[:])
	return e
}
