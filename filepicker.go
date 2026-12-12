package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.design/x/clipboard"
	"golang.org/x/image/font/gofont/goregular"
)

type fileEntry struct {
	name        string
	path        string
	isDirectory bool
}

const (
	filePickerDoubleClickInterval = 500 * time.Millisecond
	clipboardTimeout              = 500 * time.Millisecond
)

type filePicker struct {
	editor         *editor
	window         *widget.Window
	list           *widget.List
	directory      string
	pathInput      *widget.TextInput
	statusText     *widget.Text
	selected       *fileEntry
	extensions     map[string]bool
	onSelect       func(string)
	exportMode     bool
	nameInput      *widget.TextInput
	formatButton   *widget.Button
	onExport       func(string, string)
	fixedFormat    string
	lastClickEntry *fileEntry
	lastClickTime  time.Time
}

func (e *editor) openFilePicker(title, startPath string, extensions []string, onSelect func(string)) {
	e.openFilePickerMode(title, startPath, extensions, onSelect, false)
}

func (e *editor) openFilePickerMode(title, startPath string, extensions []string, onSelect func(string), exportMode bool) {
	e.openFilePickerModeFormat(title, startPath, extensions, onSelect, exportMode, "")
}

func (e *editor) openFilePickerModeFormat(
	title, startPath string,
	extensions []string,
	onSelect func(string),
	exportMode bool,
	fixedFormat string,
) {
	if e.filePrompt != nil {
		return
	}
	startDirectory, err := pickerStartDirectory(startPath)
	if err != nil {
		e.status = "file picker error: " + err.Error()
		return
	}
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		e.status = "file picker font error: " + err.Error()
		return
	}
	var face text.Face = &text.GoTextFace{Source: fontSource, Size: 18}
	allowed := make(map[string]bool, len(extensions))
	for _, extension := range extensions {
		allowed[strings.ToLower(extension)] = true
	}
	p := &filePicker{
		editor:      e,
		directory:   startDirectory,
		extensions:  allowed,
		onSelect:    onSelect,
		exportMode:  exportMode,
		fixedFormat: fixedFormat,
	}
	if fixedFormat != "" {
		e.exportFormat = fixedFormat
	}
	windowWidth := min(720, max(1, e.viewWidth-40))
	windowHeight := min(460, max(1, e.viewHeight-40))
	listWidth := min(660, max(1, windowWidth-60))
	listHeight := min(260, max(1, windowHeight-200))

	content := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(uiimage.NewBorderedNineSliceColor(
			color.NRGBA{R: 35, G: 35, B: 42, A: 255},
			color.NRGBA{R: 140, G: 140, B: 155, A: 255},
			2,
		)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(16)),
			widget.RowLayoutOpts.Spacing(10),
		)),
	)
	content.AddChild(widget.NewText(
		widget.TextOpts.Text(title, &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255}),
	))
	p.pathInput = newTextInput(
		face,
		"Directory path",
		listWidth,
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			p.navigateToInput(args.InputText)
		}),
	)
	p.pathInput.SetText(startDirectory)
	content.AddChild(p.pathInput)

	buttonImages := newPickerButtonImages()
	minHandleSize := 24
	p.list = widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(listWidth, listHeight),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true, MaxHeight: listHeight}),
		)),
		widget.ListOpts.EntryLabelFunc(func(entry any) string {
			item, ok := entry.(*fileEntry)
			if !ok {
				return ""
			}
			if item.name == ".." {
				return ".."
			}
			if item.isDirectory {
				return "[D] " + item.name
			}
			return "    " + item.name
		}),
		widget.ListOpts.EntryFontFace(&face),
		widget.ListOpts.EntryColor(&widget.ListEntryColor{
			Unselected:                 color.NRGBA{R: 223, G: 244, B: 255, A: 255},
			Selected:                   color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			DisabledUnselected:         color.NRGBA{R: 150, G: 150, B: 160, A: 255},
			DisabledSelected:           color.NRGBA{R: 150, G: 150, B: 160, A: 255},
			SelectingBackground:        color.NRGBA{R: 70, G: 70, B: 82, A: 255},
			SelectedBackground:         color.NRGBA{R: 70, G: 70, B: 82, A: 255},
			FocusedBackground:          color.NRGBA{R: 55, G: 55, B: 68, A: 255},
			SelectingFocusedBackground: color.NRGBA{R: 90, G: 90, B: 105, A: 255},
			SelectedFocusedBackground:  color.NRGBA{R: 90, G: 90, B: 105, A: 255},
			DisabledSelectedBackground: color.NRGBA{R: 50, G: 50, B: 55, A: 255},
		}),
		widget.ListOpts.EntryTextPadding(widget.NewInsetsSimple(5)),
		widget.ListOpts.ScrollContainerImage(&widget.ScrollContainerImage{
			Idle: uiimage.NewBorderedNineSliceColor(
				color.NRGBA{R: 20, G: 20, B: 26, A: 255},
				color.NRGBA{R: 100, G: 100, B: 115, A: 255},
				2,
			),
			Disabled: uiimage.NewNineSliceColor(color.NRGBA{R: 50, G: 50, B: 55, A: 255}),
			Mask:     uiimage.NewNineSliceColor(color.NRGBA{R: 255, G: 255, B: 255, A: 255}),
		}),
		widget.ListOpts.SliderParams(&widget.SliderParams{
			TrackImage: &widget.SliderTrackImage{
				Idle: uiimage.NewNineSliceColor(color.NRGBA{R: 35, G: 35, B: 42, A: 255}),
			},
			HandleImage:   buttonImages,
			MinHandleSize: &minHandleSize,
			TrackPadding:  widget.NewInsetsSimple(2),
		}),
		widget.ListOpts.HideHorizontalSlider(),
		widget.ListOpts.AllowReselect(),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			item, ok := args.Entry.(*fileEntry)
			if !ok {
				return
			}
			p.selected = item
			if exportMode && !item.isDirectory && p.nameInput != nil {
				extension := strings.ToLower(filepath.Ext(item.name))
				p.nameInput.SetText(strings.TrimSuffix(item.name, filepath.Ext(item.name)))
				if p.fixedFormat == "" && (extension == ".png" || extension == ".webp") {
					p.editor.exportFormat = strings.TrimPrefix(extension, ".")
					if p.formatButton != nil {
						p.formatButton.Text().Label = strings.ToUpper(p.editor.exportFormat)
					}
				}
			}
			p.trackEntryClick(item)
		}),
	)
	content.AddChild(p.list)

	p.statusText = widget.NewText(
		widget.TextOpts.Text("Select a file, or open a directory.", &face, color.NRGBA{R: 180, G: 180, B: 190, A: 255}),
	)
	content.AddChild(p.statusText)

	if exportMode {
		exportControls := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(3),
				widget.GridLayoutOpts.Stretch([]bool{false, true, false}, []bool{true}),
				widget.GridLayoutOpts.Spacing(8, 0),
			)),
		)
		exportControls.AddChild(widget.NewText(
			widget.TextOpts.Text("Filename", &face, color.NRGBA{R: 223, G: 244, B: 255, A: 255}),
		))
		p.nameInput = newTextInput(
			face,
			"spritesheet",
			280,
			widget.TextInputOpts.Validation(exportBaseNameInput),
		)
		defaultName := e.defaultExportName()
		if fixedFormat != "" {
			defaultName = strings.TrimSuffix(filepath.Base(startPath), filepath.Ext(startPath))
		}
		p.nameInput.SetText(defaultName)
		exportControls.AddChild(p.nameInput)
		p.formatButton = newButton(strings.ToUpper(e.exportFormat), face, buttonImages, func() {
			if p.fixedFormat != "" {
				return
			}
			e.toggleExportFormat()
			p.formatButton.Text().Label = strings.ToUpper(e.exportFormat)
		})
		exportControls.AddChild(p.formatButton)
		content.AddChild(exportControls)
	}

	if exportMode {
		buttons := widget.NewContainer(
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
			widget.ContainerOpts.Layout(widget.NewGridLayout(
				widget.GridLayoutOpts.Columns(3),
				widget.GridLayoutOpts.Stretch([]bool{true, true, false}, []bool{true}),
				widget.GridLayoutOpts.Spacing(8, 0),
			)),
		)
		buttons.AddChild(newButton("Open / Select", face, buttonImages, p.activateSelected))
		buttons.AddChild(newButton("Cancel", face, buttonImages, func() {
			p.window.Close()
		}))
		buttons.AddChild(newButton("Export", face, buttonImages, p.exportSelected))
		content.AddChild(buttons)
	} else {
		buttons := widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
				widget.RowLayoutOpts.Spacing(8),
			)),
		)
		buttons.AddChild(newButton("Open / Select", face, buttonImages, p.activateSelected))
		buttons.AddChild(newButton("Cancel", face, buttonImages, func() {
			p.window.Close()
		}))
		content.AddChild(buttons)
	}

	windowX := (e.viewWidth - windowWidth) / 2
	windowY := (e.viewHeight - windowHeight) / 2
	window := widget.NewWindow(
		widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(image.Rect(windowX, windowY, windowX+windowWidth, windowY+windowHeight)),
		widget.WindowOpts.MinSize(windowWidth, windowHeight),
		widget.WindowOpts.Contents(content),
		widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) {
			e.filePrompt = nil
			e.activeFilePicker = nil
		}),
	)
	p.window = window
	e.filePrompt = window
	e.activeFilePicker = p
	if exportMode {
		p.onExport = e.exportTo
		if e.importMode {
			p.onExport = e.exportImportTo
		}
		if fixedFormat == "json" {
			p.onExport = e.saveImportLayoutTo
		}
	}
	p.reload()
	e.ui.AddWindow(window)
	p.list.Focus(true)
}

