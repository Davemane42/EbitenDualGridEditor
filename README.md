# DualGrid Autotile Editor

A static browser editor and headless Go CLI for dual-grid materials.

The browser app generates `4×N` sheets from a source tile and a `4×N` mask, and
converts source artwork through version 1 quadrant layouts. The browser and CLI
share the same pure Go `autotile` engine. The browser UI is plain HTML, CSS, and
ES modules; the engine runs as WebAssembly in a Web Worker.

There is no Node, Vite, TypeScript, bundler, or package manager in the normal
build.

## Quick start

The repository requires Go 1.27. It is a standalone module; the sibling runtime
library checkout is not required.

```sh
sh web/scripts/build-web.sh
go run ./web/serve
```

Open <http://localhost:8080/>. Use `-addr` or `-dir` to override the server
defaults.

Build the headless CLI:

```sh
go build -o autotile ./cmd/autotile
```

## What is dual-grid?

A dual-grid renderer places artwork on half-tile offsets. Each output cell looks
at the four world cells around it, builds a four-bit mask, and chooses one of 16
canonical shapes:

```mermaid
flowchart LR
    TL["Top-left world cell"] --> MASK["4-bit mask<br/>TL=8 · TR=4<br/>BL=2 · BR=1"]
    TR["Top-right world cell"] --> MASK
    BL["Bottom-left world cell"] --> MASK
    BR["Bottom-right world cell"] --> MASK
    MASK --> SHAPE["Canonical shape<br/>none, edges, corners, full"]
    SHAPE --> CELL["Canonical source cell"]
    CELL --> OUT["Composited output sprite"]
```

The source sheet has one cell for each canonical shape. The engine's canonical
4×4 source order is:

| Source row | Column 0 | Column 1 | Column 2 | Column 3 |
| --- | --- | --- | --- | --- |
| 0 | `outer_bl` | `right_edge` | `inner_bl` | `bottom_edge` |
| 1 | `diagonal_tl_br` | `inner_br` | `full` | `inner_tl` |
| 2 | `outer_tr` | `top_edge` | `inner_tr` | `left_edge` |
| 3 | `none` | `outer_br` | `diagonal_bl_tr` | `outer_tl` |

The shape table is implemented in `autotile/shape.go` and mirrored for the
browser in `web/js/layout/model.js`. A Go test compares both tables.

The generator cuts a source tile into quadrants, rearranges them into the
compositing order, applies the mask, and writes a `4×N` sheet. The first four
rows are the canonical shapes. Extra mask rows are variants.

## Variants and the 4×N sheet

Extra mask rows or layout variant rows are alternatives for canonical shapes.
Each extra cell declares a shape such as `outer_bl` or `full`; the runtime
library treats every cell assigned to that shape as another candidate.

```mermaid
flowchart TD
    SRC["Source tile or texture"] --> GEN["Generate or Convert"]
    MASK["4×N mask<br/>or layout v1"] --> GEN
    GEN --> CAN["Rows 0–3<br/>canonical shapes"]
    GEN --> VAR["Rows 4+<br/>variant shapes"]
    CAN --> SHEET["4×N PNG sheet"]
    VAR --> SHEET
    SHEET --> RUNTIME["Runtime material<br/>canonical + variant slots"]
```

The runtime library is `github.com/davemane42/EbitenDualGrid`; the editor keeps
its formats compatible but does not import it. Its variant model
uses `Shape`, `Col`, and `Row` entries. Names are editor-only labels; the runtime
does not use them for selection. Selection among candidates is a deterministic
world-position hash.

Variant names are optional in both editor modes:

- the importer saves names in layout v1 `variantRows[].name`;
- both modes write names to optional sidecar `name` fields;
- empty names are omitted.

## Browser editor

Open the built page and choose **Generator** or **Importer** in the header. Both
modes place Selected tile beside Output with Preview below. On narrow screens,
toolbars keep equal-width buttons and the panels reflow into one column at the
compact mobile breakpoint.

### Generator

