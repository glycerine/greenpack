package _generated

import "time"

// Schemas for the -strict tests (strict_test.go). They cover every field
// type the strict profile supports.

//go:generate greenpack -strict -file strict_def.go

type StrictKind uint8
type StrictLabel string
type StrictBlob []byte
type StrictHash [32]byte
type StrictZids []uint16

type StrictPair struct {
	A uint8  `zid:"0"`
	S string `zid:"1"`
}

type StrictTimes struct {
	At  time.Time     `zid:"0"`
	Dur time.Duration `zid:"1"`
}

type StrictEvery struct {
	Critical []uint16        `zid:"0"`
	Kind     StrictKind      `zid:"1"`
	U8       uint8           `zid:"2"`
	U16      uint16          `zid:"3"`
	U32      uint32          `zid:"4"`
	U64      uint64          `zid:"5"`
	By       byte            `zid:"6"`
	B        bool            `zid:"7"`
	S        string          `zid:"8"`
	Bin      []byte          `zid:"9"`
	Fix      [32]byte        `zid:"10"`
	Big      [300]byte       `zid:"11"`
	Empty    [0]byte         `zid:"12"`
	At       time.Time       `zid:"13"`
	Dur      time.Duration   `zid:"14"`
	P        StrictPair      `zid:"15"`
	Ps       []StrictPair    `zid:"16"`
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
	L        StrictLabel     `zid:"27"`
	Bl       StrictBlob      `zid:"28"`
	H        StrictHash      `zid:"29"`
	Z        StrictZids      `zid:"30"`
	Kinds    []StrictKind    `zid:"31"`
	Skipped  uint8           `msg:"-"`
}

type StrictNoZids struct {
	A uint8
	S string
	P StrictPair
}

type StrictOuter struct {
	E  StrictEvery   `zid:"0"`
	Es []StrictEvery `zid:"1"`
	T  StrictTimes   `zid:"2"`
}
