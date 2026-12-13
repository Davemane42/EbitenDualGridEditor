package autotile_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

var builtinLayoutHashes = map[string]string{
	"blob-47-8x6.json":      "457787daef20b803b3b18326453fa309eab36c67703756924a14c4a5dd2d5782",
	"dual-grid-4x4.json":    "efcda430f486068de20873da365a5c09612e419a02113b5d12d3515ca6ee9d97",
	"gamemaker-47-8x6.json": "9dfa7e51bb4bcb3c3a14b3322044a2627dc59b1fa081918f6b4112320f219452",
	"godot-47-12x4.json":    "883b9edf2a0a7547969662bc6e43619a2ee8bbc1d14ac0d3a98808bf58b58096",
	"rpg-maker-a2-2x3.json": "ff8c4e14b856e310ed6875de5a3b86ca018d8a12abe08f43af09ec29a195db73",
	"wang-16-4x4.json":      "cb156d00125d24a49db615c35a64b553eea42128cfa58c73ea8e6f26876f9e2e",
}

func TestLoadLayoutBuiltins(t *testing.T) {
	layoutPaths, err := filepath.Glob("../assets/layouts/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(layoutPaths) != len(builtinLayoutHashes) {
		t.Fatalf("found %d built-in layouts, want %d", len(layoutPaths), len(builtinLayoutHashes))
	}
	for _, layoutPath := range layoutPaths {
		name := filepath.Base(layoutPath)
		t.Run(name, func(t *testing.T) {
			layout, err := autotile.LoadLayout(layoutPath)
			if err != nil {
				t.Fatalf("LoadLayout: %v", err)
			}
			if layout.Version != 1 {
				t.Fatalf("version = %d, want 1", layout.Version)
			}
			if segments := layout.Segments(); len(layout.Cells) != 16*segments {
				t.Fatalf("cells = %d, want %d for %d segments", len(layout.Cells), 16*segments, segments)
			}
			encoded, err := autotile.EncodeLayout(layout)
			if err != nil {
				t.Fatalf("EncodeLayout: %v", err)
			}
			sum := sha256.Sum256(encoded)
			if got := hex.EncodeToString(sum[:]); got != builtinLayoutHashes[name] {
				t.Fatalf("encoded hash = %s, want %s", got, builtinLayoutHashes[name])
			}
			savePath := filepath.Join(t.TempDir(), name)
			if err := autotile.SaveLayout(savePath, layout); err != nil {
				t.Fatalf("SaveLayout: %v", err)
			}
			saved, err := os.ReadFile(savePath)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(saved, encoded) {
				t.Fatalf("SaveLayout bytes differ from EncodeLayout")
			}
			reparsed, err := autotile.ParseLayout(encoded)
			if err != nil {
				t.Fatalf("ParseLayout: %v", err)
			}
			if !reflect.DeepEqual(reparsed, layout) {
				t.Fatalf("parse/encode round trip changed layout")
			}
		})
	}
}

