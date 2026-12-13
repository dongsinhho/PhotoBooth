package render

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
	"strings"
)

// SupportedFilterIDs is the deterministic, built-in filter catalog. Stations
// may expose only a subset through their immutable editing profile.
func SupportedFilterIDs() []string {
	return []string{"grayscale", "mono", "sepia", "brightness", "contrast", "saturation", "warm", "cool", "vintage", "matte"}
}

func validateFilterID(id string) error {
	switch strings.TrimSpace(id) {
	case "", "grayscale", "mono", "sepia", "brightness", "contrast", "saturation", "warm", "cool", "vintage", "matte":
		return nil
	default:
		return errors.New("filter preset is not supported")
	}
}

// ApplyFilter returns a new image. The input is never mutated.
func ApplyFilter(ctx context.Context, src image.Image, presetID string) (image.Image, error) {
	if src == nil || src.Bounds().Empty() {
		return nil, errors.New("filter input image is empty")
	}
	if err := validateFilterID(presetID); err != nil {
		return nil, err
	}
	if presetID == "" {
		return src, nil
	}
	bounds := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	for y := 0; y < bounds.Dy(); y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := 0; x < bounds.Dx(); x++ {
			c := color.NRGBAModel.Convert(src.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			r, g, b := float64(c.R), float64(c.G), float64(c.B)
			switch presetID {
			case "grayscale", "mono":
				luma := 0.2126*r + 0.7152*g + 0.0722*b
				r, g, b = luma, luma, luma
			case "sepia":
				r, g, b = 0.393*r+0.769*g+0.189*b, 0.349*r+0.686*g+0.168*b, 0.272*r+0.534*g+0.131*b
			case "brightness":
				r, g, b = r+22, g+22, b+22
			case "contrast":
				r, g, b = (r-128)*1.18+128, (g-128)*1.18+128, (b-128)*1.18+128
			case "saturation":
				luma := 0.2126*r + 0.7152*g + 0.0722*b
				r, g, b = luma+(r-luma)*1.35, luma+(g-luma)*1.35, luma+(b-luma)*1.35
			case "warm":
				r, g, b = r+16, g+5, b-13
			case "cool":
				r, g, b = r-10, g+3, b+17
			case "vintage":
				luma := 0.2126*r + 0.7152*g + 0.0722*b
				r = (luma+(r-luma)*0.78)*0.94 + 12
				g = (luma+(g-luma)*0.78)*0.94 + 7
				b = (luma+(b-luma)*0.78)*0.94 - 2
			case "matte":
				r, g, b = 18+r*0.88, 18+g*0.88, 18+b*0.88
			}
			out.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(clampFilterChannel(r))),
				G: uint8(math.Round(clampFilterChannel(g))),
				B: uint8(math.Round(clampFilterChannel(b))),
				A: c.A,
			})
		}
	}
	return out, nil
}

func clampFilterChannel(value float64) float64 {
	return math.Max(0, math.Min(255, value))
}
