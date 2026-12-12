package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"

	"github.com/ebitenui/ebitenui"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

func (e *editor) newUI() (*ebitenui.UI, error) {
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("load UI font: %w", err)
	}
	var labelFace text.Face = &text.GoTextFace{Source: fontSource, Size: 18}
	var buttonFace text.Face = &text.GoTextFace{Source: fontSource, Size: 16}

	root := widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.TrackHover(false)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	toolbarTitle := "Generator"
	toolbarColumns := 7
	if e.importMode {
		toolbarTitle = "Importer"
	}
	toolbarStretch := make([]bool, toolbarColumns)
	toolbarStretch[0] = true
	toolbar := widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			VerticalPosition:  widget.AnchorLayoutPositionStart,
		})),
		widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(color.NRGBA{R: 35, G: 35, B: 42, A: 255})),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(toolbarColumns),
			widget.GridLayoutOpts.Stretch(toolbarStretch, []bool{true}),
			widget.GridLayoutOpts.Padding(&widget.Insets{Left: 10, Right: 10, Top: 6, Bottom: 6}),
			widget.GridLayoutOpts.Spacing(8, 0),
		)),
	)
	e.toolbar = toolbar
	root.AddChild(toolbar)

	toolbar.AddChild(widget.NewText(
		widget.TextOpts.Text(toolbarTitle, &labelFace, color.NRGBA{R: 223, G: 244, B: 255, A: 255}),
	))
	buttonImages := &widget.ButtonImage{
		Idle: uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 70, G: 70, B: 82, A: 255},
			color.NRGBA{R: 110, G: 110, B: 125, A: 255},
			2,
		),
		Hover: uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 90, G: 90, B: 105, A: 255},
			color.NRGBA{R: 140, G: 140, B: 155, A: 255},
			2,
		),
		Pressed: uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 55, G: 55, B: 68, A: 255},
			color.NRGBA{R: 140, G: 140, B: 155, A: 255},
			2,
		),
	}
	if e.importMode {
		toolbar.AddChild(newButton("Editor (M)", buttonFace, buttonImages, e.leaveImporter))
		toolbar.AddChild(newButton("Load Source", buttonFace, buttonImages, func() {
			e.openFilePicker("Load Importer Source", e.importer.sourcePath, []string{".png"}, e.openImportSource)
		}))
		toolbar.AddChild(newButton("Export PNG (E)", buttonFace, buttonImages, e.exportImport))
		toolbar.AddChild(newButton("Load Layout", buttonFace, buttonImages, func() {
			e.openFilePicker("Load Autotile Layout", e.importer.layoutPath, []string{".json"}, e.openImportLayout)
		}))
		toolbar.AddChild(newButton("Save Layout (S)", buttonFace, buttonImages, e.saveImportLayout))
		toolbar.AddChild(newButton("Settings (T)", buttonFace, buttonImages, e.editImportSettings))
		return &ebitenui.UI{Container: root}, nil
	}
	toolbar.AddChild(newButton("Import (M)", buttonFace, buttonImages, e.enterImporter))
	toolbar.AddChild(newButton("Load Atlas", buttonFace, buttonImages, func() {
		e.openFilePicker("Load Atlas", e.atlasPath, []string{".png"}, e.openAtlas)
	}))
	toolbar.AddChild(newButton("Load Mask", buttonFace, buttonImages, e.loadMask))
	toolbar.AddChild(newButton("Export (E)", buttonFace, buttonImages, e.exportCurrent))
	toolbar.AddChild(newButton("Settings (T)", buttonFace, buttonImages, e.editGeometry))

	return &ebitenui.UI{Container: root}, nil
}

func (e *editor) toggleExportFormat() {
	if e.importMode {
		e.exportFormat = "png"
		return
	}
	if e.exportFormat == "webp" {
		e.exportFormat = "png"
	} else {
		e.exportFormat = "webp"
	}
}

func (e *editor) savePreset() {
	if e.savePrompt != nil {
		return
	}

	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		e.status = "save dialog error: " + err.Error()
		return
	}
	var face text.Face = &text.GoTextFace{Source: fontSource, Size: 18}
	buttonImages := &widget.ButtonImage{
		Idle: uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 70, G: 70, B: 82, A: 255},
			color.NRGBA{R: 110, G: 110, B: 125, A: 255},
			2,
		),
		Hover: uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 90, G: 90, B: 105, A: 255},
			color.NRGBA{R: 140, G: 140, B: 155, A: 255},
			2,
		),
		Pressed: uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 55, G: 55, B: 68, A: 255},
			color.NRGBA{R: 140, G: 140, B: 155, A: 255},
			2,
		),
	}

	dialogWidth := min(400, max(1, e.viewWidth-40))
	dialogHeight := min(170, max(1, e.viewHeight-40))
	inputWidth := min(320, max(1, dialogWidth-60))
	content := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(color.NRGBA{R: 35, G: 35, B: 42, A: 255})),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(16)),
			widget.RowLayoutOpts.Spacing(12),
		)),
	)
	content.AddChild(widget.NewText(
		widget.TextOpts.Text("Preset name", &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255}),
	))

	var nameInput *widget.TextInput
	nameInput = newTextInput(
		face,
		"Material name",
		inputWidth,
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			e.savePresetAs(args.InputText)
		}),
	)
	nameInput.SetText(e.currentPreset().Name)
	content.AddChild(nameInput)

	buttons := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(8),
		)),
	)
	buttons.AddChild(newButton("Save", face, buttonImages, func() {
		e.savePresetAs(nameInput.GetText())
	}))
	buttons.AddChild(newButton("Cancel", face, buttonImages, func() {
		e.savePrompt.Close()
	}))
	content.AddChild(buttons)

	windowX := (e.viewWidth - dialogWidth) / 2
	windowY := (e.viewHeight - dialogHeight) / 2
	window := widget.NewWindow(
		widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(image.Rect(windowX, windowY, windowX+dialogWidth, windowY+dialogHeight)),
		widget.WindowOpts.MinSize(dialogWidth, dialogHeight),
		widget.WindowOpts.Contents(content),
		widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) {
			e.savePrompt = nil
		}),
	)
	e.savePrompt = window
	e.ui.AddWindow(window)
	nameInput.Focus(true)
	nameInput.SelectAll()
}

func newTextInput(face text.Face, placeholder string, width int, opts ...widget.TextInputOpt) *widget.TextInput {
	opts = append(opts,
		widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, 0)),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     uiimage.NewNineSliceColor(color.NRGBA{R: 20, G: 20, B: 26, A: 255}),
			Disabled: uiimage.NewNineSliceColor(color.NRGBA{R: 50, G: 50, B: 55, A: 255}),
		}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{R: 223, G: 244, B: 255, A: 255},
			Disabled:      color.NRGBA{R: 150, G: 150, B: 160, A: 255},
			Caret:         color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			DisabledCaret: color.NRGBA{R: 150, G: 150, B: 160, A: 255},
		}),
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),
		widget.TextInputOpts.Placeholder(placeholder),
	)
	return widget.NewTextInput(opts...)
}

func newButton(label string, face text.Face, images *widget.ButtonImage, clicked func()) *widget.Button {
	return widget.NewButton(
		widget.ButtonOpts.Image(images),
		widget.ButtonOpts.Text(label, &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{R: 223, G: 244, B: 255, A: 255},
		}),
		widget.ButtonOpts.TextPadding(&widget.Insets{Left: 12, Right: 12, Top: 4, Bottom: 4}),
		widget.ButtonOpts.TextProcessBBCode(false),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
			clicked()
		}),
	)
}
