package autotile_test

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

type baselineCase struct {
	hash       string
	width      int
	height     int
	unresolved []int
}

var conversionBaselines = map[string]baselineCase{
	"synthetic_dual-grid-4x4.json":                                          {hash: "b78d8ce098acdd186a50a6fd81da716eba88bf0c27b841cb495056fa2fba5c41", width: 64, height: 64},
	"synthetic_region1_dual-grid-4x4.json":                                  {hash: "d591069b98622ee45a08ec593c8a43e24c220b27a202c8c1aebac322a03f0116", width: 64, height: 64},
	"synthetic_blob-47-8x6.json":                                            {hash: "371e5a1b2023c867fa5f29facb4f12aac24455c0fef6c273baf92958204fbced", width: 64, height: 64},
	"synthetic_region1_blob-47-8x6.json":                                    {hash: "c7ea29e8a185b7eb6069d7b0b4ab429deef5a7113415259d682547974b2b54fc", width: 64, height: 64},
	"synthetic_gamemaker-47-8x6.json":                                       {hash: "5847c3b4a9930d268f6d60536c36e467f809dd422ecbfd2a65d16bf77be3a530", width: 64, height: 64},
	"synthetic_region1_gamemaker-47-8x6.json":                               {hash: "73aac843d9646488a30b1cf06df87eadfedb6566adf7d4e09a4f5dd8bf58871b", width: 64, height: 64},
	"synthetic_godot-47-12x4.json":                                          {hash: "ae437b745f02b73c4dc73929443186b15233ea421ad615b1082e05bb0ef992bb", width: 64, height: 64},
	"synthetic_region1_godot-47-12x4.json":                                  {hash: "0fea8617ce7d8032c3a50da839d85a07ab76d4c39657448aba4b00b9e76bad60", width: 64, height: 64},
	"synthetic_rpg-maker-a2-2x3.json":                                       {hash: "1e3f24bd60e037e322dd82097342df18e7c57bf01597b2c19aff461cd632c88e", width: 64, height: 64},
	"synthetic_region1_rpg-maker-a2-2x3.json":                               {hash: "1fe5d8a0f41543252411684315b6193cf44643ddf639f8b2575ba63f76f10eda", width: 64, height: 64},
	"synthetic_wang-16-4x4.json":                                            {hash: "e1fb69166d550250e68fe916496c07b0740d41570b5fd3800135074f5f2ced5b", width: 64, height: 64},
	"synthetic_region1_wang-16-4x4.json":                                    {hash: "0fa33e36e01c855f2cb735aaef11c5938752bcadbdf9eac6fbc7037282393311", width: 64, height: 64},
	"fixture_rpg-maker-a2-2x3.json_rpg-maker-a2-2x3.png":                    {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"fixture_dual-grid-4x4.json_dual-grid-4x4.png":                          {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"fixture_wang-16-4x4.json_wang-16-4x4.png":                              {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"fixture_godot-47-12x4.json_godot-47-12x4.png":                          {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"fixture_gamemaker-47-8x6.json_gamemaker-47-8x6.png":                    {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"fixture_blob-47-8x6.json_blob-47-8x6.png":                              {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"fixture_rpg-maker-a2-2x3.json_rpg-maker-a2-2x3.png_custom_placeholder": {hash: "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e", width: 64, height: 64},
	"synthetic_transforms":                                                  {hash: "fcd2d34ba121488a5a2582b304b0c007fec267a98feb202c22f2f4b89ac7915e", width: 64, height: 64},
	"synthetic_unresolved":                                                  {hash: "04061765ea8429d45330786f604cabb0584b2d12bd774b3a9881e6ea47efaacb", width: 64, height: 128, unresolved: []int{5}},
	"synthetic_unresolved_custom_placeholder":                               {hash: "7b3e9866ae1be138d1bc810a94f5dd22db8f34583828a4ea14d3a5fcbe20668e", width: 64, height: 128, unresolved: []int{5}},
}

func TestConvertBaselines(t *testing.T) {
	magenta := color.NRGBA{R: 255, G: 0, B: 255, A: 255}
	seen := make(map[string]bool, len(conversionBaselines))
	run := func(name string, layout autotile.Layout, source image.Image, region image.Point, placeholder color.NRGBA) {
		seen[name] = true
		runConversionCase(t, name, layout, source, region, placeholder)
	}

	layoutPaths, err := filepath.Glob("../assets/layouts/*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, layoutPath := range layoutPaths {
		layout, err := autotile.LoadLayout(layoutPath)
		if err != nil {
			t.Fatalf("%s: %v", layoutPath, err)
		}
		base := filepath.Base(layoutPath)
		run("synthetic_"+base, layout, syntheticSource(layout, 0), image.Point{}, magenta)
		run("synthetic_region1_"+base, layout, syntheticSource(layout, 1), image.Pt(1, 1), magenta)
	}

	fixtures := []struct {
		name        string
		layout      string
		source      string
		placeholder color.NRGBA
	}{
		{"fixture_rpg-maker-a2-2x3.json_rpg-maker-a2-2x3.png", "rpg-maker-a2-2x3.json", "../assets/textures/rpg-maker-a2-2x3.png", magenta},
		{"fixture_dual-grid-4x4.json_dual-grid-4x4.png", "dual-grid-4x4.json", "../assets/textures/dual-grid-4x4.png", magenta},
		{"fixture_wang-16-4x4.json_wang-16-4x4.png", "wang-16-4x4.json", "../assets/textures/wang-16-4x4.png", magenta},
		{"fixture_godot-47-12x4.json_godot-47-12x4.png", "godot-47-12x4.json", "../assets/textures/godot-47-12x4.png", magenta},
		{"fixture_gamemaker-47-8x6.json_gamemaker-47-8x6.png", "gamemaker-47-8x6.json", "../assets/textures/gamemaker-47-8x6.png", magenta},
		{"fixture_blob-47-8x6.json_blob-47-8x6.png", "blob-47-8x6.json", "../assets/textures/blob-47-8x6.png", magenta},
		{"fixture_rpg-maker-a2-2x3.json_rpg-maker-a2-2x3.png_custom_placeholder", "rpg-maker-a2-2x3.json", "../assets/textures/rpg-maker-a2-2x3.png", color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x78}},
	}
	for _, fixture := range fixtures {
		layout, err := autotile.LoadLayout(filepath.Join("../assets/layouts", fixture.layout))
		if err != nil {
			t.Fatalf("%s: %v", fixture.name, err)
		}
		source, err := loadPNG(fixture.source)
		if err != nil {
			t.Fatalf("%s: %v", fixture.name, err)
		}
		run(fixture.name, layout, source, image.Point{}, fixture.placeholder)
	}

	transformLayout := autotile.Layout{
		Version:    1,
		Name:       "Stage 0 transforms",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 16,
		Columns:    4,
		Rows:       4,
		Cells:      make([]autotile.Cell, 16),
	}
	for slot := range 16 {
		transformLayout.Cells[slot] = autotile.Cell{
			&autotile.Quadrant{X: 0, Y: 0, Rotation: 90, Flipped: true},
			&autotile.Quadrant{X: 1, Y: 0, Rotation: 180},
			&autotile.Quadrant{X: 0, Y: 1, Rotation: 270, Flipped: true},
			&autotile.Quadrant{X: 1, Y: 1, Flipped: true},
		}
	}
	run("synthetic_transforms", transformLayout, syntheticSource(transformLayout, 1), image.Pt(1, 1), magenta)

	unresolvedLayout := autotile.Layout{
		Version:    1,
		Name:       "Stage 0 unresolved",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 32,
		Columns:    2,
		Rows:       2,
		Cells:      make([]autotile.Cell, 32),
	}
	for slot := range 16 {
		for segment := range 2 {
			cell := &unresolvedLayout.Cells[slot*2+segment]
			for quadrant := range 4 {
				cell.SetQuadrant(quadrant, &autotile.Quadrant{X: slot % 4, Y: slot / 4})
			}
		}
	}
	unresolvedLayout.Cells[5*2+1].SetQuadrant(0, nil)
	unresolvedLayout.Cells[3*2+0] = autotile.Cell{
		&autotile.Quadrant{Empty: true},
		&autotile.Quadrant{Empty: true},
		&autotile.Quadrant{Empty: true},
		&autotile.Quadrant{Empty: true},
	}
	unresolvedSource := syntheticSource(unresolvedLayout, 1)
	run("synthetic_unresolved", unresolvedLayout, unresolvedSource, image.Pt(1, 1), magenta)
	run("synthetic_unresolved_custom_placeholder", unresolvedLayout, unresolvedSource, image.Pt(1, 1), color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x78})

	for name := range conversionBaselines {
		if !seen[name] {
			t.Fatalf("baseline case %q was not exercised", name)
		}
	}
}

func runConversionCase(t *testing.T, name string, layout autotile.Layout, source image.Image, region image.Point, placeholder color.NRGBA) {
	t.Helper()
	expected, ok := conversionBaselines[name]
	if !ok {
		t.Fatalf("%s: no baseline hash", name)
	}
	result, err := autotile.Convert(source, layout, autotile.Options{Region: region, Placeholder: placeholder})
	if err != nil {
		t.Fatalf("%s: Convert: %v", name, err)
	}
	if result.Image.Bounds().Dx() != expected.width || result.Image.Bounds().Dy() != expected.height {
		t.Fatalf("%s: output %v, want %dx%d", name, result.Image.Bounds(), expected.width, expected.height)
	}
	if got := hashImage(result.Image); got != expected.hash {
		t.Fatalf("%s: pixels = %s, want %s", name, got, expected.hash)
	}
	if !slices.Equal(result.Unresolved, expected.unresolved) {
		t.Fatalf("%s: unresolved = %v, want %v", name, result.Unresolved, expected.unresolved)
	}
}

func TestConvertVariantRows(t *testing.T) {
	layout := testLayout()
	layout.VariantRows = testVariantRows()
	source := syntheticSource(layout, 0)
	result, err := autotile.Convert(source, layout, autotile.Options{
		Placeholder: color.NRGBA{R: 255, A: 255},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Image.Bounds().Dy() != 80 {
		t.Fatalf("output height = %d, want 80", result.Image.Bounds().Dy())
	}
	if len(result.Unresolved) != 0 {
		t.Fatalf("unresolved = %v, want none", result.Unresolved)
	}
	if got, want := result.Image.At(0, 64), source.At(0, 0); got != want {
		t.Fatalf("variant top-left pixel = %v, want %v", got, want)
	}
	if got, want := result.Image.At(15, 79), source.At(15, 15); got != want {
		t.Fatalf("variant bottom-right pixel = %v, want %v", got, want)
	}
}

func TestConvertTallVariantRows(t *testing.T) {
	layout := testLayout()
	layout.CellHeight = 32
	layout.Cells = make([]autotile.Cell, 32)
	for slot := range 16 {
		for segment := range 2 {
			cell := &layout.Cells[slot*2+segment]
			cell.SetQuadrant(0, &autotile.Quadrant{X: slot % 4, Y: slot / 4})
			cell.SetQuadrant(1, &autotile.Quadrant{X: slot % 4, Y: slot / 4})
			cell.SetQuadrant(2, &autotile.Quadrant{X: slot % 4, Y: slot / 4})
			cell.SetQuadrant(3, &autotile.Quadrant{X: slot % 4, Y: slot / 4})
		}
	}
	cells := make([]autotile.VariantCell, 4)
	for col := range 4 {
		segments := make([]autotile.Cell, 2)
		for segment := range 2 {
			segments[segment].SetQuadrant(0, &autotile.Quadrant{X: 0, Y: 0})
			segments[segment].SetQuadrant(1, &autotile.Quadrant{X: 1, Y: 0})
			segments[segment].SetQuadrant(2, &autotile.Quadrant{X: 0, Y: 1})
			segments[segment].SetQuadrant(3, &autotile.Quadrant{X: 1, Y: 1})
		}
		cells[col] = autotile.VariantCell{Shape: "full", Segments: segments}
	}
	layout.VariantRows = []autotile.VariantRow{{Cells: cells}}
	source := syntheticSource(layout, 0)
	result, err := autotile.Convert(source, layout, autotile.Options{
		Placeholder: color.NRGBA{R: 255, A: 255},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Image.Bounds().Dy() != 160 {
		t.Fatalf("output height = %d, want 160", result.Image.Bounds().Dy())
	}
	if got, want := result.Image.At(0, 144), source.At(0, 0); got != want {
		t.Fatalf("tall variant segment pixel = %v, want %v", got, want)
	}
}

func TestConvertVariantUnresolved(t *testing.T) {
	layout := testLayout()
	layout.VariantRows = testVariantRows()
	layout.VariantRows[0].Cells[0].Segments[0][0] = nil
	placeholder := color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	result, err := autotile.Convert(syntheticSource(layout, 0), layout, autotile.Options{
		Placeholder: placeholder,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Unresolved, []int{16}) {
		t.Fatalf("unresolved = %v, want [16]", result.Unresolved)
	}
	if got := result.Image.At(0, 64); got != placeholder {
		t.Fatalf("variant placeholder pixel = %v, want %v", got, placeholder)
	}
}

func TestConvertErrors(t *testing.T) {
	magenta := color.NRGBA{R: 255, A: 255}
	layout := testLayout()

	if _, err := autotile.Convert(nil, layout, autotile.Options{Placeholder: magenta}); err == nil || !strings.Contains(err.Error(), "source image is nil") {
		t.Fatalf("nil source error = %v", err)
	}

	badLayout := layout
	badLayout.Version = 2
	if _, err := autotile.Convert(image.NewNRGBA(image.Rect(0, 0, 64, 64)), badLayout, autotile.Options{}); err == nil {
		t.Fatal("Convert accepted an invalid layout")
	}

	shortSource := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	if _, err := autotile.Convert(shortSource, layout, autotile.Options{}); err == nil || !strings.Contains(err.Error(), "exceeds image bounds") {
		t.Fatalf("out-of-bounds region error = %v", err)
	}

	missingSegments := layout
	missingSegments.CellHeight = 32
	if _, err := autotile.Convert(image.NewNRGBA(image.Rect(0, 0, 64, 128)), missingSegments, autotile.Options{}); err == nil || !strings.Contains(err.Error(), "expected 32") {
		t.Fatalf("segment count error = %v", err)
	}

	outside := layout
	outside.Cells[0][0] = &autotile.Quadrant{X: 100, Y: 0}
	if _, err := autotile.Convert(image.NewNRGBA(image.Rect(0, 0, 64, 64)), outside, autotile.Options{}); err == nil || !strings.Contains(err.Error(), "outside image bounds") {
		t.Fatalf("mapping bounds error = %v", err)
	}
}

func syntheticSource(layout autotile.Layout, padding int) *image.NRGBA {
	width := layout.Columns*layout.CellWidth + padding*layout.TileSize
	height := layout.Rows*layout.CellHeight + padding*layout.TileSize
	source := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			source.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x*37 + y*11) % 251),
				G: uint8((x*13 + y*29) % 253),
				B: uint8((x*7 + y*17) % 255),
				A: uint8(64 + (x*3+y*5)%192),
			})
		}
	}
	return source
}

func loadPNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return png.Decode(file)
}

func hashImage(source image.Image) string {
	hash := sha256.New()
	var pixel [8]byte
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			r, g, b, a := source.At(x, y).RGBA()
			binary.BigEndian.PutUint16(pixel[0:2], uint16(r))
			binary.BigEndian.PutUint16(pixel[2:4], uint16(g))
			binary.BigEndian.PutUint16(pixel[4:6], uint16(b))
			binary.BigEndian.PutUint16(pixel[6:8], uint16(a))
			hash.Write(pixel[:])
		}
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func ExampleConvert() {
	layout := testLayout()
	source := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	result, err := autotile.Convert(source, layout, autotile.Options{
		Placeholder: color.NRGBA{R: 255, A: 255},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%dx%d %d unresolved\n", result.Image.Bounds().Dx(), result.Image.Bounds().Dy(), len(result.Unresolved))
	// Output: 64x64 0 unresolved
}