func TestLayoutQuadrantJSON(t *testing.T) {
	data := `{
  "version": 1,
  "name": "quadrants",
  "tileSize": 16,
  "cellWidth": 16,
  "cellHeight": 16,
  "columns": 4,
  "rows": 4,
  "cells": [
    [{}, {"x": 0, "y": 0}, {"x": 1, "y": 2, "flipped": true, "rotation": 90}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}],
    [{}, {}, {}, {}]
  ]
}`
	layout, err := autotile.ParseLayout([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	cell := layout.Cells[0]
	if !cell[0].Empty {
		t.Fatalf("{} did not parse as empty")
	}
	if cell[1] == nil || cell[1].Empty || cell[1].X != 0 || cell[1].Y != 0 {
		t.Fatalf("explicit zero quadrant lost its source: %#v", cell[1])
	}
	if cell[2] == nil || !cell[2].Flipped || cell[2].Rotation != 90 {
		t.Fatalf("transform quadrant lost its data: %#v", cell[2])
	}
	if cell[3] != nil {
		t.Fatalf("omitted quadrant = %#v, want nil", cell[3])
	}

	emptyJSON, err := json.Marshal(autotile.Quadrant{Empty: true, X: 3, Y: 4, Rotation: 90, Flipped: true})
	if err != nil {
		t.Fatal(err)
	}
	if string(emptyJSON) != "{}" {
		t.Fatalf("empty quadrant JSON = %s, want {}", emptyJSON)
	}
	zeroJSON, err := json.Marshal(autotile.Quadrant{X: 0, Y: 0})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(zeroJSON), `"x":0`) || !strings.Contains(string(zeroJSON), `"y":0`) {
		t.Fatalf("explicit zero quadrant JSON = %s, want explicit x/y", zeroJSON)
	}
	if strings.Contains(string(zeroJSON), "flipped") || strings.Contains(string(zeroJSON), "rotation") {
		t.Fatalf("default transform fields were not omitted: %s", zeroJSON)
	}
}

func TestLayoutVariantRowsRoundTrip(t *testing.T) {
	layout := testLayout()
	layout.VariantRows = testVariantRows()
	layout.UpdateFootprint()

	encoded, err := autotile.EncodeLayout(layout)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"variantRows"`) {
		t.Fatalf("encoded layout has no variantRows: %s", encoded)
	}
	reparsed, err := autotile.ParseLayout(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reparsed, layout) {
		t.Fatalf("variant layout round trip changed layout")
	}
}

func TestLayoutVariantClearAndResize(t *testing.T) {
	layout := testLayout()
	layout.VariantRows = testVariantRows()
	layout.Clear()
	for _, row := range layout.VariantRows {
		for _, cell := range row.Cells {
			for _, segment := range cell.Segments {
				assertEmptyCell(t, segment)
			}
		}
	}

	layout = testLayout()
	layout.VariantRows = testVariantRows()
	first := layout.VariantRows[0].Cells[0].Segments[0]
	layout.ResizeSegments(2)
	if len(layout.VariantRows[0].Cells[0].Segments) != 2 {
		t.Fatalf("variant segments = %d, want 2", len(layout.VariantRows[0].Cells[0].Segments))
	}
	if !reflect.DeepEqual(layout.VariantRows[0].Cells[0].Segments[0], first) {
		t.Fatalf("variant first segment changed")
	}
	if !reflect.DeepEqual(layout.VariantRows[0].Cells[0].Segments[1], autotile.Cell{}) {
		t.Fatalf("new variant segment = %#v, want zero cell", layout.VariantRows[0].Cells[0].Segments[1])
	}
	layout.ResizeSegments(1)
	if !reflect.DeepEqual(layout.VariantRows[0].Cells[0].Segments[0], first) {
		t.Fatalf("truncated variant segment changed")
	}
}

func TestLayoutUpdateFootprintIncludesVariantRows(t *testing.T) {
	layout := testLayout()
	layout.VariantRows = testVariantRows()
	layout.VariantRows[0].Cells[0].Segments[0][0] = &autotile.Quadrant{X: 5, Y: 7}
	layout.Columns, layout.Rows = 99, 99
	layout.UpdateFootprint()
	if layout.Columns != 3 || layout.Rows != 4 {
		t.Fatalf("variant footprint = %dx%d, want 1x4", layout.Columns, layout.Rows)
	}
}

func TestLayoutValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*autotile.Layout)
		wantErr string
	}{
		{name: "valid", mutate: func(*autotile.Layout) {}},
		{name: "version", mutate: func(l *autotile.Layout) { l.Version = 2 }, wantErr: "unsupported autotile layout version"},
		{name: "empty name", mutate: func(l *autotile.Layout) { l.Name = "" }, wantErr: "name is empty"},
		{name: "tile zero", mutate: func(l *autotile.Layout) { l.TileSize = 0 }, wantErr: "logical tile size"},
		{name: "tile odd", mutate: func(l *autotile.Layout) { l.TileSize = 15 }, wantErr: "logical tile size"},
		{name: "cell width", mutate: func(l *autotile.Layout) { l.CellWidth = 15 }, wantErr: "cell width"},
		{name: "cell height", mutate: func(l *autotile.Layout) { l.CellHeight = 24 }, wantErr: "cell height"},
		{name: "columns", mutate: func(l *autotile.Layout) { l.Columns = 0 }, wantErr: "dimensions must be positive"},
		{name: "rows", mutate: func(l *autotile.Layout) { l.Rows = 0 }, wantErr: "dimensions must be positive"},
		{name: "empty cells", mutate: func(l *autotile.Layout) { l.Cells = nil }, wantErr: "cell count"},
		{name: "cell count", mutate: func(l *autotile.Layout) { l.Cells = l.Cells[:15] }, wantErr: "cell count"},
		{name: "negative x", mutate: func(l *autotile.Layout) {
			l.Cells[0][0] = &autotile.Quadrant{X: -1}
		}, wantErr: "cannot be negative"},
		{name: "empty with source", mutate: func(l *autotile.Layout) {
			l.Cells[0][0] = &autotile.Quadrant{Empty: true, X: 1}
		}, wantErr: "empty but has a source"},
		{name: "empty with flip", mutate: func(l *autotile.Layout) {
			l.Cells[0][0] = &autotile.Quadrant{Empty: true, Flipped: true}
		}, wantErr: "empty but has a source"},
		{name: "rotation", mutate: func(l *autotile.Layout) {
			l.Cells[0][0] = &autotile.Quadrant{X: 0, Y: 0, Rotation: 45}
		}, wantErr: "rotation must be"},
		{name: "variant cell count", mutate: func(l *autotile.Layout) {
			l.VariantRows = testVariantRows()
			l.VariantRows[0].Cells = l.VariantRows[0].Cells[:3]
		}, wantErr: "must have 4 cells"},
		{name: "variant shape", mutate: func(l *autotile.Layout) {
			l.VariantRows = testVariantRows()
			l.VariantRows[0].Cells[0].Shape = "not_a_shape"
		}, wantErr: "invalid shape"},
		{name: "variant segments", mutate: func(l *autotile.Layout) {
			l.VariantRows = testVariantRows()
			l.VariantRows[0].Cells[0].Segments = nil
		}, wantErr: "segments"},
		{name: "variant mapping", mutate: func(l *autotile.Layout) {
			l.VariantRows = testVariantRows()
			l.VariantRows[0].Cells[0].Segments[0][0] = &autotile.Quadrant{X: -1}
		}, wantErr: "cannot be negative"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layout := testLayout()
			tt.mutate(&layout)
			err := layout.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestLayoutCellAccess(t *testing.T) {
	layout := testLayout()
	cell := layout.CellAt(0, 0)
	if cell == nil {
		t.Fatal("CellAt(0, 0) = nil")
	}
	cell.SetQuadrant(0, &autotile.Quadrant{Empty: true})
	if !layout.Cells[0][0].Empty {
		t.Fatal("CellAt did not return a pointer into the layout")
	}
	mapping := layout.QuadrantAt(0, 1)
	if mapping == nil {
		t.Fatal("QuadrantAt(0, 1) = nil")
	}
	mapping.X = 7
	if layout.Cells[0][1].X != 7 {
		t.Fatal("QuadrantAt did not return a pointer into the layout")
	}
	if layout.CellAt(-1, 0) != nil || layout.CellAt(16, 0) != nil || layout.CellAt(0, 1) != nil {
		t.Fatal("CellAt accepted an out-of-range index")
	}
	if layout.QuadrantAt(0, -1) != nil || layout.QuadrantAt(0, 4) != nil {
		t.Fatal("QuadrantAt accepted an out-of-range index")
	}
}

func TestLayoutUpdateFootprint(t *testing.T) {
	layout := testLayout()
	layout.Columns, layout.Rows = 99, 99
	layout.UpdateFootprint()
	if layout.Columns != 1 || layout.Rows != 1 {
		t.Fatalf("footprint = %dx%d, want 1x1", layout.Columns, layout.Rows)
	}

	empty := autotile.Layout{
		Version:    1,
		Name:       "empty",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 32,
		Columns:    7,
		Rows:       8,
		Cells:      make([]autotile.Cell, 32),
	}
	for index := range empty.Cells {
		empty.Cells[index] = autotile.Cell{
			&autotile.Quadrant{Empty: true},
			&autotile.Quadrant{Empty: true},
			&autotile.Quadrant{Empty: true},
			&autotile.Quadrant{Empty: true},
		}
	}
	empty.UpdateFootprint()
	if empty.Columns != 7 || empty.Rows != 8 {
		t.Fatalf("empty footprint = %dx%d, want unchanged 7x8", empty.Columns, empty.Rows)
	}

	tall := autotile.Layout{
		Version:    1,
		Name:       "tall",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 48,
		Columns:    99,
		Rows:       99,
		Cells:      make([]autotile.Cell, 48),
	}
	tall.Cells[0][0] = &autotile.Quadrant{X: 3, Y: 5}
	tall.UpdateFootprint()
	if tall.Columns != 2 || tall.Rows != 1 {
		t.Fatalf("tall footprint = %dx%d, want 2x1", tall.Columns, tall.Rows)
	}
}

func TestLayoutResizeSegments(t *testing.T) {
	layout := testLayout()
	layout.Cells[0] = autotile.Cell{
		&autotile.Quadrant{X: 0, Y: 0},
		&autotile.Quadrant{X: 1, Y: 0},
		&autotile.Quadrant{X: 2, Y: 0},
		&autotile.Quadrant{X: 3, Y: 0},
	}
	originalFirst := layout.Cells[0]
	originalSlot1 := layout.Cells[1]
	layout.ResizeSegments(2)
	if len(layout.Cells) != 32 {
		t.Fatalf("cells = %d, want 12", len(layout.Cells))
	}
	if !reflect.DeepEqual(layout.Cells[0], originalFirst) {
		t.Fatalf("first segment changed: %#v", layout.Cells[0])
	}
	if !reflect.DeepEqual(layout.Cells[1], autotile.Cell{}) {
		t.Fatalf("new segment = %#v, want zero cell", layout.Cells[1])
	}
	if !reflect.DeepEqual(layout.Cells[2], originalSlot1) {
		t.Fatalf("slot 1 segment 0 = %#v, want preserved cell", layout.Cells[2])
	}

	layout.ResizeSegments(1)
	if len(layout.Cells) != 16 {
		t.Fatalf("cells = %d, want 16", len(layout.Cells))
	}
	if !reflect.DeepEqual(layout.Cells[0], originalFirst) {
		t.Fatalf("truncated first segment changed: %#v", layout.Cells[0])
	}
}

func TestLayoutClear(t *testing.T) {
	layout := testLayout()
	layout.Cells[3] = autotile.Cell{
		&autotile.Quadrant{X: 1, Y: 2},
		nil,
		&autotile.Quadrant{Empty: true},
		&autotile.Quadrant{X: 0, Y: 0},
	}
	layout.ClearCell(3)
	assertEmptyCell(t, layout.Cells[3])

	layout = testLayout()
	layout.Cells[2][0] = &autotile.Quadrant{X: 1}
	layout.Clear()
	for index, cell := range layout.Cells {
		for quadrant, mapping := range cell {
			if mapping == nil || !mapping.Empty {
				t.Fatalf("cell %d quadrant %d = %#v, want empty", index, quadrant, mapping)
			}
		}
	}

	var nilCell *autotile.Cell
	nilCell.Clear()
	var nilLayout *autotile.Layout
	nilLayout.Clear()
	nilLayout.ClearCell(0)
	nilLayout.ResizeSegments(2)
}

func TestLayoutSegmentsFallback(t *testing.T) {
	tests := []struct {
		name       string
		tileSize   int
		cellHeight int
		want       int
	}{
		{name: "normal", tileSize: 16, cellHeight: 16, want: 1},
		{name: "tall", tileSize: 16, cellHeight: 48, want: 3},
		{name: "zero tile", tileSize: 0, cellHeight: 16, want: 1},
		{name: "short cell", tileSize: 16, cellHeight: 8, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layout := autotile.Layout{TileSize: tt.tileSize, CellHeight: tt.cellHeight}
			if got := layout.Segments(); got != tt.want {
				t.Fatalf("Segments() = %d, want %d", got, tt.want)
			}
		})
	}
}

func testLayout() autotile.Layout {
	layout := autotile.Layout{
		Version:    1,
		Name:       "test",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 16,
		Columns:    4,
		Rows:       4,
		Cells:      make([]autotile.Cell, 16),
	}
	for index := range layout.Cells {
		layout.Cells[index] = autotile.Cell{
			&autotile.Quadrant{X: 0, Y: 0},
			&autotile.Quadrant{X: 1, Y: 0},
			&autotile.Quadrant{X: 0, Y: 1},
			&autotile.Quadrant{X: 1, Y: 1},
		}
	}
	return layout
}

func testVariantRows() []autotile.VariantRow {
	shapes := []string{"outer_bl", "right_edge", "inner_bl", "bottom_edge"}
	cells := make([]autotile.VariantCell, 4)
	for col := range 4 {
		cells[col] = autotile.VariantCell{
			Shape: shapes[col],
			Segments: []autotile.Cell{{
				&autotile.Quadrant{X: col, Y: 0},
				&autotile.Quadrant{X: col + 1, Y: 0},
				&autotile.Quadrant{X: col, Y: 1},
				&autotile.Quadrant{X: col + 1, Y: 1},
			}},
		}
	}
	return []autotile.VariantRow{{Name: "Moss", Cells: cells}}
}

func assertEmptyCell(t *testing.T, cell autotile.Cell) {
	t.Helper()
	for quadrant, mapping := range cell {
		if mapping == nil || !mapping.Empty {
			t.Fatalf("quadrant %d = %#v, want empty", quadrant, mapping)
		}
	}
}

func TestEncodeLayoutTrailingNewline(t *testing.T) {
	data, err := autotile.EncodeLayout(testLayout())
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatalf("encoded layout does not end with a newline")
	}
	if strings.Contains(string(data), "null") {
		t.Fatalf("encoded layout contains null: %s", data)
	}
}

func TestParseLayoutErrors(t *testing.T) {
	if _, err := autotile.ParseLayout([]byte(`{`)); err == nil || !strings.Contains(err.Error(), "decode autotile layout") {
		t.Fatalf("ParseLayout malformed error = %v", err)
	}
	if _, err := autotile.ParseLayout([]byte(`{"version":2}`)); err == nil || !strings.Contains(err.Error(), "unsupported autotile layout version") {
		t.Fatalf("ParseLayout version error = %v", err)
	}
}

func TestBuiltinLayoutNames(t *testing.T) {
	layoutPaths, err := filepath.Glob("../assets/layouts/*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range layoutPaths {
		if _, ok := builtinLayoutHashes[filepath.Base(path)]; !ok {
			t.Fatalf("unexpected built-in layout %s", path)
		}
	}
	for name := range builtinLayoutHashes {
		if _, err := os.Stat(filepath.Join("../assets/layouts", name)); err != nil {
			t.Fatalf("missing built-in layout %s: %v", name, err)
		}
	}
}

func ExampleLayout() {
	layout := autotile.Layout{
		Version:    1,
		Name:       "example",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 16,
		Columns:    1,
		Rows:       1,
		Cells:      make([]autotile.Cell, 16),
	}
	fmt.Println(layout.Segments(), len(layout.Cells))
	// Output: 1 16
}
