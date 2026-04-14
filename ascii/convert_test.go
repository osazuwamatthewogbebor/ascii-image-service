package ascii

import (
	"image"
	"image/color"
	"testing"
)

func TestConvert_SimplePage(t *testing.T) {
	// Create a tiny fake image (3 x 3)
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))

	// Paint Pixels
	img.Set(0, 0, color.Black)
	img.Set(1, 0, color.White)
	img.Set(2, 0, color.Black)
	img.Set(0, 1, color.White)
	img.Set(1, 1, color.Black)
	img.Set(2, 1, color.White)
	img.Set(0, 2, color.Black)
	img.Set(1, 2, color.White)
	img.Set(2, 2, color.Black)

	result := Convert(img, 3)

	if result == "" {
		t.Errorf("expected ASCII output, got empty string")
	}
}

func TestConvert_TableDriven(t *testing.T) {
	tests := []struct {
		name string
		img  func() image.Image
	}{
		{
			name: "black image",
			img: func() image.Image {
				img := image.NewRGBA(image.Rect(0, 0, 2, 2))
				return img
			},
		},
		{
			name: "white image",
			img: func() image.Image {
				img := image.NewRGBA(image.Rect(0, 0, 2, 2))
				return img
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Convert(tt.img(), 2)

			if result == "" {
				t.Errorf("expected output, got empty")
			}
		})
	}
}

// Benchmark Testing
func BenchmartConvert(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	// random noise image (more real than blank)
	for x := 0; x < 200; x++ {
		for y := 0; y < 200; y++ {
			img.Set(x, y, color.RGBA{uint8(x * y), 100, 200, 255})
		}
	}

	for i := 0; i < b.N; i++ {
		Convert(img, 100)
	}
}
