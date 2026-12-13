package autotile

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SidecarVariant assigns a source cell to a canonical shape. Name is an
// optional editor label; the runtime library ignores it.
type SidecarVariant struct {
	Name  string `json:"name,omitempty"`
	Shape string `json:"shape"`
	Col   int    `json:"col"`
	Row   int    `json:"row"`
}

// ExportSidecar is the metadata written beside a generator export.
type ExportSidecar struct {
	Version    int              `json:"version"`
	Image      string           `json:"image"`
	TileSize   int              `json:"tileSize"`
	CellWidth  int              `json:"cellWidth"`
	CellHeight int              `json:"cellHeight"`
	OriginX    int              `json:"originX"`
	OriginY    int              `json:"originY"`
	Variants   []SidecarVariant `json:"variants"`
}

// EncodeImage writes an image as PNG.
func EncodeImage(w io.Writer, source image.Image) error {
	if err := png.Encode(w, source); err != nil {
		return fmt.Errorf("encode png: %w", err)
	}
	return nil
}

// WriteImage encodes an image as PNG. Parent directories must already exist.
func WriteImage(path string, source image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	encodeErr := EncodeImage(file, source)
	closeErr := file.Close()
	if encodeErr != nil {
		if closeErr != nil {
			encodeErr = errors.Join(encodeErr, closeErr)
		}
		return encodeErr
	}
	if closeErr != nil {
		return fmt.Errorf("close image: %w", closeErr)
	}
	return nil
}

// BuildSidecar derives variant assignments from an output sheet and constructs
// the version 1 sidecar metadata for an export.
func BuildSidecar(imagePath string, preset PresetFile, output image.Image) (ExportSidecar, error) {
	if output == nil {
		return ExportSidecar{}, fmt.Errorf("output image is nil")
	}
	if preset.Material.CellHeight <= 0 {
		return ExportSidecar{}, fmt.Errorf("source cell height must be positive")
	}
	rows := output.Bounds().Dy() / preset.Material.CellHeight
	variants := []SidecarVariant{}
	for row := 4; row < rows; row++ {
		for col := range 4 {
			shape, ok := ShapeFromSourceCell(col, row%4)
			if !ok || shape == MaskNone {
				continue
			}
			variants = append(variants, SidecarVariant{
				Shape: shape.String(),
				Col:   col,
				Row:   row,
			})
		}
	}
	return BuildSidecarFromVariants(imagePath, preset, variants)
}

// BuildSidecarFromVariants constructs version 1 sidecar metadata from explicit
// shape assignments. Assignments are normalized to row-major order and cells
// shaped "none" are omitted.
func BuildSidecarFromVariants(imagePath string, preset PresetFile, variants []SidecarVariant) (ExportSidecar, error) {
	if preset.Material.CellHeight <= 0 {
		return ExportSidecar{}, fmt.Errorf("source cell height must be positive")
	}
	normalized := make([]SidecarVariant, 0, len(variants))
	seen := make(map[[2]int]bool, len(variants))
	for _, variant := range variants {
		shape, ok := ParseShape(variant.Shape)
		if !ok {
			return ExportSidecar{}, fmt.Errorf("invalid sidecar shape %q", variant.Shape)
		}
		if variant.Col < 0 || variant.Col >= 4 {
			return ExportSidecar{}, fmt.Errorf("sidecar variant column %d is outside 0..3", variant.Col)
		}
		if variant.Row < 4 {
			return ExportSidecar{}, fmt.Errorf("sidecar variant row %d must be at least 4", variant.Row)
		}
		if shape == MaskNone {
			continue
		}
		key := [2]int{variant.Col, variant.Row}
		if seen[key] {
			return ExportSidecar{}, fmt.Errorf(
				"duplicate sidecar variant at col %d, row %d",
				variant.Col,
				variant.Row,
			)
		}
		seen[key] = true
		normalized = append(normalized, SidecarVariant{
			Name:  strings.TrimSpace(variant.Name),
			Shape: shape.String(),
			Col:   variant.Col,
			Row:   variant.Row,
		})
	}
	sort.SliceStable(normalized, func(left, right int) bool {
		if normalized[left].Row != normalized[right].Row {
			return normalized[left].Row < normalized[right].Row
		}
		return normalized[left].Col < normalized[right].Col
	})
	return ExportSidecar{
		Version:    1,
		Image:      filepath.Base(imagePath),
		TileSize:   preset.TileSize,
		CellWidth:  preset.Material.CellWidth,
		CellHeight: preset.Material.CellHeight,
		OriginX:    preset.Material.OriginX,
		OriginY:    preset.Material.OriginY,
		Variants:   normalized,
	}, nil
}

// WriteSidecar writes sidecar metadata as indented JSON.
func WriteSidecar(path string, sidecar ExportSidecar) error {
	data, err := EncodeSidecar(sidecar)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write sidecar: %w", err)
	}
	return nil
}

// EncodeSidecar encodes sidecar metadata as indented JSON without a trailing
// newline.
func EncodeSidecar(sidecar ExportSidecar) ([]byte, error) {
	data, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode sidecar: %w", err)
	}
	return data, nil
}

// ParseSidecar decodes sidecar metadata.
func ParseSidecar(data []byte) (ExportSidecar, error) {
	var sidecar ExportSidecar
	if err := json.Unmarshal(data, &sidecar); err != nil {
		return ExportSidecar{}, fmt.Errorf("decode sidecar: %w", err)
	}
	return sidecar, nil
}
