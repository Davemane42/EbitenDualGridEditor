package autotile

import (
	"image"
	"image/draw"
)

// premultiplied converts source to premultiplied RGBA. This mirrors the
// intermediate representation used by Ebiten for image composition.
func premultiplied(source image.Image) *image.RGBA {
	bounds := source.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(out, out.Bounds(), source, bounds.Min, draw.Src)
	return out
}

// unpremultiplied converts premultiplied RGBA to straight NRGBA. This is the
// same conversion image/png performs at the export boundary.
func unpremultiplied(source *image.RGBA) *image.NRGBA {
	out := image.NewNRGBA(source.Bounds())
	draw.Draw(out, out.Bounds(), source, source.Bounds().Min, draw.Src)
	return out
}

func multiplyMaskChannel(channel uint8, maskValue uint32) uint8 {
	return uint8(uint16(channel) * uint16(maskValue>>8) / 255)
}
