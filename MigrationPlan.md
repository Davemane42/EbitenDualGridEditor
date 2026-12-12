# Autotile Engine and Headless CLI Migration Plan

**Status:** proposal only. No production code has been changed. The large refactor must not start until this plan is approved.

**Baseline observed:** Go 1.27.5, Ebiten v2.8.7, ebitenui v0.7.3, sibling module `../EbitenDualGrid`, `go test ./...`, `go vet ./...`, and `go build ./...` all pass. The repository has no tests and no `.git` metadata at its root, so behavior must be pinned with characterization work before code moves.

---

## 1. Short architecture and migration plan

### Target shape

```text
┌─────────────────────────────────────────────────────────────┐
│ Ebiten frontend (root package main)                         │
│ windows, drawing, input, clipboard, file pickers, previews  │
└───────────────────────┬─────────────────────────────────────┘
                        │ standard image.Image / image.NRGBA
┌───────────────────────▼─────────────────────────────────────┐
│ autotile (reusable engine, no Ebiten/UI/display dependency) │
│ layout parse/validate, conversion, generation, geometry,    │
│ image transforms, presets, PNG/WebP export, sidecars        │
└───────────────────────┬─────────────────────────────────────┘
                        │ same public API
┌───────────────────────▼─────────────────────────────────────┐
│ cmd/autotile (headless CLI)                                 │
│ generate / convert commands, stdout results, stderr errors  │
└─────────────────────────────────────────────────────────────┘
```

### Recommended scope boundary

Keep the current Ebiten editor in the root `package main`. Do not create a second frontend module or move the UI into `internal/editor` in this refactor. The existing `autotile` package already has the right name and the pure conversion core. Extend it into the engine, add `cmd/autotile`, and adapt the editor incrementally. This is the smallest structure that satisfies the goal without imposing a larger architecture.

### Stage summary

| Stage | Outcome | Production behavior change |
| --- | --- | --- |
| 0 | Capture pre-refactor pixel baselines and fixtures | None |
| 1 | Finish pure layout/geometry/conversion engine plus tests | None |
| 2 | Move generator, presets, export, sidecars into engine | None |
| 3 | Add `cmd/autotile` using the same engine APIs | New CLI only |
| 4 | Replace editor's duplicate logic with engine calls | Intended: same outputs, less duplication |
| 5 | Documentation, cleanup, full matrix verification | None |

Every stage must leave `go test ./...`, `go vet ./...`, and `go build ./...` green. Because this checkout is not a Git repository, Stage 0 must create a filesystem snapshot in `/tmp/opencode`; if staged commits are wanted, initialize Git first with explicit approval. Existing assets must never be overwritten by verification.

---

## 2. What exists today

### 2.1 Two workflows

**Generator workflow**

1. Load an atlas and a 4×N mask.
2. Select one atlas tile.
3. Stamp that tile's four quadrants into each canonical orientation.
4. Multiply each output cell's alpha by the matching mask cell's alpha.
5. Export a `4*cellWidth × rows*cellHeight` PNG or lossless WebP plus an `.autotile.json` sidecar.

The implementation is in `main.go:438-520` (`generateCurrent`, `generateTexture`, `drawQuadrant`, `applyMask`) and `export.go:72-169`.

**Importer workflow**

1. Load a source PNG and a version 3 quadrant-layout JSON.
2. Compose each output quadrant from the mapped source quadrant, applying rotation then horizontal flip.
3. Fill unresolved output cells with a configurable placeholder color.
4. Edit quadrant mappings directly on the half-tile grid.
5. Save the layout through a confirmed Save-As picker and export the canonical `4*cellWidth × 4*cellHeight` PNG.

Conversion is already pure in `autotile/convert.go`. Editor glue, direct editing, preview, and file pickers are in `importer.go`, `importer_ui.go`, `filepicker.go`, and `ui.go`.

### 2.2 Dependency map

| File | Pure today? | Ebiten / ebitenui / clipboard | Editor state | Migration decision |
| --- | --- | --- | --- | --- |
| `autotile/layout.go` | **Yes**: `encoding/json`, `image`, `color`, `os` | No | No | Keep as engine core; extend with parse/encode helpers and layout edit helpers |
| `autotile/convert.go` | **Yes**: `image.Image`, `image.NRGBA`, `image/draw` | No | No | Keep as engine conversion core; add tests |
| `main.go` | Mixed | `ebiten`, `ebitenutil`, `inpututil`, `vector`, `ebitenui/widget`, `clipboard` | `editor` | Move generator math to engine; keep update/draw/state |
| `preset.go` | Mixed | `ebiten` only in `BuildSourceTexture` / `BuildMaterial` | `PresetFile` data | Move model, JSON, validation, source-texture composition to engine |
| `export.go` | Mixed | `ebiten` via `currentTexture` | `editor` | Move image encoding, sidecar types, variant computation to engine; keep picker callbacks |
| `geometry.go` | Mixed | `ebitenui/widget`, `ebitenui/image`, `text/v2` | `editor` | Move `validateGeometry`; keep dialog |
| `layout.go` | Pure rectangles | No | `editor` | Keep in frontend; panel layout is UI |
| `slots.go` | Mixed | `ebiten`, `ebitenutil`, `vector` | `editor` | Keep drawing; move any shared shape lookup to engine |
| `filepicker.go` | No | `ebitenui/widget`, `ebiten`, `inpututil`, `text/v2`, `clipboard` | `editor` back-pointer | Keep unchanged in frontend |
| `ui.go` | No | `ebitenui`, `text/v2` | `editor` | Keep unchanged in frontend |
| `importer.go` | Mixed | `ebiten`, `inpututil`, `dualgrid` | `importSession` | Conversion already engine; move layout-edit index/segment helpers, keep UI session |
| `importer_ui.go` | No | `ebiten`, `ebitenui`, `ebitenutil`, `vector`, `text/v2` | `importSession` | Keep unchanged in frontend |
| `../EbitenDualGrid` | No as a package | `ebiten` in `material.go`, `render.go`, `dualGrid.go` | No | Keep for preview rendering only; do not import from engine |

