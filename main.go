package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"strings"

	dualgrid "github.com/davemane42/EbitenDualGrid"
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.design/x/clipboard"
)

const (
	screenW  = 1280
	screenH  = 800
	tileSize = 16
)

type editor struct {
	atlas            *ebiten.Image
	atlasCols        int
	atlasRows        int
	atlasZoom        float64
	atlasPanX        float64
	atlasPanY        float64
	atlasDragging    bool
	atlasDragX       int
	atlasDragY       int
	atlasPanel       *ebiten.Image
	mask             *ebiten.Image
	generated        *ebiten.Image
	generateDirty    bool
	texture          *ebiten.Image
	presetFile       *PresetFile
	presetPath       string
	atlasPath        string
	maskPath         string
	ui               *ebitenui.UI
	savePrompt       *widget.Window
	geometryPrompt   *widget.Window
	filePrompt       *widget.Window
	activeFilePicker *filePicker
	clipboardErr     error
	importMode       bool
	importer         importSession

	selectedTile int
	selectedSlot int
	exportFormat string
	exportPath   string

	preview      *ebiten.Image
	previewDirty bool
	status       string
	viewWidth    int
	viewHeight   int
	toolbar      *widget.Container
}

func main() {
	atlasPath := flag.String("atlas", "", "atlas image path")
	maskPath := flag.String("mask", "assets/masks/basicMask.png", "mask image path")
	cellWidth := flag.Int("cell-width", 16, "source cell width")
	cellHeight := flag.Int("cell-height", 16, "source cell height")
	importSource := flag.String("import-source", "", "importer source PNG path")
	importLayout := flag.String("import-layout", "", "importer layout JSON path")
	startImporter := flag.Bool("import", false, "start in importer mode")
	flag.Parse()

	mask, _, maskErr := ebitenutil.NewImageFromFile(*maskPath)
	e := &editor{
		atlasZoom:    1,
		atlasPanel:   ebiten.NewImage(620, 750),
		mask:         mask,
		maskPath:     *maskPath,
		selectedTile: 0,
		selectedSlot: 0,
		previewDirty: true,
		exportFormat: "png",
		status:       "Choose Load Atlas to begin",
	}
	e.clipboardErr = clipboard.Init()
	e.presetFile = &PresetFile{
		TileSize: tileSize,
		Material: newPreset("Material", tileSize),
	}
	e.presetFile.Material.CellWidth = *cellWidth
	e.presetFile.Material.CellHeight = *cellHeight
	e.presetFile.Material.OriginX = *cellWidth / 2
	e.presetFile.Material.OriginY = *cellHeight
	if maskErr != nil {
		e.status = "mask load error: " + maskErr.Error()
	}
	e.ensurePreset()
	e.initImporter()
	e.importer.cellWidth = *cellWidth
	e.importer.cellHeight = *cellHeight
	e.importer.layout.TileSize = tileSize
	e.importer.layout.CellWidth = *cellWidth
	e.importer.layout.CellHeight = *cellHeight
	resizeImportLayout(&e.importer.layout, *cellHeight/tileSize)

	if *atlasPath != "" {
		if err := e.loadAtlas(*atlasPath); err != nil {
			e.status = err.Error()
		}
	}
	var err error
	e.ui, err = e.newUI()
	if err != nil {
		log.Fatal(err)
	}
	if *importLayout != "" {
		e.openImportLayout(*importLayout)
	}
	if *importSource != "" {
		e.openImportSource(*importSource)
	}
	if *startImporter {
		e.enterImporter()
	}

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Autotile Material Editor")
	if err := ebiten.RunGame(e); err != nil {
		log.Fatal(err)
	}
}

