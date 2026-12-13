package autotile_test

import (
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

func TestShapeSourceCells(t *testing.T) {
	wantShapes := [16]autotile.Shape{
		autotile.MaskOuterBL,
		autotile.MaskRightEdge,
		autotile.MaskInnerBL,
		autotile.MaskBottomEdge,
		autotile.MaskDiagonalTLBR,
		autotile.MaskInnerBR,
		autotile.MaskFull,
		autotile.MaskInnerTL,
		autotile.MaskOuterTR,
		autotile.MaskTopEdge,
		autotile.MaskInnerTR,
		autotile.MaskLeftEdge,
		autotile.MaskNone,
		autotile.MaskOuterBR,
		autotile.MaskDiagonalBLTR,
		autotile.MaskOuterTL,
	}
	wantNames := [16]string{
		"outer_bl",
		"right_edge",
		"inner_bl",
		"bottom_edge",
		"diagonal_tl_br",
		"inner_br",
		"full",
		"inner_tl",
		"outer_tr",
		"top_edge",
		"inner_tr",
		"left_edge",
		"none",
		"outer_br",
		"diagonal_bl_tr",
		"outer_tl",
	}
	for index, wantShape := range wantShapes {
		col, row := index%4, index/4
		t.Run(wantNames[index], func(t *testing.T) {
			shape, ok := autotile.ShapeFromSourceCell(col, row)
			if !ok || shape != wantShape {
				t.Fatalf("ShapeFromSourceCell(%d, %d) = %v, %t; want %v, true", col, row, shape, ok, wantShape)
			}
			gotCol, gotRow := autotile.SourceCell(wantShape)
			if gotCol != col || gotRow != row {
				t.Fatalf("SourceCell(%v) = (%d, %d), want (%d, %d)", wantShape, gotCol, gotRow, col, row)
			}
			if shape.String() != wantNames[index] {
				t.Fatalf("String() = %q, want %q", shape.String(), wantNames[index])
			}
			gotCol, gotRow = wantShape.SourceCell()
			if gotCol != col || gotRow != row {
				t.Fatalf("method SourceCell(%v) = (%d, %d), want (%d, %d)", wantShape, gotCol, gotRow, col, row)
			}
		})
	}
	if shape, ok := autotile.ShapeFromSourceCell(4, 0); ok {
		t.Fatalf("ShapeFromSourceCell(4, 0) = %v, true; want false", shape)
	}
	if col, row := autotile.SourceCell(autotile.Shape(16)); col != -1 || row != -1 {
		t.Fatalf("SourceCell(16) = (%d, %d), want (-1, -1)", col, row)
	}
	if got := autotile.Shape(16).String(); got != "Shape(16)" {
		t.Fatalf("invalid shape String() = %q", got)
	}
	for name := range wantNames {
		shape, ok := autotile.ParseShape(wantNames[name])
		if !ok || shape != wantShapes[name] {
			t.Fatalf("ParseShape(%q) = %v, %t; want %v, true", wantNames[name], shape, ok, wantShapes[name])
		}
	}
	if _, ok := autotile.ParseShape("not_a_shape"); ok {
		t.Fatal("ParseShape accepted an invalid name")
	}
}
