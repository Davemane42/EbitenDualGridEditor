// Package autotile converts quadrant-mapped source images into dual-grid sheets.
package autotile

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
)

const layoutVersion = 1

type Layout struct {
	Version     int          `json:"version"`
	Name        string       `json:"name"`
	TileSize    int          `json:"tileSize"`
	CellWidth   int          `json:"cellWidth"`
	CellHeight  int          `json:"cellHeight"`
	Columns     int          `json:"columns"`
	Rows        int          `json:"rows"`
	Cells       []Cell       `json:"cells"`
	VariantRows []VariantRow `json:"variantRows,omitempty"`
}

type VariantRow struct {
	Name  string        `json:"name,omitempty"`
	Cells []VariantCell `json:"cells"`
}

type VariantCell struct {
	Shape    string `json:"shape"`
	Segments []Cell `json:"segments"`
}

type Cell [4]*Quadrant

type Quadrant struct {
	X        int  `json:"-"`
	Y        int  `json:"-"`
	Flipped  bool `json:"-"`
	Empty    bool `json:"-"`
	Rotation int  `json:"-"`
}

type Options struct {
	// Region is the source origin in logical tile coordinates.
	Region      image.Point
	Placeholder color.NRGBA
}

type Result struct {
	Image      *image.NRGBA
	Unresolved []int
}