- **Load Source** — choose a bundled material tile or open a PNG, JPEG, or GIF.
- **Load Mask** — choose a bundled `4×N` mask or open one.
- Click a source tile to select it.
- **Settings** — edit logical tile size, source cell size, and origin.
- **Export** — choose a filename and optionally write a sibling
  `.autotile.json` sidecar.
- Click an extra-row cell in **Output** to select a variant. The **Selected
  tile** panel shows its source tile, transform, shape picker, and optional
  **Variant name**. Click a source tile to assign a different source tile.
- **Rotate**, **Flip**, and **Clear** edit the selected variant cell. Choosing a
  shape updates the sidecar metadata; `none` entries are omitted.
- The output, source, and dual-grid preview update automatically. Use the wheel
  or pinch to zoom; middle-drag or touch-drag to pan; **Center** resets each view.
- Preview **Grid** and **Variants** toggles control the overlay and candidate
  mixing. The shape dropdown selects square perimeter, square block, round
  perimeter, or circle.

### Importer

- **Load Source** — choose a bundled texture or open a PNG.
- **Load Layout** — choose a bundled version 1 layout or open a JSON file.
- **Settings** — edit layout name, tile size, cell size, placeholder, and mask
  opacity.
- **Save Layout** — save validated version 1 JSON with a browser save picker
  where available, otherwise as a download.
- **Export PNG** — download the converted `4×N` PNG and optionally a sidecar.
- **Add Row** appends four `none` variant cells. Select a variant cell, choose
  its shape, optionally enter a **Variant name**, and assign source quadrants.
  **Remove Row** removes the selected variant row with confirmation when needed.
- Left-click a source quadrant to map it to the selected output quadrant.
  Right-click the source to move the region, or edit **X** and **Y** in the
  Source header. Its **Grid** toggle controls the source grid layers. A yellow
  crosshair marks the active region origin independently of the grid toggle.
- **Rotate**, **Flip**, **Clear**, and **Unset** edit the selected quadrant.
  **Clear Cell** and **Clear All** ask for confirmation.
- **Mask** in the Output header chooses Off, Above, or Below. The basic mask is
  split into 4×4 sections; variant cells use their assigned shape's section.
- The **Dual-grid preview** has **Grid** and **Variants** toggles and the same
  four preview shapes as the generator.

### Keyboard shortcuts

| Key | Action |
| --- | --- |
| `M` | Switch Generator/Importer |
| `T` | Open the current mode's settings |
| `E` | Export the current mode's image |
| `S` | Save the importer layout |
| `R` / `H` | Rotate / horizontal flip the selected quadrant |
| `Delete` / `Backspace` | Clear the selected quadrant |
| `X` / `Shift+X` | Clear the cell / whole layout |
| `Escape` | Leave the importer |

## Layout, sidecar, and preset formats

### Layout v1

`tileSize` is the logical base tile size. `cellWidth` and `cellHeight` describe
the source artwork cell. `columns` and `rows` describe the source region. Each
cell is four quadrant mappings in TL, TR, BL, BR order:

```json
{
  "version": 1,
  "name": "Example",
  "tileSize": 16,
  "cellWidth": 16,
  "cellHeight": 48,
  "columns": 2,
  "rows": 3,
  "cells": [
    [
      {"x": 0, "y": 0},
      {},
      {"x": 2, "y": 0, "flipped": true, "rotation": 90},
      {"x": 1, "y": 1}
    ]
  ]
}
```

- `x`, `y` select a source quadrant relative to the region.
- `{}` intentionally leaves the output quadrant transparent.
- Omitted quadrants are unresolved and receive the placeholder color.
- `flipped` flips horizontally before rotation.
- `rotation` is `0`, `90`, `180`, or `270`.
- `cellWidth` must equal `tileSize`.
- `cellHeight` must be a positive multiple of `tileSize`.

The optional `variantRows` field appends variant rows after the canonical four
output rows. Each row has four cells; each cell has one canonical shape and one
mapping per vertical segment:

```json
{
  "version": 1,
  "variantRows": [
    {
      "name": "Moss",
      "cells": [
        {
          "shape": "outer_bl",
          "segments": [
            [
              {"x": 0, "y": 0},
              {"x": 1, "y": 0},
              {"x": 0, "y": 1},
              {"x": 1, "y": 1}
            ]
          ]
        }
      ]
    }
  ]
}
```

The example shows one cell for brevity; every variant row must have four.

### Sidecar v1

Generator and importer exports can write a sibling `.autotile.json`. The sidecar
points at the exported PNG, not the source image:

```json
{
  "version": 1,
  "image": "material.png",
  "tileSize": 16,
  "cellWidth": 16,
  "cellHeight": 32,
  "originX": 8,
  "originY": 32,
  "variants": [
    {"name": "Moss", "shape": "outer_bl", "col": 0, "row": 4}
  ]
}
```

Variant entries are sorted by output row and column. Cells shaped `none` are
omitted. `name` is optional and omitted when empty. Old readers that only
understand `{shape, col, row}` still work.

### Preset v4

The Go engine also supports generator preset files (`PresetVersion = 4`). They
store tile geometry, source cell geometry, origin, and the 16 source-slot tile
indices. The browser editor does not currently expose preset save/load; the Go
engine API provides it.

## Headless CLI

Output images are always PNG. The output path may omit its extension or end in
`.png`.

Insert `/` after a flag's leading dash(es) to comment it out, as in `-/help` or
`--/quiet`. Commented flags and their values are parsed and syntax-checked but
do not affect execution. Required options must still be supplied as active flags.

### Generate

```sh
./autotile generate \
  --source source.png \
  --tile 0 \
  --mask mask.png \
  --output material.png
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--source PATH` | required | Source image |
| `--tile N` | `0` | Row-major source tile index |
| `--mask PATH` | required | `4×N` mask image |
| `--output PATH` | required | Output PNG path |
| `--cell-width N` | `16` | Source cell width |
| `--cell-height N` | `16` | Source cell height |
| `--tile-size N` | `16` | Logical tile size for sidecar geometry |
| `--origin-x N` | `cell-width/2` | Sprite origin X |
| `--origin-y N` | `cell-height` | Sprite origin Y |
| `--no-sidecar` | off | Do not write a sidecar |
| `--sidecar-path PATH` | `<output stem>.autotile.json` | Override sidecar path |
| `--quiet` | off | Suppress the success summary |

### Convert

```sh
./autotile convert \
  --source source.png \
  --layout layout.json \
  --output dual.png
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `--source PATH` | required | Source PNG |
| `--layout PATH` | required | Version 1 layout JSON |
| `--output PATH` | required | Output PNG path |
| `--region X,Y` | `0,0` | Source region origin in logical tiles |
| `--placeholder HEX` | `FF00FFFF` | Placeholder RRGGBB or RRGGBBAA |
| `--quiet` | off | Suppress the success summary |

Exit codes are `0` for success, `1` for runtime/input errors, and `2` for usage
errors. The CLI never opens a window or requires a display.

## Engine API

```go
layout, err := autotile.LoadLayout(path)
layout, err = autotile.ParseLayout(data)
data, err = autotile.EncodeLayout(layout)
err = autotile.SaveLayout(path, layout)

result, err := autotile.Convert(source, layout, autotile.Options{
    Region:      image.Pt(1, 1),
    Placeholder: color.NRGBA{R: 255, G: 0, B: 255, A: 255},
})

generated, err := autotile.Generate(source, tileIndex, mask, autotile.GenerateOptions{
    CellWidth:  16,
    CellHeight: 32,
})

err = autotile.WriteImage(path, generated.Image)
sidecar, err := autotile.BuildSidecar(path, preset, generated.Image)
// Or build from explicit variant assignments:
sidecar, err = autotile.BuildSidecarFromVariants(path, preset, variants)
err = autotile.WriteSidecar(sidecarPath, sidecar)
```

`autotile.Generate` uses a premultiplied-alpha path. Mask RGB multiplies
premultiplied source RGB, and mask alpha multiplies source alpha. Do not replace
it with straight-alpha multiplication; doing so changes colors when alpha is
reduced.

## Build and deployment

```text
Browser main thread
  index.html, CSS, ES modules
  Canvas 2D source/output/preview
        │ postMessage