func pickerStartDirectory(startPath string) (string, error) {
	if startPath == "" {
		directory, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("get working directory: %w", err)
		}
		return directory, nil
	}
	absolute, err := filepath.Abs(startPath)
	if err != nil {
		return "", fmt.Errorf("resolve start path: %w", err)
	}
	info, err := os.Stat(absolute)
	if err == nil && info.IsDir() {
		return absolute, nil
	}
	return filepath.Dir(absolute), nil
}

func (p *filePicker) reload() {
	entries, err := os.ReadDir(p.directory)
	if err != nil {
		p.statusText.Label = "Read error: " + err.Error()
		return
	}
	items := make([]any, 0, len(entries)+1)
	items = append(items, &fileEntry{
		name:        "..",
		path:        filepath.Dir(p.directory),
		isDirectory: true,
	})
	for _, entry := range entries {
		if entry.IsDir() {
			items = append(items, &fileEntry{
				name:        entry.Name(),
				path:        filepath.Join(p.directory, entry.Name()),
				isDirectory: true,
			})
		}
	}
	for _, entry := range entries {
		if entry.IsDir() || !p.extensions[strings.ToLower(filepath.Ext(entry.Name()))] {
			continue
		}
		items = append(items, &fileEntry{
			name: entry.Name(),
			path: filepath.Join(p.directory, entry.Name()),
		})
	}
	p.selected = nil
	p.pathInput.SetText(p.directory)
	p.statusText.Label = fmt.Sprintf("%d entries", len(items))
	p.list.SetEntries(items)
	p.list.RequestRelayout()
}

