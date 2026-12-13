package autotile_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

type generatorBaseline struct {
	hash           string
	pngSidecarHash string
	width          int
	height         int
	variants       int
}

var generatorBaselines = map[string]generatorBaseline{
	"basic_tile0": {
		hash:           "aa099c39c19aa7d03195d9c9e7dcb130a3705b1f7148a3a7f087859c553c651d",
		pngSidecarHash: "f497d62aac091dfa4c438cfa3f738ea59988522f83932711506a935aa61ecf4d",
		width:          64,
		height:         64,
	},
	"variants_tile0": {
		hash:           "8d64ffe8ccf746db2525bc8da520c0da61d0f75f6973fe7cf6c1b5c123151557",
		pngSidecarHash: "8d800846814e4485c44e4030f88d9cb985d4a567ee25321325652c838a26f8b9",
		width:          64,
		height:         96,
		variants:       8,
	},
	"rock_tile0": {
		hash:           "f125227a0af9a2093ffc5782333b69fc390080701f6e173abbf8c434619e6a31",
		pngSidecarHash: "fa66debcbd8ae4daed1d969e6deae11da9726e2525c308f084749659f2d25937",
		width:          64,
		height:         64,
	},
	"alpha_probe": {
		hash:           "4c0d0bff79ab9d26913be1fa49facbf471a6eeedfa6a1833a688b5796e95330c",
		pngSidecarHash: "e879e9d42bd638518d8c5f2f2d4ddef539afa8b48a6de1a74553524d91dbdf1b",
		width:          64,
		height:         64,
	},
	"tall_16x32": {
		hash:           "b66bf8b4101173ed595b15d68dd27213bce419d9b5390b03424c9c69e4760409",
		pngSidecarHash: "fd47fbb0922eaa720bddb95f2f6ed260f72468d7660347e5c4441b68fe101783",
		width:          64,
		height:         128,
	},
	"odd_15x17": {
		hash:           "af84b921870f94770adf1ae12e821d38e85295e24664ea4c61a478e9261bd549",
		pngSidecarHash: "daf6b2bb373fdaf7060e7a0ebd568292abb4be4fec8806986c6fdf4f38e17b37",
		width:          60,
		height:         68,
	},
}

func TestGenerateBaselines(t *testing.T) {
	cases := []struct {
		name       string
		atlas      image.Image
		mask       image.Image
		tile       int
		cellWidth  int
		cellHeight int
		tileSize   int
		originX    int
		originY    int
	}{
		{"basic_tile0", loadTestPNG(t, "../assets/material/materials.png"), loadTestPNG(t, "../assets/masks/basic-mask.png"), 0, 16, 16, 16, 8, 16},
		{"variants_tile0", loadTestPNG(t, "../assets/material/materials.png"), loadTestPNG(t, "../assets/masks/grass-mask-with-variants.png"), 0, 16, 16, 16, 8, 16},
		{"rock_tile0", loadTestPNG(t, "../assets/material/materials.png"), loadTestPNG(t, "../assets/masks/rock-mask.png"), 0, 16, 16, 16, 8, 16},
		{"alpha_probe", generatorAlphaAtlas(16, 16), generatorAlphaMask(64, 64), 0, 16, 16, 16, 8, 16},
		{"tall_16x32", generatorAlphaAtlas(16, 32), generatorAlphaMask(64, 128), 0, 16, 32, 16, 8, 32},
		{"odd_15x17", generatorAlphaAtlas(15, 17), generatorAlphaMask(60, 68), 0, 15, 17, 15, 7, 17},
	}
	seen := make(map[string]bool, len(generatorBaselines))
	for _, tc := range cases {
		seen[tc.name] = true
		expected, ok := generatorBaselines[tc.name]
		if !ok {
			t.Fatalf("%s: no baseline", tc.name)
		}
		t.Run(tc.name, func(t *testing.T) {
			result, err := autotile.Generate(tc.atlas, tc.tile, tc.mask, autotile.GenerateOptions{
				CellWidth:  tc.cellWidth,
				CellHeight: tc.cellHeight,
			})
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}
			if result.Image.Bounds().Dx() != expected.width || result.Image.Bounds().Dy() != expected.height {
				t.Fatalf("output %v, want %dx%d", result.Image.Bounds(), expected.width, expected.height)
			}
			if got := hashImage(result.Image); got != expected.hash {
				t.Fatalf("pixels = %s, want %s", got, expected.hash)
			}
			if result.Rows != expected.height/tc.cellHeight {
				t.Fatalf("rows = %d, want %d", result.Rows, expected.height/tc.cellHeight)
			}

			preset := autotile.PresetFile{
				Version:  autotile.PresetVersion,
				TileSize: tc.tileSize,
				Material: autotile.MaterialPreset{
					Name:       tc.name,
					CellWidth:  tc.cellWidth,
					CellHeight: tc.cellHeight,
					OriginX:    tc.originX,
					OriginY:    tc.originY,
				},
			}
			pngSidecar, err := autotile.BuildSidecar(tc.name+".png", preset, result.Image)
			if err != nil {
				t.Fatalf("BuildSidecar png: %v", err)
			}
			if got := sidecarHash(t, pngSidecar); got != expected.pngSidecarHash {
				t.Fatalf("png sidecar = %s, want %s", got, expected.pngSidecarHash)
			}
			if len(pngSidecar.Variants) != expected.variants {
				t.Fatalf("png variants = %d, want %d", len(pngSidecar.Variants), expected.variants)
			}
			writeAndVerifyImage(t, tc.name, expected.hash, result.Image)
		})
	}
	for name := range generatorBaselines {
		if !seen[name] {
			t.Fatalf("generator baseline %q was not exercised", name)
		}
	}
}

