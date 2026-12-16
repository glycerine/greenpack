package msgp

import (
	"encoding/binary"
	"fmt"
	"time"
	"unicode/utf8"
	"unsafe"
)

// The strict decoding profile.
//
// Code generated with `greenpack -strict` gives each struct an
// UnmarshalMsgStrict method, which accepts exactly the bytes the
// generated MarshalMsg writes, apart from whole fields that an older
// writer left out or a newer one added. So no message can be re-encoded
// into a different byte string that decodes to the same value. This is
// the profile of github.com/glycerine/greenpack-rs (PLAN.md section 4.2),
// whose strict reader this is a port of; both reject:
//
//  1. trailing bytes after the top-level object;
//  2. a map key that is not a str of the form Name_zidNN_clue (Name__clue
//     in structs without zids), the zid formatted as %02d, the name
//     [A-Za-z0-9_], the clue three of [a-z0-9];
//  3. zids that are not strictly increasing;
//  4. a known zid whose key differs from the schema's;
//  5. nil anywhere;
//  6. a [N]byte field whose bin length is not N;
//  7. an integer that does not fit its field, or that is not unsigned;
//  8. a str that is not valid UTF-8;
//  9. ext, float and signed values, apart from the exact time.Time (ext 5,
//     12 bytes, nanoseconds below 1e9) and time.Duration (ext 7, an int64)
//     forms;
//  10. more than 64 levels of nesting, a length larger than the rest of
//     the input, or slices needing more than 64 bytes of memory per input
//     byte plus 1 MiB (so memory use stays proportional to the input);
//  11. a non-shortest integer or length;
//  12. a field present with a value the writer omits (it is empty);
//
// and, for a struct whose zid 0 is `Critical []uint16`, a listed zid the
// struct does not have.
//
// Only these field types are supported: uint8..uint64, byte, bool,
// string, []byte, [N]byte, time.Time, time.Duration, structs generated
// with -strict, named types of these, and slices of any of them.

// StrictMaxDepth is the nesting limit (rule 10).
const StrictMaxDepth = 64

// StrictKind says which strict check failed. The names match
// greenpack-rs's ErrorKind.
type StrictKind int

const (
	StrictShort StrictKind = iota + 1
	StrictType
	StrictOverflow
	StrictArrayLength
	StrictInvalidPrefix
	StrictExt
	StrictNil
	StrictNonCanonical
	StrictBadKey
	StrictKeyMismatch
	StrictUtf8
	StrictDepth
	StrictTooLarge
	StrictTrailing
	StrictVersion
)

var strictKindNames = [...]string{"", "Short", "Type", "Overflow", "ArrayLength", "InvalidPrefix", "Ext",
	"Nil", "NonCanonical", "BadKey", "KeyMismatch", "Utf8", "Depth", "TooLarge", "Trailing", "Version"}

func (k StrictKind) String() string {
	if k > 0 && int(k) < len(strictKindNames) {
		return strictKindNames[k]
	}
	return fmt.Sprintf("StrictKind(%d)", int(k))
}

// StrictError is the error of a strict decode.
type StrictError struct {
	Kind StrictKind
	// Offset is where in the top-level input the failing item starts.
	Offset int
}

func (e *StrictError) Error() string {
	return fmt.Sprintf("msgp strict: %v at offset %d", e.Kind, e.Offset)
}

// Resumable is false: a strict error ends the decode.
func (e *StrictError) Resumable() bool { return false }

// Strict is the state of one strict decode: nesting depth and the
// allocation budget. Generated code makes one per top-level object with
// NewStrict.
type Strict struct {
	total  int // length of the top-level input, for offsets
	depth  int
	budget int
}

// NewStrict starts a strict decode of the top-level object bts.
func NewStrict(bts []byte) *Strict {
	return &Strict{total: len(bts), budget: len(bts)*64 + 1<<20}
}

// Finish ends a strict decode; rest is what followed the object.
func (s *Strict) Finish(rest []byte) error {
	if len(rest) != 0 {
		return s.err(StrictTrailing, rest)
	}
	return nil
}

// err makes an error located at the start of b.
func (s *Strict) err(k StrictKind, b []byte) error {
	return &StrictError{Kind: k, Offset: s.total - len(b)}
}

