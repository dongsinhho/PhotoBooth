package render

import (
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderWithOverlayAlphaCompositesOnTopOfFrame(t *testing.T) {
	dir := t.TempDir()
	cfg := validTestConfig()
	cfg.Text = nil
	cfgPath := writeTestConfig(t, cfg)
	inputs := []string{filepath.Join(dir, "one.jpg"), filepath.Join(dir, "two.jpg"), filepath.Join(dir, "three.jpg")}
	for i, path := range inputs {
		createTestImage(t, path, 320, 240, color.RGBA{G: uint8(80 + i*20), A: 255})
	}
	overlay := image.NewNRGBA(image.Rect(0, 0, cfg.Canvas.Width, cfg.Canvas.Height))
	for y := 10; y < 30; y++ {
		for x := 10; x < 30; x++ {
			overlay.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	overlayPath := filepath.Join(dir, "overlay.png")
	f, err := os.Create(overlayPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, overlay); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "rendered.jpg")
	if err := New().RenderWithOverlay(context.Background(), cfgPath, overlayPath, inputs, out); err != nil {
		t.Fatalf("RenderWithOverlay: %v", err)
	}
	f, err = os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	result, err := jpeg.Decode(f)
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	got := color.NRGBAModel.Convert(result.At(20, 20)).(color.NRGBA)
	if got.R < 180 || got.G > 100 || got.B > 100 {
		t.Fatalf("overlay pixel=%+v, expected opaque red on top", got)
	}
	plain := filepath.Join(dir, "plain.jpg")
	if err := New().Render(context.Background(), cfgPath, inputs, plain); err != nil {
		t.Fatal(err)
	}
	f, err = os.Open(plain)
	if err != nil {
		t.Fatal(err)
	}
	base, err := jpeg.Decode(f)
	_ = f.Close()
	if err != nil {
		t.Fatal(err)
	}
	plainPixel := color.NRGBAModel.Convert(base.At(20, 20)).(color.NRGBA)
	if plainPixel.G < got.G+80 {
		t.Fatalf("overlay did not visibly alter the frame: base=%+v overlay=%+v", plainPixel, got)
	}
}