### 2.3 What is already independent of Ebiten

- The version 3 layout schema and JSON behavior in `autotile/layout.go`: nested cells, `{}` empty quadrants, explicit zero coordinates, validation, footprint computation, and save/load.
- The entire quadrant conversion pipeline in `autotile/convert.go`: region offsets, half-tile source mapping, rotations, flips, placeholder filling, unresolved tracking, and deterministic output dimensions.
- Pure pieces currently stranded in frontend files:
  - preset model and JSON (`preset.go`);
  - source-texture composition (`MaterialPreset.BuildSourceTexture`, once expressed over `image.Image`);
  - PNG/WebP encoding and sidecar writing (`export.go:132-169`);
  - geometry validation (`geometry.go:198-213`);
  - placeholder parsing (`importer.go:632-646`);
  - layout segment/index math and resize/clear helpers (`importer.go:245-283`, `543-547`).
- The canonical shape order/names are pure, but they live in `../EbitenDualGrid/variant.go`, and that package also imports Ebiten. The engine cannot import it without inheriting the display dependency.

### 2.4 What depends on Ebiten, UI, clipboard, or editor state

- `*ebiten.Image` is used for atlas, mask, generated sheet, source texture, previews, slot thumbnails, and all drawing.
- `ebitenui`, `widget`, `text/v2`, and `vector` are used only by the frontend (`ui.go`, `geometry.go`, `importer_ui.go`, `filepicker.go`, `slots.go`, `main.go`).
- `golang.design/x/clipboard` and X11 are used only by `filepicker.go` and startup in `main.go`.
- File pickers and save-as flows are entirely `filepicker.go`; the engine should take paths or `io.Reader`/`io.Writer`, never open a picker.
- `editor` is the mutable state container. There is no package-level mutable global state. `filePicker` holds a `*editor` back-pointer; `importSession` mixes standard source pixels, Ebiten views, layout data, selection, and preview state.
- The sibling `dualgrid` package is used for preview rendering and material construction, not for generation/conversion math. It remains a frontend dependency.

### 2.5 Two compatibility hazards already found

1. **Generator alpha is premultiplied.** The current generator uses Ebiten `DrawImage`, `ReadPixels`, and `WritePixels`. A naive standard-library implementation with straight `image.NRGBA` alpha produced **3,909 differing pixels out of 4,096** in a semi-transparent probe. An implementation that emulates Ebiten's premultiplied RGBA compositing and then converts back to `image.NRGBA` at the API boundary produced **zero differences**. The engine must use this premultiplied intermediate and never "simplify" it to straight-alpha multiplication.
2. **The layout parser has behavior that must be preserved.** `{}` means empty; `{"x":0,"y":0}` means the origin quadrant; omitted quadrants are unresolved; `columns`/`rows` are recomputed on save; and `LoadLayout` currently accepts a cell count that is any multiple of 16 while `Convert` requires exactly `16*segments`. These are current behavior, not bugs to clean up during this migration.

### 2.6 Current test and VCS situation

- No `_test.go` files exist in this repository, including the pure `autotile` package.
- The root is not a Git repository. The sibling module has its own metadata, but this module does not.
- The Ebiten generator cannot be baselined in a truly headless process without a display/Xvfb; the importer converter can.
- Existing sibling tests run Ebiten through a display and pass in the current environment.

---

## 3. Target package boundaries

### 3.1 Final layout

```text
EbitenDualGridEditor/
├── main.go                 # editor entry, update/draw/state
├── ui.go                   # ebitenui toolbar/dialogs
├── filepicker.go           # picker + clipboard
├── geometry.go             # geometry dialog
├── importer_ui.go          # importer drawing
├── importer.go             # importer UI session and actions
├── layout.go               # screen panel geometry
├── slots.go                # slot drawing
├── preset.go               # thin frontend preset helpers only, if still needed
├── export.go               # thin frontend export callbacks only
│
├── autotile/               # reusable engine: no Ebiten, ebitenui, clipboard, X11
│   ├── layout.go           # version 3 schema, JSON, validation, footprint
│   ├── geometry.go         # atlas/mask/preset geometry validation
│   ├── convert.go          # quadrant conversion
│   ├── generate.go         # 4xN mask generation
│   ├── shape.go            # canonical shape order/names
│   ├── preset.go           # generator preset model/JSON/source texture
│   ├── imageio.go          # decode/encode helpers
│   ├── export.go           # PNG/export orchestration, sidecars
│   ├── export_webp.go      # //go:build !nowebp
│   ├── export_nowebp.go    # //go:build nowebp
│   └── *_test.go
│
└── cmd/autotile/           # headless CLI: stdlib + autotile only
    ├── main.go
    ├── run.go
    ├── generate.go
    ├── convert.go
    └── run_test.go
```

No `go.work` change is required. No new module is required. The CLI and editor both use the same engine functions; only the editor converts to/from Ebiten at its boundary.

### 3.2 Dependency rules

`autotile` may import only the standard library plus the optional WebP encoder behind the `!nowebp` tag. It must not import:

- `github.com/hajimehoshi/ebiten/v2`
- `github.com/ebitenui/ebitenui`
- `golang.design/x/clipboard`
- `golang.design/x/x11`
- `github.com/davemane42/EbitenDualGrid` (its package imports Ebiten)

`cmd/autotile` may import `autotile` and the standard library. It must not import the root editor package or any Ebiten/UI package.

