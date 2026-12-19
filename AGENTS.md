# Agent Guide — DualGrid Autotile Editor

This file is the implementation guide for AI agents. `README.md` is the
human-facing overview; this document records architecture, invariants, data
formats, protocols, and verification expectations.

## Required Go skill

Always invoke `golang-how-to` at the start of every Go coding, review, debugging,
refactoring, documentation, or setup task. Follow its routing guidance and load
the relevant secondary skills together.

## Hard constraints

- The browser app is static HTML/CSS/ES modules deployed to GitHub Pages.
- Do not add Node, Vite, TypeScript, a bundler, or a JavaScript package manager
  to the normal app build.
- Do not add server endpoints for editor functionality. `web/serve` is only a
  local static file server.
- All app URLs must remain relative so hosting under a project subpath works.
- Use **source** terminology in UI and docs. Do not reintroduce “atlas”.
- PNG is the only image output format. Do not add WebP compatibility code.
- Preserve layout v1, sidecar v1, and preset v4 formats. Any schema, engine API,
  worker protocol, or CLI behavior change needs matching tests and docs.
- Do not leave generated WASM binaries, screenshots, exported textures, or
  temporary layouts in the repository.
- `web/assets/`, `web/wasm/autotile.wasm`, and `web/wasm/wasm_exec.js` are
  generated and ignored. `assets/data/` is local-only and ignored.

## Workspace

This repository is a standalone Go module targeting Go 1.27. It does not import
the sibling `../EbitenDualGrid` runtime library and does not require that
checkout to build. There is no workspace file.

```sh
sh web/scripts/build-web.sh
go run ./web/serve
```

Open `http://localhost:8080/`. Use `-addr` or `-dir` to override the server.

## Repository map

```text
autotile/                 canonical engine shared by browser and CLI
cmd/autotile/             headless CLI
cmd/autotile-wasm/        syscall/js adapter, token cache, worker ops
web/
  index.html              editor shell, dialogs, GoatCounter
  icon.svg                dual-grid logo and favicon
  icon.png                raster app icon
  css/style.css           semantic editor styles
  js/app.js               boot, mode switching, status, keyboard
  js/generator.js         generator controller and rendering
  js/importer.js          importer controller, layout edits, conversion
  js/engine/client.js     worker RPC client
  js/layout/model.js      layout v1 parse/serialize/edit model
  js/canvas/imageView.js  source/output canvas zoom, pan, grids
  js/canvas/preview.js    responsive dual-grid preview and variant grouping
  js/assets/catalog.js    catalog fetch and bundled-file loading
  js/ui/                  DOM, files, asset dialog, shape picker
  wasm/worker.js          classic worker host
  scripts/                WASM, assets, combined web build
  test.html               local browser smoke-test page
  tests/smoke.js          browser smoke assertions
.github/workflows/pages.yml
```

## Runtime architecture

```mermaid
flowchart LR
    UI["Browser UI<br/>HTML/CSS/ES modules"] --> MODES["Generator / Importer"]
    MODES -->|"tokens, layout edits"| RPC["Worker RPC"]
    RPC --> WASM["Go/WASM adapter<br/>cmd/autotile-wasm"]
    WASM --> ENGINE["autotile engine"]
    WASM -->|"PNG bytes, JSON"| MODES
    MODES --> CANVAS["Canvas 2D"]
    CLI["cmd/autotile"] --> ENGINE
```

The engine is the source of truth for image composition, layout validation,
layout encoding, and sidecar construction. JavaScript owns DOM state and the
editable layout model. The worker is not a generic service layer; it is the
WASM boundary.

### Browser main thread

- `app.js` creates the engine client, status facade, generator, and importer. It
  owns mode switching, global keyboard shortcuts, catalog preload, and dialog
  close delegation.
- `generator.js` owns generator state: source/mask images and worker tokens,
  geometry, generated PNG/bitmap, selected tile, variant assignments, variant
  row names, preview toggles, export state, and the generate sequence guard.
- `importer.js` owns importer state: source/token, layout model, layout token,
  cached layout text, dirty/full-layout fallback flag, layout byte snapshot,
  conversion result/bitmap, region, selected slot/quadrant, mask mode/opacity,
  preview toggles, and the convert sequence guard.
