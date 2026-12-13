//go:build js && wasm

// Command autotile-wasm exposes the autotile engine to browser JavaScript.
package main

import (
	"bytes"
	"fmt"
	"image"
	"syscall/js"

	"github.com/davemane42/EbitenDualGridEditor/autotile"
)

var (
	nextToken int
	images    = map[string]image.Image{}
	layouts   = map[string]autotile.Layout{}
)

func main() {
	js.Global().Set("autotileLoadImage", js.FuncOf(loadImage))
	js.Global().Set("autotileLoadLayout", js.FuncOf(loadLayout))
	js.Global().Set("autotileRelease", js.FuncOf(release))
	js.Global().Set("autotileGenerate", js.FuncOf(generate))
	js.Global().Set("autotileConvert", js.FuncOf(convert))
	js.Global().Set("autotileEncodeLayout", js.FuncOf(encodeLayout))
	js.Global().Set("autotileBuildSidecar", js.FuncOf(buildSidecar))
	js.Global().Set("autotileReady", js.ValueOf(true))
	select {}
}

func loadImage(_ js.Value, args []js.Value) (result any) {
	defer recoverResult(&result)
	if len(args) != 1 {
		return failure("invalid_request", "loadImage expects one request object")
	}
	request := args[0]
	data := copyBytes(request.Get("data"))
	if len(data) == 0 {
		return failure("invalid_request", "image bytes are empty")
	}
	var source image.Image
	var err error
	if request.Get("png").Truthy() {
		source, err = autotile.DecodePNG(bytes.NewReader(data))
	} else {
		source, err = autotile.DecodeImage(bytes.NewReader(data))
	}
	if err != nil {
		return failure("decode_image", err.Error())
	}
	token := newToken("image")
	images[token] = source

	response := newObject()
	response.Set("ok", true)
	response.Set("token", token)
	response.Set("width", source.Bounds().Dx())
	response.Set("height", source.Bounds().Dy())
	return response
}

func loadLayout(_ js.Value, args []js.Value) (result any) {
	defer recoverResult(&result)
	if len(args) != 1 {
		return failure("invalid_request", "loadLayout expects one request object")
	}
	request := args[0]
	layout, err := autotile.ParseLayout([]byte(stringValue(request, "layout", "")))
	if err != nil {
		return failure("layout", err.Error())
	}
	if name := stringValue(request, "name", ""); name != "" {
		layout.Name = name
		if err := layout.Validate(); err != nil {
			return failure("layout", err.Error())
		}
	}
	token := newToken("layout")
	layouts[token] = layout

	response := newObject()
	response.Set("ok", true)
	response.Set("token", token)
	response.Set("segments", layout.Segments())
	response.Set("cells", len(layout.Cells))
	return response
}

func release(_ js.Value, args []js.Value) (result any) {
	defer recoverResult(&result)
	if len(args) != 1 {
		return failure("invalid_request", "release expects one request object")
	}
	tokens := args[0].Get("tokens")
	if !tokens.IsUndefined() && !tokens.IsNull() {
		for index := range tokens.Length() {
			token := tokens.Index(index).String()
			delete(images, token)
			delete(layouts, token)
		}
	}
	response := newObject()
	response.Set("ok", true)
	return response
}