func (q *Quadrant) UnmarshalJSON(data []byte) error {
	var fields struct {
		X        *int  `json:"x"`
		Y        *int  `json:"y"`
		Flipped  *bool `json:"flipped"`
		Rotation *int  `json:"rotation"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	q.Empty = fields.X == nil && fields.Y == nil && fields.Flipped == nil && fields.Rotation == nil
	if fields.X != nil {
		q.X = *fields.X
	}
	if fields.Y != nil {
		q.Y = *fields.Y
	}
	if fields.Flipped != nil {
		q.Flipped = *fields.Flipped
	}
	if fields.Rotation != nil {
		q.Rotation = *fields.Rotation
	}
	return nil
}

func (q Quadrant) MarshalJSON() ([]byte, error) {
	if q.Empty {
		return []byte("{}"), nil
	}
	fields := map[string]any{
		"x": q.X,
		"y": q.Y,
	}
	if q.Flipped {
		fields["flipped"] = true
	}
	if q.Rotation != 0 {
		fields["rotation"] = q.Rotation
	}
	return json.Marshal(fields)
}

func LoadLayout(path string) (Layout, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Layout{}, fmt.Errorf("read autotile layout: %w", err)
	}
	return ParseLayout(data)
}

// ParseLayout decodes and validates a version 1 layout JSON document.
func ParseLayout(data []byte) (Layout, error) {
	var layout Layout
	if err := json.Unmarshal(data, &layout); err != nil {
		return Layout{}, fmt.Errorf("decode autotile layout: %w", err)
	}
	if err := layout.Validate(); err != nil {
		return Layout{}, err
	}
	return layout, nil
}

func (l Layout) Validate() error {
	if l.Version != layoutVersion {
		return fmt.Errorf("unsupported autotile layout version %d", l.Version)
	}
	if l.Name == "" {
		return fmt.Errorf("autotile layout name is empty")
	}
	if err := ValidateLayoutGeometry(l.TileSize, l.CellWidth, l.CellHeight); err != nil {
		return err
	}
	if l.Columns <= 0 || l.Rows <= 0 {
		return fmt.Errorf("autotile layout dimensions must be positive")
	}
	if len(l.Cells) == 0 || len(l.Cells)%16 != 0 {
		return fmt.Errorf("autotile layout cell count must be a positive multiple of 16, got %d", len(l.Cells))
	}
	for slot, cell := range l.Cells {
		if err := validateCellMappings(cell, fmt.Sprintf("cell %d", slot)); err != nil {
			return err
		}
	}
	segments := l.Segments()
	for rowIndex, row := range l.VariantRows {
		if len(row.Cells) != 4 {
			return fmt.Errorf("variant row %d must have 4 cells, got %d", rowIndex, len(row.Cells))
		}
		for colIndex, cell := range row.Cells {
			if _, ok := ParseShape(cell.Shape); !ok {
				return fmt.Errorf(
					"variant row %d cell %d has invalid shape %q",
					rowIndex,
					colIndex,
					cell.Shape,
				)
			}
			if len(cell.Segments) != segments {
				return fmt.Errorf(
					"variant row %d cell %d has %d segments, want %d",
					rowIndex,
					colIndex,
					len(cell.Segments),
					segments,
				)
			}
			for segment, segmentCell := range cell.Segments {
				label := fmt.Sprintf("variant row %d cell %d segment %d", rowIndex, colIndex, segment)
				if err := validateCellMappings(segmentCell, label); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateCellMappings(cell Cell, label string) error {
	for quadrant, mapping := range cell.quadrants() {
		if mapping == nil {
			continue
		}
		if mapping.X < 0 || mapping.Y < 0 {
			return fmt.Errorf("%s quadrant %d coordinates cannot be negative", label, quadrant)
		}
		if mapping.Empty && (mapping.X != 0 || mapping.Y != 0 || mapping.Flipped || mapping.Rotation != 0) {
			return fmt.Errorf("%s quadrant %d is empty but has a source or transform", label, quadrant)
		}
		switch mapping.Rotation {
		case 0, 90, 180, 270:
		default:
			return fmt.Errorf("%s quadrant %d rotation must be 0, 90, 180, or 270", label, quadrant)
		}
	}
	return nil
}

func (c Cell) quadrants() [4]*Quadrant {
	return [4]*Quadrant(c)
}

func (c Cell) Quadrant(index int) *Quadrant {
	if index < 0 || index >= len(c) {
		return nil
	}
	return c[index]
}

func (c *Cell) SetQuadrant(index int, quadrant *Quadrant) {
	if index < 0 || index >= len(c) {
		return
	}
	c[index] = quadrant
}

func (l *Layout) UpdateFootprint() {
	segments := l.CellHeight / l.TileSize
	if segments <= 0 {
		return
	}
	maxX := -1
	maxY := -1
	visit := func(cell Cell) {
		for _, mapping := range cell {
			if mapping == nil || mapping.Empty {
				continue
			}
			maxX = max(maxX, mapping.X)
			maxY = max(maxY, mapping.Y)
		}
	}
	for _, cell := range l.Cells {
		visit(cell)
	}
	for _, row := range l.VariantRows {
		for _, cell := range row.Cells {
			for _, segment := range cell.Segments {
				visit(segment)
			}
		}
	}
	if maxX < 0 {
		return
	}
	l.Columns = maxX/2 + 1
	l.Rows = maxY/(2*segments) + 1
}

// Segments returns the number of four-quadrant vertical segments per slot.
// Invalid or incomplete geometry falls back to one segment, matching the
// editor's historical behavior.
func (l Layout) Segments() int {
	return SegmentCount(l.TileSize, l.CellHeight)
}

// CellAt returns the cell for a slot and segment, or nil when either index is
// out of range.
func (l Layout) CellAt(slot, segment int) *Cell {
	segments := l.Segments()
	if slot < 0 || slot >= 16 || segment < 0 || segment >= segments {
		return nil
	}
	index := slot*segments + segment
	if index < 0 || index >= len(l.Cells) {
		return nil
	}
	return &l.Cells[index]
}

// QuadrantAt returns the quadrant mapping for a slot and flattened quadrant
// index, or nil when the index is out of range.
func (l Layout) QuadrantAt(slot, quadrant int) *Quadrant {
	if quadrant < 0 || quadrant >= 4*l.Segments() {
		return nil
	}
	cell := l.CellAt(slot, quadrant/4)
	if cell == nil {
		return nil
	}
	return cell.Quadrant(quadrant % 4)
}

// ResizeSegments preserves each slot's existing segments and truncates or
// appends segments as needed.
func (l *Layout) ResizeSegments(segments int) {
	if l == nil || segments <= 0 {
		return
	}
	oldSegments := len(l.Cells) / 16
	cells := make([]Cell, 16*segments)
	for slot := range 16 {
		for segment := range min(segments, oldSegments) {
			cells[slot*segments+segment] = l.Cells[slot*oldSegments+segment]
		}
	}
	l.Cells = cells
	for rowIndex := range l.VariantRows {
		for cellIndex := range l.VariantRows[rowIndex].Cells {
			cell := &l.VariantRows[rowIndex].Cells[cellIndex]
			resized := make([]Cell, segments)
			copy(resized, cell.Segments[:min(segments, len(cell.Segments))])
			cell.Segments = resized
		}
	}
}

// ClearCell marks every segment of a slot as intentionally empty.
func (l *Layout) ClearCell(slot int) {
	if l == nil {
		return
	}
	for segment := range l.Segments() {
		if cell := l.CellAt(slot, segment); cell != nil {
			cell.Clear()
		}
	}
}

// Clear marks every quadrant in the layout, including variant rows, as
// intentionally empty.
func (l *Layout) Clear() {
	if l == nil {
		return
	}
	for index := range l.Cells {
		l.Cells[index].Clear()
	}
	for rowIndex := range l.VariantRows {
		for cellIndex := range l.VariantRows[rowIndex].Cells {
			for segment := range l.VariantRows[rowIndex].Cells[cellIndex].Segments {
				l.VariantRows[rowIndex].Cells[cellIndex].Segments[segment].Clear()
			}
		}
	}
}

// Clear marks all four quadrants as intentionally empty.
func (c *Cell) Clear() {
	if c == nil {
		return
	}
	for index := range c {
		c[index] = &Quadrant{Empty: true}
	}
}

// EncodeLayout validates a layout and returns the exact JSON document written
// by SaveLayout, including its trailing newline. The layout footprint is
// recomputed on a copy.
func EncodeLayout(layout Layout) ([]byte, error) {
	layout.UpdateFootprint()
	if err := layout.Validate(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(layout, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode autotile layout: %w", err)
	}
	return append(data, '\n'), nil
}

func SaveLayout(path string, layout Layout) error {
	data, err := EncodeLayout(layout)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write autotile layout: %w", err)
	}
	return nil
}
