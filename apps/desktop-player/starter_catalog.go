package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/framepackage"
	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
)

// installDefaultEditingCatalog runs only before a new profile is persisted.
// Existing profiles, including intentionally empty allowlists, are never changed.
func installDefaultEditingCatalog(framesDir string, cfg *stationconfig.StoreConfig) error {
	temp, err := os.MkdirTemp(framesDir, ".starter-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	manager := framepackage.NewManager(framesDir)
	ids := []string{"minimal-three-strip", "classic-three-strip", "night-three-strip", "editorial-four-grid", "five-filmstrip"}
	for _, id := range ids {
		data, err := bundledFrameTemplates.ReadFile("frame-templates/" + id + ".json")
		if err != nil {
			return err
		}
		source := filepath.Join(temp, id+".json")
		if err := os.WriteFile(source, data, 0600); err != nil {
			return err
		}
		archive := filepath.Join(temp, id+framepackage.ArchiveExtension)
		if _, err := framepackage.CreatePackage(context.Background(), framepackage.CreateOptions{FramePath: source, OutputPath: archive, PackageID: id, PackageVersion: "1.0.0", Name: id, Author: "PhotoBooth contributors", License: "MIT"}); err != nil {
			return fmt.Errorf("create starter frame %s: %w", id, err)
		}
		info, err := manager.Install(context.Background(), archive)
		if err != nil {
			return fmt.Errorf("install starter frame %s: %w", id, err)
		}
		if id == ids[0] {
			cfg.Frame.ConfigPath = info.FramePath
		}
	}
	cfg.Frame.AllowedPackages = ids
	cfg.Frame.DefaultPackage = ids[0]
	cfg.Frame.AllowedFilterPresets = render.SupportedFilterIDs()
	return nil
}
