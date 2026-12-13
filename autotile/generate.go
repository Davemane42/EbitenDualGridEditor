package autotile

import (
	"fmt"
	"image"
	"image/draw"
)

// GenerateOptions describes the source cell geometry and optional per-cell
// source-tile overrides for mask generation.
type GenerateOptions struct {
	CellWidth  int
	CellHeight int
	// TileOverrides maps a flat mask-cell index (row*4+col) to a source tile
	// index. Canonical cells normally keep the base tile; extra rows are
	// variants and can use a different source tile.
	TileOverrides map[int]int
	// RotationOverrides maps a flat mask-cell index to a clockwise rotation
	// (0, 90, 180, or 270) applied to its source tile before masking.
	RotationOverrides map[int]int
	// FlipOverrides maps a flat mask-cell index to a horizontal flip applied
	// after rotation.
	FlipOverrides map[int]bool
}

// GenerateResult is the generated 4xN sheet and its row count.
type GenerateResult struct {
	Image *image.NRGBA
	Rows  int
}

// Generate composes one atlas tile into every 4xN mask cell.
//
// The first four mask rows are canonical dual-grid rows; later rows are
// variants. Mask RGB multiplies premultiplied source RGB, and mask alpha
// multiplies source alpha, matching the editor's historical Ebiten export.
func Generate(atlas image.Image, sourceTile int, mask image.Image, opts GenerateOptions) (GenerateResult, error) {
	if atlas == nil {
		return GenerateResult{}, fmt.Errorf("atlas image is nil")
	}
	if mask == nil {
		return GenerateResult{}, fmt.Errorf("mask image is nil")
	}
	if err := ValidateAtlas(atlas, opts.CellWidth, opts.CellHeight); err != nil {
		return GenerateResult{}, err
	}
	if err := ValidateMask(mask, opts.CellWidth, opts.CellHeight); err != nil {
		return GenerateResult{}, err
	}

	atlasBounds := atlas.Bounds()
	columns := atlasBounds.Dx() / opts.CellWidth
	rows := atlasBounds.Dy() / opts.CellHeight
	if sourceTile < 0 || sourceTile >= columns*rows {
		return GenerateResult{}, fmt.Errorf(
			"source tile %d is outside the %dx%d atlas grid",
			sourceTile,
			columns,
			rows,
		)
	}

	halfWidth := opts.CellWidth / 2
	halfHeight := opts.CellHeight / 2
	rightWidth := opts.CellWidth - halfWidth
	bottomHeight := opts.CellHeight - halfHeight

	maskRows := mask.Bounds().Dy() / opts.CellHeight
	for index, tile := range opts.TileOverrides {
		if index < 0 || index >= 4*maskRows {
			return GenerateResult{}, fmt.Errorf("source tile override %d is outside the mask", index)
		}
		if tile < 0 || tile >= columns*rows {
			return GenerateResult{}, fmt.Errorf(
				"source tile override %d uses tile %d outside the %dx%d atlas grid",
				index,
				tile,
				columns,
				rows,
			)
		}
	}
	for index, rotation := range opts.RotationOverrides {
		if index < 0 || index >= 4*maskRows {
			return GenerateResult{}, fmt.Errorf("rotation override %d is outside the mask", index)
		}
		switch rotation {
		case 0, 90, 180, 270:
		default:
			return GenerateResult{}, fmt.Errorf(
				"rotation override %d must be 0, 90, 180, or 270",
				index,
			)
		}
	}
	for index := range opts.FlipOverrides {
		if index < 0 || index >= 4*maskRows {
			return GenerateResult{}, fmt.Errorf("flip override %d is outside the mask", index)
		}
	}

	type tileKey struct {
		tile     int
		rotation int
		flipped  bool
	}
	atlasPixels := premultiplied(atlas)
	sourceTiles := make(map[tileKey]*image.RGBA)
	sourceTileImage := func(tileIndex, rotation int, flipped bool) (*image.RGBA, error) {
		key := tileKey{tile: tileIndex, rotation: rotation, flipped: flipped}
		if cached, ok := sourceTiles[key]; ok {
			return cached, nil
		}
		sourceX := (tileIndex % columns) * opts.CellWidth
		sourceY := (tileIndex / columns) * opts.CellHeight
		tileImage := image.NewRGBA(image.Rect(0, 0, opts.CellWidth, opts.CellHeight))
		draw.Draw(tileImage, tileImage.Bounds(), atlasPixels, image.Pt(sourceX, sourceY), draw.Src)
		transformed, err := transformTile(tileImage, rotation, flipped)
		if err != nil {
			return nil, err
		}
		sourceTiles[key] = transformed
		return transformed, nil
	}

	output := image.NewRGBA(image.Rect(0, 0, 4*opts.CellWidth, maskRows*opts.CellHeight))

	for index := range 4 * maskRows {
		col, row := index%4, index/4
		if index < 16 {
			shapeCol, shapeRow := Shape(index).SourceCell()
			if shapeCol < 0 || shapeRow < 0 {
				return GenerateResult{}, fmt.Errorf("invalid canonical shape %d", index)
			}
			col, row = shapeCol, shapeRow
		}

		tileIndex := sourceTile
		if override, ok := opts.TileOverrides[index]; ok {
			tileIndex = override
		}
		tileSource, err := sourceTileImage(
			tileIndex,
			opts.RotationOverrides[index],
			opts.FlipOverrides[index],
		)
		if err != nil {
			return GenerateResult{}, fmt.Errorf("mask cell %d: %w", index, err)
		}
		tile := image.NewRGBA(image.Rect(0, 0, opts.CellWidth, opts.CellHeight))
		copyQuadrants(tile, tileSource, halfWidth, halfHeight, rightWidth, bottomHeight)

		maskX := col * opts.CellWidth
		maskY := row * opts.CellHeight
		for y := range opts.CellHeight {
			for x := range opts.CellWidth {
				offset := tile.PixOffset(x, y)
				red, green, blue, alpha := mask.At(mask.Bounds().Min.X+maskX+x, mask.Bounds().Min.Y+maskY+y).RGBA()
				tile.Pix[offset] = multiplyMaskChannel(tile.Pix[offset], red)
				tile.Pix[offset+1] = multiplyMaskChannel(tile.Pix[offset+1], green)
				tile.Pix[offset+2] = multiplyMaskChannel(tile.Pix[offset+2], blue)
				tile.Pix[offset+3] = multiplyMaskChannel(tile.Pix[offset+3], alpha)
			}
		}

		destination := image.Rect(maskX, maskY, maskX+opts.CellWidth, maskY+opts.CellHeight)
		draw.Draw(output, destination, tile, image.Point{}, draw.Src)
	}

	return GenerateResult{
		Image: unpremultiplied(output),
		Rows:  maskRows,
	}, nil
}