func generate(_ js.Value, args []js.Value) (result any) {
	defer recoverResult(&result)
	if len(args) != 1 {
		return failure("invalid_request", "generate expects one request object")
	}
	request := args[0]
	source, err := cachedImage(request, "sourceToken")
	if err != nil {
		return failure("invalid_request", err.Error())
	}
	mask, err := cachedImage(request, "maskToken")
	if err != nil {
		return failure("invalid_request", err.Error())
	}
	tileOverrides, rotationOverrides, flipOverrides := cellOverrides(request)
	options := autotile.GenerateOptions{
		CellWidth:         intValue(request, "cellWidth", 16),
		CellHeight:        intValue(request, "cellHeight", 16),
		TileOverrides:     tileOverrides,
		RotationOverrides: rotationOverrides,
		FlipOverrides:     flipOverrides,
	}
	tile := intValue(request, "tile", 0)

	generated, err := autotile.Generate(source, tile, mask, options)
	if err != nil {
		return failure("generate", err.Error())
	}
	imageBytes, err := encodeImage(generated.Image)
	if err != nil {
		return failure("encode", err.Error())
	}

	response := newObject()
	response.Set("ok", true)
	response.Set("width", generated.Image.Bounds().Dx())
	response.Set("height", generated.Image.Bounds().Dy())
	response.Set("rows", generated.Rows)
	response.Set("image", copyToJS(imageBytes))
	return response
}

func convert(_ js.Value, args []js.Value) (responseValue any) {
	defer recoverResult(&responseValue)
	if len(args) != 1 {
		return failure("invalid_request", "convert expects one request object")
	}
	request := args[0]
	source, err := cachedImage(request, "sourceToken")
	if err != nil {
		return failure("invalid_request", err.Error())
	}
	layoutText := stringValue(request, "layout", "")
	layoutToken := stringValue(request, "layoutToken", "")
	var layout autotile.Layout
	layoutEdited := false
	if layoutText != "" {
		layout, err = autotile.ParseLayout([]byte(layoutText))
		if err != nil {
			return failure("layout", err.Error())
		}
		layoutEdited = true
	} else {
		layout, err = cachedLayout(request, "layoutToken")
		if err != nil {
			return failure("invalid_request", err.Error())
		}
	}
	if edit := request.Get("layoutEdit"); !edit.IsUndefined() && !edit.IsNull() {
		layout = cloneLayout(layout)
		if err := applyLayoutEdit(&layout, edit); err != nil {
			return failure("layout_edit", err.Error())
		}
		layoutEdited = true
	}
	placeholder, err := autotile.ParsePlaceholder(stringValue(request, "placeholder", "FF00FFFF"))
	if err != nil {
		return failure("placeholder", err.Error())
	}
	regionX := intValue(request, "regionX", 0)
	regionY := intValue(request, "regionY", 0)
	result, err := autotile.Convert(source, layout, autotile.Options{
		Region:      image.Pt(regionX, regionY),
		Placeholder: placeholder,
	})
	if err != nil {
		return failure("convert", err.Error())
	}
	imageBytes, err := encodeImage(result.Image)
	if err != nil {
		return failure("encode", err.Error())
	}
	if layoutEdited {
		if layoutToken == "" {
			layoutToken = newToken("layout")
		}
		layouts[layoutToken] = layout
	}
	unresolved := js.Global().Get("Array").New(len(result.Unresolved))
	for index, slot := range result.Unresolved {
		unresolved.SetIndex(index, slot)
	}

	response := newObject()
	response.Set("ok", true)
	response.Set("width", result.Image.Bounds().Dx())
	response.Set("height", result.Image.Bounds().Dy())
	response.Set("image", copyToJS(imageBytes))
	response.Set("unresolved", unresolved)
	response.Set("layoutToken", layoutToken)
	return response
}

func encodeLayout(_ js.Value, args []js.Value) (result any) {
	defer recoverResult(&result)
	if len(args) != 1 {
		return failure("invalid_request", "encodeLayout expects one JSON string")
	}
	layout, err := autotile.ParseLayout([]byte(args[0].String()))
	if err != nil {
		return failure("layout", err.Error())
	}
	data, err := autotile.EncodeLayout(layout)
	if err != nil {
		return failure("layout", err.Error())
	}
	response := newObject()
	response.Set("ok", true)
	response.Set("layout", string(data))
	return response
}