The root frontend may import everything above. `dualgrid` remains available for previews only.

A verification command will enforce this:

```sh
go list -deps ./autotile ./cmd/autotile | \
  grep -E 'ebiten|ebitenui|clipboard|x11' && exit 1 || true
```

The final plan is to add a documented check for this, not a fragile runtime test.

---

## 4. Proposed engine API

These are the intended public shapes; final names may be adjusted during implementation, but the boundaries and semantics should remain.

### 4.1 Layout and editing helpers

```go
// Existing schema and JSON behavior stay byte-compatible.
type Layout struct { ... }
type Cell [4]*Quadrant
type Quadrant struct { ... }

func LoadLayout(path string) (Layout, error)
func ParseLayout(data []byte) (Layout, error)
func EncodeLayout(layout Layout) ([]byte, error)
func SaveLayout(path string, layout Layout) error

func (l Layout) Validate() error
func (l Layout) Segments() int
func (l Layout) CellAt(slot, segment int) *Cell
func (l Layout) QuadrantAt(slot, quadrant int) *Quadrant
func (l *Layout) UpdateFootprint()
func (l *Layout) ResizeSegments(segments int)
func (l *Layout) ClearCell(slot int)
func (l *Layout) Clear()
func (c *Cell) Clear()
```

`ResizeSegments` must preserve the current mapping algorithm exactly:

```go
oldSegments := len(layout.Cells) / 16
cells := make([]Cell, 16*segments)
for slot := 0; slot < 16; slot++ {
    for segment := 0; segment < min(segments, oldSegments); segment++ {
        cells[slot*segments+segment] = layout.Cells[slot*oldSegments+segment]
    }
}
```

### 4.2 Geometry and validation

```go
func ValidateLayoutGeometry(tileSize, cellWidth, cellHeight int) error
func ValidatePresetGeometry(tileSize, cellWidth, cellHeight, originX, originY int) error
func ValidateAtlasDimensions(width, height, cellWidth, cellHeight int) error
func ValidateMaskDimensions(width, height, cellWidth, cellHeight int) error
func SegmentCount(tileSize, cellHeight int) int
```

These preserve the existing rules:

- logical tile size is positive and even;
- source cell width equals the logical tile size;
- source cell height is a positive multiple of the logical tile size;
- preset origin fits inside the logical tile and is not above the sprite bottom;
- atlas dimensions are positive multiples of the cell size;
- mask width is exactly `4*cellWidth`, mask height is at least `4*cellHeight`, and mask height is a multiple of `cellHeight`.

### 4.3 Generator

```go
type GenerateOptions struct {
    CellWidth  int
    CellHeight int
}

type GenerateResult struct {
    Image *image.NRGBA
    Rows  int
    // Optional: Premultiplied may carry the exact RGBA intermediate for
    // preview-only uploads. Exporters must use Image.
}

func Generate(atlas image.Image, sourceTile int, mask image.Image, opts GenerateOptions) (GenerateResult, error)
func ValidateAtlas(atlas image.Image, cellWidth, cellHeight int) error
func ValidateMask(mask image.Image, cellWidth, cellHeight int) error
```

`Generate` must implement the exact current order:

1. Crop the selected row-major atlas tile.
2. Build each output tile from source quadrants:
   - source bottom-right → destination top-left;
   - source bottom-left → destination top-right;
   - source top-right → destination bottom-left;
   - source top-left → destination bottom-right.
3. For the first 16 rows, keep the canonical source-cell order; for later rows, keep the existing `index%4`, `index/4` order.
4. Multiply only alpha by `maskAlpha/255`, through the premultiplied RGBA intermediate.
5. Return `image.NRGBA` whose pixels match the current exported PNG.

The engine will use `image.RGBA` internally and convert back to `image.NRGBA` with `image/draw` at the boundary so the exported pixels match Ebiten's `ReadPixels`/PNG path.

### 4.4 Shape table

```go
type Shape uint8

const (
    ShapeNone Shape = iota
    ... // same 16 values and names as dualgrid.Shape
)

func (s Shape) String() string
func (s Shape) SourceCell() (col, row int)
func ShapeFromSourceCell(col, row int) (Shape, bool)
```

This is a deliberately small local table because `../EbitenDualGrid` cannot be imported without Ebiten. It must match `../EbitenDualGrid/variant.go` exactly. A test will assert the 16 canonical source cells and names; the editor can optionally cross-check against `dualgrid.ShapeFromSourceCell` at build time. This is the only acceptable duplication: the canonical contract is small, stable, and tested. No generation or conversion algorithm is duplicated.

### 4.5 Generator presets

```go
type MaterialPreset struct { ... } // same JSON fields as today
type PresetFile struct { ... }     // version 4, accepts version 3

func NewPresetFile(name string, tileSize int) *PresetFile
func LoadPresetFile(path string) (*PresetFile, error)
func SavePresetFile(path string, pf *PresetFile) error
func (p MaterialPreset) Validate(tileSize int) error
func (p MaterialPreset) BuildSourceTexture(atlas image.Image, atlasCols int) (*image.NRGBA, error)
```

`BuildMaterial` stays in the frontend because it constructs an Ebiten/dualgrid material used only by previews. The preset data model, JSON, and source-texture composition move to the engine.

### 4.6 Conversion helpers

`Convert` and `Options` keep their current API:

```go
func Convert(source image.Image, layout Layout, options Options) (Result, error)
func ParsePlaceholder(value string) (color.NRGBA, error)
```

No change to `Result.Image` dimensions, `Unresolved` ordering, or error semantics.

### 4.7 Export and sidecars

