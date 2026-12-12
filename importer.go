package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	dualgrid "github.com/davemane42/EbitenDualGrid"
	"github.com/davemane42/EbitenDualGridEditor/autotile"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type importSession struct {
	source                 *ebiten.Image
	sourcePixels           image.Image
	sourcePath             string
	layout                 autotile.Layout
	layoutPath             string
	tileSize               int
	cellWidth              int
	cellHeight             int
	region                 image.Point
	selectedSource         image.Point
	selectedSourceQuadrant image.Point
	selectedSlot           int
	selectedQuadrant       int
	placeholder            color.NRGBA
	result                 autotile.Result
	resultImage            *ebiten.Image
	preview                *ebiten.Image
	exportPath             string
	zoom                   float64
	panX                   float64
	panY                   float64
	isDragging             bool
	dragX                  int
	dragY                  int
	panel                  *ebiten.Image
}

func (e *editor) initImporter() {
	e.importer = importSession{
		layoutPath:  filepath.Join("assets", "layouts", "rpg-maker-a2.json"),
		tileSize:    tileSize,
		cellWidth:   tileSize,
		cellHeight:  tileSize,
		placeholder: color.NRGBA{R: 255, G: 0, B: 255, A: 255},
		zoom:        1,
	}
	layout, err := autotile.LoadLayout(e.importer.layoutPath)
	if err != nil {
		e.status = "importer layout error: " + err.Error()
		return
	}
	e.importer.layout = layout
}

func (e *editor) enterImporter() {
	e.importMode = true
	e.rebuildUI()
	if e.importer.source == nil {
		e.status = "Importer: choose Load Source"
	}
}

func (e *editor) leaveImporter() {
	e.importMode = false
	e.importer.isDragging = false
	e.rebuildUI()
	e.previewDirty = true
}

func (e *editor) rebuildUI() {
	ui, err := e.newUI()
	if err != nil {
		e.status = "UI error: " + err.Error()
		return
	}
	e.ui = ui
}

func (e *editor) openImportSource(path string) {
	file, err := os.Open(path)
	if err != nil {
		e.status = "source load error: " + err.Error()
		return
	}
	pixels, err := png.Decode(file)
	closeErr := file.Close()
	if err != nil {
		e.status = "source load error: " + err.Error()
		return
	}
	if closeErr != nil {
		e.status = "source load error: " + closeErr.Error()
		return
	}
	layout, err := autotile.LoadLayout(e.importer.layoutPath)
	if err != nil {
		e.status = "layout load error: " + err.Error()
		return
	}
	i := &e.importer
	i.layout = layout
	i.tileSize = layout.TileSize
	i.cellWidth = layout.CellWidth
	i.cellHeight = layout.CellHeight
	i.layout.Name = strings.TrimSuffix(filepath.Base(e.importer.layoutPath), filepath.Ext(e.importer.layoutPath))
	i.selectedSlot = 0
	i.selectedQuadrant = 0
	i.sourcePixels = pixels
	i.source = ebiten.NewImageFromImage(pixels)
	i.sourcePath = path
	i.region = image.Point{}
	i.selectedSource = image.Point{}
	i.selectedSourceQuadrant = image.Point{}
	i.preview = nil
	i.result = autotile.Result{}
	i.resultImage = nil
	i.zoom = 1
	i.panX = 0
	i.panY = 0
	e.status = fmt.Sprintf("loaded source %s; tile size %d", path, i.tileSize)
	e.convertImport()
}

func (e *editor) openImportLayout(path string) {
	layout, err := autotile.LoadLayout(path)
	if err != nil {
		e.status = "layout load error: " + err.Error()
		return
	}
	i := &e.importer
	i.layout = layout
	i.tileSize = layout.TileSize
	i.cellWidth = layout.CellWidth
	i.cellHeight = layout.CellHeight
	i.layout.Name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	i.layoutPath = path
	i.region = image.Point{}
	i.preview = nil
	i.result = autotile.Result{}
	i.resultImage = nil
	e.status = "loaded layout " + layout.Name
	e.convertImport()
}