func buildSidecar(_ js.Value, args []js.Value) (result any) {
	defer recoverResult(&result)
	if len(args) != 1 {
		return failure("invalid_request", "buildSidecar expects one request object")
	}
	request := args[0]
	preset := autotile.PresetFile{
		Version:  autotile.PresetVersion,
		TileSize: intValue(request, "tileSize", 16),
		Material: autotile.MaterialPreset{
			CellWidth:  intValue(request, "cellWidth", 16),
			CellHeight: intValue(request, "cellHeight", 16),
			OriginX:    intValue(request, "originX", 8),
			OriginY:    intValue(request, "originY", 16),
		},
	}
	if err := preset.Material.Validate(preset.TileSize); err != nil {
		return failure("geometry", err.Error())
	}
	variants, err := sidecarVariants(request.Get("variants"))
	if err != nil {
		return failure("sidecar", err.Error())
	}
	sidecar, err := autotile.BuildSidecarFromVariants(
		stringValue(request, "imageName", "material.png"),
		preset,
		variants,
	)
	if err != nil {
		return failure("sidecar", err.Error())
	}
	sidecarJSON, err := autotile.EncodeSidecar(sidecar)
	if err != nil {
		return failure("sidecar", err.Error())
	}
	response := newObject()
	response.Set("ok", true)
	response.Set("sidecarJSON", string(sidecarJSON))
	return response
}

func applyLayoutEdit(layout *autotile.Layout, edit js.Value) error {
	switch stringValue(edit, "type", "") {
	case "setQuadrant":
		slot := intValue(edit, "slot", -1)
		quadrant := intValue(edit, "quadrant", -1)
		if quadrant < 0 || quadrant >= 4*layout.Segments() {
			return fmt.Errorf("quadrant %d is outside the layout", quadrant)
		}
		cell, err := layoutCellAt(layout, slot, quadrant/4)
		if err != nil {
			return err
		}
		mapping, err := quadrantValue(edit.Get("mapping"))
		if err != nil {
			return err
		}
		cell.SetQuadrant(quadrant%4, mapping)
		return nil
	case "clearCell":
		slot := intValue(edit, "slot", -1)
		if slot < 16 {
			layout.ClearCell(slot)
			return nil
		}
		index := slot - 16
		row := index / 4
		col := index % 4
		if row < 0 || row >= len(layout.VariantRows) || col < 0 || col >= len(layout.VariantRows[row].Cells) {
			return fmt.Errorf("variant cell slot %d is outside the layout", slot)
		}
		for segment := range layout.VariantRows[row].Cells[col].Segments {
			layout.VariantRows[row].Cells[col].Segments[segment].Clear()
		}
		return nil
	case "clearAll":
		layout.Clear()
		return nil
	case "addVariantRow":
		row := autotile.VariantRow{}
		for range 4 {
			cell := autotile.VariantCell{
				Shape:    "none",
				Segments: make([]autotile.Cell, layout.Segments()),
			}
			for segment := range cell.Segments {
				cell.Segments[segment].Clear()
			}
			row.Cells = append(row.Cells, cell)
		}
		layout.VariantRows = append(layout.VariantRows, row)
		return nil
	case "removeVariantRow":
		row := intValue(edit, "row", -1)
		if row < 0 || row >= len(layout.VariantRows) {
			return fmt.Errorf("variant row %d is outside the layout", row)
		}
		layout.VariantRows = append(layout.VariantRows[:row], layout.VariantRows[row+1:]...)
		return nil
	case "setVariantShape":
		row := intValue(edit, "row", -1)
		col := intValue(edit, "col", -1)
		if row < 0 || row >= len(layout.VariantRows) || col < 0 || col >= len(layout.VariantRows[row].Cells) {
			return fmt.Errorf("variant cell %d,%d is outside the layout", row, col)
		}
		shape, ok := autotile.ParseShape(stringValue(edit, "shape", ""))
		if !ok {
			return fmt.Errorf("invalid variant shape")
		}
		layout.VariantRows[row].Cells[col].Shape = shape.String()
		return nil
	case "resize":
		layout.Name = stringValue(edit, "name", layout.Name)
		layout.TileSize = intValue(edit, "tileSize", layout.TileSize)
		layout.CellWidth = intValue(edit, "cellWidth", layout.CellWidth)
		layout.CellHeight = intValue(edit, "cellHeight", layout.CellHeight)
		if layout.TileSize <= 0 || layout.CellHeight/layout.TileSize <= 0 {
			return fmt.Errorf("invalid layout geometry")
		}
		layout.ResizeSegments(layout.CellHeight / layout.TileSize)
		return nil
	default:
		return fmt.Errorf("unknown layout edit %q", stringValue(edit, "type", ""))
	}
}

