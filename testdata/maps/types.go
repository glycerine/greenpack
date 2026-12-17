package mapcases

type Entry struct {
	Label string `zid:"0"`
	N     uint16 `zid:"1"`
}

type Table struct {
	Counts map[string]uint64            `zid:"0"`
	Names  map[int64]string             `zid:"1"`
	Flags  map[uint64]bool              `zid:"2"`
	Groups map[string]map[int32][]Entry `zid:"3"`
	Rows   []map[uint16]Entry           `zid:"4"`
	Small  map[int8]uint8               `zid:"5"`
	Bytes  map[byte][]byte              `zid:"6"`
}
