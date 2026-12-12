package main

import "image"

type editorPanels struct {
	atlas    image.Rectangle
	slots    image.Rectangle
	material image.Rectangle
	preview  image.Rectangle
}

func (e *editor) Layout(outsideWidth, outsideHeight int) (int, int) {
	e.viewWidth = max(1, outsideWidth)
	e.viewHeight = max(1, outsideHeight)
	return e.viewWidth, e.viewHeight
}

func (e *editor) panels() editorPanels {
	width := max(1, e.viewWidth)
	height := max(1, e.viewHeight)
	toolbarHeight := 40
	if e.toolbar != nil && e.toolbar.GetWidget().Rect.Dy() > 0 {
		toolbarHeight = e.toolbar.GetWidget().Rect.Dy()
	}
	toolbarHeight = min(toolbarHeight, max(0, height-1))

	content := image.Rect(10, toolbarHeight, max(11, width-10), max(toolbarHeight+1, height-10))
	contentWidth := content.Dx()
	contentHeight := content.Dy()
	columnGap := 20
	if contentWidth < 44 {
		columnGap = 0
	}
	leftWidth := max(1, (contentWidth-columnGap)/2)
	rightWidth := max(1, contentWidth-columnGap-leftWidth)
	rightX := content.Min.X + leftWidth + columnGap

	rowGap := 20
	if contentHeight < 44 {
		rowGap = 0
	}
	slotsHeight := max(1, (contentHeight-rowGap)*8/15)
	bottomY := content.Min.Y + slotsHeight + rowGap
	bottomHeight := max(1, content.Max.Y-bottomY)
	bottomGap := 10
	if rightWidth < 24 {
		bottomGap = 0
	}
	materialWidth := max(1, (rightWidth-bottomGap)/2)
	previewWidth := max(1, rightWidth-bottomGap-materialWidth)

	return editorPanels{
		atlas: image.Rect(
			content.Min.X,
			content.Min.Y,
			content.Min.X+leftWidth,
			content.Max.Y,
		),
		slots: image.Rect(
			rightX,
			content.Min.Y,
			rightX+rightWidth,
			content.Min.Y+slotsHeight,
		),
		material: image.Rect(
			rightX,
			bottomY,
			rightX+materialWidth,
			bottomY+bottomHeight,
		),
		preview: image.Rect(
			rightX+materialWidth+bottomGap,
			bottomY,
			rightX+materialWidth+bottomGap+previewWidth,
			bottomY+bottomHeight,
		),
	}
}

func (e *editor) atlasRect() image.Rectangle {
	return e.panels().atlas
}

func (e *editor) slotRect(slot int) image.Rectangle {
	panel := e.panels().slots
	headerHeight := min(100, max(36, panel.Dy()/4))
	available := image.Rect(
		panel.Min.X+10,
		panel.Min.Y+headerHeight,
		max(panel.Min.X+11, panel.Max.X-10),
		max(panel.Min.Y+headerHeight+1, panel.Max.Y-10),
	)
	gap := 8
	if available.Dx() < 80 || available.Dy() < 80 {
		gap = 2
	}
	slotSize := min(
		(available.Dx()-3*gap)/4,
		(available.Dy()-3*gap)/4,
	)
	slotSize = max(1, slotSize)
	gridWidth := 4*slotSize + 3*gap
	gridHeight := 4*slotSize + 3*gap
	startX := available.Min.X + (available.Dx()-gridWidth)/2
	startY := available.Min.Y + (available.Dy()-gridHeight)/2
	col := slot % 4
	row := slot / 4
	x := startX + col*(slotSize+gap)
	y := startY + row*(slotSize+gap)
	return image.Rect(x, y, x+slotSize, y+slotSize)
}
