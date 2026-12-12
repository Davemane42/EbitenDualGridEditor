package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"
)

func (e *editor) drawImporter(screen *ebiten.Image) {
	e.drawImportSource(screen)
	e.drawImportOutput(screen)
	e.drawImportDetails(screen)
	e.drawImportPreview(screen)
}

func (e *editor) importScale() float64 {
	i := &e.importer
	if i.source == nil {
		return 1
	}
	panel := e.atlasRect()
	fit := math.Min(
		float64(panel.Dx())/float64(i.source.Bounds().Dx()),
		float64(panel.Dy())/float64(i.source.Bounds().Dy()),
	)
	return fit * i.zoom
}

func (e *editor) importOrigin() (float64, float64) {
	i := &e.importer
	panel := e.atlasRect()
	scale := e.importScale()
	x := (float64(panel.Dx())-float64(i.source.Bounds().Dx())*scale)/2 + i.panX
	y := (float64(panel.Dy())-float64(i.source.Bounds().Dy())*scale)/2 + i.panY
	return x, y
}

func (e *editor) drawImportSource(screen *ebiten.Image) {
	i := &e.importer
	rect := e.atlasRect()
	width := max(1, rect.Dx())
	height := max(1, rect.Dy())
	if i.panel == nil || i.panel.Bounds().Dx() != width || i.panel.Bounds().Dy() != height {
		if i.panel != nil {
			i.panel.Deallocate()
		}
		i.panel = ebiten.NewImage(width, height)
	}
	i.panel.Fill(color.RGBA{R: 35, G: 35, B: 42, A: 255})
	if i.source == nil {
		ebitenutil.DebugPrintAt(i.panel, "No importer source loaded", 14, 20)
		ebitenutil.DebugPrintAt(i.panel, "Use Load Source to choose a PNG.", 14, 40)
	} else {
		scale := e.importScale()
		ox, oy := e.importOrigin()
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Scale(scale, scale)
		opts.GeoM.Translate(ox, oy)
		i.panel.DrawImage(i.source, opts)

		gridStep := i.tileSize / 2
		gridCellSize := float64(gridStep) * scale
		gridColor := color.RGBA{R: 80, G: 80, B: 90, A: 255}
		for column := 0; column <= i.source.Bounds().Dx()/gridStep; column++ {
			x := float32(ox + float64(column)*gridCellSize)
			vector.StrokeLine(i.panel, x, 0, x, float32(height), 1, gridColor, false)
		}
		for row := 0; row <= i.source.Bounds().Dy()/gridStep; row++ {
			y := float32(oy + float64(row)*gridCellSize)
			vector.StrokeLine(i.panel, 0, y, float32(width), y, 1, gridColor, false)
		}
		outlineMin, outlineMax := e.importRegionOutline()
		regionX := float32(ox + float64(outlineMin.X)*gridCellSize)
		regionY := float32(oy + float64(outlineMin.Y)*gridCellSize)
		vector.StrokeRect(
			i.panel,
			regionX,
			regionY,
			float32(float64(outlineMax.X-outlineMin.X)*gridCellSize),
			float32(float64(outlineMax.Y-outlineMin.Y)*gridCellSize),
			2,
			color.RGBA{R: 80, G: 220, B: 255, A: 255},
			false,
		)
		selectedX := float32(ox + float64(i.selectedSourceQuadrant.X)*gridCellSize)
		selectedY := float32(oy + float64(i.selectedSourceQuadrant.Y)*gridCellSize)
		vector.StrokeRect(
			i.panel,
			selectedX,
			selectedY,
			float32(gridCellSize),
			float32(gridCellSize),
			2,
			color.RGBA{R: 255, G: 220, B: 60, A: 255},
			false,
		)
	}
	drawOpts := &ebiten.DrawImageOptions{}
	drawOpts.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	screen.DrawImage(i.panel, drawOpts)
	vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(width), float32(height), 1, color.RGBA{R: 100, G: 100, B: 110, A: 255}, false)
	ebitenutil.DebugPrintAt(screen, "Left-click assigns a quadrant; right-click selects region", rect.Min.X+8, rect.Min.Y+6)
	if i.source != nil {
		ebitenutil.DebugPrintAt(
			screen,
			fmt.Sprintf(
				"Tile %d,%d  Quadrant %d,%d  Region %d,%d  Zoom %.2f",
				i.selectedSource.X,
				i.selectedSource.Y,
				i.selectedSourceQuadrant.X,
				i.selectedSourceQuadrant.Y,
				i.region.X,
				i.region.Y,
				i.zoom,
			),
			rect.Min.X+8,
			rect.Min.Y+24,
		)
	}
}