func (e *editor) saveImportLayout() {
	startPath := e.importer.layoutPath
	if startPath == "" {
		startPath = filepath.Join("assets", "layouts", "layout.json")
	}
	e.openFilePickerModeFormat("Save Layout", startPath, []string{".json"}, nil, true, "json")
}

func (e *editor) saveImportLayoutTo(path, _ string) {
	e.importer.layout.UpdateFootprint()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		e.status = "layout save error: " + err.Error()
		return
	}
	if err := autotile.SaveLayout(path, e.importer.layout); err != nil {
		e.status = "layout save error: " + err.Error()
		return
	}
	e.importer.layoutPath = path
	e.status = "saved layout " + path
}

func (e *editor) convertImport() {
	i := &e.importer
	if i.sourcePixels == nil {
		e.status = "load a source image before converting"
		return
	}
	i.result = autotile.Result{}
	i.resultImage = nil
	i.preview = nil
	result, err := autotile.Convert(i.sourcePixels, i.layout, autotile.Options{
		Region:      i.region,
		Placeholder: i.placeholder,
	})
	if err != nil {
		e.status = "conversion error: " + err.Error()
		return
	}
	i.result = result
	i.resultImage = ebiten.NewImageFromImage(result.Image)
	if err := e.rebuildImportPreview(); err != nil {
		e.status = "importer preview error: " + err.Error()
		return
	}
	e.status = fmt.Sprintf(
		"converted %s; %d unresolved cells",
		i.layout.Name,
		len(result.Unresolved),
	)
}

func (e *editor) rebuildImportPreview() error {
	i := &e.importer
	mat, err := dualgrid.NewMaterialFromTilemap(
		i.tileSize,
		i.resultImage,
		nil,
		dualgrid.WithCellSize(i.cellWidth, i.cellHeight),
		dualgrid.WithOrigin(i.cellWidth/2, i.cellHeight),
	)
	if err != nil {
		return err
	}
	dg := dualgrid.NewDualGrid(5, 5, i.tileSize, 0)
	dg.AddMaterial(transparentMaterial(i.tileSize))
	dg.AddMaterial(mat)
	pattern := [5][5]bool{
		{false, true, true, false, false},
		{true, true, true, true, false},
		{true, true, true, true, true},
		{false, true, true, true, true},
		{false, false, true, true, false},
	}
	for y := range 5 {
		for x := range 5 {
			if pattern[y][x] {
				dg.SetCell(x, y, 1)
			}
		}
	}
	overhang := max(0, i.cellHeight-i.tileSize)
	i.preview = ebiten.NewImage(6*i.tileSize, 6*i.tileSize+overhang)
	worldView := image.Rect(0, -overhang, 6*i.tileSize, 6*i.tileSize)
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Translate(0, float64(overhang))
	dg.DrawTo(i.preview, worldView, opts)
	return nil
}

func (e *editor) importSegmentCount() int {
	if e.importer.tileSize <= 0 || e.importer.cellHeight < e.importer.tileSize {
		return 1
	}
	return e.importer.cellHeight / e.importer.tileSize
}

func (e *editor) currentImportCell() *autotile.Cell {
	i := &e.importer
	index := i.selectedSlot*e.importSegmentCount() + i.selectedQuadrant/4
	if index < 0 || index >= len(i.layout.Cells) {
		return nil
	}
	return &i.layout.Cells[index]
}

func (e *editor) currentImportMapping() *autotile.Quadrant {
	return e.importMappingAt(e.importer.selectedSlot, e.importer.selectedQuadrant)
}

func (e *editor) importMappingAt(slot, quadrant int) *autotile.Quadrant {
	i := &e.importer
	index := slot*e.importSegmentCount() + quadrant/4
	if index < 0 || index >= len(i.layout.Cells) {
		return nil
	}
	return i.layout.Cells[index].Quadrant(quadrant % 4)
}

