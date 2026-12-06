#!/bin/sh
# Regenerates Goose's translation of field.go and the proof boilerplate that
# goes with it. Goose and proofgen are built from the Perennial checkout that
# Lake fetched, so the translator always matches the program logic. Run
# `lake update` or `lake build` once first so that checkout exists.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
perennial="$here/.lake/packages/perennial"
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT

(cd "$perennial" && go build -o "$bin/goose" ./goose/cmd/goose)
(cd "$perennial" && go build -o "$bin/proofgen" ./goose/cmd/proofgen)

cd "$here/.."
root=github.com/roasbeef/finneycurves=K384Goose
"$bin/goose" -out lean-goose/K384Goose/Code \
	-configdir lean-goose/K384Goose/Code -dir . -lean-root "$root" .
"$bin/proofgen" -out lean-goose/K384Goose/GeneratedProof \
	-configdir lean-goose/K384Goose/Code -dir . -lean-root "$root" .
