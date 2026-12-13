package autotile_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

func TestValidateLayoutGeometry(t *testing.T) {
	tests := []struct {
		name       string
		tileSize   int
		cellWidth  int
		cellHeight int
		wantErr    string
	}{
		{name: "square", tileSize: 16, cellWidth: 16, cellHeight: 16},
		{name: "tall", tileSize: 16, cellWidth: 16, cellHeight: 48},
		{name: "tile zero", tileSize: 0, cellWidth: 0, cellHeight: 16, wantErr: "positive even"},
		{name: "tile odd", tileSize: 15, cellWidth: 15, cellHeight: 15, wantErr: "positive even"},
		{name: "cell width", tileSize: 16, cellWidth: 15, cellHeight: 16, wantErr: "cell width"},
		{name: "cell height zero", tileSize: 16, cellWidth: 16, cellHeight: 0, wantErr: "cell height"},
		{name: "cell height fractional", tileSize: 16, cellWidth: 16, cellHeight: 24, wantErr: "cell height"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := autotile.ValidateLayoutGeometry(tt.tileSize, tt.cellWidth, tt.cellHeight)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateLayoutGeometry: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePresetGeometry(t *testing.T) {
	tests := []struct {
		name       string
		tileSize   int
		cellWidth  int
		cellHeight int
		originX    int
		originY    int
		wantErr    string
	}{
		{name: "square", tileSize: 16, cellWidth: 16, cellHeight: 16, originX: 8, originY: 16},
		{name: "tall", tileSize: 16, cellWidth: 16, cellHeight: 32, originX: 8, originY: 32},
		{name: "tile zero", tileSize: 0, cellWidth: 16, cellHeight: 16, originX: 8, originY: 16, wantErr: "tile size must be positive"},
		{name: "cell zero", tileSize: 16, cellWidth: 0, cellHeight: 16, originX: 0, originY: 16, wantErr: "cell dimensions"},
		{name: "origin left", tileSize: 16, cellWidth: 10, cellHeight: 16, originX: 9, originY: 16, wantErr: "origin and cell width"},
		{name: "origin right", tileSize: 16, cellWidth: 10, cellHeight: 16, originX: 0, originY: 16, wantErr: "origin and cell width"},
		{name: "origin y", tileSize: 16, cellWidth: 16, cellHeight: 32, originX: 8, originY: 16, wantErr: "origin Y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := autotile.ValidatePresetGeometry(tt.tileSize, tt.cellWidth, tt.cellHeight, tt.originX, tt.originY)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidatePresetGeometry: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateAtlasDimensions(t *testing.T) {
	tests := []struct {
		name       string
		width      int
		height     int
		cellWidth  int
		cellHeight int
		wantErr    string
	}{
		{name: "valid", width: 64, height: 64, cellWidth: 16, cellHeight: 16},
		{name: "valid tall", width: 64, height: 128, cellWidth: 16, cellHeight: 32},
		{name: "bad width", width: 63, height: 64, cellWidth: 16, cellHeight: 16, wantErr: "multiples"},
		{name: "bad height", width: 64, height: 60, cellWidth: 16, cellHeight: 16, wantErr: "multiples"},
		{name: "too small", width: 8, height: 8, cellWidth: 16, cellHeight: 16, wantErr: "multiples"},
		{name: "zero cell", width: 64, height: 64, cellWidth: 0, cellHeight: 16, wantErr: "cell dimensions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := autotile.ValidateAtlasDimensions(tt.width, tt.height, tt.cellWidth, tt.cellHeight)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateAtlasDimensions: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateMaskDimensions(t *testing.T) {
	tests := []struct {
		name       string
		width      int
		height     int
		cellWidth  int
		cellHeight int
		wantErr    string
	}{
		{name: "valid", width: 64, height: 64, cellWidth: 16, cellHeight: 16},
		{name: "valid variants", width: 64, height: 96, cellWidth: 16, cellHeight: 16},
		{name: "valid tall", width: 64, height: 128, cellWidth: 16, cellHeight: 32},
		{name: "bad width", width: 63, height: 64, cellWidth: 16, cellHeight: 16, wantErr: "64 pixels wide"},
		{name: "too short", width: 64, height: 48, cellWidth: 16, cellHeight: 16, wantErr: "at least 64"},
		{name: "fractional", width: 64, height: 60, cellWidth: 16, cellHeight: 16, wantErr: "16-pixel rows"},
		{name: "zero cell", width: 64, height: 64, cellWidth: 0, cellHeight: 16, wantErr: "cell dimensions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := autotile.ValidateMaskDimensions(tt.width, tt.height, tt.cellWidth, tt.cellHeight)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateMaskDimensions: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestParsePlaceholder(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    color.NRGBA
		wantErr string
	}{
		{name: "rgb", value: "123456", want: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}},
		{name: "rgba", value: "12345678", want: color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x78}},
		{name: "hash", value: "#FF00FFFF", want: color.NRGBA{R: 0xff, G: 0x00, B: 0xff, A: 0xff}},
		{name: "spaces", value: "  ff00ff  ", want: color.NRGBA{R: 0xff, G: 0x00, B: 0xff, A: 0xff}},
		{name: "bad length", value: "12345", wantErr: "RRGGBB"},
		{name: "bad hex", value: "GGGGGG", wantErr: "hexadecimal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := autotile.ParsePlaceholder(tt.value)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("placeholder = %#v, want %#v", got, tt.want)
			}
		})
	}
}
