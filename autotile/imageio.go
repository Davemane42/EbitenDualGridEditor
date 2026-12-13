package autotile

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
)

// LoadImage decodes an image file using the standard PNG, JPEG, and GIF decoders.
func LoadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image: %w", err)
	}
	defer file.Close()
	return DecodeImage(file)
}

// DecodeImage decodes an image using the standard PNG, JPEG, and GIF decoders.
func DecodeImage(r io.Reader) (image.Image, error) {
	source, _, err := image.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	return source, nil
}

// LoadPNG decodes a PNG image file.
func LoadPNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open png: %w", err)
	}
	defer file.Close()
	return DecodePNG(file)
}

// DecodePNG decodes a PNG image from a reader.
func DecodePNG(r io.Reader) (image.Image, error) {
	source, err := png.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("decode png: %w", err)
	}
	return source, nil
}
