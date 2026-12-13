#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
out="$root/web/wasm"

mkdir -p "$out"
(cd "$root" && GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/autotile.wasm" ./cmd/autotile-wasm)
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
printf 'built %s\n' "$out/autotile.wasm"
