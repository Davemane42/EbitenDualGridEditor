package autotile

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
)

// PresetVersion is the current generator preset schema version.
const PresetVersion = 4

// MaterialPreset maps each dual-grid source slot to an atlas tile index.
// Tiles[sourceIndex] is an atlas tile index, or -1 for unassigned.
type MaterialPreset struct {
	Name       string  `json:"name"`
	CellWidth  int     `json:"cellWidth"`
	CellHeight int     `json:"cellHeight"`
	OriginX    int     `json:"originX"`
	OriginY    int     `json:"originY"`
	Tiles      [16]int `json:"tiles"`
}

// PresetFile is the generator preset document saved by the editor.
type PresetFile struct {
	Version  int            `json:"version"`
	Atlas    string         `json:"atlas"`
	TileSize int            `json:"tileSize"`
	Material MaterialPreset `json:"material"`
}

// NewMaterialPreset returns a preset with every source slot unassigned.
func NewMaterialPreset(name string, tileSize int) MaterialPreset {
	preset := MaterialPreset{
		Name:       name,
		CellWidth:  tileSize,
		CellHeight: tileSize,
		OriginX:    tileSize / 2,
		OriginY:    tileSize,
	}
	for index := range preset.Tiles {
		preset.Tiles[index] = -1
	}
	return preset
}

// NewPresetFile returns a version 4 preset document with default geometry.
func NewPresetFile(name string, tileSize int) *PresetFile {
	return &PresetFile{
		Version:  PresetVersion,
		TileSize: tileSize,
		Material: NewMaterialPreset(name, tileSize),
	}
}

// Validate checks the preset's geometry against the logical tile size.
func (p MaterialPreset) Validate(tileSize int) error {
	return ValidatePresetGeometry(tileSize, p.CellWidth, p.CellHeight, p.OriginX, p.OriginY)
}

// BuildSourceTexture composes the preset's assigned atlas tiles into the 4x4
// dual-grid source order. Missing or out-of-range tile indices stay
// transparent.
func (p MaterialPreset) BuildSourceTexture(atlas image.Image, atlasCols int) (*image.NRGBA, error) {
	if atlas == nil {
		return nil, fmt.Errorf("atlas image is nil")
	}
	if p.CellWidth <= 0 || p.CellHeight <= 0 {
		return nil, fmt.Errorf("source cell dimensions must be positive")
	}
	atlasRows := atlas.Bounds().Dy() / p.CellHeight
	atlasPixels := premultiplied(atlas)
	source := image.NewRGBA(image.Rect(0, 0, 4*p.CellWidth, 4*p.CellHeight))
	for index := range 16 {
		tileIndex := p.Tiles[index]
		if tileIndex < 0 || tileIndex >= atlasCols*atlasRows {
			continue
		}
		sourceX := (tileIndex % atlasCols) * p.CellWidth
		sourceY := (tileIndex / atlasCols) * p.CellHeight
		destinationX := (index % 4) * p.CellWidth
		destinationY := (index / 4) * p.CellHeight
		draw.Draw(
			source,
			image.Rect(destinationX, destinationY, destinationX+p.CellWidth, destinationY+p.CellHeight),
			atlasPixels,
			image.Pt(sourceX, sourceY),
			draw.Src,
		)
	}
	return unpremultiplied(source), nil
}

// LoadPresetFile reads a generator preset. Versions 3 and 4 are accepted.
func LoadPresetFile(path string) (*PresetFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read preset: %w", err)
	}
	var preset PresetFile
	if err := json.Unmarshal(data, &preset); err != nil {
		return nil, fmt.Errorf("decode preset: %w", err)
	}
	if preset.Version != 3 && preset.Version != PresetVersion {
		return nil, fmt.Errorf("unsupported preset version %d", preset.Version)
	}
	return &preset, nil
}

// SavePresetFile writes a version 4 generator preset.
func SavePresetFile(path string, preset *PresetFile) error {
	preset.Version = PresetVersion
	data, err := json.MarshalIndent(preset, "", "  ")
	if err != nil {
		return fmt.Errorf("encode preset: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create preset directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write preset: %w", err)
	}
	return nil
}
