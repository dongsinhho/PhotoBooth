package session

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAndValidateImmutableFramePackageSnapshots(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, "0123456789abcdef0123456789abcdef")
	if err := os.Mkdir(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	defaultPath := filepath.Join(root, "default.json")
	secondaryPath := filepath.Join(root, "secondary.json")
	defaultBytes := []byte(`{"slots":[1,2,3]}`)
	secondaryBytes := []byte(`{"slots":[1,2,3,4,5]}`)
	for path, data := range map[string][]byte{defaultPath: defaultBytes, secondaryPath: secondaryBytes} {
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	digest := func(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
	profile := validModularProfileSnapshotForTest()
	profile.Frames = FrameSelectionSnapshot{
		DefaultPackageID: "default",
		AllowedPackages: []FramePackageSnapshot{
			{PackageID: "default", Version: "1.0.0", DefinitionPath: defaultPath, AssetFile: "frame-package-000.json", DefinitionSHA256: digest(defaultBytes), SlotCount: 3},
			{PackageID: "secondary", Version: "2.0.0", DefinitionPath: secondaryPath, AssetFile: "frame-package-001.json", DefinitionSHA256: digest(secondaryBytes), SlotCount: 5},
		},
	}
	if err := ValidateModularProfileSnapshot(profile, 3); err != nil {
		t.Fatalf("profile validation: %v", err)
	}
	if err := WriteFramePackageSnapshots(sessionDir, profile); err != nil {
		t.Fatalf("write package snapshots: %v", err)
	}
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err != nil {
		t.Fatalf("validate package snapshots: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(sessionDir, "frame-package-001.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(secondaryBytes) {
		t.Fatal("secondary frame bytes changed during snapshot")
	}

	if err := os.Remove(secondaryPath); err != nil {
		t.Fatal(err)
	}
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err != nil {
		t.Fatalf("session package snapshot must survive source package removal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "frame-package-001.json"), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("tampered package snapshot should fail digest validation, got %v", err)
	}
}

func TestFramePackageSnapshotRejectsSymlinkSource(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, "0123456789abcdef0123456789abcdef")
	if err := os.Mkdir(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"slots":[1,2,3]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "linked.json")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	profile := validModularProfileSnapshotForTest()
	profile.Frames = FrameSelectionSnapshot{
		DefaultPackageID: "default",
		AllowedPackages: []FramePackageSnapshot{{
			PackageID: "default", Version: "1.0.0", DefinitionPath: link,
			AssetFile: "frame-package-000.json", DefinitionSHA256: strings.Repeat("a", 64), SlotCount: 3,
		}},
	}
	if err := WriteFramePackageSnapshots(sessionDir, profile); err == nil {
		t.Fatal("symlinked frame package source must be rejected")
	}
}

func TestFramePackageSnapshotNameValidation(t *testing.T) {
	for _, name := range []string{"frame-package-000.json", "frame-package-064.json"} {
		if !IsFramePackageSnapshotName(name) {
			t.Fatalf("expected valid name %q", name)
		}
	}
	for _, name := range []string{"frame-package-1.json", "frame-package-000.json.bak", "frame-package-../x.json", "other.json"} {
		if IsFramePackageSnapshotName(name) {
			t.Fatalf("unexpected valid name %q", name)
		}
	}
}
