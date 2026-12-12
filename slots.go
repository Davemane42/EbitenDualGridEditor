package main

import (
	"fmt"
	"image"
	"image/color"

	dualgrid "github.com/davemane42/EbitenDualGrid"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (e *editor) drawSlotMask(screen *ebiten.Image, rect image.Rectangle, slot int) {
	if e.mask != nil && e.mask.Bounds().Dx()%4 == 0 && e.mask.Bounds().Dy()%4 == 0 {
		cellWidth := e.mask.Bounds().Dx() / 4
		cellHeight := e.mask.Bounds().Dy() / 4
		col := slot % 4
		row := slot / 4
		sub := e.mask.SubImage(image.Rect(
			col*cellWidth,
			row*cellHeight,
			(col+1)*cellWidth,
			(row+1)*cellHeight,
		)).(*ebiten.Image)
		availableWidth := max(1, rect.Dx()-4)
		availableHeight := max(1, rect.Dy()-24)
		scale := min(
			float64(availableWidth)/float64(cellWidth),
			float64(availableHeight)/float64(cellHeight),
		)
		width := float64(cellWidth) * scale
		height := float64(cellHeight) * scale
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Scale(scale, scale)
		opts.GeoM.Translate(
			float64(rect.Min.X)+(float64(rect.Dx())-width)/2,
			float64(rect.Min.Y+12)+(float64(availableHeight)-height)/2,
		)
		opts.ColorScale.ScaleAlpha(0.85)
		screen.DrawImage(sub, opts)
		return
	}

	shape, ok := dualgrid.ShapeFromSourceCell(slot%4, slot/4)
	if !ok {
		return
	}
	inner := image.Rect(rect.Min.X+2, rect.Min.Y+14, rect.Max.X-2, rect.Max.Y-14)
	if inner.Empty() {
		return
	}
	halfWidth := inner.Dx() / 2
	halfHeight := inner.Dy() / 2
	for quadrant := range 4 {
		bit := 1 << (3 - quadrant)
		if int(shape)&bit == 0 {
			continue
		}
		x := inner.Min.X + quadrant%2*halfWidth
		y := inner.Min.Y + quadrant/2*halfHeight
		vector.DrawFilledRect(
			screen,
			float32(x),
			float32(y),
			float32(halfWidth),
			float32(halfHeight),
			color.RGBA{R: 180, G: 180, B: 190, A: 100},
			false,
		)
	}
}

func (e *editor) clearSlotRect() image.Rectangle {
	panel := e.panels().slots
	width := min(150, max(1, panel.Dx()-20))
	height := min(24, max(1, panel.Dy()-16))
	return image.Rect(panel.Max.X-10-width, panel.Min.Y+8, panel.Max.X-10, panel.Min.Y+8+height)
}

func (e *editor) drawClearSlotButton(screen *ebiten.Image) {
	rect := e.clearSlotRect()
	background := color.RGBA{R: 70, G: 70, B: 82, A: 255}
	if e.currentPreset().Tiles[e.selectedSlot] < 0 {
		background = color.RGBA{R: 45, G: 45, B: 52, A: 255}
	}
	vector.DrawFilledRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), background, false)
	vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 1, color.RGBA{140, 140, 155, 255}, false)
	ebitenutil.DebugPrintAt(screen, "Clear selected tile", rect.Min.X+8, rect.Min.Y+6)
}

func (e *editor) clearSlot(slot int) {
	if slot < 0 || slot >= 16 {
		return
	}
	p := e.currentPreset()
	p.Tiles[slot] = -1
	e.setCurrentPreset(p)
	e.status = fmt.Sprintf("cleared slot %d", slot)
}

func nextUnassignedSlot(p MaterialPreset, current int) int {
	for offset := 1; offset <= 16; offset++ {
		slot := (current + offset) % 16
		if p.Tiles[slot] < 0 {
			return slot
		}
	}
	return current
}