// lenHeader reads a length header. fixBase/fixMax give the fix form (fixMax
// < 0: none); b8 is the 8-bit form's lead byte (0: none). Only the shortest
// form is accepted.
func (s *Strict) lenHeader(b []byte, fixBase byte, fixMax int, b8, b16, b32 byte) (int, []byte, error) {
	if len(b) == 0 {
		return 0, b, s.err(StrictShort, b)
	}
	lead := b[0]
	var n, below int // below: largest length the next smaller form holds; -1: none
	switch {
	case fixMax >= 0 && lead >= fixBase && int(lead) <= int(fixBase)+fixMax:
		return int(lead - fixBase), b[1:], nil
	case b8 != 0 && lead == b8:
		if len(b) < 2 {
			return 0, b, s.err(StrictShort, b)
		}
		n, below = int(b[1]), fixMax
		if n <= below {
			return 0, b, s.err(StrictNonCanonical, b)
		}
		return n, b[2:], nil
	case lead == b16:
		if len(b) < 3 {
			return 0, b, s.err(StrictShort, b)
		}
		n, below = int(binary.BigEndian.Uint16(b[1:])), fixMax
		if b8 != 0 {
			below = 0xff
		}
		if n <= below {
			return 0, b, s.err(StrictNonCanonical, b)
		}
		return n, b[3:], nil
	case lead == b32:
		if len(b) < 5 {
			return 0, b, s.err(StrictShort, b)
		}
		n = int(binary.BigEndian.Uint32(b[1:]))
		if n <= 0xffff {
			return 0, b, s.err(StrictNonCanonical, b)
		}
		return n, b[5:], nil
	}
	return 0, b, s.err(StrictType, b)
}

func (s *Strict) noNil(b []byte) error {
	if len(b) > 0 && b[0] == mnil {
		return s.err(StrictNil, b)
	}
	return nil
}

// MapHeader reads a map header.
func (s *Strict) MapHeader(b []byte) (uint32, []byte, error) {
	if err := s.noNil(b); err != nil {
		return 0, b, err
	}
	n, o, err := s.lenHeader(b, 0x80, 0x0f, 0, 0xde, 0xdf)
	if err != nil {
		return 0, b, err
	}
	// Every entry takes at least two bytes.
	if n > len(o)/2 {
		return 0, b, s.err(StrictShort, b)
	}
	return uint32(n), o, nil
}

// ArrayHeader reads an array header.
func (s *Strict) ArrayHeader(b []byte) (uint32, []byte, error) {
	if err := s.noNil(b); err != nil {
		return 0, b, err
	}
	n, o, err := s.lenHeader(b, 0x90, 0x0f, 0, 0xdc, 0xdd)
	if err != nil {
		return 0, b, err
	}
	// Every element takes at least one byte.
	if n > len(o) {
		return 0, b, s.err(StrictShort, b)
	}
	return uint32(n), o, nil
}

// MakeSlice reads an array header and makes a slice of that length,
// charging it to the allocation budget. A length of 0 gives nil.
func MakeSlice[S ~[]E, E any](s *Strict, b []byte) (S, []byte, error) {
	n, o, err := s.ArrayHeader(b)
	if err != nil || n == 0 {
		return nil, o, err
	}
	var e E
	size := int(unsafe.Sizeof(e))
	if size < 1 {
		size = 1
	}
	need := int(n) * size
	if need > s.budget {
		return nil, b, s.err(StrictTooLarge, b)
	}
	s.budget -= need
	return make(S, n), o, nil
}

// Uint64 reads an unsigned integer in its shortest form.
func (s *Strict) Uint64(b []byte) (uint64, []byte, error) {
	if err := s.noNil(b); err != nil {
		return 0, b, err
	}
	if len(b) == 0 {
		return 0, b, s.err(StrictShort, b)
	}
	lead := b[0]
	var v uint64
	var size int
	var minimal bool
	switch {
	case lead <= 0x7f:
		return uint64(lead), b[1:], nil
	case lead == muint8:
		size = 2
		if len(b) < size {
			return 0, b, s.err(StrictShort, b)
		}
		v = uint64(b[1])
		minimal = v > 0x7f
	case lead == muint16:
		size = 3
		if len(b) < size {
			return 0, b, s.err(StrictShort, b)
		}
		v = uint64(binary.BigEndian.Uint16(b[1:]))
		minimal = v > 0xff
	case lead == muint32:
		size = 5
		if len(b) < size {
			return 0, b, s.err(StrictShort, b)
		}
		v = uint64(binary.BigEndian.Uint32(b[1:]))
		minimal = v > 0xffff
	case lead == muint64:
		size = 9
		if len(b) < size {
			return 0, b, s.err(StrictShort, b)
		}
		v = binary.BigEndian.Uint64(b[1:])
		minimal = v > 0xffffffff
	default:
		return 0, b, s.err(StrictType, b)
	}
	if !minimal {
		return 0, b, s.err(StrictNonCanonical, b)
	}
	return v, b[size:], nil
}