func (e *editor) loadAtlas(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return errors.New("atlas path is empty")
	}
	atlas, _, err := ebitenutil.NewImageFromFile(path)
	if err != nil {
		return fmt.Errorf("atlas load error: %w", err)
	}
	width := atlas.Bounds().Dx()
	height := atlas.Bounds().Dy()
	cellWidth := e.currentPreset().CellWidth
	cellHeight := e.currentPreset().CellHeight
	if width < cellWidth || height < cellHeight || width%cellWidth != 0 || height%cellHeight != 0 {
		return fmt.Errorf("atlas dimensions %dx%d must be positive multiples of cell size %dx%d", width, height, cellWidth, cellHeight)
	}

	e.atlas = atlas
	e.atlasCols = width / cellWidth
	e.atlasRows = height / cellHeight
	e.atlasPath = path
	e.atlasZoom = 1
	e.atlasPanX = 0
	e.atlasPanY = 0
	e.selectedTile = 0
	e.generated = nil
	e.generateDirty = true
	e.previewDirty = true
	e.presetFile.Atlas = path
	return nil
}

func (e *editor) openAtlas(path string) {
	if err := e.loadAtlas(path); err != nil {
		e.status = err.Error()
		return
	}
	e.status = "loaded atlas " + e.atlasPath
	e.generateCurrent()
}

func (e *editor) loadMask() {
	e.openFilePicker("Load Mask", e.maskPath, []string{".png"}, e.openMask)
}

func (e *editor) openMask(path string) {
	mask, _, err := ebitenutil.NewImageFromFile(path)
	if err != nil {
		e.status = "mask load error: " + err.Error()
		return
	}
	e.mask = mask
	e.maskPath = path
	e.status = "loaded mask " + path
	e.generateCurrent()
}

func (e *editor) ensurePreset() {
	if e.presetFile.TileSize <= 0 {
		e.presetFile.TileSize = tileSize
	}
	if e.presetFile.Material.Name == "" {
		e.presetFile.Material.Name = "Material"
	}
	if e.presetFile.Material.CellWidth <= 0 {
		e.presetFile.Material.CellWidth = tileSize
	}
	if e.presetFile.Material.CellHeight <= 0 {
		e.presetFile.Material.CellHeight = tileSize
	}
	if e.presetFile.Material.OriginX == 0 && e.presetFile.Material.OriginY == 0 {
		e.presetFile.Material.OriginX = e.presetFile.Material.CellWidth / 2
		e.presetFile.Material.OriginY = e.presetFile.Material.CellHeight
	}
}

func (e *editor) currentPreset() MaterialPreset {
	return e.presetFile.Material
}

func (e *editor) setCurrentPreset(p MaterialPreset) {
	e.presetFile.Material = p
	e.generated = nil
	e.generateDirty = true
	e.previewDirty = true
}

func (e *editor) Update() error {
	e.ui.Update()
	if e.generateDirty {
		e.generateCurrent()
	}
	if e.previewDirty {
		e.rebuildPreview()
	}
	if e.filePrompt != nil {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			e.filePrompt.Close()
		}
		if e.activeFilePicker != nil {
			e.activeFilePicker.handleClipboardShortcuts()
		}
		if e.activeFilePicker != nil && !e.activeFilePicker.isEditingText() {
			if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
				e.activeFilePicker.selectBoundary(false)
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyEnd) {
				e.activeFilePicker.selectBoundary(true)
			}
		}
		return nil
	}
	if e.geometryPrompt != nil {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			e.geometryPrompt.Close()
		}
		return nil
	}
	if e.savePrompt != nil {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			e.savePrompt.Close()
		}
		return nil
	}
	if e.importMode {
		e.updateImporter()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		e.enterImporter()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		e.editGeometry()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		e.exportCurrent()
	}

	mx, my := ebiten.CursorPosition()
	if e.atlas != nil && image.Pt(mx, my).In(e.atlasRect()) {
		if _, wy := ebiten.Wheel(); wy != 0 {
			panel := e.atlasRect()
			px := float64(mx - panel.Min.X)
			py := float64(my - panel.Min.Y)
			ox, oy := e.atlasOrigin()
			scale := e.atlasScale()
			preset := e.currentPreset()
			cellWidth := float64(preset.CellWidth) * scale
			cellHeight := float64(preset.CellHeight) * scale
			atlasX := (px - ox) / cellWidth
			atlasY := (py - oy) / cellHeight
			e.atlasZoom = math.Max(0.5, math.Min(8, e.atlasZoom*math.Pow(1.15, wy)))
			newScale := e.atlasScale()
			newCellWidth := float64(preset.CellWidth) * newScale
			newCellHeight := float64(preset.CellHeight) * newScale
			aw := float64(e.atlas.Bounds().Dx())
			ah := float64(e.atlas.Bounds().Dy())
			baseOx := (float64(panel.Dx()) - aw*newScale) / 2
			baseOy := (float64(panel.Dy()) - ah*newScale) / 2
			e.atlasPanX = px - atlasX*newCellWidth - baseOx
			e.atlasPanY = py - atlasY*newCellHeight - baseOy
		}
	}
	if e.atlas != nil && ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) {
		if e.atlasDragging {
			e.atlasPanX += float64(mx - e.atlasDragX)
			e.atlasPanY += float64(my - e.atlasDragY)
		}
		e.atlasDragging = true
		e.atlasDragX, e.atlasDragY = mx, my
	} else {
		e.atlasDragging = false
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && image.Pt(mx, my).In(e.atlasRect()) {
		if tile := e.atlasTileAt(mx, my); tile >= 0 {
			e.selectedTile = tile
			e.generateCurrent()
		}
	}
	return nil
}

