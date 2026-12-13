package autotile_test

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

func TestPresetVersionCompatibility(t *testing.T) {
	version3 := `{
  "version": 3,
  "atlas": "atlas.png",
  "tileSize": 16,
  "material": {
    "name": "old",
    "cellWidth": 16,
    "cellHeight": 16,
    "originX": 8,
    "originY": 16,
    "tiles": [-1,-1,-1,-1,-1,-1,-1,-1,-1,-1,-1,-1,-1,-1,-1,-1]
  }
}`
	directory := t.TempDir()
	path := filepath.Join(directory, "preset.json")
	if err := os.WriteFile(path, []byte(version3), 0o644); err != nil {
		t.Fatal(err)
	}
	preset, err := autotile.LoadPresetFile(path)
	if err != nil {
		t.Fatalf("LoadPresetFile version 3: %v", err)
	}
	if preset.Version != 3 || preset.Material.Name != "old" {
		t.Fatalf("loaded preset = %#v", preset)
	}

	preset.Version = autotile.PresetVersion
	if err := autotile.SavePresetFile(filepath.Join(directory, "nested", "saved.json"), preset); err != nil {
		t.Fatalf("SavePresetFile: %v", err)
	}
	saved, err := autotile.LoadPresetFile(filepath.Join(directory, "nested", "saved.json"))
	if err != nil {
		t.Fatalf("reload saved preset: %v", err)
	}
	if saved.Version != autotile.PresetVersion {
		t.Fatalf("saved version = %d, want %d", saved.Version, autotile.PresetVersion)
	}

	invalid := `{"version":2}`
	if err := os.WriteFile(path, []byte(invalid), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := autotile.LoadPresetFile(path); err == nil || !strings.Contains(err.Error(), "unsupported preset version") {
		t.Fatalf("invalid version error = %v", err)
	}
	if _, err := autotile.LoadPresetFile(filepath.Join(directory, "missing.json")); err == nil {
		t.Fatal("LoadPresetFile accepted a missing file")
	}
}

func TestNewPresetFile(t *testing.T) {
	preset := autotile.NewPresetFile("Grass", 16)
	if preset.Version != autotile.PresetVersion || preset.TileSize != 16 {
		t.Fatalf("preset header = %#v", preset)
	}
	if preset.Material.Name != "Grass" || preset.Material.CellWidth != 16 || preset.Material.CellHeight != 16 {
		t.Fatalf("material = %#v", preset.Material)
	}
	if preset.Material.OriginX != 8 || preset.Material.OriginY != 16 {
		t.Fatalf("origin = %d,%d", preset.Material.OriginX, preset.Material.OriginY)
	}
	for index, tile := range preset.Material.Tiles {
		if tile != -1 {
			t.Fatalf("tile %d = %d, want -1", index, tile)
		}
	}
}

func TestPresetValidate(t *testing.T) {
	valid := autotile.NewMaterialPreset("valid", 16)
	if err := valid.Validate(16); err != nil {
		t.Fatalf("valid preset: %v", err)
	}
	invalid := valid
	invalid.OriginY = 8
	if err := invalid.Validate(16); err == nil || !strings.Contains(err.Error(), "origin Y") {
		t.Fatalf("invalid origin error = %v", err)
	}
}

func TestBuildSourceTextureBaselines(t *testing.T) {
	cases := []struct {
		name     string
		atlas    image.Image
		preset   autotile.MaterialPreset
		width    int
		height   int
		wantHash string
	}{
		{
			name:  "all_tiles_16x16",
			atlas: presetAtlas(64, 64),
			preset: autotile.MaterialPreset{
				Name:       "all tiles",
				CellWidth:  16,
				CellHeight: 16,
				OriginX:    8,
				OriginY:    16,
				Tiles:      [16]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			},
			width:    64,
			height:   64,
			wantHash: "39a43505333ca93e5d47c0f5d9b0295809d36f3c7834c59cc4f4fcefe16cfd45",
		},
		{
			name:  "sparse_tiles_16x16",
			atlas: presetAtlas(64, 64),
			preset: autotile.MaterialPreset{
				Name:       "sparse",
				CellWidth:  16,
				CellHeight: 16,
				OriginX:    8,
				OriginY:    16,
				Tiles:      [16]int{0, -1, 3, 99, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			},
			width:    64,
			height:   64,
			wantHash: "f65ce8663017a22900e3049f24e7fa6d767151c5d0525058c8539e366a478594",
		},
		{
			name:  "tall_16x32",
			atlas: presetAtlas(64, 128),
			preset: autotile.MaterialPreset{
				Name:       "tall",
				CellWidth:  16,
				CellHeight: 32,
				OriginX:    8,
				OriginY:    32,
				Tiles:      [16]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			},
			width:    64,
			height:   128,
			wantHash: "4cd1b635ce7bde1b486cd77afafc187f4c7bdf01c71329cfd813ab36dee41a68",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			atlasCols := tc.atlas.Bounds().Dx() / tc.preset.CellWidth
			source, err := tc.preset.BuildSourceTexture(tc.atlas, atlasCols)
			if err != nil {
				t.Fatalf("BuildSourceTexture: %v", err)
			}
			if source.Bounds().Dx() != tc.width || source.Bounds().Dy() != tc.height {
				t.Fatalf("texture %v, want %dx%d", source.Bounds(), tc.width, tc.height)
			}
			if got := hashImage(source); got != tc.wantHash {
				t.Fatalf("texture hash = %s, want %s", got, tc.wantHash)
			}
		})
	}
}

func TestBuildSourceTextureErrors(t *testing.T) {
	preset := autotile.NewMaterialPreset("test", 16)
	if _, err := preset.BuildSourceTexture(nil, 4); err == nil {
		t.Fatal("BuildSourceTexture accepted a nil atlas")
	}
	preset.CellWidth = 0
	if _, err := preset.BuildSourceTexture(image.NewNRGBA(image.Rect(0, 0, 16, 16)), 1); err == nil {
		t.Fatal("BuildSourceTexture accepted zero cell width")
	}
}

func TestPresetJSONShape(t *testing.T) {
	preset := autotile.NewPresetFile("shape", 16)
	data, err := json.Marshal(preset)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"version":4`, `"atlas":""`, `"tileSize":16`, `"material"`, `"tiles"`} {
		if !strings.Contains(string(data), field) {
			t.Fatalf("preset JSON missing %s: %s", field, data)
		}
	}
}

func presetAtlas(width, height int) *image.NRGBA {
	atlas := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			atlas.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x*37 + y*11) % 251),
				G: uint8((x*13 + y*29) % 253),
				B: uint8((x*7 + y*17) % 255),
				A: uint8(64 + (x*3+y*5)%192),
			})
		}
	}
	return atlas
}