func (p *filePicker) navigate(directory string) {
	p.directory = directory
	p.reload()
}

func (p *filePicker) navigateToInput(value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		p.statusText.Label = "Enter a directory path."
		return
	}
	directory, err := filepath.Abs(value)
	if err != nil {
		p.statusText.Label = "Invalid path: " + err.Error()
		return
	}
	info, err := os.Stat(directory)
	if err != nil {
		p.statusText.Label = "Invalid path: " + err.Error()
		return
	}
	if !info.IsDir() {
		p.statusText.Label = "Path is not a directory."
		return
	}
	p.navigate(directory)
	p.pathInput.Focus(false)
}

func (p *filePicker) focusedTextInput() *widget.TextInput {
	if p.pathInput != nil && p.pathInput.IsFocused() {
		return p.pathInput
	}
	if p.nameInput != nil && p.nameInput.IsFocused() {
		return p.nameInput
	}
	return nil
}

func (p *filePicker) isEditingText() bool {
	return p.focusedTextInput() != nil
}

func (p *filePicker) handleClipboardShortcuts() {
	input := p.focusedTextInput()
	if input == nil {
		return
	}
	isControlPressed := ebiten.IsKeyPressed(ebiten.KeyControl) ||
		ebiten.IsKeyPressed(ebiten.KeyControlLeft) ||
		ebiten.IsKeyPressed(ebiten.KeyControlRight)
	if !isControlPressed {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		p.copyText(input.GetText())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		p.pasteText(input)
	}
}