// ValidateAtlas verifies that an atlas is tiled by the given source cell size.
func ValidateAtlas(atlas image.Image, cellWidth, cellHeight int) error {
	if atlas == nil {
		return fmt.Errorf("atlas image is nil")
	}
	return ValidateAtlasDimensions(atlas.Bounds().Dx(), atlas.Bounds().Dy(), cellWidth, cellHeight)
}

// ValidateMask verifies that a mask has four columns and a whole number of
// source-cell rows.
func ValidateMask(mask image.Image, cellWidth, cellHeight int) error {
	if mask == nil {
		return fmt.Errorf("mask image is nil")
	}
	return ValidateMaskDimensions(mask.Bounds().Dx(), mask.Bounds().Dy(), cellWidth, cellHeight)
}

func transformTile(source *image.RGBA, rotation int, flipped bool) (*image.RGBA, error) {
	if rotation == 0 && !flipped {
		return source, nil
	}
	bounds := source.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if rotation%180 != 0 && width != height {
		return nil, fmt.Errorf("90-degree variant rotation requires a square source cell")
	}
	output := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			sourceX, sourceY := x, y
			switch rotation {
			case 90:
				sourceX, sourceY = y, width-1-x
			case 180:
				sourceX, sourceY = width-1-x, height-1-y
			case 270:
				sourceX, sourceY = height-1-y, x
			}
			if flipped {
				sourceX = width - 1 - sourceX
			}
			output.SetRGBA(
				x,
				y,
				source.RGBAAt(bounds.Min.X+sourceX, bounds.Min.Y+sourceY),
			)
		}
	}
	return output, nil
}

func copyQuadrants(dst, src *image.RGBA, halfWidth, halfHeight, rightWidth, bottomHeight int) {
	draw.Draw(dst, image.Rect(0, 0, halfWidth, halfHeight), src, image.Pt(halfWidth, halfHeight), draw.Src)
	draw.Draw(dst, image.Rect(halfWidth, 0, halfWidth+rightWidth, halfHeight), src, image.Pt(0, halfHeight), draw.Src)
	draw.Draw(dst, image.Rect(0, halfHeight, halfWidth, halfHeight+bottomHeight), src, image.Pt(halfWidth, 0), draw.Src)
	draw.Draw(dst, image.Rect(halfWidth, halfHeight, halfWidth+rightWidth, halfHeight+bottomHeight), src, image.Point{}, draw.Src)
}