func (s *Strict) uintMax(b []byte, max uint64) (uint64, []byte, error) {
	v, o, err := s.Uint64(b)
	if err == nil && v > max {
		return 0, b, s.err(StrictOverflow, b)
	}
	return v, o, err
}

// Uint32 reads a uint32.
func (s *Strict) Uint32(b []byte) (uint32, []byte, error) {
	v, o, err := s.uintMax(b, 1<<32-1)
	return uint32(v), o, err
}

// Uint16 reads a uint16.
func (s *Strict) Uint16(b []byte) (uint16, []byte, error) {
	v, o, err := s.uintMax(b, 1<<16-1)
	return uint16(v), o, err
}

// Uint8 reads a uint8 (or byte).
func (s *Strict) Uint8(b []byte) (uint8, []byte, error) {
	v, o, err := s.uintMax(b, 1<<8-1)
	return uint8(v), o, err
}

// Bool reads true or false.
func (s *Strict) Bool(b []byte) (bool, []byte, error) {
	if err := s.noNil(b); err != nil {
		return false, b, err
	}
	if len(b) == 0 {
		return false, b, s.err(StrictShort, b)
	}
	switch b[0] {
	case mtrue:
		return true, b[1:], nil
	case mfalse:
		return false, b[1:], nil
	}
	return false, b, s.err(StrictType, b)
}

func (s *Strict) take(b []byte, hdr []byte, n int) ([]byte, []byte, error) {
	if len(b) < n {
		return nil, hdr, s.err(StrictShort, hdr)
	}
	return b[:n], b[n:], nil
}

func (s *Strict) strBytes(b []byte) ([]byte, []byte, error) {
	n, o, err := s.lenHeader(b, 0xa0, 0x1f, mstr8, mstr16, mstr32)
	if err != nil {
		return nil, b, err
	}
	return s.take(o, b, n)
}

func (s *Strict) binBytes(b []byte) ([]byte, []byte, error) {
	n, o, err := s.lenHeader(b, 0, -1, mbin8, mbin16, mbin32)
	if err != nil {
		return nil, b, err
	}
	return s.take(o, b, n)
}

// String reads a valid UTF-8 str.
func (s *Strict) String(b []byte) (string, []byte, error) {
	if err := s.noNil(b); err != nil {
		return "", b, err
	}
	v, o, err := s.strBytes(b)
	if err != nil {
		return "", b, err
	}
	if !utf8.Valid(v) {
		return "", b, s.err(StrictUtf8, b)
	}
	return string(v), o, nil
}

// Bytes reads a bin, copied. A zero length gives nil.
func (s *Strict) Bytes(b []byte) ([]byte, []byte, error) {
	if err := s.noNil(b); err != nil {
		return nil, b, err
	}
	v, o, err := s.binBytes(b)
	if err != nil || len(v) == 0 {
		return nil, o, err
	}
	return append([]byte(nil), v...), o, nil
}

// Exact reads a [N]byte field: a bin of exactly len(into) bytes.
func (s *Strict) Exact(b []byte, into []byte) ([]byte, error) {
	if err := s.noNil(b); err != nil {
		return b, err
	}
	n, o, err := s.lenHeader(b, 0, -1, mbin8, mbin16, mbin32)
	if err != nil {
		return b, err
	}
	if n != len(into) {
		return b, s.err(StrictArrayLength, b)
	}
	v, o, err := s.take(o, b, n)
	if err != nil {
		return b, err
	}
	copy(into, v)
	return o, nil
}

// Time reads a time.Time: ext 5, 12 bytes, nanoseconds below 1e9.
func (s *Strict) Time(b []byte) (time.Time, []byte, error) {
	if err := s.noNil(b); err != nil {
		return time.Time{}, b, err
	}
	if len(b) < 15 {
		return time.Time{}, b, s.err(StrictShort, b)
	}
	if b[0] != mext8 || b[1] != 12 {
		return time.Time{}, b, s.err(StrictType, b)
	}
	if b[2] != TimeExtension {
		return time.Time{}, b, s.err(StrictExt, b)
	}
	sec := int64(binary.BigEndian.Uint64(b[3:]))
	nsec := binary.BigEndian.Uint32(b[11:])
	if nsec >= 1e9 {
		return time.Time{}, b, s.err(StrictNonCanonical, b)
	}
	return time.Unix(sec, int64(nsec)).Local(), b[15:], nil
}

