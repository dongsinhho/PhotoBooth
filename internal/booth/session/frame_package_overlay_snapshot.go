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
	FramePackageOverlaySuffix        = "-overlay.png"
	maxFramePackageOverlayBytes      = 4 << 20
	maxFramePackageOverlayTotalBytes = 16 << 20
)

func IsFramePackageOverlaySnapshotName(name string) bool {
	if !strings.HasPrefix(name, FramePackageSnapshotPrefix) || !strings.HasSuffix(name, FramePackageOverlaySuffix) {
		return false
	}
	middle := strings.TrimSuffix(strings.TrimPrefix(name, FramePackageSnapshotPrefix), FramePackageOverlaySuffix)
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

func readBoundedOverlay(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxFramePackageOverlayBytes {
		return nil, errors.New("frame overlay is not a bounded regular file")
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
		return nil, errors.New("frame overlay identity changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxFramePackageOverlayBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxFramePackageOverlayBytes {
		return nil, errors.New("frame overlay size is outside supported limit")
	}
	return data, nil
}

func WriteFramePackageOverlaySnapshots(sessionDir string, profile *ModularProfileSnapshot) error {
	if profile == nil || profile.Frames.UsingLegacyFrame {
		return nil
	}
	if err := ValidateModularProfileSnapshot(profile, profile.PhotoSession.StillPhotoQuota); err != nil {
		return fmt.Errorf("validate profile before overlay snapshot: %w", err)
	}
	var total int64
	for _, frame := range profile.Frames.AllowedPackages {
		if frame.OverlayAssetFile == "" {
			continue
		}
		data, err := readBoundedOverlay(frame.OverlayPath)
		if err != nil {
			return fmt.Errorf("read frame package %q overlay: %w", frame.PackageID, err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != frame.OverlaySHA256 {
			return fmt.Errorf("frame package %q overlay changed after profile preflight", frame.PackageID)
		}
		total += int64(len(data))
		if total > maxFramePackageOverlayTotalBytes {
			return fmt.Errorf("allowlisted frame overlays exceed %d bytes", maxFramePackageOverlayTotalBytes)
		}
		target := filepath.Join(sessionDir, frame.OverlayAssetFile)
		if err := stationconfig.ValidateStorageChild(sessionDir, target); err != nil {
			return fmt.Errorf("validate frame package %q overlay snapshot path: %w", frame.PackageID, err)
		}
		if err := writeImmutableFramePackage(target, data); err != nil {
			return fmt.Errorf("persist frame package %q overlay snapshot: %w", frame.PackageID, err)
		}
	}
	return nil
}

func ValidateFramePackageOverlaySnapshots(sessionDir string, profile *ModularProfileSnapshot) error {
	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		return fmt.Errorf("read session directory for frame overlays: %w", err)
	}
	expected := make(map[string]FramePackageSnapshot)
	if profile != nil && !profile.Frames.UsingLegacyFrame {
		for _, frame := range profile.Frames.AllowedPackages {
			if frame.OverlayAssetFile == "" {
				continue
			}
			if !IsFramePackageOverlaySnapshotName(frame.OverlayAssetFile) || !validSHA256(frame.OverlaySHA256) {
				return fmt.Errorf("frame package %q overlay metadata is invalid", frame.PackageID)
			}
			expected[frame.OverlayAssetFile] = frame
		}
	}
	var total int64
	for name, frame := range expected {
		path := filepath.Join(sessionDir, name)
		if err := stationconfig.ValidateStorageChild(sessionDir, path); err != nil {
			return fmt.Errorf("validate overlay snapshot path: %w", err)
		}
		data, err := readBoundedOverlay(path)
		if err != nil {
			return fmt.Errorf("read immutable frame overlay %q: %w", frame.PackageID, err)
		}
		total += int64(len(data))
		if total > maxFramePackageOverlayTotalBytes {
			return fmt.Errorf("frame overlay snapshots exceed %d bytes", maxFramePackageOverlayTotalBytes)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != frame.OverlaySHA256 {
			return fmt.Errorf("frame package %q overlay SHA-256 does not match session profile", frame.PackageID)
		}
	}
	for _, entry := range entries {
		if IsFramePackageOverlaySnapshotName(entry.Name()) {
			if _, ok := expected[entry.Name()]; !ok {
				return fmt.Errorf("unexpected frame package overlay artifact %q", entry.Name())
			}
		}
	}
	return nil
}

func ReadFramePackageOverlaySnapshot(sessionDir string, profile *ModularProfileSnapshot, packageID string) (string, error) {
	if profile == nil || profile.Frames.UsingLegacyFrame {
		return "", errors.New("managed frame package profile is required")
	}
	if err := ValidateFramePackageOverlaySnapshots(sessionDir, profile); err != nil {
		return "", err
	}
	for _, frame := range profile.Frames.AllowedPackages {
		if frame.PackageID != packageID {
			continue
		}
		if frame.OverlayAssetFile == "" {
			return "", nil
		}
		path := filepath.Join(sessionDir, frame.OverlayAssetFile)
		if err := stationconfig.ValidateStorageChild(sessionDir, path); err != nil {
			return "", err
		}
		return path, nil
	}
	return "", fmt.Errorf("frame package %q is not in the session allowlist", packageID)
}
