package main

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	dualgrid "github.com/davemane42/EbitenDualGrid"
	"github.com/hajimehoshi/ebiten/v2"
)

const presetVersion = 4

// MaterialPreset maps each dual-grid source slot to an atlas tile index.
// Tiles[sourceIndex] = atlas tile index, or -1 for unassigned.
type MaterialPreset struct {
	Name       string  `json:"name"`
	CellWidth  int     `json:"cellWidth"`
	CellHeight int     `json:"cellHeight"`
	OriginX    int     `json:"originX"`
	OriginY    int     `json:"originY"`
	Tiles      [16]int `json:"tiles"`
}

// PresetFile is the JSON document saved by the editor.
type PresetFile struct {
	Version  int            `json:"version"`
	Atlas    string         `json:"atlas"`
	TileSize int            `json:"tileSize"`
	Material MaterialPreset `json:"material"`
}

func newPreset(name string, tileSize int) MaterialPreset {
	p := MaterialPreset{
		Name:       name,
		CellWidth:  tileSize,
		CellHeight: tileSize,
		OriginX:    tileSize / 2,
		OriginY:    tileSize,
	}
	for i := range p.Tiles {
		p.Tiles[i] = -1
	}
	return p
}

func presetPathForName(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("preset name is empty")
	}
	if strings.ContainsAny(name, `/\\`) {
		return "", fmt.Errorf("preset name cannot contain path separators")
	}
	filename := strings.ToLower(strings.Join(strings.Fields(name), "_"))
	return filepath.Join("assets", "data", filename+".json"), nil
}

// BuildSourceTexture returns the 4x4 texture in dual-grid source order.
func (p MaterialPreset) BuildSourceTexture(atlas *ebiten.Image, atlasCols int) *ebiten.Image {
	width := p.CellWidth
	height := p.CellHeight
	src := ebiten.NewImage(4*width, 4*height)
	atlasRows := atlas.Bounds().Dy() / height
	for i := range 16 {
		tileIndex := p.Tiles[i]
		if tileIndex < 0 || tileIndex >= atlasCols*atlasRows {
			continue
		}
		ax := (tileIndex % atlasCols) * width
		ay := (tileIndex / atlasCols) * height
		dx := (i % 4) * width
		dy := (i / 4) * height
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(float64(dx), float64(dy))
		src.DrawImage(atlas.SubImage(image.Rect(ax, ay, ax+width, ay+height)).(*ebiten.Image), opts)
	}
	return src
}

// BuildMaterial creates a dual-grid material from the source-order texture.
func (p MaterialPreset) BuildMaterial(atlas *ebiten.Image, atlasCols, tileSize int) (dualgrid.Material, error) {
	return dualgrid.NewMaterialFromTilemap(
		tileSize,
		p.BuildSourceTexture(atlas, atlasCols),
		nil,
		dualgrid.WithCellSize(p.CellWidth, p.CellHeight),
		dualgrid.WithOrigin(p.OriginX, p.OriginY),
	)
}

func loadPresetFile(path string) (*PresetFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read preset: %w", err)
	}
	var pf PresetFile
	if err := json.Unmarshal(data, &pf); err != nil {
		return nil, fmt.Errorf("decode preset: %w", err)
	}
	if pf.Version != 3 && pf.Version != presetVersion {
		return nil, fmt.Errorf("unsupported preset version %d", pf.Version)
	}
	return &pf, nil
}

func savePresetFile(path string, pf *PresetFile) error {
	pf.Version = presetVersion
	data, err := json.MarshalIndent(pf, "", "  ")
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
