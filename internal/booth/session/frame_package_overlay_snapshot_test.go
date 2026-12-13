package session

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSessionOverlayFixture(t *testing.T, path string) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 320, 480))
	img.SetNRGBA(10, 10, color.NRGBA{R: 255, A: 180})
	img.SetNRGBA(11, 10, color.NRGBA{R: 255, A: 0})
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestFramePackageOverlaySnapshotIsImmutableAndSessionOwned(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, "0123456789abcdef0123456789abcdef")
	if err := os.Mkdir(sessionDir, 0700); err != nil {
		t.Fatal(err)
	}
	definition := filepath.Join(root, "frame.json")
	definitionBytes := []byte(`{"slots":[1,2,3]}`)
	if err := os.WriteFile(definition, definitionBytes, 0600); err != nil {
		t.Fatal(err)
	}
	overlayPath := filepath.Join(root, "overlay.png")
	overlayBytes := writeSessionOverlayFixture(t, overlayPath)
	sum := sha256.Sum256(definitionBytes)
	overlaySum := sha256.Sum256(overlayBytes)
	profile := validModularProfileSnapshotForTest()
	profile.Frames = FrameSelectionSnapshot{DefaultPackageID: "default", AllowedPackages: []FramePackageSnapshot{{
		PackageID: "default", Version: "1.0.0", DefinitionPath: definition, AssetFile: "frame-package-000.json",
		DefinitionSHA256: hex.EncodeToString(sum[:]), OverlayPath: overlayPath,
		OverlayAssetFile: "frame-package-000-overlay.png", OverlaySHA256: hex.EncodeToString(overlaySum[:]), SlotCount: 3,
	}}}
	if err := ValidateModularProfileSnapshot(profile, 3); err != nil {
		t.Fatalf("profile validation: %v", err)
	}
	if err := WriteFramePackageSnapshots(sessionDir, profile); err != nil {
		t.Fatalf("write snapshots: %v", err)
	}
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err != nil {
		t.Fatalf("validate snapshots: %v", err)
	}
	if err := os.Remove(overlayPath); err != nil {
		t.Fatal(err)
	}
	resolved, err := ReadFramePackageOverlaySnapshot(sessionDir, profile, "default")
	if err != nil {
		t.Fatalf("resolve session overlay after source removal: %v", err)
	}
	got, err := os.ReadFile(resolved)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(overlayBytes) {
		t.Fatal("session overlay bytes differ from packaged source")
	}
	if err := os.WriteFile(resolved, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("tampered overlay must fail digest validation, got %v", err)
	}
}