func TestGenerateVariantTileOverride(t *testing.T) {
	atlas := image.NewNRGBA(image.Rect(0, 0, 32, 16))
	red := color.NRGBA{R: 255, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	for y := range 16 {
		for x := range 32 {
			if x < 16 {
				atlas.SetNRGBA(x, y, red)
			} else {
				atlas.SetNRGBA(x, y, blue)
			}
		}
	}
	mask := image.NewNRGBA(image.Rect(0, 0, 64, 80))
	for y := range 80 {
		for x := range 64 {
			mask.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}

	result, err := autotile.Generate(atlas, 0, mask, autotile.GenerateOptions{
		CellWidth:     16,
		CellHeight:    16,
		TileOverrides: map[int]int{16: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Image.NRGBAAt(0, 64); got != blue {
		t.Fatalf("variant tile pixel = %#v, want %#v", got, blue)
	}
	if got := result.Image.NRGBAAt(0, 0); got != red {
		t.Fatalf("canonical tile pixel = %#v, want %#v", got, red)
	}

	if _, err := autotile.Generate(atlas, 0, mask, autotile.GenerateOptions{
		CellWidth:     16,
		CellHeight:    16,
		TileOverrides: map[int]int{80: 1},
	}); err == nil || !strings.Contains(err.Error(), "outside the mask") {
		t.Fatalf("bad override index error = %v", err)
	}
	if _, err := autotile.Generate(atlas, 0, mask, autotile.GenerateOptions{
		CellWidth:     16,
		CellHeight:    16,
		TileOverrides: map[int]int{16: 2},
	}); err == nil || !strings.Contains(err.Error(), "outside the 2x1 atlas grid") {
		t.Fatalf("bad override tile error = %v", err)
	}
}

func TestGenerateVariantTransforms(t *testing.T) {
	const cell = 4
	atlas := image.NewNRGBA(image.Rect(0, 0, 4*cell, cell))
	pattern := func(x, y int) color.NRGBA {
		return color.NRGBA{R: uint8(10 + x*50), G: uint8(20 + y*50), B: 0x40, A: 255}
	}
	for y := range cell {
		for x := range cell {
			atlas.SetNRGBA(x, y, color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 255})
			atlas.SetNRGBA(cell+x, y, pattern(x, y))
			atlas.SetNRGBA(2*cell+x, y, pattern(y, cell-1-x))
			atlas.SetNRGBA(3*cell+x, y, pattern(cell-1-x, y))
		}
	}
	mask := image.NewNRGBA(image.Rect(0, 0, 4*cell, 5*cell))
	for y := range 5 * cell {
		for x := range 4 * cell {
			mask.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	generate := func(options autotile.GenerateOptions) *image.NRGBA {
		t.Helper()
		options.CellWidth = cell
		options.CellHeight = cell
		result, err := autotile.Generate(atlas, 0, mask, options)
		if err != nil {
			t.Fatal(err)
		}
		return result.Image
	}
	assertVariantCellEqual := func(want, got *image.NRGBA) {
		t.Helper()
		for y := 4 * cell; y < 5*cell; y++ {
			for x := range cell {
				if want.NRGBAAt(x, y) != got.NRGBAAt(x, y) {
					t.Fatalf("variant pixel %d,%d = %#v, want %#v", x, y, got.NRGBAAt(x, y), want.NRGBAAt(x, y))
				}
			}
		}
	}

	rotated := generate(autotile.GenerateOptions{
		TileOverrides:     map[int]int{16: 1},
		RotationOverrides: map[int]int{16: 90},
	})
	preRotated := generate(autotile.GenerateOptions{TileOverrides: map[int]int{16: 2}})
	assertVariantCellEqual(rotated, preRotated)

	flipped := generate(autotile.GenerateOptions{
		TileOverrides: map[int]int{16: 1},
		FlipOverrides: map[int]bool{16: true},
	})
	preFlipped := generate(autotile.GenerateOptions{TileOverrides: map[int]int{16: 3}})
	assertVariantCellEqual(flipped, preFlipped)
}

func TestGenerateMultipliesMaskColor(t *testing.T) {
	atlas := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	mask := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	atlasColor := color.NRGBA{R: 200, G: 160, B: 120, A: 255}
	maskColor := color.NRGBA{R: 128, G: 128, B: 128, A: 255}
	for y := range 16 {
		for x := range 16 {
			atlas.SetNRGBA(x, y, atlasColor)
		}
	}
	for y := range 64 {
		for x := range 64 {
			mask.SetNRGBA(x, y, maskColor)
		}
	}

	result, err := autotile.Generate(atlas, 0, mask, autotile.GenerateOptions{CellWidth: 16, CellHeight: 16})
	if err != nil {
		t.Fatal(err)
	}
	want := color.NRGBA{R: 100, G: 80, B: 60, A: 255}
	if got := result.Image.NRGBAAt(0, 0); got != want {
		t.Fatalf("gray-masked pixel = %#v, want %#v", got, want)
	}
}

func TestGenerateErrors(t *testing.T) {
	atlas := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	mask := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	options := autotile.GenerateOptions{CellWidth: 16, CellHeight: 16}
	if _, err := autotile.Generate(nil, 0, mask, options); err == nil {
		t.Fatal("Generate accepted a nil atlas")
	}
	if _, err := autotile.Generate(atlas, 0, nil, options); err == nil {
		t.Fatal("Generate accepted a nil mask")
	}
	if _, err := autotile.Generate(atlas, 1, mask, options); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("tile bounds error = %v", err)
	}
	if _, err := autotile.Generate(atlas, 0, image.NewNRGBA(image.Rect(0, 0, 48, 64)), options); err == nil || !strings.Contains(err.Error(), "64 pixels wide") {
		t.Fatalf("mask width error = %v", err)
	}
	if _, err := autotile.Generate(atlas, 0, image.NewNRGBA(image.Rect(0, 0, 64, 32)), options); err == nil || !strings.Contains(err.Error(), "at least 64") {
		t.Fatalf("mask height error = %v", err)
	}
	if _, err := autotile.Generate(atlas, 0, mask, autotile.GenerateOptions{CellWidth: 0, CellHeight: 0}); err == nil {
		t.Fatal("Generate accepted zero cell geometry")
	}
}

func TestGenerateTallQuadrantOrdering(t *testing.T) {
	atlas := image.NewNRGBA(image.Rect(0, 0, 16, 32))
	for y := range 32 {
		for x := range 16 {
			atlas.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 0x40, A: 0xff})
		}
	}
	mask := image.NewNRGBA(image.Rect(0, 0, 64, 128))
	for y := range 128 {
		for x := range 64 {
			mask.SetNRGBA(x, y, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		}
	}
	result, err := autotile.Generate(atlas, 0, mask, autotile.GenerateOptions{CellWidth: 16, CellHeight: 32})
	if err != nil {
		t.Fatal(err)
	}
	if result.Rows != 4 || result.Image.Bounds().Dx() != 64 || result.Image.Bounds().Dy() != 128 {
		t.Fatalf("result = %v rows %d", result.Image.Bounds(), result.Rows)
	}
	// Output cell 0 occupies canonical source cell (0,3); its top-left quadrant
	// comes from atlas quadrant (8,16).
	got := result.Image.NRGBAAt(0, 3*32)
	want := atlas.NRGBAAt(8, 16)
	if got != want {
		t.Fatalf("top-left quadrant = %#v, want %#v", got, want)
	}
}

func writeAndVerifyImage(t *testing.T, name, expectedHash string, source image.Image) {
	t.Helper()
	directory := t.TempDir()
	pngPath := filepath.Join(directory, name+".png")
	if err := autotile.WriteImage(pngPath, source); err != nil {
		t.Fatalf("WriteImage png: %v", err)
	}
	pngImage, err := loadPNG(pngPath)
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	if got := hashImage(pngImage); got != expectedHash {
		t.Fatalf("png pixels = %s, want %s", got, expectedHash)
	}
}

func sidecarHash(t *testing.T, sidecar autotile.ExportSidecar) string {
	t.Helper()
	data, err := json.MarshalIndent(sidecar, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func loadTestPNG(t *testing.T, path string) image.Image {
	t.Helper()
	source, err := loadPNG(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return source
}

func generatorAlphaAtlas(width, height int) *image.NRGBA {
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

func generatorAlphaMask(width, height int) *image.NRGBA {
	mask := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			mask.SetNRGBA(x, y, color.NRGBA{
				R: 255,
				G: 255,
				B: 255,
				A: uint8((x*11 + y*17) % 256),
			})
		}
	}
	return mask
}