func layoutCellAt(layout *autotile.Layout, slot, segment int) (*autotile.Cell, error) {
	if slot < 0 {
		return nil, fmt.Errorf("cell slot %d is outside the layout", slot)
	}
	if slot < 16 {
		cell := layout.CellAt(slot, segment)
		if cell == nil {
			return nil, fmt.Errorf("cell slot %d segment %d is outside the layout", slot, segment)
		}
		return cell, nil
	}
	index := slot - 16
	row := index / 4
	col := index % 4
	if row < 0 || row >= len(layout.VariantRows) || col < 0 || col >= len(layout.VariantRows[row].Cells) {
		return nil, fmt.Errorf("variant cell slot %d is outside the layout", slot)
	}
	cell := &layout.VariantRows[row].Cells[col]
	if segment < 0 || segment >= len(cell.Segments) {
		return nil, fmt.Errorf("variant cell slot %d segment %d is outside the layout", slot, segment)
	}
	return &cell.Segments[segment], nil
}

func quadrantValue(value js.Value) (*autotile.Quadrant, error) {
	if value.IsUndefined() || value.IsNull() {
		return nil, nil
	}
	if value.Type() != js.TypeObject {
		return nil, fmt.Errorf("quadrant mapping must be an object or null")
	}
	if value.Get("empty").Truthy() {
		return &autotile.Quadrant{Empty: true}, nil
	}
	rotation := intValue(value, "rotation", 0)
	switch rotation {
	case 0, 90, 180, 270:
	default:
		return nil, fmt.Errorf("rotation must be 0, 90, 180, or 270")
	}
	return &autotile.Quadrant{
		X:        intValue(value, "x", 0),
		Y:        intValue(value, "y", 0),
		Flipped:  value.Get("flipped").Truthy(),
		Rotation: rotation,
	}, nil
}

func sidecarVariants(value js.Value) ([]autotile.SidecarVariant, error) {
	if value.IsUndefined() || value.IsNull() {
		return []autotile.SidecarVariant{}, nil
	}
	if value.Type() != js.TypeObject {
		return nil, fmt.Errorf("sidecar variants must be an array")
	}
	variants := make([]autotile.SidecarVariant, 0, value.Length())
	for index := range value.Length() {
		entry := value.Index(index)
		if entry.Type() != js.TypeObject {
			return nil, fmt.Errorf("sidecar variant %d must be an object", index)
		}
		variants = append(variants, autotile.SidecarVariant{
			Name:  stringValue(entry, "name", ""),
			Shape: stringValue(entry, "shape", ""),
			Col:   intValue(entry, "col", -1),
			Row:   intValue(entry, "row", -1),
		})
	}
	return variants, nil
}

func cachedImage(request js.Value, key string) (image.Image, error) {
	token := stringValue(request, key, "")
	if token == "" {
		return nil, fmt.Errorf("%s is empty", key)
	}
	source, ok := images[token]
	if !ok {
		return nil, fmt.Errorf("unknown image token %q", token)
	}
	return source, nil
}