func (p *filePicker) copyText(value string) {
	if value == "" {
		p.statusText.Label = "There is no text to copy."
		return
	}
	if p.editor.clipboardErr != nil {
		p.statusText.Label = "Clipboard unavailable: " + p.editor.clipboardErr.Error()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	if _, err := clipboard.Write(ctx, clipboard.FmtText, []byte(value)); err != nil {
		p.statusText.Label = "Copy failed: " + err.Error()
		return
	}
	p.statusText.Label = "Copied field text."
}

func (p *filePicker) pasteText(input *widget.TextInput) {
	if p.editor.clipboardErr != nil {
		p.statusText.Label = "Clipboard unavailable: " + p.editor.clipboardErr.Error()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	data, err := clipboard.Read(ctx, clipboard.FmtText)
	if err != nil {
		p.statusText.Label = "Paste failed: " + err.Error()
		return
	}
	value := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, string(data))
	if value == "" {
		p.statusText.Label = "Clipboard has no text to paste."
		return
	}
	input.Insert(value)
	p.statusText.Label = "Pasted clipboard text."
}

func (p *filePicker) selectBoundary(last bool) {
	entries := p.list.Entries()
	if len(entries) == 0 {
		return
	}
	index := 0
	if last {
		index = len(entries) - 1
	}
	p.list.SetSelectedEntry(entries[index])
}

func (p *filePicker) trackEntryClick(item *fileEntry) {
	if !inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		p.lastClickEntry = nil
		return
	}
	now := time.Now()
	isDoubleClick := p.lastClickEntry == item && now.Sub(p.lastClickTime) <= filePickerDoubleClickInterval
	p.lastClickEntry = item
	p.lastClickTime = now
	if !isDoubleClick {
		return
	}
	p.lastClickEntry = nil
	p.activateSelected()
}

func (p *filePicker) activateSelected() {
	if p.selected == nil {
		p.statusText.Label = "Select a file or directory first."
		return
	}
	if p.selected.isDirectory {
		p.navigate(p.selected.path)
		return
	}
	if p.exportMode {
		p.statusText.Label = "Ready to export " + p.selected.name
		return
	}
	onSelect := p.onSelect
	path := p.selected.path
	p.window.Close()
	onSelect(path)
}

func exportBaseNameInput(value string) (bool, *string) {
	if strings.ContainsAny(value, "./\\") {
		return false, nil
	}
	return true, nil
}

func (p *filePicker) exportSelected() {
	if p.nameInput == nil || p.onExport == nil {
		return
	}
	name := strings.TrimSpace(p.nameInput.GetText())
	if name == "" {
		p.statusText.Label = "Enter a filename."
		return
	}
	if strings.ContainsAny(name, `/\\`) {
		p.statusText.Label = "Filename cannot contain path separators."
		return
	}
	format := p.editor.exportFormat
	if p.fixedFormat != "" {
		format = p.fixedFormat
	}
	name += "." + format
	path := filepath.Join(p.directory, name)
	onExport := p.onExport
	p.window.Close()
	onExport(path, format)
}

func newPickerButtonImages() *widget.ButtonImage {
	return &widget.ButtonImage{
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
}
