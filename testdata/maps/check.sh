#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d testdata/maps/runXXXXXX)
trap 'rm -rf "$tmp"' EXIT
cp testdata/maps/types.go testdata/maps/maps_test.go testdata/maps/vectors.txt "$tmp/"
go run . -strict -no-structnames-onwire -file "$tmp/types.go"
go test -count=1 "./$tmp"