func (e *editor) savePresetAs(name string) {
	name = strings.TrimSpace(name)
	path, err := presetPathForName(name)
	if err != nil {
		e.status = "save error: " + err.Error()
		return
	}
	pf := *e.presetFile
	pf.Material.Name = name
	if err := savePresetFile(path, &pf); err != nil {
		e.status = "save error: " + err.Error()
		return
	}
	*e.presetFile = pf
	e.presetPath = path
	e.previewDirty = true
	if e.savePrompt != nil {
		e.savePrompt.Close()
	}
	e.status = "saved " + path
}

func (e *editor) loadPreset() {
	e.openFilePicker("Load Preset", e.presetPath, []string{".json"}, e.loadPresetFromPath)
}

func (e *editor) loadPresetFromPath(path string) {
	pf, err := loadPresetFile(path)
	if err != nil {
		e.status = "load error: " + err.Error()
		return
	}
	previous := e.presetFile
	e.presetFile = pf
	e.ensurePreset()
	if pf.Atlas != "" {
		if err := e.loadAtlas(pf.Atlas); err != nil {
			e.presetFile = previous
			e.status = err.Error()
			return
		}
	}
	e.presetPath = path
	e.generated = nil
	e.generateDirty = true
	e.previewDirty = true
	e.status = "loaded " + e.presetPath
}

func (e *editor) rebuildPreview() {
	if e.atlas == nil {
		e.texture = nil
		e.preview = nil
		e.previewDirty = false
		return
	}
	e.texture = e.currentTexture()
	p := e.currentPreset()
	logicalTileSize := e.presetFile.TileSize
	mat, err := dualgrid.NewMaterialFromTilemap(
		logicalTileSize,
		e.texture,
		nil,
		dualgrid.WithCellSize(p.CellWidth, p.CellHeight),
		dualgrid.WithOrigin(p.OriginX, p.OriginY),
	)
	if err != nil {
		e.status = "preview error: " + err.Error()
		e.previewDirty = false
		return
	}

	dg := dualgrid.NewDualGrid(5, 5, logicalTileSize, 0)
	dg.AddMaterial(transparentMaterial(logicalTileSize))
	dg.AddMaterial(mat)
	pattern := [5][5]bool{
		{false, true, true, false, false},
		{true, true, true, true, false},
		{true, true, true, true, true},
		{false, true, true, true, true},
		{false, false, true, true, false},
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			if pattern[y][x] {
				dg.SetCell(x, y, 1)
			}
		}
	}

	overhang := max(0, p.OriginY-logicalTileSize)
	e.preview = ebiten.NewImage(6*logicalTileSize, 6*logicalTileSize+overhang)
	worldView := image.Rect(0, -overhang, 6*logicalTileSize, 6*logicalTileSize)
	var opts ebiten.DrawImageOptions
	opts.GeoM.Translate(0, float64(overhang))
	dg.DrawTo(e.preview, worldView, &opts)
	e.previewDirty = false
}

func (e *editor) currentTexture() *ebiten.Image {
	if e.atlas == nil {
		return nil
	}
	if e.generated != nil {
		return e.generated
	}
	p := e.currentPreset()
	return p.BuildSourceTexture(e.atlas, e.atlasCols)
}

