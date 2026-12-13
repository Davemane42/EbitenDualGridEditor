# TODO

## Verification

- [ ] Confirm the production GitHub Pages site reports page views at
      https://dualgrideditor.goatcounter.com/help/start.

## Feature follow-ups

- [ ] Add generator selected-slot thumbnails and the bitmask diagram.
- [ ] Add RPG Maker XP and A3/A4 wall composition.
- [ ] Add common 9-tile and 13-tile generator templates.
- [ ] Add GameMaker's distinct 16-tile edge format.

## Notes

- PNG is the only image output format.
- Layout v1, sidecar v1, and preset v4 are stable formats.
- Variant names are editor-only labels; empty names are omitted from sidecars.
- Browser smoke tests live in `web/test.html` and `web/tests/`; they are
  local-only and are not copied by the GitHub Pages workflow.
- Engine API, worker protocol, layout schema, sidecar schema, and CLI changes
  need matching tests and documentation.
- The primary browser target is current desktop Chromium; Firefox and Safari are
  best-effort.