func (e *editor) drawImportOutput(screen *ebiten.Image) {
	i := &e.importer
	panel := e.panels().slots
	vector.DrawFilledRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.RGBA{R: 35, G: 35, B: 42, A: 255}, false)
	rows := 4
	if i.resultImage != nil {
		rows = i.resultImage.Bounds().Dy() / i.cellHeight
	}
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Canonical 4x%d output", rows), panel.Min.X+10, panel.Min.Y+8)
	ebitenutil.DebugPrintAt(screen, "Click a cell to edit; right-click clears its quadrant", panel.Min.X+10, panel.Min.Y+24)
	unresolved := make(map[int]bool, len(i.result.Unresolved))
	for _, slot := range i.result.Unresolved {
		unresolved[slot] = true
	}
	for slot := range 16 {
		rect := e.slotRect(slot)
		vector.DrawFilledRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), color.RGBA{R: 20, G: 20, B: 24, A: 255}, false)
		if i.resultImage != nil {
			sub := i.resultImage.SubImage(image.Rect(
				(slot%4)*i.cellWidth,
				(slot/4)*i.cellHeight,
				(slot%4+1)*i.cellWidth,
				(slot/4+1)*i.cellHeight,
			)).(*ebiten.Image)
			scale := math.Min(
				float64(rect.Dx())/float64(i.cellWidth),
				float64(rect.Dy())/float64(i.cellHeight),
			)
			width := float64(i.cellWidth) * scale
			height := float64(i.cellHeight) * scale
			opts := &ebiten.DrawImageOptions{}
			opts.GeoM.Scale(scale, scale)
			opts.GeoM.Translate(float64(rect.Min.X)+(float64(rect.Dx())-width)/2, float64(rect.Min.Y)+(float64(rect.Dy())-height)/2)
			screen.DrawImage(sub, opts)
		} else {
			e.drawSlotMask(screen, rect, slot)
		}
		border := color.RGBA{R: 100, G: 100, B: 110, A: 255}
		if unresolved[slot] {
			border = color.RGBA{R: 255, G: 80, B: 100, A: 255}
		}
		if slot == i.selectedSlot {
			border = color.RGBA{R: 255, G: 220, B: 60, A: 255}
		}
		vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 2, border, false)
		ebitenutil.DebugPrintAt(screen, strconv.Itoa(slot), rect.Min.X+4, rect.Min.Y+4)
	}
}

func (e *editor) importQuadrantGrid() (int, int, int) {
	panel := e.panels().material
	rows := 2 * e.importSegmentCount()
	cellSize := min(44, max(12, (panel.Dy()-170)/rows))
	gridWidth := 2 * cellSize
	x := panel.Min.X + (panel.Dx()-gridWidth)/2
	y := panel.Min.Y + 104
	return x, y, cellSize
}

func (e *editor) importQuadrantRect(quadrant int) image.Rectangle {
	x, y, size := e.importQuadrantGrid()
	x += quadrant % 2 * size
	y += quadrant / 2 * size
	return image.Rect(x, y, x+size, y+size)
}

func (e *editor) importButtonRect(index int) image.Rectangle {
	panel := e.panels().material
	_, gridY, cellSize := e.importQuadrantGrid()
	width := max(1, (panel.Dx()-40)/3)
	height := 28
	x := panel.Min.X + 10 + index*(width+10)
	y := gridY + 2*e.importSegmentCount()*cellSize + 12
	return image.Rect(x, y, x+width, y+height)
}

func (e *editor) importRotateRect() image.Rectangle { return e.importButtonRect(0) }
func (e *editor) importFlipRect() image.Rectangle   { return e.importButtonRect(1) }
func (e *editor) importClearRect() image.Rectangle  { return e.importButtonRect(2) }

func (e *editor) importScopeClearRect(index int) image.Rectangle {
	panel := e.panels().material
	firstRow := e.importButtonRect(0)
	width := max(1, (panel.Dx()-30)/2)
	x := panel.Min.X + 10 + index*(width+10)
	y := firstRow.Max.Y + 8
	return image.Rect(x, y, x+width, y+28)
}

func (e *editor) importCellClearRect() image.Rectangle    { return e.importScopeClearRect(0) }
func (e *editor) importTilemapClearRect() image.Rectangle { return e.importScopeClearRect(1) }