func (e *editor) generateCurrent() {
	e.generateDirty = false
	if e.atlas == nil {
		e.status = "load an atlas before generating"
		return
	}
	if e.mask == nil {
		e.status = "no mask loaded"
		return
	}
	p := e.currentPreset()
	expectedMaskWidth := 4 * p.CellWidth
	maskHeight := e.mask.Bounds().Dy()
	if e.mask.Bounds().Dx() != expectedMaskWidth || maskHeight < 4*p.CellHeight || maskHeight%p.CellHeight != 0 {
		e.status = fmt.Sprintf(
			"mask must be %d pixels wide and at least %d pixels high with %d-pixel rows, got %dx%d",
			expectedMaskWidth,
			4*p.CellHeight,
			p.CellHeight,
			e.mask.Bounds().Dx(),
			maskHeight,
		)
		return
	}
	e.generated = generateTexture(e.atlas, e.atlasCols, e.selectedTile, e.mask, p.CellWidth, p.CellHeight)
	e.previewDirty = true
	e.status = fmt.Sprintf("generated 4x%d %s", maskHeight/p.CellHeight, e.currentPreset().Name)
}

func generateTexture(atlas *ebiten.Image, atlasCols, sourceTile int, mask *ebiten.Image, width, height int) *ebiten.Image {
	sx := (sourceTile % atlasCols) * width
	sy := (sourceTile / atlasCols) * height
	srcTile := ebiten.NewImage(width, height)
	srcOpts := &ebiten.DrawImageOptions{}
	srcTile.DrawImage(atlas.SubImage(image.Rect(sx, sy, sx+width, sy+height)).(*ebiten.Image), srcOpts)
	halfWidth := width / 2
	halfHeight := height / 2
	rightWidth := width - halfWidth
	bottomHeight := height - halfHeight

	rows := mask.Bounds().Dy() / height
	out := ebiten.NewImage(4*width, rows*height)
	for index := range 4 * rows {
		tile := ebiten.NewImage(width, height)
		drawQuadrant(tile, srcTile, halfWidth, halfHeight, 0, 0, halfWidth, halfHeight)
		drawQuadrant(tile, srcTile, 0, halfHeight, halfWidth, 0, rightWidth, halfHeight)
		drawQuadrant(tile, srcTile, halfWidth, 0, 0, halfHeight, halfWidth, bottomHeight)
		drawQuadrant(tile, srcTile, 0, 0, halfWidth, halfHeight, rightWidth, bottomHeight)

		col, row := index%4, index/4
		if index < 16 {
			col, row = dualgrid.SourceCell(dualgrid.Shape(index))
		}
		mx := col * width
		my := row * height
		maskTile := mask.SubImage(image.Rect(mx, my, mx+width, my+height)).(*ebiten.Image)
		applyMask(tile, maskTile, width, height)

		outOpts := &ebiten.DrawImageOptions{}
		outOpts.GeoM.Translate(float64(mx), float64(my))
		out.DrawImage(tile, outOpts)
	}
	return out
}

func drawQuadrant(dst, src *ebiten.Image, sx, sy, dx, dy, width, height int) {
	sub := src.SubImage(image.Rect(sx, sy, sx+width, sy+height)).(*ebiten.Image)
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Translate(float64(dx), float64(dy))
	dst.DrawImage(sub, opts)
}

func applyMask(tile, maskTile *ebiten.Image, width, height int) {
	tilePixels := make([]byte, width*height*4)
	maskPixels := make([]byte, width*height*4)
	tile.ReadPixels(tilePixels)
	maskTile.ReadPixels(maskPixels)
	for i := 0; i < len(tilePixels); i += 4 {
		a := uint16(tilePixels[i+3]) * uint16(maskPixels[i+3]) / 255
		tilePixels[i+3] = uint8(a)
	}
	tile.WritePixels(tilePixels)
}

func transparentMaterial(ts int) dualgrid.Material {
	img := ebiten.NewImage(4*ts, 4*ts)
	mat, err := dualgrid.NewMaterialFromTilemap(ts, img, nil)
	if err != nil {
		log.Fatal(err)
	}
	return mat
}

