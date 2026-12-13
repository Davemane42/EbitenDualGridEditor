package autotile

import "fmt"

// Shape identifies one of the 16 canonical dual-grid bitmasks.
type Shape uint8

const (
	MaskNone Shape = iota
	MaskOuterBR
	MaskOuterBL
	MaskBottomEdge
	MaskOuterTR
	MaskRightEdge
	MaskDiagonalBLTR
	MaskInnerBR
	MaskOuterTL
	MaskDiagonalTLBR
	MaskLeftEdge
	MaskInnerBL
	MaskTopEdge
	MaskInnerTR
	MaskInnerTL
	MaskFull
)

var shapeNames = [16]string{
	"none",
	"outer_br",
	"outer_bl",
	"bottom_edge",
	"outer_tr",
	"right_edge",
	"diagonal_bl_tr",
	"inner_br",
	"outer_tl",
	"diagonal_tl_br",
	"left_edge",
	"inner_bl",
	"top_edge",
	"inner_tr",
	"inner_tl",
	"full",
}

// String returns the shape's stable lowercase name.
func (s Shape) String() string {
	if int(s) >= len(shapeNames) {
		return fmt.Sprintf("Shape(%d)", s)
	}
	return shapeNames[s]
}

// ParseShape resolves a stable shape name such as "right_edge".
func ParseShape(name string) (Shape, bool) {
	for index, candidate := range shapeNames {
		if candidate == name {
			return Shape(index), true
		}
	}
	return 0, false
}

// canonicalSourceOrder maps positions in the 4x4 source sheet to their shapes.
var canonicalSourceOrder = [16]Shape{
	MaskOuterBL,
	MaskRightEdge,
	MaskInnerBL,
	MaskBottomEdge,
	MaskDiagonalTLBR,
	MaskInnerBR,
	MaskFull,
	MaskInnerTL,
	MaskOuterTR,
	MaskTopEdge,
	MaskInnerTR,
	MaskLeftEdge,
	MaskNone,
	MaskOuterBR,
	MaskDiagonalBLTR,
	MaskOuterTL,
}

// SourceCell returns the canonical source cell for a shape.
// Invalid shapes return (-1, -1).
func SourceCell(shape Shape) (col, row int) {
	for index, sourceShape := range canonicalSourceOrder {
		if sourceShape == shape {
			return index % 4, index / 4
		}
	}
	return -1, -1
}

// SourceCell returns the canonical source cell for the shape.
func (s Shape) SourceCell() (col, row int) {
	return SourceCell(s)
}

// ShapeFromSourceCell resolves a canonical 4x4 source cell to its shape.
func ShapeFromSourceCell(col, row int) (Shape, bool) {
	if col < 0 || col >= 4 || row < 0 || row >= 4 {
		return 0, false
	}
	return canonicalSourceOrder[row*4+col], true
}
