package autotile_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

func TestBuildSidecarVariants(t *testing.T) {
	preset := autotile.PresetFile{
		Version:  autotile.PresetVersion,
		TileSize: 16,
		Material: autotile.MaterialPreset{
			Name:       "variants",
			CellWidth:  16,
			CellHeight: 16,
			OriginX:    8,
			OriginY:    16,
		},
	}
	sidecar, err := autotile.BuildSidecar("assets/generated.png", preset, image.NewNRGBA(image.Rect(0, 0, 64, 96)))
	if err != nil {
		t.Fatal(err)
	}
	if sidecar.Version != 1 || sidecar.Image != "generated.png" {
		t.Fatalf("sidecar header = %#v", sidecar)
	}
	want := []autotile.SidecarVariant{
		{Shape: "outer_bl", Col: 0, Row: 4},
		{Shape: "right_edge", Col: 1, Row: 4},
		{Shape: "inner_bl", Col: 2, Row: 4},
		{Shape: "bottom_edge", Col: 3, Row: 4},
		{Shape: "diagonal_tl_br", Col: 0, Row: 5},
		{Shape: "inner_br", Col: 1, Row: 5},
		{Shape: "full", Col: 2, Row: 5},
		{Shape: "inner_tl", Col: 3, Row: 5},
	}
	if len(sidecar.Variants) != len(want) {
		t.Fatalf("variants = %#v, want %#v", sidecar.Variants, want)
	}
	for index := range want {
		if sidecar.Variants[index] != want[index] {
			t.Fatalf("variant %d = %#v, want %#v", index, sidecar.Variants[index], want[index])
		}
	}
	if data, err := json.Marshal(sidecar); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(string(data), `"variants":[{`) {
		t.Fatalf("variants did not marshal as a non-nil array: %s", data)
	}
}

