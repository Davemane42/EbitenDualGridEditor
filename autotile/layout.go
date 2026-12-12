// Package autotile converts quadrant-mapped source images into dual-grid sheets.
package autotile

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
)

const layoutVersion = 3

type Layout struct {
	Version    int    `json:"version"`
	Name       string `json:"name"`
	TileSize   int    `json:"tileSize"`
	CellWidth  int    `json:"cellWidth"`
	CellHeight int    `json:"cellHeight"`
	Columns    int    `json:"columns"`
	Rows       int    `json:"rows"`
	Cells      []Cell `json:"cells"`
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
	if l.TileSize < 2 || l.TileSize%2 != 0 {
		return fmt.Errorf("logical tile size must be a positive even number")
	}
	if l.CellWidth != l.TileSize {
		return fmt.Errorf("source cell width must equal the logical tile size")
	}
	if l.CellHeight < l.TileSize || l.CellHeight%l.TileSize != 0 {
		return fmt.Errorf("source cell height must be a positive multiple of the logical tile size")
	}
	if l.Columns <= 0 || l.Rows <= 0 {
		return fmt.Errorf("autotile layout dimensions must be positive")
	}
	if len(l.Cells) == 0 || len(l.Cells)%16 != 0 {
		return fmt.Errorf("autotile layout cell count must be a positive multiple of 16, got %d", len(l.Cells))
	}
	for slot, cell := range l.Cells {
		for quadrant, mapping := range cell.quadrants() {
			if mapping == nil {
				continue
			}
			if mapping.X < 0 || mapping.Y < 0 {
				return fmt.Errorf("cell %d quadrant %d coordinates cannot be negative", slot, quadrant)
			}
			if mapping.Empty && (mapping.X != 0 || mapping.Y != 0 || mapping.Flipped || mapping.Rotation != 0) {
				return fmt.Errorf("cell %d quadrant %d is empty but has a source or transform", slot, quadrant)
			}
			switch mapping.Rotation {
			case 0, 90, 180, 270:
			default:
				return fmt.Errorf("cell %d quadrant %d rotation must be 0, 90, 180, or 270", slot, quadrant)
			}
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
	for _, cell := range l.Cells {
		for _, mapping := range cell {
			if mapping == nil || mapping.Empty {
				continue
			}
			maxX = max(maxX, mapping.X)
			maxY = max(maxY, mapping.Y)
		}
	}
	if maxX < 0 {
		return
	}
	l.Columns = maxX/2 + 1
	l.Rows = maxY/(2*segments) + 1
}

func SaveLayout(path string, layout Layout) error {
	layout.UpdateFootprint()
	if err := layout.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(layout, "", "  ")
	if err != nil {
		return fmt.Errorf("encode autotile layout: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return fmt.Errorf("write autotile layout: %w", err)
	}
	return nil
}
