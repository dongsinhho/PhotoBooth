package workflow

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/dongsinhho/PhotoBooth/internal/booth/session"
)

type effectsRenderer interface {
	RenderWithEffects(ctx context.Context, configPath, overlayPath, filterID string, inputPaths []string, outputPath string) error
}

func renderSessionEdit(ctx context.Context, sessionDir string, manifest session.Manifest, framePath string, inputs []string, renderer Renderer, outputPath string) error {
	if manifest.EditRecipe == nil {
		return renderer.Render(ctx, framePath, inputs, outputPath)
	}
	overlayPath, err := session.ResolveEditRecipeOverlay(sessionDir, manifest)
	if err != nil {
		return err
	}
	filterID := ""
	if len(manifest.EditRecipe.FilterPresetIDs) == 1 {
		filterID = manifest.EditRecipe.FilterPresetIDs[0]
	}
	if overlayPath == "" && filterID == "" {
		return renderer.Render(ctx, framePath, inputs, outputPath)
	}
	composer, ok := renderer.(effectsRenderer)
	if !ok {
		return errors.New("selected edit requires a filter/overlay-capable renderer")
	}
	if overlayPath != "" && filepath.Dir(filepath.Clean(overlayPath)) != filepath.Clean(sessionDir) {
		return errors.New("resolved overlay is outside the session workspace")
	}
	return composer.RenderWithEffects(ctx, framePath, overlayPath, filterID, inputs, outputPath)
}