```go
type ImageFormat string
const (
    FormatPNG  ImageFormat = "png"
    FormatWebP ImageFormat = "webp"
)

type SidecarVariant struct {
    Shape string `json:"shape"`
    Col   int    `json:"col"`
    Row   int    `json:"row"`
}
type ExportSidecar struct { ... } // version 1, same fields as today

func FormatForPath(path string) (ImageFormat, error)
func LoadImage(path string) (image.Image, error)
func LoadPNG(path string) (image.Image, error)
func EncodeImage(w io.Writer, format ImageFormat, img image.Image) error
func WriteImage(path string, format ImageFormat, img image.Image) error
func BuildSidecar(imagePath string, preset PresetFile, output image.Image) ExportSidecar
func WriteSidecar(path string, sidecar ExportSidecar) error
func WebPAvailable() bool
```

Sidecar semantics stay exact:

- version 1;
- `image` is only the exported file's base name;
- `tileSize`, `cellWidth`, `cellHeight`, `originX`, `originY` come from the preset;
- variants are rows `4..rows-1`, columns `0..3`, with `ShapeFromSourceCell(col, row%4)`;
- generator export writes the sidecar by default; importer export still writes PNG only with no sidecar.

### 4.8 Error contract

The engine returns wrapped errors with context. It must not call `log.Fatal`, `os.Exit`, or write editor status text. Suggested sentinel categories:

```go
var (
    ErrUnsupportedLayoutVersion
    ErrInvalidGeometry
    ErrInvalidMask
    ErrInvalidAtlas
    ErrUnsupportedImageFormat
    ErrWebPUnavailable
)
```

The CLI maps usage errors to exit code 2 and operational errors to exit code 1. The editor maps returned errors to its existing status prefixes (`atlas load error:`, `mask load error:`, `conversion error:`, `export error:`, etc.).

---

## 5. CLI contract

### 5.1 Command shape

Use the standard library `flag` package with one `FlagSet` per command. This repository has only two commands and no configuration layering; adding Cobra/Viper would be more architecture than the task needs. `cmd/autotile/main.go` stays minimal:

```go
func main() {
    os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
```

`run` returns an exit code, so the CLI is testable without `os.Exit`.

### 5.2 `autotile generate`

```sh
autotile generate \
  --atlas atlas.png \
  --tile 0 \
  --mask mask.png \
  --output material.png
```

| Flag | Required | Default | Meaning |
| --- | --- | --- | --- |
| `--atlas` | yes | — | Source atlas image |
| `--tile` | no | `0` | Row-major atlas tile index |
| `--mask` | yes | — | 4×N mask image |
| `--output` | yes | — | Output image path |
| `--format` | no | inferred from output extension | `png` or `webp` |
| `--cell-width` | no | `16` | Source cell width |
| `--cell-height` | no | `16` | Source cell height |
| `--tile-size` | no | `16` | Logical tile size for sidecar geometry |
| `--origin-x` | no | `cell-width/2` | Sprite origin X for sidecar geometry |
| `--origin-y` | no | `cell-height` | Sprite origin Y for sidecar geometry |
| `--no-sidecar` | no | false | Do not write `<output>.autotile.json` |
| `--sidecar-path` | no | `<output>.autotile.json` | Override sidecar path |
| `--quiet` | no | false | Suppress success summary |

The output dimensions are `4*cellWidth × (maskHeight/cellHeight)*cellHeight`. The sidecar is written by default, matching the editor's generator export.

### 5.3 `autotile convert`

```sh
autotile convert \
  --source source.png \
  --layout layout.json \
  --output dual.png
```

| Flag | Required | Default | Meaning |
| --- | --- | --- | --- |
| `--source` | yes | — | Source PNG |
| `--layout` | yes | — | Version 3 layout JSON |
| `--output` | yes | — | Output image path |
| `--format` | no | `png` | `png` or `webp` |
| `--region` | no | `0,0` | Source region origin in logical tile coordinates |
| `--placeholder` | no | `FF00FFFF` | Placeholder RRGGBB or RRGGBBAA |
| `--quiet` | no | false | Suppress success summary |

The output dimensions are `4*cellWidth × 4*cellHeight`. No sidecar is written, matching the current importer's "Export PNG" behavior. The source is decoded as PNG to preserve the current importer's format contract; the atlas/mask loader may use the broader image decoders supported by Ebiten today.

### 5.4 I/O and exit behavior

- Success summaries go to **stdout**.
- Errors go to **stderr** as `autotile <command>: <error>`.
- Exit `0` on success, `1` on operational/runtime error, `2` on usage/flag error.
- No window, display server, clipboard, file picker, or Ebiten package is opened.
- The CLI never writes into `assets/` unless the user explicitly points `--output` there.
- All failures leave a useful error and do not terminate via `log.Fatal`.

---

## 6. Behavior contracts that must not change

### 6.1 Layout JSON

- Version must be exactly `3` for importer layouts.
- `Cell` remains `[4]*Quadrant` in TL, TR, BL, BR order.
- `{}` means intentionally empty.
- `{"x":0,"y":0}` means the source origin quadrant; zero coordinates are explicit, not empty.
- An omitted quadrant is unresolved and causes its whole output cell to use the placeholder.
- `flipped` defaults to `false`; `rotation` defaults to `0` and is one of `0, 90, 180, 270`.
- Empty quadrants cannot also specify coordinates or transforms.
- `columns`/`rows` remain source-region footprints and are recomputed on save from mapped coordinates and cell height.
- Loading a layout does not silently rewrite it. Saving is still Save-As to a confirmed path.
- Built-in layouts and user-created layouts must load with identical output pixels. Do not tighten validation or change JSON field semantics.

### 6.2 Conversion

