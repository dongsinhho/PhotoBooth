package main

import (
	"context"
	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
	"github.com/dongsinhho/PhotoBooth/internal/booth/framepackage"
	"path/filepath"
	"testing"
)

func TestBundledFrameTemplatesInstallAndValidate(t *testing.T) {
	framesDir := t.TempDir()
	if err := installFrameTemplates(framesDir); err != nil {
		t.Fatal(err)
	}
	items := listFrameTemplates(framesDir)
	if len(items) != 5 {
		t.Fatalf("template count=%d, want 5: %+v", len(items), items)
	}
	want := map[int]bool{3: false, 4: false, 5: false}
	for _, item := range items {
		if _, ok := want[item.SlotCount]; !ok {
			t.Fatalf("unexpected template slot count: %+v", item)
		}
		want[item.SlotCount] = true
	}
	for slots, found := range want {
		if !found {
			t.Errorf("missing %d-slot template", slots)
		}
	}
}

func TestStarterCatalogNewProfileAndExistingProfilePreserved(t *testing.T) {
	base := t.TempDir()
	app := NewApp()
	app.playerDataDir = base
	settings, err := app.GetPlayerSettings()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := stationconfig.Load(settings.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Frame.AllowedPackages) != 5 || len(cfg.Frame.AllowedFilterPresets) != 10 {
		t.Fatalf("unexpected starter catalog: %+v", cfg.Frame)
	}
	if cfg.Frame.DefaultPackage != "minimal-three-strip" {
		t.Fatalf("unexpected default package: %s", cfg.Frame.DefaultPackage)
	}
	manager := framepackage.NewManager(filepath.Join(base, "frames"))
	installed, err := manager.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 5 {
		t.Fatalf("installed frames=%d", len(installed))
	}
	cfg.Frame.AllowedPackages = nil
	cfg.Frame.DefaultPackage = ""
	cfg.Frame.AllowedFilterPresets = nil
	if err := stationconfig.Save(settings.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	next := NewApp()
	next.playerDataDir = base
	if _, err := next.GetPlayerSettings(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := stationconfig.Load(settings.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Frame.AllowedPackages) != 0 || len(reloaded.Frame.AllowedFilterPresets) != 0 {
		t.Fatalf("existing profile was changed: %+v", reloaded.Frame)
	}
}

func TestUpgradeUnmodifiedLegacyStarterCatalog(t *testing.T) {
	base := t.TempDir()
	app := NewApp()
	app.playerDataDir = base
	settings, err := app.GetPlayerSettings()
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := stationconfig.Load(settings.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Frame.ConfigPath = filepath.Join(base, "frames", "templates", "classic-three-strip.json")
	cfg.Frame.AllowedPackages = nil
	cfg.Frame.DefaultPackage = ""
	cfg.Frame.AllowedFilterPresets = nil
	if err := stationconfig.Save(settings.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	next := NewApp()
	next.playerDataDir = base
	if _, err := next.GetPlayerSettings(); err != nil {
		t.Fatal(err)
	}
	upgraded, err := stationconfig.Load(settings.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if upgraded.Frame.DefaultPackage != "classic-three-strip" || len(upgraded.Frame.AllowedPackages) != 5 || len(upgraded.Frame.AllowedFilterPresets) != 10 {
		t.Fatalf("upgrade failed: %+v", upgraded.Frame)
	}
}