- `layout/model.js` owns the editable layout v1 representation, shape metadata,
  variant flattening, quadrant transforms, segment resizing, footprint/outline,
  and PNG filename helpers.
- `canvas/imageView.js` owns source/output canvas fit, zoom, pan, shared canvas
  backing-store sizing, image-aligned grid/overlay drawing, origin markers, and
  common wheel, middle-drag, and touch gestures. Preview listeners attach to the
  full `.canvas-shell` while the canvas element receives the transform.
- `canvas/preview.js` owns the four preview patterns, variant grouping, and
  responsive preview drawing. Tiles are composed at native resolution and
  upscaled by an integer factor. A separate overlay canvas draws 1 px grid
  lines and follows the image's pan/zoom without being CSS-transformed. The
  canvas bitmap covers its shell; the pattern is fitted inside it.
- `ui/files.js` owns image decoding via ImageBitmap, downloads, save picker
  fallback, basename handling, and PNG filename normalization.
- `ui/shapePicker.js` owns the shared 16-shape dialog. The grid is built once.
- `ui/assetDialog.js` owns bundled asset selection and download buttons.
- `ui/dom.js` owns `byId`, file-input binding, filename-dialog opening, and form
  value helpers.

There is one intended path:

```text
DOM event -> mode controller -> worker/engine call -> render
```

Do not add an event bus, component framework, manager layer, or a second source
of layout state.

### Worker and WASM adapter

Files:

- `web/wasm/worker.js` loads `wasm_exec.js` and `autotile.wasm`, waits for
  `autotileReady`, dispatches operations, and transfers image buffers.
- `web/js/engine/client.js` maintains the ready promise and pending request map.
- `cmd/autotile-wasm/main.go` implements the operations and an in-memory token
  cache.

Current operations:

| Operation | Request | Result |
| --- | --- | --- |
| `loadImage` | `{data: Uint8Array, png?: boolean}` | `{ok, token, width, height}` |
| `loadLayout` | `{layout: string, name?: string}` | `{ok, token, segments, cells}` |
| `release` | `{tokens: string[]}` | `{ok}` |
| `generate` | `{sourceToken, maskToken, tile, cellWidth, cellHeight, tileOverrides}` | `{ok, width, height, rows, image}` |
| `convert` | `{sourceToken, layoutToken, layout?, layoutEdit?, regionX, regionY, placeholder}` | `{ok, width, height, image, unresolved, layoutToken}` |
| `encodeLayout` | layout JSON string | `{ok, layout}` |
| `buildSidecar` | `{imageName, tileSize, cellWidth, cellHeight, originX, originY, variants}` | `{ok, sidecarJSON}` |

Worker messages use `{id, op, payload}`. Results return as `{id, result}`.
Successful image results are transferred as `Uint8Array` buffers.

Token rules:

- `loadImage` decodes once with `DecodeImage`, or with `DecodePNG` when
  `png: true`; the decoded image is cached by token.
- `loadLayout` parses/validates and caches a layout by token. An optional `name`
  overrides the validated layout name.
- `generate` and `convert` resolve tokens instead of receiving image bytes or
  full layout JSON.
- `convert` accepts either a cached `layoutToken` or a full `layout` string. It
  returns the layout token used.
- Common importer edits use `layoutEdit` objects. The adapter clones the cached
  layout before applying an edit, then stores the edited layout only after the
  conversion and PNG encode succeed.
- Tokens are stable while an image/layout is active. `release` drops them when a
  source, mask, or layout is replaced. The cache dies with the worker.

Supported `layoutEdit` types:

| Type | Fields |
| --- | --- |
| `setQuadrant` | `slot`, `quadrant`, `mapping` (`null`, `{empty:true}`, or `{x,y,flipped,rotation}`) |
| `clearCell` | `slot` |
| `clearAll` | — |
| `addVariantRow` | — |
| `removeVariantRow` | `row` |
| `setVariantShape` | `row`, `col`, `shape` |
| `resize` | `name`, `tileSize`, `cellWidth`, `cellHeight` |

