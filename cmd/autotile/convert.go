package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

const convertUsage = `Usage: autotile convert [options]

Convert source artwork using a version 1 quadrant layout.

Options:
  --source PATH         Source PNG (required)
  --layout PATH         Version 1 layout JSON (required)
  --output PATH         Output PNG path (required)
  --region X,Y          Source region origin in logical tiles (default 0,0)
  --placeholder HEX     Placeholder RRGGBB or RRGGBBAA (default FF00FFFF)
  --quiet               Suppress the success summary
`

type convertFlags struct {
	source      string
	layout      string
	output      string
	region      string
	placeholder string
	quiet       bool
}

func runConvert(args []string, stdout io.Writer) error {
	if hasHelp(args) {
		fmt.Fprint(stdout, convertUsage)
		return nil
	}
	var opts convertFlags
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.source, "source", "", "source PNG")
	fs.StringVar(&opts.layout, "layout", "", "version 1 layout JSON")
	fs.StringVar(&opts.output, "output", "", "output PNG path")
	fs.StringVar(&opts.region, "region", "0,0", "source region origin X,Y")
	fs.StringVar(&opts.placeholder, "placeholder", "FF00FFFF", "placeholder color")
	fs.BoolVar(&opts.quiet, "quiet", false, "suppress the success summary")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, convertUsage)
			return nil
		}
		return usagef("%v", err)
	}
	if fs.NArg() != 0 {
		return usagef("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if strings.TrimSpace(opts.source) == "" {
		return usagef("--source is required")
	}
	if strings.TrimSpace(opts.layout) == "" {
		return usagef("--layout is required")
	}
	if strings.TrimSpace(opts.output) == "" {
		return usagef("--output is required")
	}
	if err := validatePNGOutput(opts.output); err != nil {
		return err
	}
	region, err := parseRegion(opts.region)
	if err != nil {
		return err
	}
	placeholder, err := autotile.ParsePlaceholder(opts.placeholder)
	if err != nil {
		return usagef("--placeholder: %v", err)
	}

	source, err := autotile.LoadPNG(opts.source)
	if err != nil {
		return fmt.Errorf("load source: %w", err)
	}
	layout, err := autotile.LoadLayout(opts.layout)
	if err != nil {
		return fmt.Errorf("load layout: %w", err)
	}
	result, err := autotile.Convert(source, layout, autotile.Options{
		Region:      region,
		Placeholder: placeholder,
	})
	if err != nil {
		return fmt.Errorf("convert: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(opts.output), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := autotile.WriteImage(opts.output, result.Image); err != nil {
		return fmt.Errorf("write image: %w", err)
	}
	if !opts.quiet {
		fmt.Fprintf(
			stdout,
			"converted %s: %dx%d -> %s (%d unresolved)\n",
			layout.Name,
			result.Image.Bounds().Dx(),
			result.Image.Bounds().Dy(),
			opts.output,
			len(result.Unresolved),
		)
	}
	return nil
}

func parseRegion(value string) (image.Point, error) {
	parts := strings.Split(value, ",")
	if len(parts) != 2 {
		return image.Point{}, usagef("--region must be X,Y")
	}
	x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return image.Point{}, usagef("--region X must be a whole number")
	}
	y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return image.Point{}, usagef("--region Y must be a whole number")
	}
	if x < 0 || y < 0 {
		return image.Point{}, usagef("--region coordinates cannot be negative")
	}
	return image.Pt(x, y), nil
}