func cloneLayout(source autotile.Layout) autotile.Layout {
	clone := source
	clone.Cells = make([]autotile.Cell, len(source.Cells))
	for index, cell := range source.Cells {
		clone.Cells[index] = cloneCell(cell)
	}
	if source.VariantRows != nil {
		clone.VariantRows = make([]autotile.VariantRow, len(source.VariantRows))
		for rowIndex, row := range source.VariantRows {
			clone.VariantRows[rowIndex].Name = row.Name
			clone.VariantRows[rowIndex].Cells = make([]autotile.VariantCell, len(row.Cells))
			for cellIndex, cell := range row.Cells {
				clone.VariantRows[rowIndex].Cells[cellIndex].Shape = cell.Shape
				clone.VariantRows[rowIndex].Cells[cellIndex].Segments = make([]autotile.Cell, len(cell.Segments))
				for segmentIndex, segment := range cell.Segments {
					clone.VariantRows[rowIndex].Cells[cellIndex].Segments[segmentIndex] = cloneCell(segment)
				}
			}
		}
	}
	return clone
}

func cloneCell(source autotile.Cell) autotile.Cell {
	clone := source
	for index, quadrant := range source {
		if quadrant != nil {
			value := *quadrant
			clone[index] = &value
		}
	}
	return clone
}

func cachedLayout(request js.Value, key string) (autotile.Layout, error) {
	token := stringValue(request, key, "")
	if token == "" {
		return autotile.Layout{}, fmt.Errorf("%s is empty", key)
	}
	layout, ok := layouts[token]
	if !ok {
		return autotile.Layout{}, fmt.Errorf("unknown layout token %q", token)
	}
	return layout, nil
}

func newToken(kind string) string {
	nextToken++
	return fmt.Sprintf("%s-%d", kind, nextToken)
}

func recoverResult(result *any) {
	if recovered := recover(); recovered != nil {
		*result = failure("panic", fmt.Sprint(recovered))
	}
}

func newObject() js.Value {
	return js.Global().Get("Object").New()
}

func failure(code, message string) js.Value {
	response := newObject()
	response.Set("ok", false)
	details := newObject()
	details.Set("code", code)
	details.Set("message", message)
	response.Set("error", details)
	return response
}

func copyBytes(value js.Value) []byte {
	if value.IsUndefined() || value.IsNull() {
		return nil
	}
	length := value.Length()
	data := make([]byte, length)
	js.CopyBytesToGo(data, value)
	return data
}

func copyToJS(data []byte) js.Value {
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	return array
}

func stringValue(object js.Value, key, fallback string) string {
	value := object.Get(key)
	if value.IsUndefined() || value.IsNull() {
		return fallback
	}
	return value.String()
}

func intValue(object js.Value, key string, fallback int) int {
	value := object.Get(key)
	if value.IsUndefined() || value.IsNull() {
		return fallback
	}
	return value.Int()
}

func cellOverrides(request js.Value) (map[int]int, map[int]int, map[int]bool) {
	value := request.Get("tileOverrides")
	if value.IsUndefined() || value.IsNull() || value.Type() != js.TypeObject {
		return nil, nil, nil
	}
	count := value.Length()
	if count == 0 {
		return nil, nil, nil
	}
	tiles := make(map[int]int, count)
	rotations := make(map[int]int)
	flips := make(map[int]bool)
	for index := range count {
		entry := value.Index(index)
		if entry.Type() != js.TypeObject {
			continue
		}
		cell := intValue(entry, "index", -1)
		if cell < 0 {
			continue
		}
		if tile := intValue(entry, "tile", -1); tile >= 0 {
			tiles[cell] = tile
		}
		if rotation := intValue(entry, "rotation", 0); rotation != 0 {
			rotations[cell] = rotation
		}
		if entry.Get("flipped").Truthy() {
			flips[cell] = true
		}
	}
	return tiles, rotations, flips
}

func encodeImage(source image.Image) ([]byte, error) {
	var buffer bytes.Buffer
	if err := autotile.EncodeImage(&buffer, source); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
