package autotile

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// ParsePlaceholder parses an RRGGBB or RRGGBBAA hexadecimal color.
func ParsePlaceholder(value string) (color.NRGBA, error) {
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