func resizeImportLayout(layout *autotile.Layout, segments int) {
	oldSegments := len(layout.Cells) / 16
	cells := make([]autotile.Cell, 16*segments)
	for slot := range 16 {
		for segment := range min(segments, oldSegments) {
			cells[slot*segments+segment] = layout.Cells[slot*oldSegments+segment]
		}
	}
	layout.Cells = cells
}

func (e *editor) updateImporter() {
	if inpututil.IsKeyJustPressed(ebiten.KeyM) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		e.leaveImporter()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		e.editImportSettings()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyS) {
		e.saveImportLayout()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		e.exportImport()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		e.rotateImportQuadrant()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyH) {
		e.flipImportQuadrant()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		e.clearImportQuadrant()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyX) {
		isShiftPressed := ebiten.IsKeyPressed(ebiten.KeyShift) ||
			ebiten.IsKeyPressed(ebiten.KeyShiftLeft) ||
			ebiten.IsKeyPressed(ebiten.KeyShiftRight)
		if isShiftPressed {
			e.clearImportTilemap()
		} else {
			e.clearImportCell()
		}
	}

	mx, my := ebiten.CursorPosition()
	i := &e.importer
	if i.source != nil && image.Pt(mx, my).In(e.atlasRect()) {
		if _, wheelY := ebiten.Wheel(); wheelY != 0 {
			e.zoomImportAt(mx, my, wheelY)
		}
	}
	if i.source != nil && ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) {
		if i.isDragging {
			i.panX += float64(mx - i.dragX)
			i.panY += float64(my - i.dragY)
		}
		i.isDragging = true
		i.dragX, i.dragY = mx, my
	} else {
		i.isDragging = false
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		e.clickImporter(mx, my)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if image.Pt(mx, my).In(e.atlasRect()) {
			if tile, ok := e.importTileAt(mx, my); ok {
				e.selectImportRegion(tile)
			}
			return
		}
		if slot := e.slotAt(mx, my); slot >= 0 {
			e.selectImportSlot(slot)
			e.clearImportQuadrant()
		}
	}
}

func (e *editor) clickImporter(mx, my int) {
	point := image.Pt(mx, my)
	switch {
	case point.In(e.importRotateRect()):
		e.rotateImportQuadrant()
		return
	case point.In(e.importFlipRect()):
		e.flipImportQuadrant()
		return
	case point.In(e.importClearRect()):
		e.clearImportQuadrant()
		return
	case point.In(e.importCellClearRect()):
		e.clearImportCell()
		return
	case point.In(e.importTilemapClearRect()):
		e.clearImportTilemap()
		return
	}
	for quadrant := range 4 * e.importSegmentCount() {
		if point.In(e.importQuadrantRect(quadrant)) {
			e.selectImportQuadrant(quadrant)
			return
		}
	}
	if slot := e.slotAt(mx, my); slot >= 0 {
		e.selectImportSlot(slot)
		return
	}
	if !point.In(e.atlasRect()) {
		return
	}
	if quadrant, ok := e.importQuadrantAt(mx, my); ok {
		e.assignImportQuadrant(quadrant)
	}
}

func (e *editor) importRegionQuadrantOrigin() image.Point {
	return image.Pt(
		e.importer.region.X*2,
		e.importer.region.Y*2,
	)
}

func (e *editor) selectImportRegion(tile image.Point) {
	i := &e.importer
	i.selectedSource = tile
	i.region = tile
	i.selectedSourceQuadrant = e.importRegionQuadrantOrigin()
	e.convertImport()
}

func (e *editor) selectImportSlot(slot int) {
	i := &e.importer
	i.selectedSlot = slot
	mapping := e.currentImportMapping()
	if mapping == nil || mapping.Empty {
		segments := e.importSegmentCount()
		for quadrant := range 4 * segments {
			index := slot*segments + quadrant/4
			if index >= len(i.layout.Cells) {
				break
			}
			candidate := i.layout.Cells[index].Quadrant(quadrant % 4)
			if candidate != nil && !candidate.Empty {
				i.selectedQuadrant = quadrant
				break
			}
		}
	}
	e.syncImportSourceSelection()
}