`slot` is `0..15` for canonical output slots and `16 + row*4 + col` for variant
rows. `quadrant` is the flattened four-quadrant index across all segments
(`segment*4 + TL/TR/BL/BR`).

Important worker invariants:

- The adapter must not mutate a cached layout on a failed edit. Clone first.
- Cache the edited layout only after conversion and encoding succeed.
- `layoutToken` remains stable across edit operations; do not create a new token
  for every edit.
- The browser sends a full layout when the token is missing or
  `layoutCacheDirty` is set. Shape-only edits set the dirty flag because they do
  not trigger conversion.
- `convertSequence` invalidates stale conversion responses when source/layout
  loads or saves occur.
- Any token that is replaced must be released with `release`.

### Go engine

The `autotile` package is pure Go and has no Ebiten or display dependency.

| File | Responsibility |
| --- | --- |
| `shape.go` | 16 canonical shape names/enums and canonical source-cell mapping |
| `layout.go` | Layout v1 parse/validate/encode, quadrant JSON, variant rows, resize/clear/footprint |
| `convert.go` | Quadrant layout to `4×N` PNG output |
| `generate.go` | Source tile + mask to `4×N` PNG output, tile/transform overrides |
| `export.go` | PNG-only encoding, sidecar v1 construction/encoding/parsing |
| `preset.go` | Preset v4 and material preset helpers |
| `geometry.go` | Shared geometry validation and segment count |
| `imageio.go` | PNG/JPEG/GIF readers |
| `imageops.go` | Premultiplied RGBA conversion and mask channel multiply |
| `placeholder.go` | RRGGBB/RRGGBBAA parser |

Engine rules:

- `Generate` uses the historical premultiplied-alpha path. Mask RGB multiplies
  premultiplied source RGB; mask alpha multiplies source alpha. Do not replace
  it with straight-alpha multiplication.
- `Convert` validates the layout and source bounds, copies each quadrant with
  flip/rotation, and marks unresolved slots with the placeholder color.
- `Generate` writes canonical rows first; extra mask rows are variants.
- `EncodeLayout` recomputes the footprint on a copy and returns canonical JSON
  with a trailing newline.
- `BuildSidecar` derives variants from output rows; `BuildSidecarFromVariants`
  accepts explicit entries. Both omit `none`, sort by row/col, and preserve the
  optional editor `name`.
- Sidecar v1 is additive: old readers ignore `name`.
- Output is always PNG. There is no WebP path, format flag, or build tag.

### CLI

`cmd/autotile` has `generate` and `convert`.

- `generate` writes PNG plus a sidecar by default. It accepts source, tile, mask,
  output, cell size, tile size, origin, sidecar controls, and quiet mode.
- `convert` writes PNG only and accepts source, layout, output, region,
  placeholder, and quiet mode.
- Output paths may omit an extension or end in `.png`; other extensions are
  rejected.
- Insert `/` after a flag's leading dash(es) to comment it out (`-/help`,
  `--/quiet`). Commented flags and values are syntax-checked without affecting
  execution; required options must still be active.
- Exit codes: `0` success, `1` runtime/input error, `2` usage error.
- The CLI must remain headless and use the same engine as the browser.

## Data formats

### Shapes

Canonical source order (row-major):

```text
outer_bl       right_edge    inner_bl      bottom_edge
diagonal_tl_br inner_br      full          inner_tl
outer_tr       top_edge      inner_tr      left_edge
none           outer_br      diagonal_bl_tr outer_tl
```

The browser duplicates this table for synchronous rendering. The Go test
`autotile/shape_web_test.go` compares the JS and Go tables; update both together.

### Layout v1

```text
Layout{Version, Name, TileSize, CellWidth, CellHeight, Columns, Rows,
       Cells []Cell, VariantRows []VariantRow}
Cell [4]*Quadrant
Quadrant{X, Y, Flipped, Empty, Rotation}
VariantRow{Name, Cells [4]VariantCell}
VariantCell{Shape, Segments []Cell}
```

Rules:

- Version is `3`; name must be non-empty.
- `tileSize` is positive and even.
- `cellWidth == tileSize`.
- `cellHeight` is a positive multiple of `tileSize`.
- `len(Cells)` is `16 * segments`.
- Each variant row has four cells.
- Each variant cell shape is one of the 16 canonical names.
- Each variant cell has `segments` cell mappings.
- `{}` is intentionally empty; omitted quadrants are unresolved (`null`).
- Empty quadrants cannot carry source/transform data.
- Rotations are `0`, `90`, `180`, or `270`.

The browser model uses the same JSON shape but keeps a mutable JS object.
`serializeLayout` omits the optional `variantRows` field when empty and omits
empty row names.

### Sidecar v1

```text
ExportSidecar{Version:1, Image, TileSize, CellWidth, CellHeight,
              OriginX, OriginY, Variants []SidecarVariant}
SidecarVariant{Name,omitempty, Shape, Col, Row}
```

- `image` points at the exported PNG, not the source image.
- Variant rows start at output row 4.
- Entries are row-major and omit `none`.
- `name` is editor-only and omitted when empty.
- Generation and importer exports both use Go `BuildSidecarFromVariants`.

### Preset v4

`PresetFile{Version, Atlas, TileSize, Material}` and
`MaterialPreset{Name, CellWidth, CellHeight, OriginX, OriginY, Tiles [16]int}`.
`Tiles` maps canonical source slots to source tile indices; `-1` is unassigned.
The JSON field is named `atlas` for compatibility but user-facing text must say
source.

## Browser state and DOM conventions

DOM IDs use mode prefixes:

- `generator-*`
- `importer-*`
- shared: `asset-*`, `shape-picker-*`, `save-layout-*`, `mode-*`, `status`

Most controls are looked up once in the mode controller's `ui` object. Dialogs
close through `[data-close-dialog]` delegated in `app.js` or native dialog
close events. Filename dialogs use `openFilenameDialog`.

`style.css` uses `.panel-controls` for shared header actions and
`--workspace-gap` for workspace spacing. Both editor modes use a desktop grid
of `4fr 3fr 1fr`: Source occupies the left half, Output three-quarters of the
right half, and Selected tile one-quarter. Preview spans the right half below
them. At 1050 px Source spans the top row; at 680 px all panels stack in one
column. Mobile toolbar buttons use automatic equal-width grid columns, so
their sizing does not depend on mode-specific selectors.

Generator state includes:

- `source`, `mask`, `sourceToken`, `maskToken`;
- `geometry`, `generated` (`image`, `width`, `height`, `bitmap`);
- `selectedTile`, `selectedVariantCell`, `variantAssignments`, `variantRowNames`;
- `generateSequence`, preview toggles, and sidecar inclusion.

Importer state includes:

- `source`, `sourceToken`, `layout`, `layoutToken`, `cachedLayoutText`,
  `layoutCacheDirty`, `layoutBytes`, `layoutName`;
- `result` (`image`, `width`, `height`, `unresolved`, `bitmap`);
- region, `selectedSlot`, `selectedQuadrant`, mask mode/opacity, placeholder;
- `convertSequence`, preview toggles.

Variant naming:

- Importer names live in `layout.variantRows[row].name`.
- Generator names live in `variantRowNames` keyed by extra mask row.
- Both modes expose a **Variant name** input in Selected tile.
- Name changes that do not convert mark the layout cache dirty; the next
  conversion sends full layout JSON.

## Build and hosting

- `build-wasm.sh`: compiles `cmd/autotile-wasm` with
  `GOOS=js GOARCH=wasm`, then copies the matching `wasm_exec.js`.
- `build-assets.sh`: copies `assets/layouts`, `masks`, `material`, and `textures`
  into `web/assets`, generates `catalog.json`, and validates filenames.
- `build-web.sh`: runs WASM and asset builds.
- `web/serve`: local static server with `application/wasm` MIME registration.
- GitHub Pages workflow copies `index.html`, `icon.svg`, `icon.png`, `css`,
  `js`, `wasm`, and `assets`. It does not deploy `test.html` or `tests/`.
- GoatCounter is loaded from `web/index.html`. Do not move it into the worker or
  build scripts.