// Duration reads a time.Duration: ext 7 holding an int64 (0xd3 form).
func (s *Strict) Duration(b []byte) (time.Duration, []byte, error) {
	if err := s.noNil(b); err != nil {
		return 0, b, err
	}
	if len(b) < 4 {
		return 0, b, s.err(StrictShort, b)
	}
	if b[0] != mext8 {
		return 0, b, s.err(StrictType, b)
	}
	n := int(b[1])
	if n > 9 {
		return 0, b, s.err(StrictType, b)
	}
	if len(b) < n+3 {
		return 0, b, s.err(StrictShort, b)
	}
	if b[2] != DurationExtension {
		return 0, b, s.err(StrictExt, b)
	}
	if n != 9 || b[3] != mint64 {
		return 0, b, s.err(StrictNonCanonical, b)
	}
	return time.Duration(int64(binary.BigEndian.Uint64(b[4:]))), b[12:], nil
}

// BeginStruct starts a struct: checks the depth and reads its map header.
// Call EndStruct when its fields are read.
func (s *Strict) BeginStruct(b []byte) (uint32, []byte, error) {
	if s.depth >= StrictMaxDepth {
		return 0, b, s.err(StrictDepth, b)
	}
	s.depth++
	return s.MapHeader(b)
}

// EndStruct ends a struct begun with BeginStruct.
func (s *Strict) EndStruct() { s.depth-- }

// StrictSchema is what generated code tells the reader about a struct.
type StrictSchema struct {
	// Keys: the generated decoder's field table. Fields with zids come
	// first, at index = zid; placeholders have the key "".
	Keys []string
	// Skip marks placeholders (struct{}, msg:"-", negative zids).
	Skip []bool
	// HasZids: the struct's fields carry zids.
	HasZids bool
	// NumZids: fields 0..NumZids-1 are addressed by zid.
	NumZids int
}

// ZidOrder tracks the last zid read in one map (rule 3). Its zero value
// is the start of a map.
type ZidOrder struct {
	seen bool
	last uint64
}

// next records zid z; false if it is not above the last one.
func (o *ZidOrder) next(z uint64) bool {
	if o.seen && z <= o.last {
		return false
	}
	o.seen, o.last = true, z
	return true
}

// Key reads a field key (rules 2, 3 and 4). It returns the field's index,
// or -1 for an unknown zid or a placeholder: skip that value with Skip.
func (s *Strict) Key(b []byte, sc *StrictSchema, order *ZidOrder) (int, []byte, error) {
	if len(b) == 0 {
		return 0, b, s.err(StrictShort, b)
	}
	if lead := b[0]; !(lead >= 0xa0 && lead <= 0xbf || lead >= mstr8 && lead <= mstr32) {
		return 0, b, s.err(StrictBadKey, b)
	}
	key, o, err := s.strBytes(b)
	if err != nil {
		return 0, b, err
	}
	hasZid, z, ok := ParseKey(key)
	if !ok || hasZid != sc.HasZids {
		return 0, b, s.err(StrictBadKey, b)
	}
	known := len(sc.Keys)
	if sc.HasZids {
		known = sc.NumZids
	} else {
		// Without zids there is no evolution: keys must be known, and
		// their order is the field order.
		found := false
		for i, k := range sc.Keys {
			if k != "" && k == string(key) {
				z, found = uint64(i), true
				break
			}
		}
		if !found {
			return 0, b, s.err(StrictBadKey, b)
		}
	}
	if !order.next(z) {
		return 0, b, s.err(StrictNonCanonical, b)
	}
	if z >= uint64(known) {
		return -1, o, nil
	}
	if sc.Skip[z] {
		return -1, o, nil
	}
	if sc.Keys[z] != string(key) {
		return 0, b, s.err(StrictKeyMismatch, b)
	}
	return int(z), o, nil
}

