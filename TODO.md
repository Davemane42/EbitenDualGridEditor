# Editor roadmap

## Completed

- [x] Standalone Go module with `go.work` using `../EbitenDualGrid`.
- [x] One material type and one configurable mask; no Wall/TopWall/Floor split.
- [x] ebitenui toolbar with atlas loading, generation, export, save, and load.
- [x] Start with `go run .` without arguments.
- [x] Prompt for a preset name when saving.
- [x] Open ebitenui file pickers for atlas PNG and preset JSON loading.
- [x] Resize the actual Ebiten render and editor panels to any window size with a stretchable ebitenui toolbar.
- [x] Keep long file-picker lists scrollable with visible borders, a leading `..` parent entry, and an editable synchronized directory path.
- [x] Open files and directories with double-click and support Ctrl+C/Ctrl+V in picker text fields.
- [x] Align the library, slot shapes, mask, and exports with the canonical 4×4 layout.
- [x] Add library regression coverage for all 16 source cells.

## Configurable cells and tall walls

- [x] Add an editable square logical tile size, defaulting to 16×16 to match the dual-grid API.
- [x] Add editable source-cell dimensions independently of the base size, such as a 16×16 base with 16×32 tall-wall artwork.
- [x] Add editable origin offsets, defaulting to bottom-center of the source cell.
- [x] Use source-cell dimensions for atlas grids, hit testing, tile selection, masks, generation, and exported sheets.
- [x] Keep logical base dimensions for dual-grid preview rendering.
- [x] Build preview materials with `WithCellSize`, followed by `WithOrigin` when customized.
- [x] Expand the preview viewport to show upward tall-wall overhang without clipping.
- [x] Preserve each cell's aspect ratio in slot and material previews instead of stretching tall cells into squares.
- [x] Validate dimensions, origins, atlas divisibility, and mask compatibility in the UI.
- [x] Save and reload all geometry settings in the preset JSON.
- [x] Verify both 16×16 materials and 16×32 tall walls through the real editor, including a pixel-identical `grass_tall.png` round trip.

## Shape-guided assignment workflow

- [x] Show the corresponding mask cell in unassigned slots and hide it after artwork is assigned.
- [x] Show cell index, row/column, bitmask, and shape name beside the selected bitmask preview instead of on the grid.
- [x] Add a button to clear the selected tile assignment.
- [x] After assigning an atlas tile, advance to the next unassigned canonical slot.
- [x] Allow clicking any slot to change the assignment order manually.
- [x] Preserve the canonical layout: the full shape is at cell 6 and the empty shape is at cell 12.
- [x] Verify automatic advancement and manual slot override through the real editor.

## PNG/WebP export and sidecar metadata

- [x] Add PNG/WebP format selection and export the current 4×4 material.
- [x] Open a destination file browser with filename controls and a right-aligned Export button.
- [x] Keep extensions non-editable and select PNG/WebP automatically when choosing an existing file.
- [x] Write a versioned `.autotile.json` sidecar beside the exported image.
- [x] Point `image` to the finished spritesheet, never the source atlas.
- [x] Include image filename, logical tile size, cell width/height, origin, and variants.
- [x] Reuse the preset name for image and sidecar filenames.
- [x] Make export failures visible without leaving misleading success status.
- [x] Verify PNG and lossless WebP exports have identical pixels and correct sidecars.
- [x] Update README controls, formats, and examples.

## Next: 4×N sheets and variants

- [x] Load a mask or pre-authored 4×N sheet.
- [ ] Add and remove variant rows beyond the canonical first four rows.
- [ ] Assign an extra cell to a named dual-grid shape.
- [ ] Suggest shapes from mask quadrant coverage and warn when organic masks are ambiguous.
- [ ] Preview variant selection and tall artwork together.
- [x] Save variant mappings in the sidecar.

## Library-side sidecar loading

- [ ] Add shared shape-name parsing alongside `Shape.String()`.
- [ ] Add `LoadVariantSpec` and `LoadVariantSpecBeside` to `EbitenDualGrid`.
- [ ] Add `NewMaterialFromMaskFile` with automatic adjacent-sidecar loading.
- [ ] Use sidecar geometry and variants through the existing material constructors.
- [ ] Add library tests for round trips, missing files, malformed metadata, and tall-wall geometry.
- [ ] Update library documentation and agent guidance where behavior changes.

## Autotile importer

- [x] Add a separate importer mode and source-sheet mapping UI.
- [x] Keep layouts in data-driven JSON presets.
- [x] Support 16-tile Wang sets and common 47-tile blob orders.
- [x] Add RPG Maker quadrant composition and Godot terrain layouts.
- [x] Support custom shape assignments with optional flips and rotations.
- [x] Export only a canonical 4×N PNG without sidecar metadata.
- [x] Mark unresolved output cells with a configurable placeholder color.
- [x] Render the imported material with the dual-grid preview pattern.
- [x] Add equivalent grass source fixtures for every supported importer layout.
- [x] Use one direct quadrant-based JSON representation with nested cells, embedded geometry, and computed footprints.

- [x] Edit output quadrants on a half-tile atlas grid with source highlighting, transforms, clear, and layout saving.
- [x] Replace the atlas workflow with automatic 4×N mask generation.
- [x] Support tall cells as multiple four-quadrant segments in the same layout schema.
- [x] Put mode switching beside the title on M and keep conversion automatic.
- [x] Reset layout edits when loading a new source and add clear-cell and clear-tilemap actions.
- [x] Save layouts through a destination JSON picker, edit layout names in settings, and use the filename on load.
- [x] Use mapped-only source outlines, remove format-specific region logic, and move tall layouts on the logical base-tile grid.

## Importer follow-up formats

- [ ] Parse native Godot `.tres`, Tiled `.tsx`, and Unity RuleTile atlas mappings.
- [ ] Add RPG Maker XP and A3/A4 wall composition.
- [ ] Add common 9-tile and 13-tile generator templates.
- [ ] Add GameMaker's distinct 16-tile edge format.

## Verification for each implementation step

- [x] Format changed Go files.
- [x] Run `go test ./...`, `go vet ./...`, and `go build ./...` in affected modules.
- [x] Exercise the changed workflow with a real atlas and mask.
- [x] Update README and TODO status in the same change.
- [x] Remove temporary presets, screenshots, exports, and binaries after verification.