## Verification

Format changed Go files, then run:

```sh
go test ./...
go vet ./...
go build ./...
go test -race ./autotile ./cmd/autotile
GOOS=js GOARCH=wasm go build -o /tmp/autotile-wasm ./cmd/autotile-wasm
sh web/scripts/build-web.sh
```

Also run:

```sh
node --check <changed JS files>
```

Browser checks:

- Open `http://localhost:8080/test.html` for the local smoke suite. It covers
  shape metadata, variant grouping/names, native-resolution preview scaling,
  grid synchronization, canvas gestures, tokenized generation and conversion,
  layout edits, Go sidecar construction, and error propagation.
- Generator: source/mask, variants, shape picker, rotate/flip/clear, sidecar.
- Importer: source/layout, add/remove rows, naming, shape picker, mask
  Off/Above/Below, Unset, Clear Cell/All confirmations.
- Zoom/pan/Center on Source, Output, and previews, including touch-drag and
  pinch gestures.
- Save Layout, both export flows, and subpath hosting.
- Compare exported PNGs byte-for-byte with the CLI for identical inputs.
- Verify the header remains usable at narrow widths; it switches layout at
  1050 px and uses the compact mobile layout at 680 px. Status stays right of
  the mode navigation and scrolls horizontally without a visible scrollbar.

Do not leave generated artifacts in the repository after browser work.

## Change playbooks

### Add a Go engine feature

1. Implement in `autotile` with focused tests.
2. Keep layout v1/sidecar v1/preset v4 compatibility unless explicitly approved.
3. Expose it through `cmd/autotile-wasm` only if the browser needs it.
4. Update CLI docs/tests if the CLI is affected.
5. Update README and AGENTS data/architecture notes.

### Add a worker operation

1. Add the adapter function and global registration in
   `cmd/autotile-wasm/main.go`.
2. Add the worker switch case in `web/wasm/worker.js`.
3. Add the client method in `web/js/engine/client.js`.
4. Define token ownership and failure behavior. Release temporary tokens.
5. Add a browser smoke check or mode test.
6. Update the worker protocol table in this file and README.

### Add a browser control

1. Add a semantic control with a mode-prefixed ID to `web/index.html`.
2. Look it up once in the mode controller's `ui` object.
3. Wire the event to the existing mode path; do not add a global event bus.
4. Update render/update functions and disabled states.
5. Add CSS using existing panel/control classes and variables.
6. Exercise the mode in a browser and add a smoke assertion when useful.

### Change a schema

- Layout changes require validation, encode/decode round trips, migration or an
  explicit version bump, CLI coverage, and tests.
- Sidecar changes must remain additive within v1 unless a version bump is
  approved; old readers must continue to work.
- Preset changes require `LoadPresetFile` compatibility and CLI/docs updates.
- Update the canonical examples in README and the schema section here.

### Add an asset

Place it in the appropriate `assets/` folder with a kebab-case name.
`build-assets.sh` discovers it automatically and adds it to the catalog. Layout
and texture pairs must share a basename. Do not commit `web/assets/`.

## Known pitfalls

- Do not send full image bytes or layout JSON on every generate/convert call.
  Use tokens and small layout edits.
- Do not forget to release replaced tokens.
- Do not apply an edit to the cached layout before a successful conversion;
  clone first.
- `layoutToken` is stable across edits; a shape-only edit marks the cache dirty
  rather than forcing an immediate conversion.
- Conversion responses are sequence-guarded. Bumping `convertSequence` when
  replacing a source/layout prevents stale responses from resurrecting tokens.
- Sidecar variants start at row 4. Output rows 0–3 are canonical.
- Sidecar `none` entries are omitted and sidecars are sorted row-major.
- Variant names are labels only; runtime selection ignores them.
- Preview candidate order is row-major, matching the runtime library.
- `Generate` must keep the premultiplied-alpha path.
- The shape table exists in both Go and JS; update both and run
  `TestWebShapeMetadata`.
- The app must keep working from a subpath; never use root-relative app URLs.
- PNG only: do not add WebP branches, flags, or build tags.
