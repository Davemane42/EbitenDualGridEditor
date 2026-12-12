package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	dualgrid "github.com/davemane42/EbitenDualGrid"
	"github.com/kolesa-team/go-webp/v2/encoder"
	"github.com/kolesa-team/go-webp/v2/webp"
)

type sidecarVariant struct {
	Shape string `json:"shape"`
	Col   int    `json:"col"`
	Row   int    `json:"row"`
}

type exportSidecar struct {
	Version    int              `json:"version"`
	Image      string           `json:"image"`
	TileSize   int              `json:"tileSize"`
	CellWidth  int              `json:"cellWidth"`
	CellHeight int              `json:"cellHeight"`
	OriginX    int              `json:"originX"`
	OriginY    int              `json:"originY"`
	Variants   []sidecarVariant `json:"variants"`
}

func (e *editor) exportCurrent() {
	if e.currentTexture() == nil {
		e.status = "load an atlas before exporting"
		return
	}
	startPath, err := e.defaultExportPath()
	if err != nil {
		e.status = "export error: " + err.Error()
		return
	}
	e.openFilePickerMode("Export", startPath, []string{".png", ".webp"}, nil, true)
}

func (e *editor) defaultExportPath() (string, error) {
	if e.importMode {
		return e.importExportPath(), nil
	}
	if e.exportPath != "" {
		return e.exportPath, nil
	}
	presetPath, err := presetPathForName(e.currentPreset().Name)
	if err != nil {
		return "", err
	}
	baseName := strings.TrimSuffix(filepath.Base(presetPath), filepath.Ext(presetPath))
	return filepath.Join("assets", "data", "generated_"+baseName+"."+e.exportFormat), nil
}

func (e *editor) defaultExportName() string {
	path, err := e.defaultExportPath()
	if err != nil {
		return "material"
	}
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func (e *editor) exportTo(path, format string) {
	tex := e.currentTexture()
	if tex == nil {
		e.status = "load an atlas before exporting"
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		e.status = "export error: " + err.Error()
		return
	}
	if err := writeExportImage(path, format, tex); err != nil {
		e.status = "export error: " + err.Error()
		return
	}

	p := e.currentPreset()
	metadata := exportSidecar{
		Version:    1,
		Image:      filepath.Base(path),
		TileSize:   e.presetFile.TileSize,
		CellWidth:  p.CellWidth,
		CellHeight: p.CellHeight,
		OriginX:    p.OriginX,
		OriginY:    p.OriginY,
		Variants:   e.exportVariants(),
	}
	sidecarPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".autotile.json"
	if err := writeExportSidecar(sidecarPath, metadata); err != nil {
		e.status = "sidecar error: " + err.Error()
		return
	}
	e.exportPath = path
	e.exportFormat = format
	e.status = "exported " + path + " and " + sidecarPath
}

func (e *editor) exportVariants() []sidecarVariant {
	variants := []sidecarVariant{}
	texture := e.currentTexture()
	if texture == nil {
		return variants
	}
	cellHeight := e.currentPreset().CellHeight
	rows := texture.Bounds().Dy() / cellHeight
	for row := 4; row < rows; row++ {
		for col := range 4 {
			shape, ok := dualgrid.ShapeFromSourceCell(col, row%4)
			if !ok {
				continue
			}
			variants = append(variants, sidecarVariant{
				Shape: shape.String(),
				Col:   col,
				Row:   row,
			})
		}
	}
	return variants
}

func writeExportImage(path, format string, source image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	switch format {
	case "png":
		err = png.Encode(file, source)
	case "webp":
		var options *encoder.Options
		options, err = encoder.NewLosslessEncoderOptions(encoder.PresetDefault, 6)
		if err == nil {
			err = webp.Encode(file, source, options)
		}
	default:
		err = fmt.Errorf("unsupported image format %q", format)
	}
	if err != nil {
		if closeErr := file.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		return fmt.Errorf("encode %s: %w", format, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close image: %w", err)
	}
	return nil
}

func writeExportSidecar(path string, metadata exportSidecar) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("encode sidecar: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write sidecar: %w", err)
	}
	return nil
}