func (e *editor) selectImportQuadrant(quadrant int) {
	e.importer.selectedQuadrant = quadrant
	e.syncImportSourceSelection()
}

func (e *editor) importRegionOutline() (image.Point, image.Point) {
	origin := e.importRegionQuadrantOrigin()
	topLeft := origin
	bottomRight := origin
	hasMappings := false
	for _, cell := range e.importer.layout.Cells {
		for quadrant := range 4 {
			mapping := cell.Quadrant(quadrant)
			if mapping == nil || mapping.Empty {
				continue
			}
			x := origin.X + mapping.X
			y := origin.Y + mapping.Y
			if !hasMappings {
				topLeft = image.Pt(x, y)
				bottomRight = image.Pt(x+1, y+1)
				hasMappings = true
				continue
			}
			topLeft.X = min(topLeft.X, x)
			topLeft.Y = min(topLeft.Y, y)
			bottomRight.X = max(bottomRight.X, x+1)
			bottomRight.Y = max(bottomRight.Y, y+1)
		}
	}
	return topLeft, bottomRight
}

func (e *editor) syncImportSourceSelection() {
	i := &e.importer
	mapping := e.currentImportMapping()
	if mapping == nil || mapping.Empty {
		return
	}
	origin := e.importRegionQuadrantOrigin()
	x := origin.X + mapping.X
	y := origin.Y + mapping.Y
	i.selectedSourceQuadrant = image.Pt(x, y)
	i.selectedSource = image.Pt(x/2, y/2)
}

func (e *editor) assignImportQuadrant(source image.Point) {
	i := &e.importer
	origin := e.importRegionQuadrantOrigin()
	mapping := &autotile.Quadrant{
		X: source.X - origin.X,
		Y: source.Y - origin.Y,
	}
	cell := e.currentImportCell()
	if cell == nil {
		return
	}
	if current := cell.Quadrant(i.selectedQuadrant % 4); current != nil && !current.Empty {
		mapping.Flipped = current.Flipped
		mapping.Rotation = current.Rotation
	}
	cell.SetQuadrant(i.selectedQuadrant%4, mapping)
	i.selectedSourceQuadrant = source
	i.selectedSource = image.Pt(source.X/2, source.Y/2)
	e.convertImport()
}

func (e *editor) rotateImportQuadrant() {
	mapping := e.currentImportMapping()
	if mapping == nil || mapping.Empty {
		return
	}
	mapping.Rotation = (mapping.Rotation + 90) % 360
	e.convertImport()
}

func (e *editor) flipImportQuadrant() {
	mapping := e.currentImportMapping()
	if mapping == nil || mapping.Empty {
		return
	}
	mapping.Flipped = !mapping.Flipped
	e.convertImport()
}

func (e *editor) clearImportQuadrant() {
	cell := e.currentImportCell()
	if cell == nil {
		return
	}
	cell.SetQuadrant(
		e.importer.selectedQuadrant%4,
		&autotile.Quadrant{Empty: true},
	)
	e.convertImport()
}

func (e *editor) clearImportCell() {
	segments := e.importSegmentCount()
	for segment := range segments {
		cellIndex := e.importer.selectedSlot*segments + segment
		if cellIndex >= len(e.importer.layout.Cells) {
			continue
		}
		clearImportCellData(&e.importer.layout.Cells[cellIndex])
	}
	e.convertImport()
}

func (e *editor) clearImportTilemap() {
	for index := range e.importer.layout.Cells {
		clearImportCellData(&e.importer.layout.Cells[index])
	}
	e.convertImport()
}

func clearImportCellData(cell *autotile.Cell) {
	for quadrant := range 4 {
		cell.SetQuadrant(quadrant, &autotile.Quadrant{Empty: true})
	}
}

