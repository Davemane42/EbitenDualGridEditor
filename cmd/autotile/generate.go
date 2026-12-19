package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

const generateUsage = `Usage: autotile generate [options]

Generate a 4xN dual-grid sheet from one source tile and a 4xN mask.

Insert / after a flag's leading dash(es), such as --/quiet, to syntax-check
the flag and its value without applying it.

Options:
  --source PATH         Source image (required)
  --tile N              Row-major source tile index (default 0)
  --mask PATH           4xN mask image (required)
  --output PATH         Output PNG path (required)
  --cell-width N        Source cell width (default 16)
  --cell-height N       Source cell height (default 16)
  --tile-size N         Logical tile size for sidecar geometry (default 16)
  --origin-x N          Sprite origin X (default cell-width/2)
  --origin-y N          Sprite origin Y (default cell-height)
  --no-sidecar          Do not write <output>.autotile.json
  --sidecar-path PATH   Override the sidecar destination
  --quiet               Suppress the success summary
`

type generateFlags struct {
	source      string
	tile        int
	mask        string
	output      string
	cellWidth   int
	cellHeight  int
	tileSize    int
	originX     int
	originY     int
	noSidecar   bool
	sidecarPath string
	quiet       bool
}

func runGenerate(args []string, stdout io.Writer) error {
	if hasHelp(args) {
		fmt.Fprint(stdout, generateUsage)
		return nil
	}
	var opts generateFlags
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	commentedHelpFlag(fs, "h")
	commentedHelpFlag(fs, "help")
	stringFlag(fs, &opts.source, "source", "", "source image")
	intFlag(fs, &opts.tile, "tile", 0, "row-major source tile index")
	stringFlag(fs, &opts.mask, "mask", "", "4xN mask image")
	commentedOutput := stringFlag(fs, &opts.output, "output", "", "output PNG path")
	intFlag(fs, &opts.cellWidth, "cell-width", 16, "source cell width")
	intFlag(fs, &opts.cellHeight, "cell-height", 16, "source cell height")
	intFlag(fs, &opts.tileSize, "tile-size", 16, "logical tile size")
	intFlag(fs, &opts.originX, "origin-x", -1, "sprite origin X")
	intFlag(fs, &opts.originY, "origin-y", -1, "sprite origin Y")
	boolFlag(fs, &opts.noSidecar, "no-sidecar", false, "do not write a sidecar")
	stringFlag(fs, &opts.sidecarPath, "sidecar-path", "", "sidecar destination")
	boolFlag(fs, &opts.quiet, "quiet", false, "suppress the success summary")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, generateUsage)
			return nil
		}
		return usagef("%v", err)
	}
	if fs.NArg() != 0 {
		return usagef("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if err := validatePNGOutput(*commentedOutput); err != nil {
		return err
	}
	if strings.TrimSpace(opts.source) == "" {
		return usagef("--source is required")
	}
	if strings.TrimSpace(opts.mask) == "" {
		return usagef("--mask is required")
	}
	if strings.TrimSpace(opts.output) == "" {
		return usagef("--output is required")
	}
	if err := validatePNGOutput(opts.output); err != nil {
		return err
	}
	if opts.noSidecar && opts.sidecarPath != "" {
		return usagef("--no-sidecar and --sidecar-path cannot be combined")
	}
	if opts.originX < 0 {
		opts.originX = opts.cellWidth / 2
	}
	if opts.originY < 0 {
		opts.originY = opts.cellHeight
	}

	previewName := strings.TrimSuffix(filepath.Base(opts.output), filepath.Ext(opts.output))
	if previewName == "" {
		previewName = "material"
	}
	preset := autotile.PresetFile{
		Version:  autotile.PresetVersion,
		Atlas:    opts.source,
		TileSize: opts.tileSize,
		Material: autotile.MaterialPreset{
			Name:       previewName,
			CellWidth:  opts.cellWidth,
			CellHeight: opts.cellHeight,
			OriginX:    opts.originX,
			OriginY:    opts.originY,
		},
	}
	for index := range preset.Material.Tiles {
		preset.Material.Tiles[index] = -1
	}
	if err := preset.Material.Validate(opts.tileSize); err != nil {
		return fmt.Errorf("geometry: %w", err)
	}

	source, err := autotile.LoadImage(opts.source)
	if err != nil {
		return fmt.Errorf("load source: %w", err)
	}
	mask, err := autotile.LoadImage(opts.mask)
	if err != nil {
		return fmt.Errorf("load mask: %w", err)
	}
	result, err := autotile.Generate(source, opts.tile, mask, autotile.GenerateOptions{
		CellWidth:  opts.cellWidth,
		CellHeight: opts.cellHeight,
	})
	if err != nil {
		return fmt.Errorf("generate: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(opts.output), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := autotile.WriteImage(opts.output, result.Image); err != nil {
		return fmt.Errorf("write image: %w", err)
	}

	sidecarPath := ""
	if !opts.noSidecar {
		sidecarPath = opts.sidecarPath
		if sidecarPath == "" {
			sidecarPath = strings.TrimSuffix(opts.output, filepath.Ext(opts.output)) + ".autotile.json"
		}
		sidecar, err := autotile.BuildSidecar(opts.output, preset, result.Image)
		if err != nil {
			return fmt.Errorf("build sidecar: %w", err)
		}
		if err := os.MkdirAll(filepath.Dir(sidecarPath), 0o755); err != nil {
			return fmt.Errorf("create sidecar directory: %w", err)
		}
		if err := autotile.WriteSidecar(sidecarPath, sidecar); err != nil {
			return fmt.Errorf("write sidecar: %w", err)
		}
	}

	if !opts.quiet {
		fmt.Fprintf(stdout, "generated %dx%d -> %s\n", result.Image.Bounds().Dx(), result.Image.Bounds().Dy(), opts.output)
		if sidecarPath != "" {
			fmt.Fprintf(stdout, "wrote sidecar -> %s\n", sidecarPath)
		}
	}
	return nil
}
