package msgp

import (
	"bytes"
	"cmp"
	"slices"
	"unsafe"
)

// SortedKeys gives generated streaming and append writers identical map order.
// Go compares strings lexicographically by byte, including embedded NULs.
func SortedKeys[M ~map[K]V, K cmp.Ordered, V any](m M) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// MakeMap accounts for the key and value before allocating the table.
func MakeMap[M ~map[K]V, K comparable, V any](s *Strict, b []byte) (M, uint32, []byte, error) {
	n, o, err := s.BeginStruct(b)
	if err != nil || n == 0 {
		return nil, n, o, err
	}
	var k K
	var v V
	size := 16 + int(unsafe.Sizeof(k)) + int(unsafe.Sizeof(v))
	if int(n) > s.budget/size {
		return nil, 0, b, s.err(StrictTooLarge, b)
	}
	s.budget -= int(n) * size
	return make(M, n), n, o, nil
}

// MapKey checks order before decoding the value, including duplicate keys.
func MapKey[K cmp.Ordered](s *Strict, b []byte, prev K, seen bool) (key K, rest []byte, err error) {
	if err = s.noNil(b); err != nil {
		return
	}
	switch p := any(&key).(type) {
	case *string:
		*p, rest, err = s.String(b)
	case *uint, *uint8, *uint16, *uint32, *uint64:
		var v uint64
		v, rest, err = s.Uint64(b)
		if err == nil {
			switch q := any(&key).(type) {
			case *uint:
				*q = uint(v)
			case *uint8:
				*q = uint8(v)
			case *uint16:
				*q = uint16(v)
			case *uint32:
				*q = uint32(v)
			case *uint64:
				*q = v
			}
			if bits := 8 * unsafe.Sizeof(key); v>>bits != 0 {
				err = s.err(StrictOverflow, b)
			}
		}
	case *int, *int8, *int16, *int32, *int64:
		var v int64
		v, rest, err = s.signedKey(b)
		if err == nil {
			switch q := any(&key).(type) {
			case *int:
				*q = int(v)
			case *int8:
				*q = int8(v)
			case *int16:
				*q = int16(v)
			case *int32:
				*q = int32(v)
			case *int64:
				*q = v
			}
			if shift := 64 - 8*unsafe.Sizeof(key); v<<shift>>shift != v {
				err = s.err(StrictOverflow, b)
			}
		}
	default:
		err = s.err(StrictType, b)
	}
	if err == nil && seen && key <= prev {
		err = s.err(StrictNonCanonical, b)
	}
	return
}

func (s *Strict) signedKey(b []byte) (int64, []byte, error) {
	v, o, err := (*NilBitsStack)(nil).ReadInt64Bytes(b)
	if err != nil {
		if err == ErrShortBytes {
			return 0, b, s.err(StrictShort, b)
		}
		return 0, b, s.err(StrictType, b)
	}
	var buf [9]byte
	if !bytes.Equal(b[:len(b)-len(o)], AppendInt64(buf[:0], v)) {
		return 0, b, s.err(StrictNonCanonical, b)
	}
	return v, o, nil
}

// SkipField uses the field clue to distinguish ordinary maps from records,
// even when the map happens to contain keys resembling struct fields.
func (s *Strict) SkipField(key, b []byte) ([]byte, error) {
	k, _, err := s.strBytes(key)
	if err != nil {
		return b, err
	}
	return s.skipValue(b, bytes.HasSuffix(k, []byte("_map")))
}

// Unknown nested maps have no schema. The first key determines the family.
// Small positive fixints belong to both signed and unsigned families.
func (s *Strict) skipMap(b []byte, ordinary bool) ([]byte, error) {
	n, b, err := s.MapHeader(b)
	if err != nil {
		return b, err
	}
	s.depth++
	defer s.EndStruct()
	var prev string
	var last uint64
	var order ZidOrder
	var family byte
	for i := uint32(0); i < n; i++ {
		k := b
		if len(k) == 0 {
			return b, s.err(StrictShort, k)
		}
		clue := false
		lead := k[0]
		if lead >= 0xa0 && lead <= 0xbf || lead >= mstr8 && lead <= mstr32 {
			key, o, e := s.String(k)
			if e != nil {
				return b, e
			}
			b = o
			has, z, ok := ParseKey([]byte(key))
			if i == 0 {
				family = 's'
				if !ordinary && ok && has {
					family = 'r'
				}
			}
			switch family {
			case 'r':
				if !has || !ok {
					return b, s.err(StrictBadKey, k)
				}
				if !order.next(z) {
					return b, s.err(StrictNonCanonical, k)
				}
				clue = bytes.HasSuffix([]byte(key), []byte("_map"))
			case 's':
				if i > 0 && key <= prev {
					return b, s.err(StrictNonCanonical, k)
				}
				prev = key
			default:
				return b, s.err(StrictType, k)
			}
		} else {
			if family == 's' || family == 'r' {
				return b, s.err(StrictType, k)
			}
			var u uint64
			if lead >= mint8 && lead <= mint64 || lead >= 0xe0 {
				if family == 'u' {
					return b, s.err(StrictType, k)
				}
				v, o, e := s.signedKey(k)
				if e != nil {
					return b, e
				}
				if family == 0 {
					last ^= 1 << 63
				}
				u, b, family = uint64(v)^(1<<63), o, 'i'
			} else {
				if lead >= muint8 && lead <= muint64 {
					if family == 'i' {
						return b, s.err(StrictType, k)
					}
					family = 'u'
				}
				u, b, err = s.Uint64(k)
				if err != nil {
					return b, err
				}
				if family == 'i' {
					u ^= 1 << 63
				}
			}
			if i > 0 && u <= last {
				return b, s.err(StrictNonCanonical, k)
			}
			last = u
		}
		b, err = s.skipValue(b, clue)
		if err != nil {
			return b, err
		}
	}
	return b, nil
}