Web Worker
  wasm_exec.js
  autotile.wasm
        │
  Go autotile engine

autotile CLI
  same Go engine
```

- `web/scripts/build-wasm.sh` compiles `cmd/autotile-wasm` and copies Go's
  `wasm_exec.js`.
- `web/scripts/build-assets.sh` copies bundled layouts, masks, material tiles,
  and textures, then writes `web/assets/catalog.json`.
- `web/scripts/build-web.sh` runs both.
- The GitHub Pages workflow copies `index.html`, `icon.svg`, `icon.png`, `css`,
  `js`, `wasm`, and `assets`; the local smoke-test page is not deployed.
- All URLs are relative, so the app works from a project subpath.
- Page views use [GoatCounter](https://dualgrideditor.goatcounter.com/help/start).
  The static script is loaded by `web/index.html`.

Generated `web/wasm/autotile.wasm`, `web/wasm/wasm_exec.js`, and `web/assets/`
are ignored build artifacts.

## Included assets

Layout and texture pairs share basenames:

| Layout | Source texture | Input order |
| --- | --- | --- |
| `rpg-maker-a2-2x3.json` | `rpg-maker-a2-2x3.png` | RPG Maker VX Ace/MV/MZ A2 ground autotiles; also one 2×3 frame from an A1 sheet |
| `dual-grid-4x4.json` | `dual-grid-4x4.png` | Canonical dual-grid and Godot 2×2 corner order |
| `wang-16-4x4.json` | `wang-16-4x4.png` | Sixteen corner masks in ascending row-major order |
| `godot-47-12x4.json` | `godot-47-12x4.png` | Common 47-tile Godot 3×3-minimal template |
| `gamemaker-47-8x6.json` | `gamemaker-47-8x6.png` | GameMaker's 47-tile order, including reserved empty cell |
| `blob-47-8x6.json` | `blob-47-8x6.png` | 47 canonical masks in ascending row-major order plus an empty cell |

All six pairs convert to the same canonical 64×64 sheet. `blob-47-8x6.png` is the
ascending-mask variant; load it with `blob-47-8x6.json`, not the GameMaker
layout.

Godot `.tres`, Tiled `.tsx`, and Unity RuleTile metadata are not parsed. RPG Maker
XP, A3/A4 wall composition, and 9/13-tile templates remain follow-up formats.

## Verification

```sh
gofmt -w <changed Go files>
go test ./...
go vet ./...
go build ./...
go test -race ./autotile ./cmd/autotile
GOOS=js GOARCH=wasm go build -o /tmp/autotile-wasm ./cmd/autotile-wasm
sh web/scripts/build-web.sh
```

Browser checks:

- Load a material source and mask; compare the exported PNG with the CLI.
- Test variants, sidecars, region offsets, placeholders, rotate/flip/clear, save
  and reload, and tall quadrant selection.
- Load A2, ascending 47-blob, Godot, GameMaker, Wang, and dual-grid sources; all
  six must export the same canonical sheet.
- Importer: add/remove variant rows, assign names and shapes, fill quadrants,
  save/reload, and compare the `4×N` PNG and sidecar with the CLI.
- Compare browser and CLI PNGs byte-for-byte for the same inputs.
- Open `http://localhost:8080/test.html` after serving `web/` to run the browser
  smoke tests. The page and `web/tests/` are local-only.
- Serve `web/` from a subpath to verify GitHub Pages-style relative URLs.

## Current limitations

- PNG is the only image output format.
- Browser Save Layout uses a save picker where supported; other browsers
  download JSON.
- The browser caches layout bytes for source reload; it cannot re-read an
  arbitrary path after the file input closes.
- Native Godot, Tiled, and Unity metadata parsing is not implemented.
- Interactive tall quadrant editing and preview are covered by browser checks
  and engine tests; cross-browser file behavior is checked manually.