func (e *editor) Draw(screen *ebiten.Image) {
	e.viewWidth = max(1, screen.Bounds().Dx())
	e.viewHeight = max(1, screen.Bounds().Dy())
	screen.Fill(color.RGBA{24, 24, 30, 255})
	if e.importMode {
		e.drawImporter(screen)
		e.ui.Draw(screen)
		e.drawCursor(screen)
		if e.status != "" {
			ebitenutil.DebugPrintAt(screen, e.status, e.panels().slots.Min.X, max(0, e.viewHeight-20))
		}
		return
	}
	e.drawAtlas(screen)
	e.drawGenerated(screen)
	e.drawMask(screen)
	e.drawPreview(screen)
	e.ui.Draw(screen)
	e.drawCursor(screen)
	if e.status != "" {
		ebitenutil.DebugPrintAt(screen, e.status, e.panels().slots.Min.X, max(0, e.viewHeight-20))
	}
}

func (e *editor) atlasScale() float64 {
	aw := float64(e.atlas.Bounds().Dx())
	ah := float64(e.atlas.Bounds().Dy())
	panel := e.atlasRect()
	fit := math.Min(float64(panel.Dx())/aw, float64(panel.Dy())/ah)
	return fit * e.atlasZoom
}

func (e *editor) atlasOrigin() (float64, float64) {
	aw := float64(e.atlas.Bounds().Dx())
	ah := float64(e.atlas.Bounds().Dy())
	panel := e.atlasRect()
	scale := e.atlasScale()
	ox := (float64(panel.Dx())-aw*scale)/2 + e.atlasPanX
	oy := (float64(panel.Dy())-ah*scale)/2 + e.atlasPanY
	return ox, oy
}

func (e *editor) atlasTileAt(mx, my int) int {
	if e.atlas == nil || e.atlasCols == 0 || e.atlasRows == 0 {
		return -1
	}
	panel := e.atlasRect()
	px := float64(mx - panel.Min.X)
	py := float64(my - panel.Min.Y)
	if px < 0 || py < 0 || px >= float64(panel.Dx()) || py >= float64(panel.Dy()) {
		return -1
	}
	ox, oy := e.atlasOrigin()
	scale := e.atlasScale()
	preset := e.currentPreset()
	col := int((px - ox) / (float64(preset.CellWidth) * scale))
	row := int((py - oy) / (float64(preset.CellHeight) * scale))
	if col < 0 || col >= e.atlasCols || row < 0 || row >= e.atlasRows {
		return -1
	}
	return row*e.atlasCols + col
}

func (e *editor) slotAt(mx, my int) int {
	for i := 0; i < 16; i++ {
		if image.Pt(mx, my).In(e.slotRect(i)) {
			return i
		}
	}
	return -1
}

func (e *editor) drawAtlas(screen *ebiten.Image) {
	rect := e.atlasRect()
	width := max(1, rect.Dx())
	height := max(1, rect.Dy())
	if e.atlasPanel == nil || e.atlasPanel.Bounds().Dx() != width || e.atlasPanel.Bounds().Dy() != height {
		if e.atlasPanel != nil {
			e.atlasPanel.Deallocate()
		}
		e.atlasPanel = ebiten.NewImage(width, height)
	}
	panel := e.atlasPanel
	panel.Fill(color.RGBA{35, 35, 42, 255})
	if e.atlas == nil {
		ebitenutil.DebugPrintAt(panel, "No atlas loaded", 14, 20)
		ebitenutil.DebugPrintAt(panel, "Use Load Atlas to choose a PNG.", 14, 40)
	} else {
		scale := e.atlasScale()
		ox, oy := e.atlasOrigin()
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Scale(scale, scale)
		opts.GeoM.Translate(ox, oy)
		panel.DrawImage(e.atlas, opts)

		preset := e.currentPreset()
		cellWidth := float64(preset.CellWidth) * scale
		cellHeight := float64(preset.CellHeight) * scale
		gridColor := color.RGBA{80, 80, 90, 255}
		for c := 0; c <= e.atlasCols; c++ {
			x := float32(ox + float64(c)*cellWidth)
			vector.StrokeLine(panel, x, 0, x, float32(height), 1, gridColor, false)
		}
		for r := 0; r <= e.atlasRows; r++ {
			y := float32(oy + float64(r)*cellHeight)
			vector.StrokeLine(panel, 0, y, float32(width), y, 1, gridColor, false)
		}

		col := e.selectedTile % e.atlasCols
		row := e.selectedTile / e.atlasCols
		x := float32(ox + float64(col)*cellWidth)
		y := float32(oy + float64(row)*cellHeight)
		vector.StrokeRect(panel, x, y, float32(cellWidth), float32(cellHeight), 2, color.RGBA{255, 220, 60, 255}, false)
	}

	var drawOpts ebiten.DrawImageOptions
	drawOpts.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	screen.DrawImage(panel, &drawOpts)
	vector.StrokeRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(width), float32(height), 1, color.RGBA{100, 100, 110, 255}, false)
	if e.atlas != nil {
		col := e.selectedTile % e.atlasCols
		row := e.selectedTile / e.atlasCols
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Selected tile: %d (col %d, row %d)  Zoom: %.2f", e.selectedTile, col, row, e.atlasZoom), rect.Min.X+4, rect.Min.Y+4)
	}
}

