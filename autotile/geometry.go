package autotile

import "fmt"

// ValidateLayoutGeometry validates the geometry rules shared by version 1
// layouts and image dimensions.
func ValidateLayoutGeometry(tileSize, cellWidth, cellHeight int) error {
	if tileSize < 2 || tileSize%2 != 0 {
		return fmt.Errorf("logical tile size must be a positive even number")
	}
	if cellWidth != tileSize {
		return fmt.Errorf("source cell width must equal the logical tile size")
	}
	if cellHeight < tileSize || cellHeight%tileSize != 0 {
		return fmt.Errorf("source cell height must be a positive multiple of the logical tile size")
	}
	return nil
}

// ValidatePresetGeometry validates the editable generator geometry, including
// the sprite origin. It intentionally follows the editor's existing rules and
// error messages.
func ValidatePresetGeometry(tileSize, cellWidth, cellHeight, originX, originY int) error {
	if tileSize <= 0 {
		return fmt.Errorf("logical tile size must be positive")
	}
	if cellWidth <= 0 || cellHeight <= 0 {
		return fmt.Errorf("source cell dimensions must be positive")
	}
	left := tileSize/2 - originX
	if left < 0 || left+cellWidth > tileSize {
		return fmt.Errorf("origin and cell width must fit within the logical tile width")
	}
	if originY < cellHeight {
		return fmt.Errorf("origin Y must be at least the cell height")
	}
	return nil
}

// ValidateAtlasDimensions verifies that an atlas is tiled by the given cell
// dimensions. It returns the same diagnostic used by the editor.
func ValidateAtlasDimensions(width, height, cellWidth, cellHeight int) error {
	if cellWidth <= 0 || cellHeight <= 0 {
		return fmt.Errorf("source cell dimensions must be positive")
	}
	if width < cellWidth || height < cellHeight || width%cellWidth != 0 || height%cellHeight != 0 {
		return fmt.Errorf(
			"atlas dimensions %dx%d must be positive multiples of cell size %dx%d",
			width,
			height,
			cellWidth,
			cellHeight,
		)
	}
	return nil
}

// ValidateMaskDimensions verifies the 4xN mask geometry used by the generator.
func ValidateMaskDimensions(width, height, cellWidth, cellHeight int) error {
	if cellWidth <= 0 || cellHeight <= 0 {
		return fmt.Errorf("source cell dimensions must be positive")
	}
	expectedMaskWidth := 4 * cellWidth
	if width != expectedMaskWidth || height < 4*cellHeight || height%cellHeight != 0 {
		return fmt.Errorf(
			"mask must be %d pixels wide and at least %d pixels high with %d-pixel rows, got %dx%d",
			expectedMaskWidth,
			4*cellHeight,
			cellHeight,
			width,
			height,
		)
	}
	return nil
}

// SegmentCount returns the number of logical tile rows covered by a source
// cell. Invalid or incomplete geometry falls back to one segment.
func SegmentCount(tileSize, cellHeight int) int {
	if tileSize <= 0 || cellHeight < tileSize {
		return 1
	}
	return cellHeight / tileSize
}
