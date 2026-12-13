package main

import (
	"context"
	"embed"
	"fmt"
	"github.com/dongsinhho/PhotoBooth/internal/booth/render"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed frame-templates/*.json
var bundledFrameTemplates embed.FS

type FrameTemplateOption struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SlotCount int    `json:"slot_count"`
	Path      string `json:"path"`
}

func installFrameTemplates(framesDir string) error {
	targetDir := filepath.Join(framesDir, "templates")
	if err := os.MkdirAll(targetDir, 0700); err != nil {
		return fmt.Errorf("create frame template directory: %w", err)
	}
	entries, err := fs.ReadDir(bundledFrameTemplates, "frame-templates")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		target := filepath.Join(targetDir, entry.Name())
		if _, err := os.Lstat(target); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		data, err := bundledFrameTemplates.ReadFile(filepath.ToSlash(filepath.Join("frame-templates", entry.Name())))
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0600); err != nil {
			return fmt.Errorf("install frame template %s: %w", entry.Name(), err)
		}
	}
	return nil
}

func listFrameTemplates(framesDir string) []FrameTemplateOption {
	dir := filepath.Join(framesDir, "templates")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	result := make([]FrameTemplateOption, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		cfg, err := render.LoadConfig(context.Background(), path)
		if err != nil {
			continue
		}
		result = append(result, FrameTemplateOption{ID: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())), Name: cfg.Name, SlotCount: len(cfg.Slots), Path: path})
	}
	return result
}
