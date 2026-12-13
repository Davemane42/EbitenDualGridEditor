package autotile_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

// TestWebShapeMetadata keeps the browser's canonical shape table in sync with
// the engine. The editor deliberately keeps the table in JS for synchronous
// rendering, so this test is the parity check across the two languages.
func TestWebShapeMetadata(t *testing.T) {
	data, err := os.ReadFile("../web/js/layout/model.js")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	names := jsArrayStrings(t, text, "export const shapeNames = [")
	canonical := jsArrayStrings(t, text, "const canonicalShapeCells = [")
	if len(names) != 16 {
		t.Fatalf("shapeNames has %d entries, want 16", len(names))
	}
	if len(canonical) != 16 {
		t.Fatalf("canonicalShapeCells has %d entries, want 16", len(canonical))
	}

	seen := make(map[string]bool, len(names))
	for index, name := range names {
		shape, ok := autotile.ParseShape(name)
		if !ok || shape.String() != name || int(shape) != index {
			t.Fatalf("shapeNames[%d] = %q does not match engine shape", index, name)
		}
		if seen[name] {
			t.Fatalf("duplicate shape name %q", name)
		}
		seen[name] = true
	}

	for index, name := range canonical {
		col, row := index%4, index/4
		shape, ok := autotile.ShapeFromSourceCell(col, row)
		if !ok || shape.String() != name {
			t.Fatalf(
				"canonicalShapeCells[%d][%d] = %q, engine shape is %q",
				row,
				col,
				name,
				shape.String(),
			)
		}
		sourceCol, sourceRow := autotile.SourceCell(shape)
		if sourceCol != col || sourceRow != row {
			t.Fatalf(
				"shape %q source cell = (%d,%d), want (%d,%d)",
				name,
				sourceCol,
				sourceRow,
				col,
				row,
			)
		}
	}
}

func jsArrayStrings(t *testing.T, text, marker string) []string {
	t.Helper()
	start := strings.Index(text, marker)
	if start < 0 {
		t.Fatalf("marker %q not found", marker)
	}
	start += len(marker)
	end := strings.Index(text[start:], "];")
	if end < 0 {
		t.Fatalf("array end for %q not found", marker)
	}
	block := text[start : start+end]
	matches := regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(block, -1)
	values := make([]string, 0, len(matches))
	for _, match := range matches {
		values = append(values, match[1])
	}
	return values
}