- Region origin is in logical tile coordinates.
- Source quadrant positions use the half-tile grid: `(x/2, y/2)`, with half-tile offsets for odd coordinates.
- Rotation is applied before horizontal flip.
- 90°/270° rotation requires a square quadrant.
- Output is `4*cellWidth × 4*cellHeight`, transparent for empty quadrants.
- If any segment of a slot has an unresolved quadrant, the entire slot is filled with the placeholder, even if other quadrants were copied first. Preserve this exact overwrite behavior.
- `Unresolved` contains slot indices in ascending order.
- `cellWidth == tileSize`, `cellHeight` is a positive multiple of `tileSize`, and the layout has exactly `16*segments` cells at conversion time.
- `UpdateFootprint` leaves `columns`/`rows` unchanged if no non-empty mapping exists; save recalculates them.

### 6.3 Generator

- Atlas tile selection is row-major.
- Quadrant placement order is exact: bottom-right to top-left, bottom-left to top-right, top-right to bottom-left, top-left to bottom-right.
- Mask width is `4*cellWidth`; mask height is at least `4*cellHeight` and a multiple of `cellHeight`.
- The first four rows are canonical; extra rows are variants preserved in existing order.
- Output positions match the mask cell positions; output dimensions are exactly `4*cellWidth × maskRows*cellHeight`.
- Alpha multiplication uses the premultiplied path described in §2.5. Do not use straight-alpha multiplication.
- Pixels must match the current exported PNG/WebP when decoded, including RGB, not just alpha.
- Tall artwork (cell height greater than logical tile size) remains supported; 16 cells per vertical segment and the existing preview overhang stay intact.
- The generator export fallback (`currentTexture` building a 4×4 source texture from preset assignments when no generated sheet exists) remains available.

### 6.4 Sidecars

- Generator exports always write a version 1 sidecar unless the new CLI explicitly opts out.
- `image` is only the output file's base name.
- Variants cover rows after the first four, columns `0..3`, with the same shape names and order as today.
- Importer exports remain canonical PNG only, with no sidecar.
- Do not silently drop variants, tall cells, source-region controls, or save/load behavior.

### 6.5 Editor behavior

- Automatic preview updates after atlas tile, mask, geometry, region, mapping, rotate, flip, clear, and settings changes.
- Generator load validates atlas divisibility, resets zoom/pan/tile selection, and stores the atlas path.
- Geometry Settings keeps the current default-origin remap behavior: if the old origin equals the old cell's bottom-center, the new default follows the new cell dimensions.
- Geometry applies only after validation, resets atlas view/tile selection, recalculates atlas columns/rows, regenerates, and updates status.
- Importer Load Source reloads the layout from disk first, discarding unsaved mapping edits, resets region/selection/result/preview, names the layout after the JSON filename, and converts automatically.
- Importer Load Layout resets region/result/preview but keeps the loaded source, and names the layout after the filename.
- Save Layout opens the destination picker, updates the in-memory footprint before saving, saves only to the confirmed path, and keeps that path current.
- Direct editing keeps the flat index `slot*segments + quadrant/4` and local quadrant `quadrant%4`.
- Reassigning a source quadrant preserves the existing mapping's `flipped` and `rotation`.
- Right-click source selects region; right-click output clears a quadrant; `R`, `H`, `Delete`, `X`, `Shift+X`, and all buttons keep their current meanings.
- Source outline covers only mapped quadrants and shrinks when mappings are cleared.
- Importer Settings keeps its validation rules: name non-empty, logical tile size positive/even, cell width equals logical tile size, cell height a multiple, placeholder hex parsing, segment-preserving resize, selected-quadrant clamp, region reset, and automatic conversion.
- File-picker scroll, Home/End, double-click, path editing, and Ctrl+C/Ctrl+V remain untouched.
- Clipboard and file picker errors continue to appear in editor status, not engine errors.

### 6.6 Presets

- Preset version remains 4; version 3 files continue to load.
- Unknown versions still error.
- Preset JSON fields and default origins remain unchanged.
- `presetPathForName` behavior remains frontend-owned; no assets are overwritten by tests.

---

## 7. Staged migration

### Stage 0 — Baseline and safety net

**Purpose:** pin current outputs before touching production code. No behavior change.

1. Create a baseline snapshot:
   - `/tmp/opencode/baseline-<timestamp>/EbitenDualGridEditor`
   - `/tmp/opencode/baseline-<timestamp>/EbitenDualGrid`
   - Include `go.work`, `go.work.sum`, and assets.
2. Record the environment (`go version`, Ebiten version, module state) in the baseline directory.
3. Build a temporary Ebiten-based baseline harness outside the repo (or a temporary `_test.go` in the snapshot) that:
   - loads real atlases/masks;
   - calls the current `generateTexture` for the generator matrix;
   - writes decoded pixels, not just PNG bytes, plus PNG/WebP outputs;
   - records the exact sidecar JSON.
4. Build a temporary pure harness for conversion:
   - loops every `assets/layouts/*.json`;
   - converts both real fixtures and deterministic synthetic sources;
   - writes raw `image.NRGBA` pixels or hashes.
5. Capture a semi-transparent generator probe with varied alpha to pin the premultiplied behavior.
6. Store a manifest of SHA-256 hashes of decoded pixel buffers plus dimensions. These become expected constants in permanent engine tests later.
7. Remove the temporary harness from the workspace. Verification outputs stay under `/tmp/opencode`.
8. Confirm `git` is still absent or, with explicit approval, initialize a local repository and commit the untouched baseline.

**Acceptance:** baseline manifest exists, the workspace is unchanged except for this plan, and current build/test/vet are still green.

### Stage 1 — Pure layout, geometry, and conversion engine

**Purpose:** make the already-pure core complete and tested, without touching the editor's UI.

