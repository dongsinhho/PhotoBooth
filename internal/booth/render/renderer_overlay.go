package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
)

// RenderWithOverlay composes the frame layout first, then alpha-composites a
// transparent PNG over the exact canvas. The overlay is a local, verified
// session asset; it is never fetched from a package path during rendering.
func (r *Renderer) RenderWithOverlay(ctx context.Context, configPath, overlayPath string, inputPaths []string, outputPath string) error {
	return r.RenderWithEffects(ctx, configPath, overlayPath, "", inputPaths, outputPath)
}

// RenderWithEffects applies one preset to every source photo, composes the
// selected frame, and optionally composites its session-owned overlay last.
func (r *Renderer) RenderWithEffects(ctx context.Context, configPath, overlayPath, filterID string, inputPaths []string, outputPath string) error {
	if err := validateFilterID(filterID); err != nil {
		return err
	}
	if overlayPath == "" {
		return r.RenderWithFilter(ctx, configPath, filterID, inputPaths, outputPath)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	cfg, err := LoadConfig(ctx, configPath)
	if err != nil {
		return err
	}
	info, err := os.Lstat(overlayPath)
	if err != nil {
		return fmt.Errorf("inspect frame overlay: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 4<<20 {
		return errors.New("frame overlay must be a bounded regular file no larger than 4 MiB")
	}
	data, err := os.ReadFile(overlayPath)
	if err != nil {
		return fmt.Errorf("read frame overlay: %w", err)
	}
	if len(data) == 0 || len(data) > 4<<20 {
		return errors.New("frame overlay size is outside the supported limit")
	}
	header, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("decode frame overlay header: %w", err)
	}
	if format != "png" || header.Width != cfg.Canvas.Width || header.Height != cfg.Canvas.Height ||
		header.Width > maxCanvasSize || header.Height > maxCanvasSize || int64(header.Width)*int64(header.Height) > maxCanvasPixels {
		return errors.New("frame overlay must be a PNG matching the exact bounded frame canvas")
	}
	overlay, decodedFormat, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("decode frame overlay: %w", err)
	}
	if decodedFormat != "png" || overlay.Bounds().Dx() != cfg.Canvas.Width || overlay.Bounds().Dy() != cfg.Canvas.Height {
		return errors.New("frame overlay content does not match its validated canvas")
	}
	hasTransparency := false
	for y := overlay.Bounds().Min.Y; y < overlay.Bounds().Max.Y && !hasTransparency; y++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		for x := overlay.Bounds().Min.X; x < overlay.Bounds().Max.X; x++ {
			_, _, _, alpha := overlay.At(x, y).RGBA()
			if alpha < 0xffff {
				hasTransparency = true
				break
			}
		}
	}
	if !hasTransparency {
		return errors.New("frame overlay must contain at least one transparent pixel")
	}

	tempDir, err := os.MkdirTemp("", "photobooth-overlay-base-*")
	if err != nil {
		return fmt.Errorf("create temporary base-render workspace: %w", err)
	}
	defer os.RemoveAll(tempDir)
	basePath := filepath.Join(tempDir, "base.jpg")
	if err := r.RenderWithFilter(ctx, configPath, filterID, inputPaths, basePath); err != nil {
		return fmt.Errorf("render frame layout before overlay: %w", err)
	}
	base, err := decodeImage(basePath)
	if err != nil {
		return fmt.Errorf("decode base frame render: %w", err)
	}
	if base.Bounds().Dx() != cfg.Canvas.Width || base.Bounds().Dy() != cfg.Canvas.Height {
		return errors.New("base frame render dimensions do not match overlay canvas")
	}
	canvas := image.NewRGBA(image.Rect(0, 0, cfg.Canvas.Width, cfg.Canvas.Height))
	draw.Draw(canvas, canvas.Bounds(), base, base.Bounds().Min, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), overlay, overlay.Bounds().Min, draw.Over)
	return writeJPEGAtomic(ctx, outputPath, canvas, cfg.JPEGQuality)
}
