package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

func TestRunRoot(t *testing.T) {
	code, stdout, stderr := runCLI()
	if code != 2 || stdout != "" || !strings.Contains(stderr, "Usage: autotile") {
		t.Fatalf("no args = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI("help")
	if code != 0 || !strings.Contains(stdout, "Commands:") || stderr != "" {
		t.Fatalf("help = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, _, stderr = runCLI("unknown")
	if code != 2 || !strings.Contains(stderr, "unknown command") {
		t.Fatalf("unknown command = %d, stderr %q", code, stderr)
	}
	code, stdout, stderr = runCLI("generate", "--help")
	if code != 0 || !strings.Contains(stdout, "Usage: autotile generate") || stderr != "" {
		t.Fatalf("generate help = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestCommentedHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "generate single dash", args: []string{"generate", "-/help"}},
		{name: "generate double dash", args: []string{"generate", "--/help"}},
		{name: "convert", args: []string{"convert", "-/help"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(tt.args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, "--source is required") {
				t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
}

func TestCommentedFlagErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown flag", args: []string{"generate", "--/unknown"}, want: "flag provided but not defined: -/unknown"},
		{name: "invalid integer", args: []string{"generate", "--/tile", "invalid"}, want: "invalid value \"invalid\" for flag -/tile"},
		{name: "missing value", args: []string{"generate", "--/source"}, want: "flag needs an argument: -/source"},
		{name: "invalid boolean", args: []string{"generate", "--/quiet=invalid"}, want: "invalid boolean value \"invalid\" for -/quiet"},
		{name: "invalid help boolean", args: []string{"generate", "-/help=invalid"}, want: "invalid boolean value \"invalid\" for -/help"},
		{name: "invalid output extension", args: []string{"generate", "--/output", "ignored.webp"}, want: "output must be .png"},
		{name: "invalid region", args: []string{"convert", "--/region", "invalid"}, want: "--/region must be X,Y"},
		{name: "invalid placeholder", args: []string{"convert", "--/placeholder", "invalid"}, want: "--/placeholder"},
		{name: "required flags remain required", args: []string{"generate", "--/source", "source.png", "--/mask", "mask.png", "--/output", "output.png"}, want: "--source is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(tt.args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, tt.want) {
				t.Fatalf("exit = %d, stdout %q, stderr %q; want code 2 and stderr containing %q", code, stdout, stderr, tt.want)
			}
		})
	}
}

func TestGenerateCommentedFlags(t *testing.T) {
	directory := t.TempDir()
	output := filepath.Join(directory, "material.png")
	code, stdout, stderr := runCLI(
		"generate",
		"--source", "../../assets/material/materials.png",
		"--mask", "../../assets/masks/basic-mask.png",
		"--output", output,
		"--/source", "../../missing.png",
		"--/mask", "../../missing.png",
		"--/tile", "100",
		"--/output", filepath.Join(directory, "ignored.png"),
		"--/cell-width", "8",
		"-/no-sidecar",
		"--/quiet",
	)
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "generated 64x64") || !strings.Contains(stdout, "wrote sidecar") {
		t.Fatalf("stdout = %q", stdout)
	}
	if got := hashPNGFile(t, output); got != "aa099c39c19aa7d03195d9c9e7dcb130a3705b1f7148a3a7f087859c553c651d" {
		t.Fatalf("pixels = %s", got)
	}
	if _, err := os.Stat(filepath.Join(directory, "material.autotile.json")); err != nil {
		t.Fatalf("active sidecar: %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, "ignored.png")); !os.IsNotExist(err) {
		t.Fatalf("commented output exists or stat failed: %v", err)
	}
}

func TestConvertCommentedFlags(t *testing.T) {
	directory := t.TempDir()
	output := filepath.Join(directory, "dual.png")
	code, stdout, stderr := runCLI(
		"convert",
		"--source", "../../assets/textures/rpg-maker-a2-2x3.png",
		"--layout", "../../assets/layouts/rpg-maker-a2-2x3.json",
		"--output", output,
		"--/source", "../../missing.png",
		"--/layout", "../../missing.json",
		"--/output", filepath.Join(directory, "ignored.png"),
		"--/region", "1,1",
		"--/placeholder", "11223344",
		"--/quiet",
	)
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "converted RPG Maker A2") {
		t.Fatalf("stdout = %q", stdout)
	}
	if got := hashPNGFile(t, output); got != "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e" {
		t.Fatalf("pixels = %s", got)
	}
	if _, err := os.Stat(filepath.Join(directory, "ignored.png")); !os.IsNotExist(err) {
		t.Fatalf("commented output exists or stat failed: %v", err)
	}
}

func TestGenerateBasic(t *testing.T) {
	directory := t.TempDir()
	output := filepath.Join(directory, "nested", "material.png")
	code, stdout, stderr := runCLI(
		"generate",
		"--source", "../../assets/material/materials.png",
		"--tile", "0",
		"--mask", "../../assets/masks/basic-mask.png",
		"--output", output,
	)
	if code != 0 {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q", stderr)
	}
	if !strings.Contains(stdout, "generated 64x64") || !strings.Contains(stdout, "wrote sidecar") {
		t.Fatalf("stdout = %q", stdout)
	}
	imageHash := hashPNGFile(t, output)
	if imageHash != "aa099c39c19aa7d03195d9c9e7dcb130a3705b1f7148a3a7f087859c553c651d" {
		t.Fatalf("pixels = %s", imageHash)
	}
	sidecarPath := filepath.Join(directory, "nested", "material.autotile.json")
	sidecar := readSidecar(t, sidecarPath)
	if sidecar.Image != "material.png" || sidecar.TileSize != 16 || sidecar.CellWidth != 16 || sidecar.CellHeight != 16 {
		t.Fatalf("sidecar = %#v", sidecar)
	}
	if sidecar.OriginX != 8 || sidecar.OriginY != 16 || len(sidecar.Variants) != 0 {
		t.Fatalf("sidecar geometry/variants = %#v", sidecar)
	}
}

func TestGenerateVariants(t *testing.T) {
	output := filepath.Join(t.TempDir(), "variant.png")
	code, stdout, stderr := runCLI(
		"generate",
		"--source", "../../assets/material/materials.png",
		"--mask", "../../assets/masks/grass-mask-with-variants.png",
		"--output", output,
	)
	if code != 0 {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if got := hashPNGFile(t, output); got != "8d64ffe8ccf746db2525bc8da520c0da61d0f75f6973fe7cf6c1b5c123151557" {
		t.Fatalf("pixels = %s", got)
	}
	sidecar := readSidecar(t, filepath.Join(filepath.Dir(output), "variant.autotile.json"))
	if len(sidecar.Variants) != 8 {
		t.Fatalf("variants = %#v", sidecar.Variants)
	}
	if sidecar.Variants[0] != (autotile.SidecarVariant{Shape: "outer_bl", Col: 0, Row: 4}) {
		t.Fatalf("first variant = %#v", sidecar.Variants[0])
	}
}

func TestGenerateTall(t *testing.T) {
	directory := t.TempDir()
	maskPath := filepath.Join(directory, "mask.png")
	writeTestImage(t, maskPath, tallMask(64, 128))
	sourceImage := image.NewNRGBA(image.Rect(0, 0, 16, 32))
	for y := range 32 {
		for x := range 16 {
			sourceImage.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 16), G: uint8(y * 8), B: 0x40, A: 0xff})
		}
	}
	sourcePath := filepath.Join(directory, "source.png")
	writeTestImage(t, sourcePath, sourceImage)
	output := filepath.Join(directory, "tall.png")
	code, stdout, stderr := runCLI(
		"generate",
		"--source", sourcePath,
		"--tile", "0",
		"--mask", maskPath,
		"--output", output,
		"--cell-height", "32",
	)
	if code != 0 {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "generated 64x128") {
		t.Fatalf("stdout = %q", stdout)
	}
	source, err := autotile.LoadImage(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	mask, err := autotile.LoadImage(maskPath)
	if err != nil {
		t.Fatal(err)
	}
	result, err := autotile.Generate(source, 0, mask, autotile.GenerateOptions{CellWidth: 16, CellHeight: 32})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hashPNGFile(t, output), hashImage(result.Image); got != want {
		t.Fatalf("pixels = %s, want %s", got, want)
	}
	sidecar := readSidecar(t, filepath.Join(directory, "tall.autotile.json"))
	if sidecar.CellHeight != 32 || sidecar.OriginY != 32 {
		t.Fatalf("sidecar = %#v", sidecar)
	}
}

func TestGenerateOptions(t *testing.T) {
	directory := t.TempDir()
	output := filepath.Join(directory, "quiet.png")
	code, stdout, stderr := runCLI(
		"generate",
		"--source", "../../assets/material/materials.png",
		"--mask", "../../assets/masks/basic-mask.png",
		"--output", output,
		"--no-sidecar",
		"--quiet",
	)
	if code != 0 {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("quiet stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(directory, "quiet.autotile.json")); !os.IsNotExist(err) {
		t.Fatalf("sidecar exists or stat failed: %v", err)
	}

	customOutput := filepath.Join(directory, "custom.png")
	customSidecar := filepath.Join(directory, "meta", "custom-sidecar.json")
	code, _, stderr = runCLI(
		"generate",
		"--source", "../../assets/material/materials.png",
		"--mask", "../../assets/masks/basic-mask.png",
		"--output", customOutput,
		"--sidecar-path", customSidecar,
		"--quiet",
	)
	if code != 0 {
		t.Fatalf("custom sidecar exit = %d, stderr %q", code, stderr)
	}
	sidecar := readSidecar(t, customSidecar)
	if sidecar.Image != "custom.png" {
		t.Fatalf("custom sidecar = %#v", sidecar)
	}

	geometryOutput := filepath.Join(directory, "geometry.png")
	code, _, stderr = runCLI(
		"generate",
		"--source", "../../assets/material/materials.png",
		"--mask", "../../assets/masks/basic-mask.png",
		"--output", geometryOutput,
		"--tile-size", "32",
		"--origin-x", "16",
		"--origin-y", "16",
		"--quiet",
	)
	if code != 0 {
		t.Fatalf("geometry exit = %d, stderr %q", code, stderr)
	}
	geometrySidecar := readSidecar(t, filepath.Join(directory, "geometry.autotile.json"))
	if geometrySidecar.TileSize != 32 || geometrySidecar.OriginX != 16 || geometrySidecar.OriginY != 16 {
		t.Fatalf("geometry sidecar = %#v", geometrySidecar)
	}

}

func TestGenerateErrors(t *testing.T) {
	directory := t.TempDir()
	badMaskPath := filepath.Join(directory, "bad-mask.png")
	writeTestImage(t, badMaskPath, image.NewNRGBA(image.Rect(0, 0, 60, 64)))
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{name: "missing source", args: []string{"generate"}, code: 2, want: "--source is required"},
		{name: "missing output", args: []string{"generate", "--source", "../../assets/material/materials.png", "--mask", "../../assets/masks/basic-mask.png"}, code: 2, want: "--output is required"},
		{name: "missing file", args: []string{"generate", "--source", "../../missing.png", "--mask", "../../assets/masks/basic-mask.png", "--output", filepath.Join(directory, "out.png")}, code: 1, want: "load source"},
		{name: "bad mask", args: []string{"generate", "--source", "../../assets/material/materials.png", "--mask", badMaskPath, "--output", filepath.Join(directory, "out.png")}, code: 1, want: "mask"},
		{name: "bad extension", args: []string{"generate", "--source", "../../assets/material/materials.png", "--mask", "../../assets/masks/basic-mask.png", "--output", filepath.Join(directory, "out.webp")}, code: 2, want: "output must be .png"},
		{name: "removed format flag", args: []string{"generate", "--source", "../../assets/material/materials.png", "--mask", "../../assets/masks/basic-mask.png", "--output", filepath.Join(directory, "out.png"), "--format", "png"}, code: 2, want: "flag provided but not defined"},
		{name: "sidecar conflict", args: []string{"generate", "--source", "../../assets/material/materials.png", "--mask", "../../assets/masks/basic-mask.png", "--output", filepath.Join(directory, "out.png"), "--no-sidecar", "--sidecar-path", "x"}, code: 2, want: "cannot be combined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, stderr := runCLI(tt.args...)
			if code != tt.code || !strings.Contains(stderr, tt.want) {
				t.Fatalf("exit = %d, stderr %q; want %d containing %q", code, stderr, tt.code, tt.want)
			}
		})
	}
}

func TestConvertA2(t *testing.T) {
	output := filepath.Join(t.TempDir(), "dual.png")
	code, stdout, stderr := runCLI(
		"convert",
		"--source", "../../assets/textures/rpg-maker-a2-2x3.png",
		"--layout", "../../assets/layouts/rpg-maker-a2-2x3.json",
		"--output", output,
	)
	if code != 0 {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q", stderr)
	}
	if !strings.Contains(stdout, "RPG Maker A2") || !strings.Contains(stdout, "64x64") {
		t.Fatalf("stdout = %q", stdout)
	}
	if got := hashPNGFile(t, output); got != "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e" {
		t.Fatalf("pixels = %s", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(output), "dual.autotile.json")); !os.IsNotExist(err) {
		t.Fatalf("convert wrote a sidecar: %v", err)
	}
}

func TestConvertVariantRows(t *testing.T) {
	directory := t.TempDir()
	layout, err := autotile.LoadLayout("../../assets/layouts/dual-grid-4x4.json")
	if err != nil {
		t.Fatal(err)
	}
	shapes := []string{"outer_bl", "right_edge", "inner_bl", "bottom_edge"}
	cells := make([]autotile.VariantCell, 4)
	for col := range 4 {
		cells[col] = autotile.VariantCell{
			Shape: shapes[col],
			Segments: []autotile.Cell{{
				&autotile.Quadrant{X: col, Y: 0},
				&autotile.Quadrant{X: col, Y: 1},
				&autotile.Quadrant{X: col, Y: 2},
				&autotile.Quadrant{X: col, Y: 3},
			}},
		}
	}
	layout.VariantRows = []autotile.VariantRow{{Cells: cells}}
	data, err := autotile.EncodeLayout(layout)
	if err != nil {
		t.Fatal(err)
	}
	layoutPath := filepath.Join(directory, "variant-layout.json")
	if err := os.WriteFile(layoutPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(directory, "variant.png")
	code, stdout, stderr := runCLI(
		"convert",
		"--source", "../../assets/textures/dual-grid-4x4.png",
		"--layout", layoutPath,
		"--output", output,
	)
	if code != 0 {
		t.Fatalf("exit = %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "64x80") {
		t.Fatalf("stdout = %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(directory, "variant.autotile.json")); !os.IsNotExist(err) {
		t.Fatalf("convert wrote a sidecar: %v", err)
	}
}

func TestConvertFixtures(t *testing.T) {
	cases := []struct {
		name   string
		source string
		layout string
		hash   string
	}{
		{"godot", "../../assets/textures/godot-47-12x4.png", "../../assets/layouts/godot-47-12x4.json", "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e"},
		{"gamemaker", "../../assets/textures/gamemaker-47-8x6.png", "../../assets/layouts/gamemaker-47-8x6.json", "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e"},
		{"wang", "../../assets/textures/wang-16-4x4.png", "../../assets/layouts/wang-16-4x4.json", "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e"},
		{"dual", "../../assets/textures/dual-grid-4x4.png", "../../assets/layouts/dual-grid-4x4.json", "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e"},
		{"blob47", "../../assets/textures/blob-47-8x6.png", "../../assets/layouts/blob-47-8x6.json", "ef9975a576d277fcf5b76c3038800aca1469f7735bce33d26d45ecafecdfb86e"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), tc.name+".png")
			code, _, stderr := runCLI(
				"convert",
				"--source", tc.source,
				"--layout", tc.layout,
				"--output", output,
				"--quiet",
			)
			if code != 0 {
				t.Fatalf("exit = %d, stderr %q", code, stderr)
			}
			if got := hashPNGFile(t, output); got != tc.hash {
				t.Fatalf("pixels = %s, want %s", got, tc.hash)
			}
		})
	}
}

func TestConvertRegionAndPlaceholder(t *testing.T) {
	directory := t.TempDir()
	base, err := autotile.LoadPNG("../../assets/textures/dual-grid-4x4.png")
	if err != nil {
		t.Fatal(err)
	}
	padded := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	drawImageAt(padded, image.Pt(16, 16), base)

	sourcePath := filepath.Join(directory, "padded.png")
	writeTestImage(t, sourcePath, padded)
	output := filepath.Join(directory, "region.png")
	code, _, stderr := runCLI(
		"convert",
		"--source", sourcePath,
		"--layout", "../../assets/layouts/dual-grid-4x4.json",
		"--output", output,
		"--region", "1,1",
	)
	if code != 0 {
		t.Fatalf("region exit = %d, stderr %q", code, stderr)
	}
	layout, err := autotile.LoadLayout("../../assets/layouts/dual-grid-4x4.json")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := autotile.Convert(padded, layout, autotile.Options{Region: image.Pt(1, 1), Placeholder: color.NRGBA{R: 255, G: 0, B: 255, A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hashPNGFile(t, output), hashImage(expected.Image); got != want {
		t.Fatalf("region pixels = %s, want %s", got, want)
	}

	unresolved := autotile.Layout{
		Version:    1,
		Name:       "unresolved",
		TileSize:   16,
		CellWidth:  16,
		CellHeight: 16,
		Columns:    4,
		Rows:       4,
		Cells:      make([]autotile.Cell, 16),
	}
	layoutPath := filepath.Join(directory, "unresolved.json")
	data, err := autotile.EncodeLayout(unresolved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layoutPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	placeholderOutput := filepath.Join(directory, "placeholder.png")
	code, _, stderr = runCLI(
		"convert",
		"--source", sourcePath,
		"--layout", layoutPath,
		"--output", placeholderOutput,
		"--placeholder", "11223344",
	)
	if code != 0 {
		t.Fatalf("placeholder exit = %d, stderr %q", code, stderr)
	}
	placeholder, err := autotile.ParsePlaceholder("11223344")
	if err != nil {
		t.Fatal(err)
	}
	expected, err = autotile.Convert(padded, unresolved, autotile.Options{Placeholder: placeholder})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hashPNGFile(t, placeholderOutput), hashImage(expected.Image); got != want {
		t.Fatalf("placeholder pixels = %s, want %s", got, want)
	}
}

func TestConvertErrors(t *testing.T) {
	directory := t.TempDir()
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{name: "missing source", args: []string{"convert"}, code: 2, want: "--source is required"},
		{name: "missing layout", args: []string{"convert", "--source", "../../assets/textures/rpg-maker-a2-2x3.png"}, code: 2, want: "--layout is required"},
		{name: "bad region", args: []string{"convert", "--source", "../../assets/textures/rpg-maker-a2-2x3.png", "--layout", "../../assets/layouts/rpg-maker-a2-2x3.json", "--output", filepath.Join(directory, "out.png"), "--region", "x"}, code: 2, want: "--region"},
		{name: "bad placeholder", args: []string{"convert", "--source", "../../assets/textures/rpg-maker-a2-2x3.png", "--layout", "../../assets/layouts/rpg-maker-a2-2x3.json", "--output", filepath.Join(directory, "out.png"), "--placeholder", "xyz"}, code: 2, want: "--placeholder"},
		{name: "missing source file", args: []string{"convert", "--source", "../../missing.png", "--layout", "../../assets/layouts/rpg-maker-a2-2x3.json", "--output", filepath.Join(directory, "out.png")}, code: 1, want: "load source"},
		{name: "missing layout file", args: []string{"convert", "--source", "../../assets/textures/rpg-maker-a2-2x3.png", "--layout", "../../missing.json", "--output", filepath.Join(directory, "out.png")}, code: 1, want: "load layout"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, stderr := runCLI(tt.args...)
			if code != tt.code || !strings.Contains(stderr, tt.want) {
				t.Fatalf("exit = %d, stderr %q; want %d containing %q", code, stderr, tt.code, tt.want)
			}
		})
	}
}

func runCLI(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func readSidecar(t *testing.T, path string) autotile.ExportSidecar {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var sidecar autotile.ExportSidecar
	if err := json.Unmarshal(data, &sidecar); err != nil {
		t.Fatal(err)
	}
	return sidecar
}

func hashPNGFile(t *testing.T, path string) string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	source, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	return hashImage(source)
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

func writeTestImage(t *testing.T, path string, source image.Image) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, source); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func tallMask(width, height int) *image.NRGBA {
	mask := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			mask.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8((x + y) % 256)})
		}
	}
	return mask
}

func drawImageAt(destination *image.NRGBA, point image.Point, source image.Image) {
	for y := source.Bounds().Min.Y; y < source.Bounds().Max.Y; y++ {
		for x := source.Bounds().Min.X; x < source.Bounds().Max.X; x++ {
			destination.Set(x-source.Bounds().Min.X+point.X, y-source.Bounds().Min.Y+point.Y, source.At(x, y))
		}
	}
}
