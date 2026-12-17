#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d testdata/maps/runXXXXXX)
trap 'rm -rf "$tmp"' EXIT
cp testdata/maps/types.go testdata/maps/maps_test.go testdata/maps/vectors.txt "$tmp/"
cat >"$tmp/plain.go" <<'GO'
package mapcases
type Plain struct {
    Counts map[string]uint64
    Names map[int64]string
}
GO
go run . -file "$tmp/plain.go"
if grep -q SortedKeys "$tmp/plain_gen.go"; then
    echo "ordinary generator sorted map keys" >&2
    exit 1
fi
test "$(grep -c ' := range z.Counts {' "$tmp/plain_gen.go")" -ge 2
go run . -strict -no-structnames-onwire -file "$tmp/types.go"
go test -count=1 "./$tmp"