func (e *editor) drawSlots(screen *ebiten.Image) {
	panel := e.panels().slots
	vector.DrawFilledRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.RGBA{35, 35, 42, 255}, false)
	ebitenutil.DebugPrintAt(screen, "4x4 material slots", panel.Min.X+10, panel.Min.Y+8)
	ebitenutil.DebugPrintAt(screen, "Bitmask: TL=8  TR=4  BL=2  BR=1", panel.Min.X+10, panel.Min.Y+22)
	p := e.currentPreset()
	for i := 0; i < 16; i++ {
		r := e.slotRect(i)
		vector.DrawFilledRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), color.RGBA{20, 20, 24, 255}, false)
		tile := p.Tiles[i]
		if tile >= 0 && tile < e.atlasCols*e.atlasRows && e.atlas != nil {
			col := tile % e.atlasCols
			row := tile / e.atlasCols
			sx := col * p.CellWidth
			sy := row * p.CellHeight
			sub := e.atlas.SubImage(image.Rect(sx, sy, sx+p.CellWidth, sy+p.CellHeight)).(*ebiten.Image)
			scale := math.Min(
				float64(r.Dx())/float64(p.CellWidth),
				float64(r.Dy())/float64(p.CellHeight),
			)
			width := float64(p.CellWidth) * scale
			height := float64(p.CellHeight) * scale
			opts := &ebiten.DrawImageOptions{}
			opts.GeoM.Scale(scale, scale)
			opts.GeoM.Translate(
				float64(r.Min.X)+(float64(r.Dx())-width)/2,
				float64(r.Min.Y)+(float64(r.Dy())-height)/2,
			)
			screen.DrawImage(sub, opts)
		}
		if tile < 0 {
			e.drawSlotMask(screen, r, i)
		}
		border := color.RGBA{100, 100, 110, 255}
		if i == e.selectedSlot {
			border = color.RGBA{255, 220, 60, 255}
		}
		vector.StrokeRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 2, border, false)
	}
	e.drawClearSlotButton(screen)
	e.drawBitmaskDiagram(screen)
}

