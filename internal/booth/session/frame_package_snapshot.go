package session

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
)

const (
	FramePackageSnapshotPrefix = "frame-package-"
	maxFramePackageBytes       = 1 << 20
	maxFramePackageTotalBytes  = 16 << 20
)

// WriteFramePackageSnapshots copies every allowlisted definition into the
// session workspace. Source files are never trusted by path alone: each is a
// bounded regular file whose bytes must match the profile digest.
func WriteFramePackageSnapshots(sessionDir string, profile *ModularProfileSnapshot) error {
	if profile == nil || profile.Frames.UsingLegacyFrame {
		return nil
	}
	if err := ValidateModularProfileSnapshot(profile, profile.PhotoSession.StillPhotoQuota); err != nil {
		return fmt.Errorf("validate frame package profile before snapshot: %w", err)
	}
	dir := sessionDir
	var total int64
	for index := range profile.Frames.AllowedPackages {
		frame := &profile.Frames.AllowedPackages[index]
		source, err := readBoundedFrameDefinition(frame.DefinitionPath)
		if err != nil {
			return fmt.Errorf("read frame package %q definition: %w", frame.PackageID, err)
		}
		total += int64(len(source))
		if total > maxFramePackageTotalBytes {
			return fmt.Errorf("allowlisted frame definitions exceed %d bytes", maxFramePackageTotalBytes)
		}
		sum := sha256.Sum256(source)
		if hex.EncodeToString(sum[:]) != frame.DefinitionSHA256 {
			return fmt.Errorf("frame package %q definition changed after profile preflight", frame.PackageID)
		}
		target := filepath.Join(dir, frame.AssetFile)
		if err := stationconfig.ValidateStorageChild(dir, target); err != nil {
			return fmt.Errorf("validate frame package %q snapshot path: %w", frame.PackageID, err)
		}
		if err := writeImmutableFramePackage(target, source); err != nil {
			return fmt.Errorf("persist frame package %q snapshot: %w", frame.PackageID, err)
		}
	}
	return WriteFramePackageOverlaySnapshots(sessionDir, profile)
}

// ValidateFramePackageSnapshots fails closed if any package definition is
// missing, changed, redirected, oversized, or accompanied by unknown files.
func ValidateFramePackageSnapshots(sessionDir string, profile *ModularProfileSnapshot) error {
	dir := sessionDir
	if profile == nil || profile.Frames.UsingLegacyFrame {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("read session directory for unexpected frame package assets: %w", err)
		}
		for _, entry := range entries {
			if IsFramePackageSnapshotName(entry.Name()) || IsFramePackageOverlaySnapshotName(entry.Name()) {
				return fmt.Errorf("frame package asset %q is not declared by a managed profile", entry.Name())
			}
		}
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read session directory for frame package snapshots: %w", err)
	}
	expected := make(map[string]struct{}, len(profile.Frames.AllowedPackages))
	for _, frame := range profile.Frames.AllowedPackages {
		expected[frame.AssetFile] = struct{}{}
	}
	var total int64
	for _, frame := range profile.Frames.AllowedPackages {
		path := filepath.Join(dir, frame.AssetFile)
		if err := stationconfig.ValidateStorageChild(dir, path); err != nil {
			return fmt.Errorf("validate frame package %q asset path: %w", frame.PackageID, err)
		}
		data, err := readBoundedFrameDefinition(path)
		if err != nil {
			return fmt.Errorf("read immutable frame package %q: %w", frame.PackageID, err)
		}
		total += int64(len(data))
		if total > maxFramePackageTotalBytes {
			return fmt.Errorf("frame package snapshots exceed %d bytes", maxFramePackageTotalBytes)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != frame.DefinitionSHA256 {
			return fmt.Errorf("immutable frame package %q SHA-256 does not match the session profile", frame.PackageID)
		}
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), FramePackageSnapshotPrefix) && !IsFramePackageOverlaySnapshotName(entry.Name()) {
			if _, ok := expected[entry.Name()]; !ok {
				return fmt.Errorf("unexpected frame package snapshot artifact %q", entry.Name())
			}
		}
	}
	if err := ValidateFramePackageOverlaySnapshots(sessionDir, profile); err != nil {
		return err
	}
	return nil
}

func readBoundedFrameDefinition(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxFramePackageBytes {
		return nil, errors.New("frame definition is not a bounded regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, errors.New("frame definition identity changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxFramePackageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxFramePackageBytes {
		return nil, errors.New("frame definition size is outside the supported limit")
	}
	return data, nil
}

func writeImmutableFramePackage(path string, data []byte) error {
	if _, err := os.Lstat(path); err == nil {
		return errors.New("frame package snapshot already exists; refusing to replace it")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(path)
	temp, err := os.CreateTemp(dir, ".frame-package-*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return publishFrameSnapshotNoReplace(tempPath, path)
}

func IsFramePackageSnapshotName(name string) bool {
	if !strings.HasPrefix(name, FramePackageSnapshotPrefix) || !strings.HasSuffix(name, ".json") {
		return false
	}
	middle := strings.TrimSuffix(strings.TrimPrefix(name, FramePackageSnapshotPrefix), ".json")
	if len(middle) != 3 {
		return false
	}
	for _, r := range middle {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ReadFramePackageSnapshot resolves one package from the immutable session
// allowlist and re-verifies the full declared asset set before returning it.
func ReadFramePackageSnapshot(sessionDir string, profile *ModularProfileSnapshot, packageID string) (string, error) {
	if profile == nil || profile.Frames.UsingLegacyFrame {
		return "", errors.New("managed frame package profile is required")
	}
	if strings.TrimSpace(packageID) == "" {
		return "", errors.New("frame package ID is required")
	}
	if err := ValidateFramePackageSnapshots(sessionDir, profile); err != nil {
		return "", fmt.Errorf("validate immutable frame package assets: %w", err)
	}
	for _, frame := range profile.Frames.AllowedPackages {
		if frame.PackageID != packageID {
			continue
		}
		path := filepath.Join(sessionDir, frame.AssetFile)
		if err := stationconfig.ValidateStorageChild(sessionDir, path); err != nil {
			return "", fmt.Errorf("validate selected frame asset path: %w", err)
		}
		data, err := readBoundedFrameDefinition(path)
		if err != nil {
			return "", fmt.Errorf("read selected immutable frame asset: %w", err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != frame.DefinitionSHA256 {
			return "", errors.New("selected immutable frame asset digest does not match its profile")
		}
		return path, nil
	}
	return "", fmt.Errorf("frame package %q is not in the session allowlist", packageID)
}
