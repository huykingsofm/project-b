package pack

import "image/color"

func colorOf(red, green, blue, alpha int) color.NRGBA {
	return color.NRGBA{R: uint8(red), G: uint8(green), B: uint8(blue), A: uint8(alpha)}
}