func (e *editor) drawBitmaskDiagram(screen *ebiten.Image) {
	const cell = 18
	panel := e.panels().slots
	x0, y0 := panel.Min.X+10, panel.Min.Y+42
	shape, _ := dualgrid.ShapeFromSourceCell(e.selectedSlot%4, e.selectedSlot/4)
	bitmask := int(shape)
	drawCell := func(x, y int, filled bool, label string) {
		if filled {
			vector.DrawFilledRect(screen, float32(x), float32(y), cell, cell, color.RGBA{200, 160, 80, 255}, false)
		} else {
			vector.DrawFilledRect(screen, float32(x), float32(y), cell, cell, color.RGBA{50, 50, 60, 255}, false)
		}
		vector.StrokeRect(screen, float32(x), float32(y), cell, cell, 1, color.RGBA{150, 150, 160, 255}, false)
		ebitenutil.DebugPrintAt(screen, label, x+2, y+2)
	}
	drawCell(x0, y0, bitmask&8 != 0, "TL")
	drawCell(x0+cell, y0, bitmask&4 != 0, "TR")
	drawCell(x0, y0+cell, bitmask&2 != 0, "BL")
	drawCell(x0+cell, y0+cell, bitmask&1 != 0, "BR")
	ebitenutil.DebugPrintAt(
		screen,
		fmt.Sprintf("Cell %d (%d,%d)  Bitmask %d", e.selectedSlot, e.selectedSlot%4, e.selectedSlot/4, bitmask),
		x0+2*cell+10,
		y0,
	)
	ebitenutil.DebugPrintAt(
		screen,
		fmt.Sprintf("%s  TL=%d TR=%d BL=%d BR=%d", shape, b2i(bitmask&8), b2i(bitmask&4), b2i(bitmask&2), b2i(bitmask&1)),
		x0+2*cell+10,
		y0+14,
	)
}

func b2i(b int) int {
	if b != 0 {
		return 1
	}
	return 0
}

func (e *editor) drawGenerated(screen *ebiten.Image) {
	title := "Generated output"
	if e.generated != nil {
		title = fmt.Sprintf("Generated 4x%d", e.generated.Bounds().Dy()/e.currentPreset().CellHeight)
	}
	drawImagePanel(screen, e.panels().slots, e.generated, title)
}

func (e *editor) drawMask(screen *ebiten.Image) {
	drawImagePanel(screen, e.panels().material, e.mask, "Mask")
}

func drawImagePanel(screen *ebiten.Image, panel image.Rectangle, texture *ebiten.Image, title string) {
	vector.DrawFilledRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.RGBA{35, 35, 42, 255}, false)
	ebitenutil.DebugPrintAt(screen, title, panel.Min.X+10, panel.Min.Y+8)
	if texture == nil {
		return
	}
	availableWidth := max(1, panel.Dx()-20)
	availableHeight := max(1, panel.Dy()-38)
	scale := math.Min(
		float64(availableWidth)/float64(texture.Bounds().Dx()),
		float64(availableHeight)/float64(texture.Bounds().Dy()),
	)
	width := float64(texture.Bounds().Dx()) * scale
	height := float64(texture.Bounds().Dy()) * scale
	x := float64(panel.Min.X) + (float64(panel.Dx())-width)/2
	y := float64(panel.Min.Y+28) + (float64(availableHeight)-height)/2
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Scale(scale, scale)
	opts.GeoM.Translate(x, y)
	screen.DrawImage(texture, opts)
}

func (e *editor) drawPreview(screen *ebiten.Image) {
	panel := e.panels().preview
	vector.DrawFilledRect(screen, float32(panel.Min.X), float32(panel.Min.Y), float32(panel.Dx()), float32(panel.Dy()), color.RGBA{35, 35, 42, 255}, false)
	ebitenutil.DebugPrintAt(screen, "Preview: "+e.currentPreset().Name, panel.Min.X+10, panel.Min.Y+8)
	if e.preview == nil {
		return
	}
	availableWidth := max(1, panel.Dx()-20)
	availableHeight := max(1, panel.Dy()-38)
	pw := e.preview.Bounds().Dx()
	ph := e.preview.Bounds().Dy()
	scale := math.Min(float64(availableWidth)/float64(pw), float64(availableHeight)/float64(ph))
	w := float64(pw) * scale
	h := float64(ph) * scale
	x := float64(panel.Min.X) + (float64(panel.Dx())-w)/2
	y := float64(panel.Min.Y+28) + (float64(availableHeight)-h)/2
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Scale(scale, scale)
	opts.GeoM.Translate(x, y)
	screen.DrawImage(e.preview, opts)
}

func (e *editor) drawCursor(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()
	vector.DrawFilledCircle(screen, float32(mx), float32(my), 3, color.RGBA{255, 80, 80, 255}, false)
	vector.StrokeCircle(screen, float32(mx), float32(my), 5, 1, color.RGBA{255, 255, 255, 255}, false)
}