1. Extend `autotile/layout.go`:
   - add `ParseLayout`, `EncodeLayout` (keep `LoadLayout`/`SaveLayout` wrappers);
   - add `Segments`, `CellAt`, `QuadrantAt`, `ResizeSegments`, `ClearCell`, `Clear`, `Cell.Clear`;
   - preserve `Quadrant.UnmarshalJSON`/`MarshalJSON` and validation behavior exactly.
2. Add `autotile/geometry.go` with the validation helpers from `geometry.go` and mask/atlas dimension checks.
3. Move `parsePlaceholder` into the engine.
4. Add `autotile/layout_test.go` and `autotile/convert_test.go`:
   - load/parse/encode round-trip for every built-in layout;
   - empty vs explicit-zero quadrants;
   - omitted quadrant/unresolved behavior;
   - footprint recalculation;
   - resize segment preservation and truncation;
   - all conversion baseline hashes;
   - transforms, region offsets, placeholder colors, tall cells, errors, output dimensions.
5. Replace the editor's local validation/placeholder calls with thin wrappers, or keep local wrappers that delegate. This lets the editor compile with minimal change.
6. Do not move generation or export yet.

**Acceptance:** all conversion baseline hashes match Stage 0; editor still builds; engine has no Ebiten imports.

### Stage 2 — Generator, presets, export, and sidecars

**Purpose:** move the remaining pure math and I/O into the engine while the editor still uses its old code.

1. Add `autotile/shape.go` with the canonical 16-shape table and names. Add tests for all source cells and names.
2. Add `autotile/generate.go`:
   - `ValidateAtlas`, `ValidateMask`, `Generate`;
   - premultiplied RGBA intermediate and `image.NRGBA` output;
   - exact quadrant ordering, canonical rows, variant rows, tall-cell and odd-size handling.
3. Add `autotile/preset.go`:
   - move `MaterialPreset`, `PresetFile`, `newPreset`, load/save, validation, and `BuildSourceTexture` over `image.Image`;
   - keep `BuildMaterial` as a frontend-only helper.
4. Add `autotile/imageio.go` and `autotile/export.go`:
   - load/decode helpers;
   - PNG encoding;
   - sidecar types, variant computation, sidecar writing;
   - create parent directories only where the current editor does.
5. Add WebP isolation:
   - `export_webp.go` with `//go:build !nowebp` imports the lossless encoder;
   - `export_nowebp.go` returns `ErrWebPUnavailable`;
   - `WebPAvailable()` lets the editor hide or reject WebP when built without it.
6. Add `autotile/generate_test.go`, `preset_test.go`, `export_test.go`, `shape_test.go`:
   - generator matrix baseline hashes;
   - semi-transparent alpha probe;
   - variant sidecar exact values;
   - PNG/WebP decoded-pixel round trips;
   - preset version 3/4 and geometry errors;
   - no writes outside `t.TempDir`.
7. Do not wire the editor yet. Keep the old functions in place so this stage can be verified in isolation.

**Acceptance:** engine tests pass, generator hashes match Stage 0, sidecar JSON matches, editor still builds unchanged, `-tags nowebp` builds and tests the engine.

### Stage 3 — Headless CLI

**Purpose:** prove the engine is usable without the editor and without a display.

1. Add `cmd/autotile/main.go`, `run.go`, `generate.go`, `convert.go`.
2. Implement both commands with stdlib `flag`, the flags in §5, stdout/stderr discipline, and exit codes.
3. Add CLI tests:
   - `run` with arguments and captured stdout/stderr;
   - generate basic, variants, tall, WebP, sidecar opt-out, missing file, invalid tile, invalid mask;
   - convert A2, Godot, GameMaker, direct 16-tile, tall, region offset, placeholder;
   - usage errors return 2; operational errors return 1;
   - all outputs in `t.TempDir()`.
4. Run both workflows in a headless environment:
   ```sh
   env -u DISPLAY -u WAYLAND_DISPLAY /tmp/opencode/autotile ...
   ```
5. Verify CLI outputs pixel-for-pixel against Stage 0 baselines.
6. Verify dependency isolation:
   ```sh
   go list -deps ./autotile ./cmd/autotile | grep -E 'ebiten|ebitenui|clipboard|x11'
   ```
   It must produce no matches.
7. Verify PNG-only build:
   ```sh
   go build -tags nowebp -o /tmp/opencode/autotile-png ./cmd/autotile
   ```
   WebP requests must return a clear `ErrWebPUnavailable` and exit 1.

**Acceptance:** CLI works with no display, matches all baselines, and has no Ebiten dependency.

### Stage 4 — Editor adapters and duplicate removal

**Purpose:** make the editor call the engine, changing only the UI boundary and preserving behavior.

#### 4a. Generator adapter

1. Load atlas/mask once as standard images, then create Ebiten views:
   - add `atlasSource image.Image`, `maskSource image.Image`;
   - decode with `autotile.LoadImage` (or the appropriate PNG-only helper);
   - keep `e.atlas`/`e.mask` as `*ebiten.Image` for drawing.
2. `loadAtlas` calls `autotile.ValidateAtlas`, then creates the Ebiten view and resets state exactly as today.
3. `openMask` creates both standard and Ebiten views; `generateCurrent` calls `autotile.Generate`.
4. Keep `generatedPixels image.Image` (or `*image.NRGBA`) for export and `e.generated *ebiten.Image` for drawing. Set both after generation.
5. Split `currentTexture` into:
   - `currentTexturePixels()` returning standard image data;
   - `currentTexture()` returning the Ebiten view used by preview.
6. `exportTo` uses `autotile.WriteImage`, `autotile.BuildSidecar`, and `autotile.WriteSidecar`; the existing file picker callbacks and default paths stay.
7. Remove `generateTexture`, `drawQuadrant`, and `applyMask` from the frontend.

**Acceptance:** generator UI still auto-updates; editor exports match CLI/baseline; preview renders correctly; build/test/vet green.

