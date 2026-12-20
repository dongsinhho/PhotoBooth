package framepackage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
)

// validateOverlayCanvas binds a transparent decorative PNG to the exact
// canvas dimensions declared by its frame definition.
func validateOverlayCanvas(frameBytes, overlayBytes []byte) error {
	var definition struct {
		Canvas struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"canvas"`
	}
	if err := json.Unmarshal(frameBytes, &definition); err != nil {
		return fmt.Errorf("read frame canvas for overlay: %w", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(overlayBytes))
	if err != nil {
		return fmt.Errorf("decode overlay canvas: %w", err)
	}
	if format != "png" || cfg.Width != definition.Canvas.Width || cfg.Height != definition.Canvas.Height {
		return errors.New("overlay.png dimensions must exactly match the frame canvas")
	}
	return nil
}

// ReadInstalledOverlay returns the verified decorative overlay asset for one
// immutable installed frame package. No mutable external path is accepted.
func (m *Manager) ReadInstalledOverlay(ctx context.Context, packageID, version string) ([]byte, error) {
	info, err := m.findInstalled(ctx, packageID, version)
	if err != nil {
		return nil, err
	}
	if !info.HasOverlay || info.OverlayPath == "" {
		return nil, errors.New("frame package has no decorative overlay")
	}
	data, err := readRegularFile(info.OverlayPath, maxOverlayBytes)
	if err != nil {
		return nil, fmt.Errorf("read installed decorative overlay: %w", err)
	}
	if err := validateOptionalPayloads(map[string][]byte{"overlay.png": data}); err != nil {
		return nil, err
	}
	frameBytes, err := readRegularFile(info.FramePath, maxDefinitionBytes)
	if err != nil {
		return nil, fmt.Errorf("read installed frame definition: %w", err)
	}
	if err := validateOverlayCanvas(frameBytes, data); err != nil {
		return nil, err
	}
	return data, nil
}
