package autotile

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
)

type geometry struct {
	tileSize   int
	cellWidth  int
	cellHeight int
	segments   int
}

func Convert(source image.Image, layout Layout, options Options) (Result, error) {
	result := Result{Unresolved: []int{}}
	if source == nil {
		return result, fmt.Errorf("source image is nil")
	}
	if err := layout.Validate(); err != nil {
		return result, err
	}
	geometry, err := newGeometry(layout)
	if err != nil {
		return result, err
	}
	if len(layout.Cells) != 16*geometry.segments {
		return result, fmt.Errorf(
			"layout has %d cells, expected %d for %d vertical segments",
			len(layout.Cells),
			16*geometry.segments,
			geometry.segments,
		)
	}
	if options.Region.X < 0 || options.Region.Y < 0 {
		return result, fmt.Errorf("source region coordinates cannot be negative")
	}
	region := image.Rect(
		options.Region.X*geometry.tileSize,
		options.Region.Y*geometry.tileSize,
		options.Region.X*geometry.tileSize+layout.Columns*geometry.cellWidth,
		options.Region.Y*geometry.tileSize+layout.Rows*geometry.cellHeight,
	)
	if !region.In(image.Rectangle{Max: source.Bounds().Size()}) {
		return result, fmt.Errorf(
			"source region %dx%d cells at %d,%d exceeds image bounds %dx%d",
			layout.Columns,
			layout.Rows,
			options.Region.X,
			options.Region.Y,
			source.Bounds().Dx(),
			source.Bounds().Dy(),
		)
	}

	outputRows := 4 + len(layout.VariantRows)
	result.Image = image.NewNRGBA(image.Rect(0, 0, 4*geometry.cellWidth, outputRows*geometry.cellHeight))
	unresolved := make(map[int]bool)
	for slot := range 16 {
		for segment := range geometry.segments {
			cell := layout.Cells[slot*geometry.segments+segment]
			for quadrant, mapping := range cell.quadrants() {
				if mapping == nil {
					unresolved[slot] = true
					continue
				}
				if mapping.Empty {
					continue
				}
				if err := copyQuadrant(source, options, geometry, mapping, result.Image, slot, segment, quadrant); err != nil {
					return Result{}, fmt.Errorf("cell %d segment %d quadrant %d: %w", slot, segment, quadrant, err)
				}
			}
		}
	}
	for rowIndex, row := range layout.VariantRows {
		outputRow := 4 + rowIndex
		for colIndex, variantCell := range row.Cells {
			slot := outputRow*4 + colIndex
			for segment, cell := range variantCell.Segments {
				for quadrant, mapping := range cell.quadrants() {
					if mapping == nil {
						unresolved[slot] = true
						continue
					}
					if mapping.Empty {
						continue
					}
					if err := copyQuadrant(source, options, geometry, mapping, result.Image, slot, segment, quadrant); err != nil {
						return Result{}, fmt.Errorf(
							"variant row %d cell %d segment %d quadrant %d: %w",
							rowIndex,
							colIndex,
							segment,
							quadrant,
							err,
						)
					}
				}
			}
		}
	}
	for slot := range outputRows * 4 {
		if unresolved[slot] {
			fillCell(result.Image, slot, geometry, options.Placeholder)
			result.Unresolved = append(result.Unresolved, slot)
		}
	}
	return result, nil
}

func newGeometry(layout Layout) (geometry, error) {
	geometry := geometry{
		tileSize:   layout.TileSize,
		cellWidth:  layout.CellWidth,
		cellHeight: layout.CellHeight,
		segments:   1,
	}
	if geometry.tileSize < 2 || geometry.tileSize%2 != 0 {
		return geometry, fmt.Errorf("tile size must be a positive even number")
	}
	if geometry.cellWidth != geometry.tileSize {
		return geometry, fmt.Errorf("cell width must equal the logical tile size")
	}
	if geometry.cellHeight < geometry.tileSize || geometry.cellHeight%geometry.tileSize != 0 {
		return geometry, fmt.Errorf("cell height must be a positive multiple of the logical tile size")
	}
	geometry.segments = geometry.cellHeight / geometry.tileSize
	return geometry, nil
}

func copyQuadrant(
	source image.Image,
	options Options,
	geometry geometry,
	mapping *Quadrant,
	output *image.NRGBA,
	slot int,
	segment int,
	quadrant int,
) error {
	sourceRect := sourceQuadrantRectangle(options.Region, geometry, mapping.X, mapping.Y)
	if !sourceRect.In(image.Rectangle{Max: source.Bounds().Size()}) {
		return fmt.Errorf("source quadrant %d,%d is outside image bounds", mapping.X, mapping.Y)
	}
	tile, err := transformedQuadrant(source, sourceRect, mapping)
	if err != nil {
		return err
	}
	destination := quarterRectangle(geometry.tileSize, quadrant).Add(cellSegmentRectangle(slot, segment, geometry).Min)
	draw.Draw(output, destination, tile, image.Point{}, draw.Src)
	return nil
}

func sourceQuadrantRectangle(region image.Point, geometry geometry, x, y int) image.Rectangle {
	half := geometry.tileSize / 2
	x0 := region.X*geometry.tileSize + (x/2)*geometry.cellWidth
	y0 := region.Y*geometry.tileSize + (y/2)*geometry.tileSize
	if x%2 != 0 {
		x0 += half
	}
	if y%2 != 0 {
		y0 += half
	}
	return image.Rect(x0, y0, x0+half, y0+half)
}

func transformedQuadrant(source image.Image, rect image.Rectangle, mapping *Quadrant) (*image.NRGBA, error) {
	width := rect.Dx()
	height := rect.Dy()
	if mapping.Rotation%180 != 0 && width != height {
		return nil, fmt.Errorf("90-degree rotation requires a square quadrant")
	}
	tile := image.NewNRGBA(image.Rect(0, 0, width, height))
	bounds := source.Bounds()
	for y := range height {
		for x := range width {
			sx, sy := x, y
			switch mapping.Rotation {
			case 90:
				sx, sy = y, width-1-x
			case 180:
				sx, sy = width-1-x, height-1-y
			case 270:
				sx, sy = height-1-y, x
			}
			if mapping.Flipped {
				sx = width - 1 - sx
			}
			tile.SetNRGBA(x, y, color.NRGBAModel.Convert(source.At(bounds.Min.X+rect.Min.X+sx, bounds.Min.Y+rect.Min.Y+sy)).(color.NRGBA))
		}
	}
	return tile, nil
}

func quarterRectangle(size, quadrant int) image.Rectangle {
	half := size / 2
	x0 := quadrant % 2 * half
	y0 := quadrant / 2 * half
	return image.Rect(x0, y0, x0+half, y0+half)
}

func cellSegmentRectangle(slot, segment int, geometry geometry) image.Rectangle {
	x0 := (slot % 4) * geometry.cellWidth
	y0 := (slot/4)*geometry.cellHeight + segment*geometry.tileSize
	return image.Rect(x0, y0, x0+geometry.cellWidth, y0+geometry.tileSize)
}

func cellRectangle(slot int, geometry geometry) image.Rectangle {
	return image.Rect(
		(slot%4)*geometry.cellWidth,
		(slot/4)*geometry.cellHeight,
		(slot%4+1)*geometry.cellWidth,
		(slot/4+1)*geometry.cellHeight,
	)
}

func fillCell(output *image.NRGBA, slot int, geometry geometry, placeholder color.NRGBA) {
	draw.Draw(output, cellRectangle(slot, geometry), &image.Uniform{C: placeholder}, image.Point{}, draw.Src)
}
