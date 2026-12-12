# Autotile Material Editor

Standalone Ebitengine editor for generating dual-grid materials from masks and converting external autotile layouts. The toolbar uses [ebitenui](https://github.com/ebitenui/ebitenui).

## Local development

The included `go.work` uses this module and the sibling `../EbitenDualGrid` checkout. Keep that directory layout for local builds. The module targets Go 1.27.

```bash
go run .
```

No arguments are required. The generator opens first. Choose **Load Atlas** and **Load Mask** to begin. **M** switches between Generator and Importer, and **Esc** leaves the current mode or cancels a dialog.

The window resizes freely. File pickers support scrolling, **Home** and **End**, and double-click to enter directories or open files. Paths are editable; press Enter to navigate. In path and export-filename fields, **Ctrl+C** copies the field text and **Ctrl+V** pastes over the selection or at the caret.

Optional flags:

- `-atlas` — load a generator atlas PNG.
- `-mask` — load a mask PNG; defaults to `assets/masks/basicMask.png`.
- `-cell-width` and `-cell-height` — source-cell dimensions; both default to `16`.
- `-import` — start in importer mode.
- `-import-source` — load an importer source PNG at startup.
- `-import-layout` — use a specific importer layout JSON instead of RPG Maker A2.

## Generator

The generator samples one selected atlas tile and applies every cell in the mask automatically. There is no Generate button: changing the atlas tile, mask, or geometry rebuilds the output.

- **Load Atlas** — choose the source atlas and click one tile.
- **Load Mask** — choose a 4×N mask with at least four rows.
- **Settings (T)** — edit logical tile size, cell width/height, and origin. Tab moves between fields and Enter applies.
- **Export (E)** — write PNG or lossless WebP plus an `.autotile.json` sidecar.
- **Mouse wheel / middle-drag** — zoom and pan the atlas.

The first four mask rows use canonical dual-grid shape order. Additional rows are preserved in their existing order for variants. The screen shows the selected atlas tile, mask, generated 4×N sheet, and dual-grid preview. Tall artwork extends upward from its bottom-center origin without clipping.

## Export sidecar

Generator export writes the finished 4×N spritesheet and a sibling `.autotile.json`. The sidecar points to the exported image, not the source atlas:

```json
{
  "version": 1,
  "image": "generated_grass.webp",
  "tileSize": 16,
  "cellWidth": 16,
  "cellHeight": 32,
  "originX": 8,
  "originY": 32,
  "variants": []
}
```

`image` contains only the exported filename. Cell geometry supports tall artwork. Rows after the first four are written as shape variants. PNG and WebP preserve sprite pixels.

## Importer

The importer edits source-to-output quadrant mappings directly. The toolbar order is **Load Source**, **Export**, **Load Layout**, **Save Layout**, and **Settings**, with **Editor (M)** beside the mode title.

- **Load Source** — choose a PNG and reload the current layout from disk, discarding unsaved mapping edits. Tile and cell geometry are restored from the layout file.
- **Right-click the atlas** — move the source region on the logical 1×1 base-tile grid, independently of source-cell height. The blue outline covers only mapped source quadrants and shrinks when mappings are cleared.
- **Click an output cell** — highlight its corresponding source quadrant on the atlas.
- **Click a selector quadrant** — choose which output quadrant to edit and locate on the atlas.
- **Left-click the atlas** — assign a source quadrant on the half-tile grid to the selected output quadrant.
- **R / H** — rotate or horizontally flip the selected quadrant.
- **Right-click an output cell / Delete / Clear** — mark the selected quadrant as intentionally empty.
- **X / Cell** — clear every quadrant in the selected cell, including all tall-cell segments.
- **Shift+X / All** — clear every quadrant in the whole tilemap.
- **Save Layout (S)** — open a destination JSON picker and save the version 3 layout only to the path you confirm. The confirmed path becomes the current layout path.
- **Export PNG (E)** — write only the canonical 4×N PNG without a sidecar.

Conversion and preview rebuild automatically after region and mapping changes. The output marks unresolved cells with the configurable placeholder, defaulting to opaque magenta. Loading a layout sets its display name to the JSON filename without the extension. Settings edit the layout name, logical tile size, source-cell dimensions, and placeholder color.

### Tall cells

Cell width must equal the logical tile size. Cell height must be a positive multiple of it. Each 16×16 segment has four quadrants, so a logical 16×16 tile with 16×32 artwork has eight editable quadrants and produces a 4×8 sheet.

Layouts contain 16 cells per vertical segment. A 16×32 material therefore has 32 `Cell` objects: entries 0 and 1 are the top and bottom segments of output cell 0, entries 2 and 3 belong to cell 1, and so on. The selector expands from 2×2 to 2×4 or taller as needed.

### Included layouts and format notes

| Layout | Input |
| --- | --- |
| `rpg-maker-a2.json` | RPG Maker VX Ace, MV, and MZ A2 ground autotiles; also one 2×3 frame from an A1 sheet |
| `dual-grid-4x4.json` | Canonical dual-grid and Godot 2×2 corner order |
| `dual-grid-4x8.json` | Canonical 16×32 tall cells with two four-quadrant segments per shape |
| `wang-16-row-major.json` | Sixteen corner masks in ascending row-major order |
| `godot-blob-12x4.json` | The common 47-tile Godot 3×3-minimal template |
| `gamemaker-blob-8x6.json` | GameMaker's 47-tile template order, with its reserved empty first cell |

A 16-tile corner/Wang set matches the dual-grid model directly. A 47-tile blob set describes edge and diagonal neighbors, so its quarter pieces are selected to produce the 16 corner combinations. RPG Maker A2 stores quarter pieces in a compact 2×3 block. These are different formats, not just different tile orders. GameMaker's separate 16-tile edge format is not a corner/Wang set and is not included yet.

Godot `.tres`, Tiled `.tsx`, and Unity RuleTile metadata can describe arbitrary atlas positions rather than one universal PNG order. This version imports their common image layouts, but does not parse those native metadata files. RPG Maker XP, A3/A4 wall composition, and the common 9-tile/13-tile generator templates remain follow-up formats.

### Grass importer fixtures

`assets/testdata` contains equivalent grass source sheets for manual and regression checks:

| Source image | Layout to select |
| --- | --- |
| `grass_a2.png` | `rpg-maker-a2.json` |
| `grass_dual_4x4.png` | `dual-grid-4x4.json` |
| `grass_wang_16.png` | `wang-16-row-major.json` |
| `grass_godot_47.png` | `godot-blob-12x4.json` |
| `grass_gamemaker_47.png` | `gamemaker-blob-8x6.json` |

Select the generic layout in `assets/layouts`. The A2 fixture is manually authored because A2's fixed inner/outer pieces cannot represent every dual-grid mask automatically. Each image converts according to its own artwork; `grass_dual_4x4.png` is also a byte-identical copy of `assets/textures/grass_flat.png`. For example:

```bash
go run . -import \
  -import-source assets/testdata/grass_a2.png \
  -import-layout assets/layouts/rpg-maker-a2.json
```

For the tall fixture:

```bash
go run . -cell-height 32 -import \
  -import-source assets/textures/grass_tall.png \
  -import-layout assets/layouts/dual-grid-4x8.json
```

### Direct quadrant layout JSON

Every layout uses the same version 3 representation. `tileSize` is the logical base-tile size; `cellWidth` and `cellHeight` describe source-cell artwork. `columns` and `rows` define the selectable source region in cells. Each cell is an array of four quadrant mappings in TL, TR, BL, BR order.

```json
{
  "version": 3,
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

The example has one cell for brevity; a layout must contain 16 cells per vertical segment. Each quadrant supports:

- `x`, `y` — source-quadrant coordinates relative to the selected region origin. Explicit zeroes select the origin quadrant.
- `{}` — intentionally leave the output quadrant transparent.
- `flipped` — flip the source quadrant horizontally before rotation, defaulting to `false`.
- `rotation` — `0`, `90`, `180`, or `270`, defaulting to `0`.

An omitted quadrant is unresolved and marks its output cell with the placeholder. Empty quadrants cannot also specify a source or transform. `cellWidth` must equal `tileSize`, and `cellHeight` must be a positive multiple of it. Loading a layout restores this geometry in Settings; applying Settings updates the same fields for the next save. On save, `columns` and `rows` are recalculated from the actual mapped quadrant coordinates and cell height rather than retained from a starter preset.

## Current scope

The editor supports automatic 4×N mask generation, tall-wall conversion and previews, direct quadrant layout editing, PNG and lossless WebP export, and finished-sheet sidecars with variants. Native engine-metadata importers are separate follow-up work.
