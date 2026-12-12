package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

func (e *editor) editGeometry() {
	if e.geometryPrompt != nil {
		return
	}
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		e.status = "geometry dialog error: " + err.Error()
		return
	}
	var face text.Face = &text.GoTextFace{Source: fontSource, Size: 18}
	buttonImages := newPickerButtonImages()
	dialogWidth := min(460, max(1, e.viewWidth-40))
	dialogHeight := min(420, max(1, e.viewHeight-40))
	inputWidth := min(180, max(1, dialogWidth-260))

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
	content.AddChild(widget.NewText(
		widget.TextOpts.Text("Tile geometry", &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255}),
	))

	fields := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
			widget.GridLayoutOpts.Spacing(8, 8),
		)),
	)
	inputs := map[string]*widget.TextInput{}
	labels := []struct {
		key   string
		label string
		value int
	}{
		{key: "tileSize", label: "Logical tile size (square)", value: e.presetFile.TileSize},
		{key: "cellWidth", label: "Source cell width", value: e.currentPreset().CellWidth},
		{key: "cellHeight", label: "Source cell height", value: e.currentPreset().CellHeight},
		{key: "originX", label: "Origin X", value: e.currentPreset().OriginX},
		{key: "originY", label: "Origin Y", value: e.currentPreset().OriginY},
	}
	var apply func()
	for _, field := range labels {
		fields.AddChild(widget.NewText(
			widget.TextOpts.Text(field.label, &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255}),
		))
		input := newTextInput(
			face,
			"",
			inputWidth,
			widget.TextInputOpts.Validation(numericInput),
			widget.TextInputOpts.SubmitHandler(func(*widget.TextInputChangedEventArgs) {
				apply()
			}),
		)
		input.SetText(strconv.Itoa(field.value))
		inputs[field.key] = input
		fields.AddChild(input)
	}
	content.AddChild(fields)

	statusText := widget.NewText(
		widget.TextOpts.Text("Example: logical 16, cells 16x32 for tall walls.", &face, color.NRGBA{R: 180, G: 180, B: 190, A: 255}),
	)
	content.AddChild(statusText)
	buttons := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(8),
		)),
	)
	buttons.AddChild(newButton("Apply", face, buttonImages, func() {
		apply()
	}))
	buttons.AddChild(newButton("Cancel", face, buttonImages, func() {
		e.geometryPrompt.Close()
	}))
	content.AddChild(buttons)

	apply = func() {
		if err := e.applyGeometry(inputs); err != nil {
			statusText.Label = err.Error()
			e.status = "geometry error: " + err.Error()
		}
	}
	window := widget.NewWindow(
		widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(geometryDialogRect(dialogWidth, dialogHeight, e.viewWidth, e.viewHeight)),
		widget.WindowOpts.MinSize(dialogWidth, dialogHeight),
		widget.WindowOpts.Contents(content),
		widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) {
			e.geometryPrompt = nil
		}),
	)
	e.geometryPrompt = window
	e.ui.AddWindow(window)
	inputs["tileSize"].Focus(true)
}

func numericInput(value string) (bool, *string) {
	for _, r := range value {
		if r < '0' || r > '9' {
			return false, nil
		}
	}
	return true, nil
}

func (e *editor) applyGeometry(inputs map[string]*widget.TextInput) error {
	values := make(map[string]int, len(inputs))
	for key, input := range inputs {
		value, err := strconv.Atoi(strings.TrimSpace(input.GetText()))
		if err != nil {
			return fmt.Errorf("%s must be a whole number", key)
		}
		values[key] = value
	}
	candidate := *e.presetFile
	candidate.TileSize = values["tileSize"]
	candidate.Material.CellWidth = values["cellWidth"]
	candidate.Material.CellHeight = values["cellHeight"]
	candidate.Material.OriginX = values["originX"]
	candidate.Material.OriginY = values["originY"]
	if candidate.Material.OriginX == e.currentPreset().CellWidth/2 &&
		candidate.Material.OriginY == e.currentPreset().CellHeight {
		candidate.Material.OriginX = candidate.Material.CellWidth / 2
		candidate.Material.OriginY = candidate.Material.CellHeight
	}
	if err := validateGeometry(&candidate); err != nil {
		return err
	}
	if e.atlas != nil {
		width := e.atlas.Bounds().Dx()
		height := e.atlas.Bounds().Dy()
		if width%candidate.Material.CellWidth != 0 || height%candidate.Material.CellHeight != 0 {
			return fmt.Errorf(
				"atlas dimensions %dx%d are not divisible by cell size %dx%d",
				width,
				height,
				candidate.Material.CellWidth,
				candidate.Material.CellHeight,
			)
		}
	}

	*e.presetFile = candidate
	e.atlasZoom = 1
	e.atlasPanX = 0
	e.atlasPanY = 0
	e.selectedTile = 0
	e.generated = nil
	e.generateDirty = true
	e.previewDirty = true
	if e.atlas != nil {
		e.atlasCols = e.atlas.Bounds().Dx() / candidate.Material.CellWidth
		e.atlasRows = e.atlas.Bounds().Dy() / candidate.Material.CellHeight
	}
	if e.geometryPrompt != nil {
		e.geometryPrompt.Close()
	}
	e.status = fmt.Sprintf(
		"logical tile %d; source cells %dx%d; origin %d,%d",
		candidate.TileSize,
		candidate.Material.CellWidth,
		candidate.Material.CellHeight,
		candidate.Material.OriginX,
		candidate.Material.OriginY,
	)
	e.generateCurrent()
	return nil
}

func validateGeometry(pf *PresetFile) error {
	if pf.TileSize <= 0 {
		return fmt.Errorf("logical tile size must be positive")
	}
	if pf.Material.CellWidth <= 0 || pf.Material.CellHeight <= 0 {
		return fmt.Errorf("source cell dimensions must be positive")
	}
	left := pf.TileSize/2 - pf.Material.OriginX
	if left < 0 || left+pf.Material.CellWidth > pf.TileSize {
		return fmt.Errorf("origin and cell width must fit within the logical tile width")
	}
	if pf.Material.OriginY < pf.Material.CellHeight {
		return fmt.Errorf("origin Y must be at least the cell height")
	}
	return nil
}

func geometryDialogRect(width, height, viewWidth, viewHeight int) image.Rectangle {
	x := (viewWidth - width) / 2
	y := (viewHeight - height) / 2
	return image.Rect(x, y, x+width, y+height)
}
