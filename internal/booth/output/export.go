package output

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ExportJPEG copies an already-finalized JPEG to a user-selected destination.
// It never changes the source and refuses to replace an existing destination.
// A same-directory temporary file is fully written and synced before publish.
func ExportJPEG(ctx context.Context, sourcePath, destinationPath string) (string, error) {
	if ctx == nil {
		return "", errors.New("export context is required")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	sourcePath = strings.TrimSpace(sourcePath)
	destinationPath = strings.TrimSpace(destinationPath)
	if sourcePath == "" || destinationPath == "" {
		return "", errors.New("export source and destination are required")
	}
	if !strings.EqualFold(filepath.Ext(destinationPath), ".jpg") && !strings.EqualFold(filepath.Ext(destinationPath), ".jpeg") {
		return "", errors.New("export destination must use a .jpg or .jpeg extension")
	}
	sourceInfo, err := os.Lstat(sourcePath)
	if err != nil {
		return "", fmt.Errorf("inspect finalized photo: %w", err)
	}
	if !sourceInfo.Mode().IsRegular() || sourceInfo.Size() < 1 {
		return "", errors.New("export source must be a non-empty regular file")
	}
	destinationDir := filepath.Dir(destinationPath)
	dirInfo, err := os.Stat(destinationDir)
	if err != nil {
		return "", fmt.Errorf("inspect export destination folder: %w", err)
	}
	if !dirInfo.IsDir() {
		return "", errors.New("export destination folder is not a directory")
	}
	if same, err := sameFilePath(sourcePath, destinationPath); err != nil {
		return "", err
	} else if same {
		return "", errors.New("export destination must be different from the local saved photo")
	}

	src, err := os.Open(sourcePath)
	if err != nil {
		return "", fmt.Errorf("open finalized photo: %w", err)
	}
	defer src.Close()
	temp, err := os.CreateTemp(destinationDir, ".photobooth-export-*.partial")
	if err != nil {
		return "", fmt.Errorf("create temporary export: %w", err)
	}
	tempPath := temp.Name()
	published := false
	defer func() {
		_ = temp.Close()
		if !published {
			_ = os.Remove(tempPath)
		}
	}()
	if _, err := io.Copy(temp, &contextReader{ctx: ctx, reader: src}); err != nil {
		return "", fmt.Errorf("write temporary export: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := temp.Sync(); err != nil {
		return "", fmt.Errorf("sync temporary export: %w", err)
	}
	if err := temp.Close(); err != nil {
		return "", fmt.Errorf("close temporary export: %w", err)
	}

	// Publish with an OS-native atomic no-replace rename. Unlike hard links,
	// this works on common removable filesystems such as FAT32 and exFAT.
	if err := publishNoReplace(tempPath, destinationPath); err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("export destination already exists; refusing to overwrite: %w", err)
		}
		return "", fmt.Errorf("publish export without overwriting: %w", err)
	}
	published = true
	return destinationPath, nil
}

func sameFilePath(sourcePath, destinationPath string) (bool, error) {
	sourceAbs, err := filepath.Abs(sourcePath)
	if err != nil {
		return false, fmt.Errorf("resolve export source: %w", err)
	}
	destinationAbs, err := filepath.Abs(destinationPath)
	if err != nil {
		return false, fmt.Errorf("resolve export destination: %w", err)
	}
	if filepath.Clean(sourceAbs) == filepath.Clean(destinationAbs) {
		return true, nil
	}
	destinationInfo, err := os.Lstat(destinationPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect existing export destination: %w", err)
	}
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return false, fmt.Errorf("inspect export source identity: %w", err)
	}
	return os.SameFile(sourceInfo, destinationInfo), nil
}