#### 4b. Importer adapter

1. `openImportSource` uses the engine loader for the PNG source, then creates the Ebiten view. Keep the current order: reload layout from disk before resetting session state.
2. `convertImport` continues to call `autotile.Convert`; the result is immutable engine data.
3. Replace editor-local layout math with engine helpers:
   - `importSegmentCount` → `Layout.Segments`;
   - `currentImportCell`/`importMappingAt` → `Layout.CellAt`/`QuadrantAt`;
   - `resizeImportLayout` → `Layout.ResizeSegments`;
   - `clearImportCellData` → `Cell.Clear`;
   - clear-all → `Layout.Clear`.
4. Move `parsePlaceholder` calls to the engine helper.
5. Keep `importSession` selection, zoom/pan, preview, and status in the frontend.
6. Keep `saveImportLayoutTo`'s in-memory `UpdateFootprint` call before `SaveLayout` so the current layout path behavior is unchanged.
7. Remove duplicate helpers only after call sites are converted.

**Acceptance:** source reload, layout load/save-as, direct quadrant editing, rotate/flip/clear, tall cells, region selection, and automatic conversion behave as before.

#### 4c. Cleanup

Remove now-dead frontend code:

- `generateTexture`, `drawQuadrant`, `applyMask`;
- `writeExportImage`, `writeExportSidecar`, sidecar types, `exportVariants`;
- `validateGeometry`, `parsePlaceholder`, duplicate resize/clear helpers;
- unused preset Ebiten methods where no caller remains;
- any duplicate shape lookup that the engine now owns.

Do not remove or change `filepicker.go`, toolbar behavior, clipboard handling, or dialogs. Do not rewrite the UI.

**Acceptance:** no duplicated conversion/generation logic remains; engine imports stay clean; editor build/tests green.

### Stage 5 — Documentation and final verification

1. Update `README.md`:
   - engine API overview and package boundaries;
   - CLI build/install examples and full flag tables;
   - headless and `nowebp` build notes;
   - behavior contracts and current limitations.
2. Update `TODO.md`:
   - mark the migration stages complete;
   - list remaining limitations (native Godot/Tiled/Unity metadata importers unchanged, no pure Ebiten preview rewrite, etc.).
3. Optionally update `AGENTS.md` verification commands to mention the CLI and dependency check. Do not change the required-skill instruction.
4. Run the full matrix in §8.
5. Remove all temporary harnesses, binaries, generated screenshots, exports, and presets. Leave only intentional fixtures/tests.

---

## 8. Verification matrix

### 8.1 Conversion: built-in layouts

| Layout | Fixture(s) | What it covers |
| --- | --- | --- |
| `rpg-maker-a2.json` | `assets/testdata/grass_a2.png`, `grass_a2_manual.png`, `a2_test.png` | A2 reference, quadrants, empty cells, origin mappings |
| `dual-grid-4x4.json` | `grass_dual_4x4.png` (identical to `grass_flat.png`) | Direct 16-tile canonical sheet |
| `wang-16-row-major.json` | `grass_wang_16.png` | Direct 16-tile row-major sheet |
| `godot-blob-12x4.json` | `grass_godot_47.png` | Godot 3×3-minimal fixture |
| `gamemaker-blob-8x6.json` | `grass_gamemaker_47.png` | GameMaker 47 fixture, reserved empty cell |
| `dual-grid-4x8.json` | `assets/textures/grass_tall.png` | 16×32 tall cells, 16 cells per segment, 4×8 output |
| `crypt-walls.json` | `CryptWalls.png` | Tall crypt walls, mapped-only region |
| `3x3-3TileWall.json` | `CaveTiles.png` | 16×48 tall walls, larger region |

Also run every layout against a deterministic synthetic source whose pixels encode their source coordinates. This catches quadrant swaps and transform errors that artwork fixtures can hide.

### 8.2 Conversion edge cases

- `{}` empty quadrants and explicit `{"x":0,"y":0}` origin quadrants.
- Omitted quadrant and placeholder fill of the whole cell.
- All four rotations and horizontal flip, in combination.
- Region origin `(0,0)` and a nonzero region on a padded synthetic source.
- Placeholder `FF00FFFF` and a custom alpha placeholder.
- Tall cell segments, segment-preserving resize/truncation, and 16-cell-per-segment count.
- Output dimensions: `4*cellWidth × 4*cellHeight`.
- Error cases: bad version, negative coordinates, invalid rotation, empty quadrant with transform, insufficient cells, out-of-bounds mapping.

### 8.3 Generator cases

| Case | Atlas | Mask | Geometry |
| --- | --- | --- | --- |
| Basic canonical | `CaveTiles.png` or synthetic | `assets/masks/basicMask.png` (64×64) | 16×16 |
| Variant rows + sidecar | `CaveTiles.png` or synthetic | `assets/masks/grassMaskWithVarient.png` (64×96) | 16×16 |
| Rock mask | `CryptWalls.png` | `assets/masks/rockMask.png` (64×64) | 16×16 |
| Tall generator | synthetic atlas | synthetic 64×128 mask | 16×32 |
| Alpha/premultiplication | synthetic semi-transparent atlas | synthetic varying-alpha mask | 16×16 |
| Odd cell size | synthetic | synthetic mask | e.g. 15×17 |
| Tile selection | `CaveTiles.png` | basic mask | first, middle, last tile |
| Output formats | any above | any above | PNG and lossless WebP decoded-pixel equality |

For each case verify:

- output dimensions;
- decoded RGB and alpha against Stage 0;
- exact sidecar JSON, including variants;
- no sidecar when `--no-sidecar`;
- tall-cell overhang and `4×N` preservation.

### 8.4 CLI checks

