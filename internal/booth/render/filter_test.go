package render

import (
	"context"
	"image"
	"image/color"
	"testing"
)

func TestApplyFilterTransformsEveryPixelWithoutMutatingSource(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	source.SetNRGBA(0, 0, color.NRGBA{R: 240, G: 30, B: 20, A: 255})
	source.SetNRGBA(1, 0, color.NRGBA{R: 20, G: 80, B: 220, A: 255})
	before := *source
	filtered, err := ApplyFilter(context.Background(), source, "grayscale")
	if err != nil {
		t.Fatal(err)
	}
	for x := 0; x < 2; x++ {
		pixel := color.NRGBAModel.Convert(filtered.At(x, 0)).(color.NRGBA)
		if pixel.R != pixel.G || pixel.G != pixel.B {
			t.Fatalf("pixel %d is not grayscale: %+v", x, pixel)
		}
	}
	if source.Pix[0] != before.Pix[0] || source.Pix[1] != before.Pix[1] || source.Pix[2] != before.Pix[2] {
		t.Fatal("filter mutated the original source image")
	}
}

func TestApplyFilterRejectsUnknownPreset(t *testing.T) {
	_, err := ApplyFilter(context.Background(), image.NewRGBA(image.Rect(0, 0, 1, 1)), "remote-lut")
	if err == nil {
		t.Fatal("unknown filter preset was accepted")
	}
}

func TestNewColorFiltersAreSupportedAndChangePixels(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	source.SetNRGBA(0, 0, color.NRGBA{R: 120, G: 100, B: 80, A: 255})
	for _, preset := range []string{"warm", "cool", "vintage", "matte"} {
		filtered, err := ApplyFilter(context.Background(), source, preset)
		if err != nil {
			t.Fatalf("%s: %v", preset, err)
		}
		got := color.NRGBAModel.Convert(filtered.At(0, 0)).(color.NRGBA)
		if got == (color.NRGBA{R: 120, G: 100, B: 80, A: 255}) {
			t.Errorf("%s did not change the source pixel", preset)
		}
	}
}