func TestBuildSidecarFromVariants(t *testing.T) {
	preset := autotile.PresetFile{
		Version:  autotile.PresetVersion,
		TileSize: 16,
		Material: autotile.MaterialPreset{
			CellWidth:  16,
			CellHeight: 16,
			OriginX:    8,
			OriginY:    16,
		},
	}
	sidecar, err := autotile.BuildSidecarFromVariants("assets/material.png", preset, []autotile.SidecarVariant{
		{Shape: "full", Col: 2, Row: 5},
		{Shape: "none", Col: 1, Row: 4},
		{Name: "  Moss  ", Shape: "outer_bl", Col: 0, Row: 4},
		{Shape: "right_edge", Col: 1, Row: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []autotile.SidecarVariant{
		{Name: "Moss", Shape: "outer_bl", Col: 0, Row: 4},
		{Shape: "right_edge", Col: 1, Row: 4},
		{Shape: "full", Col: 2, Row: 5},
	}
	if sidecar.Image != "material.png" || len(sidecar.Variants) != len(want) {
		t.Fatalf("sidecar = %#v", sidecar)
	}
	for index := range want {
		if sidecar.Variants[index] != want[index] {
			t.Fatalf("variant %d = %#v, want %#v", index, sidecar.Variants[index], want[index])
		}
	}
	if data, err := json.Marshal(sidecar); err != nil {
		t.Fatal(err)
	} else {
		if !strings.Contains(string(data), `"name":"Moss"`) {
			t.Fatalf("sidecar did not preserve the variant name: %s", data)
		}
		if strings.Contains(string(data), `"name":""`) {
			t.Fatalf("sidecar emitted an empty variant name: %s", data)
		}
	}
	if _, err := autotile.BuildSidecarFromVariants("out.png", preset, []autotile.SidecarVariant{
		{Shape: "not_a_shape", Col: 0, Row: 4},
	}); err == nil {
		t.Fatal("invalid shape accepted")
	}
	if _, err := autotile.BuildSidecarFromVariants("out.png", preset, []autotile.SidecarVariant{
		{Shape: "full", Col: 0, Row: 4},
		{Shape: "outer_bl", Col: 0, Row: 4},
	}); err == nil {
		t.Fatal("duplicate cell accepted")
	}
}

func TestBuildSidecarOmitsNone(t *testing.T) {
	preset := autotile.PresetFile{
		TileSize: 16,
		Material: autotile.MaterialPreset{CellWidth: 16, CellHeight: 16, OriginX: 8, OriginY: 16},
	}
	// Seven rows exercise row 7, whose canonical row%4 shape is "none".
	sidecar, err := autotile.BuildSidecar("out.png", preset, image.NewNRGBA(image.Rect(0, 0, 64, 112)))
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range sidecar.Variants {
		if variant.Shape == "none" {
			t.Fatalf("sidecar includes none: %#v", sidecar.Variants)
		}
	}
}

func TestBuildSidecarNoVariants(t *testing.T) {
	preset := autotile.PresetFile{
		TileSize: 16,
		Material: autotile.MaterialPreset{
			CellWidth:  16,
			CellHeight: 16,
			OriginX:    8,
			OriginY:    16,
		},
	}
	sidecar, err := autotile.BuildSidecar("out.png", preset, image.NewNRGBA(image.Rect(0, 0, 64, 64)))
	if err != nil {
		t.Fatal(err)
	}
	if len(sidecar.Variants) != 0 || sidecar.Variants == nil {
		t.Fatalf("variants = %#v, want empty non-nil slice", sidecar.Variants)
	}
	if data, err := json.Marshal(sidecar); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(string(data), `"variants":[]`) {
		t.Fatalf("empty variants JSON = %s", data)
	}
}

func TestBuildSidecarErrors(t *testing.T) {
	preset := autotile.PresetFile{Material: autotile.MaterialPreset{CellHeight: 16}}
	if _, err := autotile.BuildSidecar("out.png", preset, nil); err == nil {
		t.Fatal("BuildSidecar accepted a nil image")
	}
	preset.Material.CellHeight = 0
	if _, err := autotile.BuildSidecar("out.png", preset, image.NewNRGBA(image.Rect(0, 0, 64, 64))); err == nil {
		t.Fatal("BuildSidecar accepted zero cell height")
	}
}

func TestWriteSidecar(t *testing.T) {
	sidecar := autotile.ExportSidecar{
		Version:    1,
		Image:      "out.png",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 16,
		OriginX:    8,
		OriginY:    16,
		Variants:   []autotile.SidecarVariant{},
	}
	path := filepath.Join(t.TempDir(), "out.autotile.json")
	if err := autotile.WriteSidecar(path, sidecar); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Fatalf("sidecar bytes = %s, want %s", data, want)
	}
	if bytes.HasSuffix(data, []byte("\n")) {
		t.Fatalf("sidecar unexpectedly has a trailing newline")
	}
}

func TestWriteImageRoundTrip(t *testing.T) {
	source := presetAtlas(32, 32)
	directory := t.TempDir()
	pngPath := filepath.Join(directory, "out.png")
	if err := autotile.WriteImage(pngPath, source); err != nil {
		t.Fatal(err)
	}
	pngImage, err := loadPNG(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hashImage(pngImage), hashImage(source); got != want {
		t.Fatalf("png hash = %s, want %s", got, want)
	}
}

func TestLoadImage(t *testing.T) {
	source, err := autotile.LoadImage("../assets/masks/basic-mask.png")
	if err != nil {
		t.Fatal(err)
	}
	if source.Bounds().Dx() != 64 || source.Bounds().Dy() != 64 {
		t.Fatalf("loaded image = %v", source.Bounds())
	}
	pngSource, err := autotile.LoadPNG("../assets/masks/basic-mask.png")
	if err != nil {
		t.Fatal(err)
	}
	if pngSource.Bounds() != source.Bounds() {
		t.Fatalf("LoadPNG bounds = %v, LoadImage bounds = %v", pngSource.Bounds(), source.Bounds())
	}
	if _, err := autotile.LoadImage("../assets/masks/missing.png"); err == nil {
		t.Fatal("LoadImage accepted a missing file")
	}
	if _, err := autotile.LoadPNG("../assets/layouts/rpg-maker-a2-2x3.json"); err == nil {
		t.Fatal("LoadPNG accepted a JSON file")
	}
}

func TestPresetAtlasImageTypes(t *testing.T) {
	// Exercise the premultiplied conversion with a non-NRGBA source as well.
	source := image.NewRGBA(image.Rect(0, 0, 2, 2))
	source.SetRGBA(0, 0, color.RGBA{R: 128, G: 64, B: 32, A: 128})
	preset := autotile.MaterialPreset{
		CellWidth:  2,
		CellHeight: 2,
		OriginX:    1,
		OriginY:    2,
		Tiles:      [16]int{0},
	}
	texture, err := preset.BuildSourceTexture(source, 1)
	if err != nil {
		t.Fatal(err)
	}
	if texture.Bounds().Dx() != 8 || texture.Bounds().Dy() != 8 {
		t.Fatalf("texture bounds = %v", texture.Bounds())
	}
}
