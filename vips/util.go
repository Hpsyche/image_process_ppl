package vips

import "fmt"

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ColorBlack is a shortcut to black RGB color representation.
var ColorBlack = Color{
	R:     0,
	G:     0,
	B:     0,
	Exist: true,
}

// ConvertRGBToColor converts an RGB array to a vips.Color struct
func ConvertRGBToColor(rgb []int32) Color {
	if len(rgb) != 3 {
		return ColorBlack
	}
	return Color{
		R: uint8(rgb[0]),
		G: uint8(rgb[1]),
		B: uint8(rgb[2]),
	}
}

func (c *Color) Hex() string {
	return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
}

const pangoTextTmpl = "<span foreground=\"#%s\">%s</span>"

func getPangoText(color Color, text string) string {
	return fmt.Sprintf(pangoTextTmpl, color.Hex(), text)
}
