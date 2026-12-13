package framepackage

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeFixtureOverlay(t *testing.T, dir string, width, height int, transparent bool) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			alpha := uint8(255)
			if transparent && x == 0 && y == 0 {
				alpha = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{R: 240, G: 30, B: 140, A: alpha})
		}
	}
	path := filepath.Join(dir, "overlay.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFramePackageOverlayRoundTrip(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	framePath := writeFixtureFrame(t, dir, "frame.json", 1)
	overlayPath := writeFixtureOverlay(t, dir, 320, 640, true)
	archive := filepath.Join(dir, "overlay-frame-1.0.0.pbframe")

	created, err := CreatePackage(ctx, CreateOptions{
		FramePath: framePath, OverlayPath: overlayPath, OutputPath: archive,
		PackageID: "overlay-frame", PackageVersion: "1.0.0",
		Name: "Overlay frame", Author: "PhotoBooth Test", License: "CC0-1.0",
	})
	if err != nil {
		t.Fatalf("CreatePackage: %v", err)
	}
	if !created.HasOverlay {
		t.Fatal("created package does not report its overlay")
	}

	manager := NewManager(filepath.Join(dir, "managed"))
	validated, err := manager.Validate(ctx, archive)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if !validated.HasOverlay {
		t.Fatal("validated package does not report its overlay")
	}
	installed, err := manager.Install(ctx, archive)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !installed.HasOverlay || installed.OverlayPath == "" {
		t.Fatalf("installed package has no overlay path: %+v", installed)
	}
	got, err := manager.ReadInstalledOverlay(ctx, "overlay-frame", "1.0.0")
	if err != nil {
		t.Fatalf("ReadInstalledOverlay: %v", err)
	}
	want, err := os.ReadFile(overlayPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("installed overlay bytes differ from the packaged asset")
	}
}

func TestFramePackageOverlayRejectsWrongCanvasAndOpaquePNG(t *testing.T) {
	ctx := context.Background()
	for _, test := range []struct {
		name   string
		width  int
		height int
		alpha  bool
	}{
		{name: "wrong-canvas", width: 640, height: 640, alpha: true},
		{name: "opaque", width: 320, height: 640, alpha: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			framePath := writeFixtureFrame(t, dir, "frame.json", 1)
			overlayPath := writeFixtureOverlay(t, dir, test.width, test.height, test.alpha)
			_, err := CreatePackage(ctx, CreateOptions{
				FramePath: framePath, OverlayPath: overlayPath,
				OutputPath: filepath.Join(dir, "invalid.pbframe"),
				PackageID:  "invalid-overlay", PackageVersion: "1.0.0",
				Name: "Invalid overlay", Author: "PhotoBooth Test", License: "CC0-1.0",
			})
			if err == nil {
				t.Fatal("expected invalid overlay to be rejected")
			}
		})
	}
}