- `autotile generate` and `autotile convert` success paths.
- Missing/unknown flags return exit 2 with stderr.
- Missing files, bad layouts, bad masks, and out-of-bounds tiles return exit 1 with stderr.
- stdout contains only the success summary; stderr contains only failures.
- No display:
  ```sh
  env -u DISPLAY -u WAYLAND_DISPLAY /tmp/opencode/autotile generate ...
  env -u DISPLAY -u WAYLAND_DISPLAY /tmp/opencode/autotile convert ...
  ```
- No Ebiten/UI/X11/clipboard dependencies:
  ```sh
  go list -deps ./autotile ./cmd/autotile | \
    grep -E 'ebiten|ebitenui|clipboard|x11'
  ```
  Must be empty.
- PNG-only:
  ```sh
  go build -tags nowebp -o /tmp/opencode/autotile-png ./cmd/autotile
  go test -tags nowebp ./autotile ./cmd/autotile
  ```
- `go.work` still resolves:
  ```sh
  go list ./...
  go build ./...
  ```
  Keep `../EbitenDualGrid` available. Do not run `go work sync` as part of verification; it can rewrite module versions.

### 8.5 Editor checks

Exercise the real Ebiten editor with a real atlas and mask after Stage 4:

- Generator: load atlas, load basic mask, select different tiles, change geometry to 16×32 with a tall mask, confirm automatic preview and export; compare the editor's exported PNG to the CLI's output for the same inputs.
- Generator: load variant mask, confirm 4×6 sheet and variant sidecar.
- Importer: load each fixture/layout pair, confirm output dimensions and preview; select cells/quadrants, assign, rotate, flip, clear, clear cell, clear tilemap, change region, confirm blue outline and automatic conversion.
- Importer: Save Layout to a temporary path, reload it, and confirm identical mappings/footprint.
- Importer: Load Source after edits, confirm the layout is reloaded from disk and unsaved edits are discarded, matching current README behavior.
- Importer Settings: tall 16×32, resize/segment preservation, name change, placeholder change, selected-quadrant clamp.
- File picker and clipboard: scroll, Home/End, double-click, Ctrl+C/Ctrl+V still work.
- Tall preview: no clipping above tall walls.

Screenshots or temporary layouts for this manual pass go under `/tmp/opencode`, not `assets/`.

### 8.6 Standard commands

Run after every stage:

```sh
gofmt -w <changed Go files>
go test ./...
go vet ./...
go build ./...
```

If the sibling module is touched (it should not be), also:

```sh
(cd ../EbitenDualGrid && go test ./...)
```

Do not leave generated presets, screenshots, exported textures, binaries, or temporary layouts in the repository.

---

## 9. Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Generator pixels differ because Ebiten uses premultiplied alpha | Use the verified premultiplied RGBA intermediate; pin semi-transparent baseline; compare decoded RGB and alpha |
| No tests and no Git history | Stage 0 snapshot; add characterization/engine tests before moving code; use type aliases and small stages |
| Layout JSON changes accidentally | Keep parser/marshaler semantics verbatim; round-trip every built-in layout; never rewrite assets |
| Editor behavior drifts while moving UI state | Move only pure helpers; leave `editor`/`importSession` state and picker callbacks in place; manual UI matrix |
| Tall cells or variants silently dropped | Explicit generator/conversion tests for `cellHeight > tileSize`, extra mask rows, sidecar variants, and 4×8 output |
| WebP bloats PNG-only builds | Isolate in `//go:build !nowebp`; provide `nowebp` stubs and test tag builds |
| CLI accidentally imports Ebiten | Dependency check; `cmd/autotile` imports only engine/stdlib; headless test with display unset |
| `go.work` or sibling checkout breaks | Do not change `go.work`; keep sibling package for preview; verify workspace build |
| Preview pixels differ in low-alpha cases if uploaded from NRGBA | Exported pixels are the contract; verify editor preview visually; optionally carry a premultiplied buffer for preview upload if needed |
| Baseline capture requires a display | Current environment has a display; if unavailable, use Xvfb or explicitly report generator baseline as unverified. Do not claim pixel parity without it |
| Dead preset save/load paths are accidentally removed | Keep them through the migration; they are not wired to the toolbar but are existing behavior and can be preserved or documented as dead code |

---

## 10. Explicit non-goals

- Do not change the version 3 layout schema or version 4 preset schema.
- Do not change the built-in layouts or overwrite `assets/layouts`, `assets/data`, or `assets/testdata`.
- Do not rewrite the Ebiten UI, replace ebitenui, or move the editor to a new module.
- Do not add native Godot/Tiled/Unity metadata parsers in this migration.
- Do not change the sibling `EbitenDualGrid` module unless a separate, approved task requires it.
- Do not make the CLI open a window, use a clipboard, or depend on a display server.
- Do not drop variants, tall walls, source-region controls, save-as, or source reload behavior.

---

## 11. Approval checklist

Before Stage 1 starts, confirm these defaults:

- [ ] Keep the Ebiten editor in the root `package main`; do not create `cmd/editor`.
- [ ] Extend the existing `autotile` package; do not create a second module.
- [ ] Use stdlib `flag` for the two-command CLI; no Cobra/Viper.
- [ ] Use `//go:build !nowebp` / `nowebp` for optional WebP.
- [ ] Generator CLI writes a sidecar by default; converter CLI writes no sidecar.
- [ ] Keep the CLI's success summary on stdout and errors on stderr; no binary image on stdout.
- [ ] Use a `/tmp/opencode` snapshot for rollback, or initialize Git first.
- [ ] Approve all stages, or approve Stage 0 only.

After approval, implementation starts with Stage 0 and stops at each stage boundary for verification before proceeding. The final report will state exactly what moved, what is shared, what was verified, and what could not be verified (including any user-created layout or display-dependent case).