func (e *editor) importTileAt(mx, my int) (image.Point, bool) {
	quadrant, ok := e.importQuadrantAt(mx, my)
	if !ok {
		return image.Point{}, false
	}
	return image.Pt(quadrant.X/2, quadrant.Y/2), true
}

func (e *editor) importQuadrantAt(mx, my int) (image.Point, bool) {
	i := &e.importer
	if i.source == nil || i.tileSize <= 0 {
		return image.Point{}, false
	}
	panel := e.atlasRect()
	ox, oy := e.importOrigin()
	halfTile := float64(i.tileSize/2) * e.importScale()
	sourceX := (float64(mx-panel.Min.X) - ox) / halfTile
	sourceY := (float64(my-panel.Min.Y) - oy) / halfTile
	if sourceX < 0 || sourceY < 0 {
		return image.Point{}, false
	}
	x := int(sourceX)
	y := int(sourceY)
	if x >= i.source.Bounds().Dx()/(i.tileSize/2) || y >= i.source.Bounds().Dy()/(i.tileSize/2) {
		return image.Point{}, false
	}
	return image.Pt(x, y), true
}

func (e *editor) zoomImportAt(mx, my int, wheelY float64) {
	i := &e.importer
	panel := e.atlasRect()
	px := float64(mx - panel.Min.X)
	py := float64(my - panel.Min.Y)
	ox, oy := e.importOrigin()
	oldScale := e.importScale()
	tileX := (px - ox) / (float64(i.cellWidth) * oldScale)
	tileY := (py - oy) / (float64(i.tileSize) * oldScale)
	i.zoom = max(0.5, min(8, i.zoom*math.Pow(1.15, wheelY)))
	newScale := e.importScale()
	baseX := (float64(panel.Dx()) - float64(i.source.Bounds().Dx())*newScale) / 2
	baseY := (float64(panel.Dy()) - float64(i.source.Bounds().Dy())*newScale) / 2
	i.panX = px - tileX*float64(i.cellWidth)*newScale - baseX
	i.panY = py - tileY*float64(i.tileSize)*newScale - baseY
}

func (e *editor) exportImport() {
	if e.importer.resultImage == nil {
		e.status = "convert a source before exporting"
		return
	}
	e.exportFormat = "png"
	e.openFilePickerModeFormat("Export canonical PNG", e.importExportPath(), []string{".png"}, nil, true, "png")
}

func (e *editor) importExportPath() string {
	if e.importer.exportPath != "" {
		return e.importer.exportPath
	}
	base := "material"
	if e.importer.sourcePath != "" {
		base = strings.TrimSuffix(filepath.Base(e.importer.sourcePath), filepath.Ext(e.importer.sourcePath))
	}
	return filepath.Join("assets", "data", base+"_dual.png")
}

func (e *editor) exportImportTo(path, _ string) {
	if e.importer.resultImage == nil {
		e.status = "convert a source before exporting"
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		e.status = "export error: " + err.Error()
		return
	}
	if err := writeExportImage(path, "png", e.importer.result.Image); err != nil {
		e.status = "export error: " + err.Error()
		return
	}
	e.importer.exportPath = path
	e.status = "exported canonical PNG " + path
}

func parsePlaceholder(value string) (color.NRGBA, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if len(value) != 6 && len(value) != 8 {
		return color.NRGBA{}, fmt.Errorf("placeholder must be RRGGBB or RRGGBBAA")
	}
	channels := [4]uint8{0, 0, 0, 255}
	for index := range len(value) / 2 {
		channel, err := strconv.ParseUint(value[index*2:index*2+2], 16, 8)
		if err != nil {
			return color.NRGBA{}, fmt.Errorf("placeholder must contain only hexadecimal digits")
		}
		channels[index] = uint8(channel)
	}
	return color.NRGBA{R: channels[0], G: channels[1], B: channels[2], A: channels[3]}, nil
}
