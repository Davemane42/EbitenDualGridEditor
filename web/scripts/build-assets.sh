#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
out="$root/web/assets"
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

rm -rf "$out"
mkdir -p "$out"

# Copy the complete asset folders so new layouts, masks, tiles, and textures
# become available without editing this script.
cp -R "$root/assets/layouts" "$out/layouts"
cp -R "$root/assets/masks" "$out/masks"
cp -R "$root/assets/material" "$out/material"
cp -R "$root/assets/textures" "$out/textures"

write_group() {
  key=$1
  dir=$2
  printf '  "%s": [' "$key"
  find "$root/assets/$dir" -maxdepth 1 -type f -print | sort > "$tmp"
  first=1
  while IFS= read -r file; do
    [ -n "$file" ] || continue
    name=$(basename "$file")
    case "$name" in
      *'"'*|*\\*|*[[:cntrl:]]*)
        printf 'build-assets: unsupported filename: %s\n' "$name" >&2
        exit 1
        ;;
    esac
    if [ "$first" -eq 1 ]; then
      first=0
    else
      printf ','
    fi
    printf '\n    {"filename": "%s", "path": "assets/%s/%s"}' "$name" "$dir" "$name"
  done < "$tmp"
  if [ "$first" -eq 1 ]; then
    printf ']'
  else
    printf '\n  ]'
  fi
}

{
  printf '{\n'
  first_group=1
  for pair in materials:material masks:masks textures:textures layouts:layouts; do
    if [ "$first_group" -eq 1 ]; then
      first_group=0
    else
      printf ',\n'
    fi
    write_group "${pair%%:*}" "${pair#*:}"
  done
  printf '\n}\n'
} > "$out/catalog.json"

printf 'copied default assets to %s\n' "$out"
