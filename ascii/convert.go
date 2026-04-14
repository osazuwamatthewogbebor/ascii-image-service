package ascii

import (
	"image"
	"image/color"
	"strings"
)

// ASCII characters from dark to light
var asciiChars = "@%#*=+-:."

// Convert image to ASCII string
func Convert(img image.Image, width int) string {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	// Maintain aspect ratio
	ratio := float64(h) / float64(w)
	newHeight := int(float64(width) * ratio * 0.5)

	var result strings.Builder

	for y := 0; y < newHeight; y++ {
		for x := 0; x < width; x++ {
			px := int(float64(x) * float64(w) / float64(width))
			py := int(float64(y) * float64(h) / float64(newHeight))

			gray := toGray(img.At(px, py))
			gray = adjustContrast(gray)
			char := mapToChar(gray)

			result.WriteByte(char)
		}
		result.WriteByte('\n')
	}

	return result.String()
}

// Convert color to grayscale intensity
func toGray(c color.Color) uint8 {
	r, g, b, _ := c.RGBA()

	// Convert form 16 bit to 8 bit
	r8 := float64(r >> 8)
	g8 := float64(g >> 8)
	b8 := float64(b >> 8)

	// Luminance formula
	gray := 0.299*r8 + 0.587*g8 + 0.114*b8
	return uint8(gray)
}

// Map grayscale to ASCII char
func mapToChar(gray uint8) byte {
	index := int(gray) * (len(asciiChars) - 1) / 255
	return asciiChars[index]
}

// Adjust Contrast
func adjustContrast(gray uint8) uint8 {
	// contrast factor (>1 increases contrast)
	contrast := 1.5

	f := (float64(gray)/255.0-0.5)*contrast + 0.5

	// clamp between 0-1
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}

	return uint8(f * 255)
}