// ParseKey parses a key exactly as fmt's "%s_zid%02d_%s" (or "%s__%s")
// formats it, from the right, so names may contain underscores.
func ParseKey(key []byte) (hasZid bool, zid uint64, ok bool) {
	p := lastUnderscore(key)
	if p < 0 {
		return
	}
	head, clue := key[:p], key[p+1:]
	if len(clue) != 3 {
		return
	}
	for _, c := range clue {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return
		}
	}
	var name []byte
	if len(head) > 0 && head[len(head)-1] == '_' {
		name = head[:len(head)-1]
	} else {
		q := lastUnderscore(head)
		if q < 0 {
			return
		}
		digits := head[q+1:]
		if len(digits) < 3 || string(digits[:3]) != "zid" {
			return
		}
		digits = digits[3:]
		if len(digits) < 2 || len(digits) > 2 && digits[0] == '0' {
			return
		}
		for _, d := range digits {
			if d < '0' || d > '9' {
				return
			}
			if zid > (1<<64-1-uint64(d-'0'))/10 {
				return // overflows uint64
			}
			zid = zid*10 + uint64(d-'0')
		}
		hasZid = true
		name = head[:q]
	}
	if len(name) == 0 {
		return
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return
		}
	}
	ok = true
	return
}

func lastUnderscore(b []byte) int {
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == '_' {
			return i
		}
	}
	return -1
}

// Present is the rule 12 error: the field whose key starts b holds a
// value the writer omits.
func (s *Strict) Present(b []byte) error {
	return s.err(StrictNonCanonical, b)
}

// CheckCritical: every zid listed in a struct's Critical field (zid 0,
// []uint16) must be one the struct has, below numZids. b is what follows
// the struct, for the error offset.
func CheckCritical[S ~[]E, E ~uint16](s *Strict, b []byte, critical S, numZids int) error {
	for _, z := range critical {
		if int(z) >= numZids {
			return s.err(StrictVersion, b)
		}
	}
	return nil
}

// Skip skips one value of an unknown field, applying the strict rules to
// everything in it.
func (s *Strict) Skip(b []byte) ([]byte, error) {
	if s.depth >= StrictMaxDepth {
		return b, s.err(StrictDepth, b)
	}
	if len(b) == 0 {
		return b, s.err(StrictShort, b)
	}
	lead := b[0]
	var err error
	switch {
	case lead == mnil:
		return b, s.err(StrictNil, b)
	case lead <= 0x7f || lead >= muint8 && lead <= muint64:
		_, b, err = s.Uint64(b)
	case lead == mtrue || lead == mfalse:
		_, b, err = s.Bool(b)
	case lead >= 0xa0 && lead <= 0xbf || lead >= mstr8 && lead <= mstr32:
		_, b, err = s.String(b)
	case lead >= mbin8 && lead <= mbin32:
		_, b, err = s.binBytes(b)
	case lead >= 0x90 && lead <= 0x9f || lead == marray16 || lead == marray32:
		var n uint32
		n, b, err = s.ArrayHeader(b)
		if err != nil {
			return b, err
		}
		s.depth++
		for i := uint32(0); i < n && err == nil; i++ {
			b, err = s.Skip(b)
		}
		s.depth--
	case lead >= 0x80 && lead <= 0x8f || lead == mmap16 || lead == mmap32:
		// An unknown struct: keys well formed and in zid order.
		var n uint32
		n, b, err = s.MapHeader(b)
		if err != nil {
			return b, err
		}
		s.depth++
		var order ZidOrder
		for i := uint32(0); i < n && err == nil; i++ {
			k := b
			if len(k) == 0 {
				return b, s.err(StrictShort, k)
			}
			if !(k[0] >= 0xa0 && k[0] <= 0xbf || k[0] >= mstr8 && k[0] <= mstr32) {
				return b, s.err(StrictBadKey, k)
			}
			var key []byte
			key, b, err = s.strBytes(k)
			if err != nil {
				return b, err
			}
			hasZid, z, ok := ParseKey(key)
			if !ok || !hasZid {
				return b, s.err(StrictBadKey, k)
			}
			if !order.next(z) {
				return b, s.err(StrictNonCanonical, k)
			}
			b, err = s.Skip(b)
		}
		s.depth--
	case lead == mext8:
		if len(b) >= 3 && b[1] == 12 && b[2] == TimeExtension {
			_, b, err = s.Time(b)
		} else if len(b) >= 3 && b[1] == 9 && b[2] == DurationExtension {
			_, b, err = s.Duration(b)
		} else {
			return b, s.err(StrictExt, b)
		}
	case lead == 0xc1:
		return b, s.err(StrictInvalidPrefix, b)
	case lead == mext16 || lead == mext32 || lead >= mfixext1 && lead <= mfixext16:
		return b, s.err(StrictExt, b)
	default: // signed ints, floats
		return b, s.err(StrictType, b)
	}
	return b, err
}
