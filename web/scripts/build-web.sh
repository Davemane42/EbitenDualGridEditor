#!/bin/sh
set -eu

here=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
sh "$here/build-wasm.sh"
sh "$here/build-assets.sh"
