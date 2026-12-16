// Package gocompat holds Go types whose greenpack encoding the Rust port
// must match. go generate (greenpack -strict, v0.545.0) makes the Go codec;
// greenpack-rs makes the Rust one from this same file
// (compat/src/gocompat_gen.rs). genvectors records what Go writes and
// accepts, for the Rust tests.
package gocompat

import "time"

//go:generate greenpack -strict

// Times covers the two built-in extensions: time.Time (ext 5) and
// time.Duration (ext 7).
type Times struct {
	At  time.Time     `zid:"0"`
	Dur time.Duration `zid:"1"`
}

// Named types: every field of one is keyed with the clue "rct".
type Kind uint8
type Label string
type Blob []byte
type Hash [32]byte
type Zids []uint16
type Stamp time.Time

const (
	KindA Kind = 0x20 + iota
	KindB
)

// HashLen sizes an array through a constant.
const HashLen = 32

// Pair is a small nested struct.
type Pair struct {
	A uint8  `zid:"0"`
	S string `zid:"1"`
}

// Every covers each supported field shape.
type Every struct {
	Critical []uint16        `zid:"0"`
	Kind     Kind            `zid:"1"`
	U8       uint8           `zid:"2"`
	U16      uint16          `zid:"3"`
	U32      uint32          `zid:"4"`
	U64      uint64          `zid:"5"`
	By       byte            `zid:"6"`
	B        bool            `zid:"7"`
	S        string          `zid:"8"`
	Bin      []byte          `zid:"9"`
	Fix      [HashLen]byte   `zid:"10"`
	Big      [300]byte       `zid:"11"`
	Empty    [0]byte         `zid:"12"`
	At       time.Time       `zid:"13"`
	Dur      time.Duration   `zid:"14"`
	P        Pair            `zid:"15"`
	Ps       []Pair          `zid:"16"`
	Bins     [][]byte        `zid:"17"`
	Hashes   [][32]byte      `zid:"18"`
	Strs     []string        `zid:"19"`
	Bools    []bool          `zid:"20"`
	U64s     []uint64        `zid:"21"`
	Ats      []time.Time     `zid:"22"`
	Durs     []time.Duration `zid:"23"`
	Nested   [][]uint16      `zid:"24"`
	Retired  struct{}        `zid:"25"`
	Renamed  uint32          `zid:"26" msg:"other"`
	L        Label           `zid:"27"`
	Bl       Blob            `zid:"28"`
	H        Hash            `zid:"29"`
	Z        Zids            `zid:"30"`
	Kinds    []Kind          `zid:"31"`
	Skipped  uint8           `msg:"-"`
	hidden   uint8
}

// NoZids has no zid tags: keys are Name__clue, in field order.
type NoZids struct {
	A uint8
	S string
	P Pair
}

// Outer nests Every, for depth and for structs inside slices.
type Outer struct {
	E  Every   `zid:"0"`
	Es []Every `zid:"1"`
	T  Times   `zid:"2"`
}

// Wide has 101 fields: three-digit zids and a map16 header.
type Wide struct {
	F0   uint8 `zid:"0"`
	F1   uint8 `zid:"1"`
	F2   uint8 `zid:"2"`
	F3   uint8 `zid:"3"`
	F4   uint8 `zid:"4"`
	F5   uint8 `zid:"5"`
	F6   uint8 `zid:"6"`
	F7   uint8 `zid:"7"`
	F8   uint8 `zid:"8"`
	F9   uint8 `zid:"9"`
	F10  uint8 `zid:"10"`
	F11  uint8 `zid:"11"`
	F12  uint8 `zid:"12"`
	F13  uint8 `zid:"13"`
	F14  uint8 `zid:"14"`
	F15  uint8 `zid:"15"`
	F16  uint8 `zid:"16"`
	F17  uint8 `zid:"17"`
	F18  uint8 `zid:"18"`
	F19  uint8 `zid:"19"`
	F20  uint8 `zid:"20"`
	F21  uint8 `zid:"21"`
	F22  uint8 `zid:"22"`
	F23  uint8 `zid:"23"`
	F24  uint8 `zid:"24"`
	F25  uint8 `zid:"25"`
	F26  uint8 `zid:"26"`
	F27  uint8 `zid:"27"`
	F28  uint8 `zid:"28"`
	F29  uint8 `zid:"29"`
	F30  uint8 `zid:"30"`
	F31  uint8 `zid:"31"`
	F32  uint8 `zid:"32"`
	F33  uint8 `zid:"33"`
	F34  uint8 `zid:"34"`
	F35  uint8 `zid:"35"`
	F36  uint8 `zid:"36"`
	F37  uint8 `zid:"37"`
	F38  uint8 `zid:"38"`
	F39  uint8 `zid:"39"`
	F40  uint8 `zid:"40"`
	F41  uint8 `zid:"41"`
	F42  uint8 `zid:"42"`
	F43  uint8 `zid:"43"`
	F44  uint8 `zid:"44"`
	F45  uint8 `zid:"45"`
	F46  uint8 `zid:"46"`
	F47  uint8 `zid:"47"`
	F48  uint8 `zid:"48"`
	F49  uint8 `zid:"49"`
	F50  uint8 `zid:"50"`
	F51  uint8 `zid:"51"`
	F52  uint8 `zid:"52"`
	F53  uint8 `zid:"53"`
	F54  uint8 `zid:"54"`
	F55  uint8 `zid:"55"`
	F56  uint8 `zid:"56"`
	F57  uint8 `zid:"57"`
	F58  uint8 `zid:"58"`
	F59  uint8 `zid:"59"`
	F60  uint8 `zid:"60"`
	F61  uint8 `zid:"61"`
	F62  uint8 `zid:"62"`
	F63  uint8 `zid:"63"`
	F64  uint8 `zid:"64"`
	F65  uint8 `zid:"65"`
	F66  uint8 `zid:"66"`
	F67  uint8 `zid:"67"`
	F68  uint8 `zid:"68"`
	F69  uint8 `zid:"69"`
	F70  uint8 `zid:"70"`
	F71  uint8 `zid:"71"`
	F72  uint8 `zid:"72"`
	F73  uint8 `zid:"73"`
	F74  uint8 `zid:"74"`
	F75  uint8 `zid:"75"`
	F76  uint8 `zid:"76"`
	F77  uint8 `zid:"77"`
	F78  uint8 `zid:"78"`
	F79  uint8 `zid:"79"`
	F80  uint8 `zid:"80"`
	F81  uint8 `zid:"81"`
	F82  uint8 `zid:"82"`
	F83  uint8 `zid:"83"`
	F84  uint8 `zid:"84"`
	F85  uint8 `zid:"85"`
	F86  uint8 `zid:"86"`
	F87  uint8 `zid:"87"`
	F88  uint8 `zid:"88"`
	F89  uint8 `zid:"89"`
	F90  uint8 `zid:"90"`
	F91  uint8 `zid:"91"`
	F92  uint8 `zid:"92"`
	F93  uint8 `zid:"93"`
	F94  uint8 `zid:"94"`
	F95  uint8 `zid:"95"`
	F96  uint8 `zid:"96"`
	F97  uint8 `zid:"97"`
	F98  uint8 `zid:"98"`
	F99  uint8 `zid:"99"`
	F100 uint8 `zid:"100"`
}