func (e *editor) drawImportDetails(screen *ebiten.Image) {
	i := &e.importer
	panel := e.panels().material
	vector.DrawFilledRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.RGBA{R: 35, G: 35, B: 42, A: 255}, false)
	quadrantNames := [4]string{"TL", "TR", "BL", "BR"}
	quadrantName := fmt.Sprintf("%s%d", quadrantNames[i.selectedQuadrant%4], i.selectedQuadrant/4+1)
	lines := []string{
		i.layout.Name,
		fmt.Sprintf("Cell %d, quadrant %s", i.selectedSlot, quadrantName),
		fmt.Sprintf("Cells %dx%d; left assigns, right selects region", i.cellWidth, i.cellHeight),
	}
	mapping := e.currentImportMapping()
	switch {
	case mapping == nil:
		lines = append(lines, "Unresolved: click an atlas quadrant to assign")
	case mapping.Empty:
		lines = append(lines, "Empty: click an atlas quadrant to assign")
	default:
		lines = append(lines, fmt.Sprintf(
			"Source %d,%d  R%d  Flip=%t",
			mapping.X,
			mapping.Y,
			mapping.Rotation,
			mapping.Flipped,
		))
	}
	for index, line := range lines {
		ebitenutil.DebugPrintAt(screen, line, panel.Min.X+10, panel.Min.Y+8+index*22)
	}
	for quadrant := range 4 * e.importSegmentCount() {
		rect := e.importQuadrantRect(quadrant)
		border := color.RGBA{R: 100, G: 100, B: 110, A: 255}
		if quadrant == i.selectedQuadrant {
			border = color.RGBA{R: 255, G: 220, B: 60, A: 255}
		}
		vector.DrawFilledRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), color.RGBA{R: 20, G: 20, B: 24, A: 255}, false)
		vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 2, border, false)
		ebitenutil.DebugPrintAt(screen, quadrantNames[quadrant%4], rect.Min.X+4, rect.Min.Y+4)
		mapping := e.importMappingAt(i.selectedSlot, quadrant)
		label := "unset"
		switch {
		case mapping == nil:
		case mapping.Empty:
			label = "empty"
		default:
			label = fmt.Sprintf("%d,%d", mapping.X, mapping.Y)
		}
		ebitenutil.DebugPrintAt(screen, label, rect.Min.X+4, rect.Min.Y+22)
	}
	labels := []string{"Rotate (R)", "Flip (H)", "Clear (Del)"}
	for index, label := range labels {
		rect := e.importButtonRect(index)
		vector.DrawFilledRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), color.RGBA{R: 70, G: 70, B: 82, A: 255}, false)
		vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 1, color.RGBA{R: 140, G: 140, B: 155, A: 255}, false)
		ebitenutil.DebugPrintAt(screen, label, rect.Min.X+6, rect.Min.Y+8)
	}
	scopeLabels := []string{"Cell (X)", "All (Shift+X)"}
	for index, label := range scopeLabels {
		rect := e.importScopeClearRect(index)
		vector.DrawFilledRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), color.RGBA{R: 70, G: 70, B: 82, A: 255}, false)
		vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), 1, color.RGBA{R: 140, G: 140, B: 155, A: 255}, false)
		ebitenutil.DebugPrintAt(screen, label, rect.Min.X+6, rect.Min.Y+8)
	}
}

func (e *editor) drawImportPreview(screen *ebiten.Image) {
	i := &e.importer
	panel := e.panels().preview
	vector.DrawFilledRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.RGBA{R: 35, G: 35, B: 42, A: 255}, false)
	ebitenutil.DebugPrintAt(screen, "Material preview", panel.Min.X+10, panel.Min.Y+8)
	if i.preview == nil {
		ebitenutil.DebugPrintAt(screen, "Convert a source to preview the material", panel.Min.X+10, panel.Min.Y+30)
		return
	}
	availableWidth := max(1, panel.Dx()-20)
	availableHeight := max(1, panel.Dy()-38)
	previewWidth := i.preview.Bounds().Dx()
	previewHeight := i.preview.Bounds().Dy()
	scale := math.Min(
		float64(availableWidth)/float64(previewWidth),
		float64(availableHeight)/float64(previewHeight),
	)
	width := float64(previewWidth) * scale
	height := float64(previewHeight) * scale
	x := float64(panel.Min.X) + (float64(panel.Dx())-width)/2
	y := float64(panel.Min.Y+28) + (float64(availableHeight)-height)/2
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Scale(scale, scale)
	opts.GeoM.Translate(x, y)
	screen.DrawImage(i.preview, opts)
}

func (e *editor) editImportSettings() {
	if e.geometryPrompt != nil {
		return
	}
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		e.status = "importer settings error: " + err.Error()
		return
	}
	var face text.Face = &text.GoTextFace{Source: fontSource, Size: 18}
	dialogWidth := min(440, max(1, e.viewWidth-40))
	dialogHeight := min(400, max(1, e.viewHeight-40))
	content := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 35, G: 35, B: 42, A: 255},
			color.NRGBA{R: 140, G: 140, B: 155, A: 255},
			2,
		)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(16)),
			widget.RowLayoutOpts.Spacing(12),
		)),
	)
	content.AddChild(widget.NewText(widget.TextOpts.Text("Importer settings", &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255})))
	nameInput := newTextInput(face, "Layout name", 180)
	nameInput.SetText(e.importer.layout.Name)
	tileInput := newTextInput(face, "16", 180, widget.TextInputOpts.Validation(numericInput))
	tileInput.SetText(strconv.Itoa(e.importer.tileSize))
	cellWidthInput := newTextInput(face, "16", 180, widget.TextInputOpts.Validation(numericInput))
	cellWidthInput.SetText(strconv.Itoa(e.importer.cellWidth))
	cellHeightInput := newTextInput(face, "16", 180, widget.TextInputOpts.Validation(numericInput))
	cellHeightInput.SetText(strconv.Itoa(e.importer.cellHeight))
	placeholderInput := newTextInput(face, "FF00FFFF", 180)
	placeholderInput.SetText(fmt.Sprintf("%02X%02X%02X%02X", e.importer.placeholder.R, e.importer.placeholder.G, e.importer.placeholder.B, e.importer.placeholder.A))
	for _, row := range []struct {
		label string
		input *widget.TextInput
	}{
		{label: "Layout name", input: nameInput},
		{label: "Logical tile size", input: tileInput},
		{label: "Source cell width", input: cellWidthInput},
		{label: "Source cell height", input: cellHeightInput},
		{label: "Placeholder RRGGBBAA", input: placeholderInput},
	} {
		fields := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{true}),
			widget.GridLayoutOpts.Spacing(8, 0),
		)))
		fields.AddChild(widget.NewText(widget.TextOpts.Text(row.label, &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255})))
		fields.AddChild(row.input)
		content.AddChild(fields)
	}
	statusText := widget.NewText(widget.TextOpts.Text("Unresolved cells use the placeholder color.", &face, color.NRGBA{R: 180, G: 180, B: 190, A: 255}))
	content.AddChild(statusText)
	buttonImages := newPickerButtonImages()
	var apply func()
	buttons := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Spacing(8),
	)))
	buttons.AddChild(newButton("Apply", face, buttonImages, func() { apply() }))
	buttons.AddChild(newButton("Cancel", face, buttonImages, func() { e.geometryPrompt.Close() }))
	content.AddChild(buttons)
	apply = func() {
		name := strings.TrimSpace(nameInput.GetText())
		if name == "" {
			statusText.Label = "Layout name cannot be empty."
			return
		}
		size, err := strconv.Atoi(strings.TrimSpace(tileInput.GetText()))
		if err != nil || size < 2 || size%2 != 0 {
			statusText.Label = "Logical tile size must be a positive even number."
			return
		}
		cellWidth, err := strconv.Atoi(strings.TrimSpace(cellWidthInput.GetText()))
		if err != nil || cellWidth != size {
			statusText.Label = "Source cell width must equal the logical tile size."
			return
		}
		cellHeight, err := strconv.Atoi(strings.TrimSpace(cellHeightInput.GetText()))
		if err != nil || cellHeight < size || cellHeight%size != 0 {
			statusText.Label = "Source cell height must be a multiple of the logical tile size."
			return
		}
		placeholder, err := parsePlaceholder(placeholderInput.GetText())
		if err != nil {
			statusText.Label = err.Error()
			return
		}
		i := &e.importer
		i.layout.Name = name
		i.layout.TileSize = size
		i.layout.CellWidth = cellWidth
		i.layout.CellHeight = cellHeight
		i.tileSize = size
		i.cellWidth = cellWidth
		i.cellHeight = cellHeight
		i.placeholder = placeholder
		segments := cellHeight / size
		resizeImportLayout(&i.layout, segments)
		i.selectedQuadrant = min(i.selectedQuadrant, 4*segments-1)
		i.region = image.Point{}
		i.resultImage = nil
		i.preview = nil
		e.geometryPrompt.Close()
		e.convertImport()
	}
	windowX := (e.viewWidth - dialogWidth) / 2
	windowY := (e.viewHeight - dialogHeight) / 2
	window := widget.NewWindow(
		widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(image.Rect(windowX, windowY, windowX+dialogWidth, windowY+dialogHeight)),
		widget.WindowOpts.MinSize(dialogWidth, dialogHeight),
		widget.WindowOpts.Contents(content),
		widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) { e.geometryPrompt = nil }),
	)
	e.geometryPrompt = window
	e.ui.AddWindow(window)
	nameInput.Focus(true)
	nameInput.SelectAll()
}
