package session

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const recoveryTestID = "0123456789abcdef0123456789abcdef"

func recoveryTestManifest() Manifest {
	frameDigest := sha256.Sum256([]byte("frame"))
	configDigest := sha256.Sum256([]byte("run-config"))
	manifest := NewManifest(
		recoveryTestID,
		3,
		"C:\\frames\\frame.json",
		hex.EncodeToString(frameDigest[:]),
		hex.EncodeToString(configDigest[:]),
	)
	manifest.Version = LegacyManifestVersion
	return manifest
}

func writeRecoveryJPEG(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: uint8(40 + x*20), G: uint8(60 + y*20), B: 120, A: 255})
		}
	}
	if err := jpeg.Encode(file, img, &jpeg.Options{Quality: 80}); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func truncateJPEGScanPayload(t *testing.T, data []byte) []byte {
	t.Helper()
	marker := bytes.Index(data, []byte{0xff, 0xda})
	if marker < 0 || marker+4 > len(data) {
		t.Fatal("JPEG fixture has no complete start-of-scan marker")
	}
	segmentLength := int(data[marker+2])<<8 | int(data[marker+3])
	scanStart := marker + 2 + segmentLength
	if scanStart >= len(data)-2 {
		t.Fatalf("JPEG fixture has no scan payload to truncate: size=%d scan_start=%d", len(data), scanStart)
	}
	truncated := append([]byte(nil), data[:scanStart]...)
	return append(truncated, 0xff, 0xd9)
}

func writeRecoveryCaptures(t *testing.T, sessionDir string, count int) {
	t.Helper()
	for i := 1; i <= count; i++ {
		writeRecoveryJPEG(t, filepath.Join(sessionDir, "captures", captureFileName(i)))
	}
}

func captureFileName(index int) string {
	return "capture-0" + string(rune('0'+index)) + ".jpg"
}

func TestValidateJPEGFileRejectsTruncatedPayloadAfterValidHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "truncated.jpg")
	writeRecoveryJPEG(t, path)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(original) < 64 {
		t.Fatalf("fixture JPEG is unexpectedly small: %d bytes", len(original))
	}
	truncated := truncateJPEGScanPayload(t, original)
	if err := os.WriteFile(path, truncated, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateJPEGHeader(path); err != nil {
		t.Fatalf("header-only discovery should accept the intact JPEG header: %v", err)
	}
	if err := ValidateJPEGFile(path); err == nil {
		t.Fatal("full JPEG validation accepted a truncated image payload")
	}
}

func TestManifestWriteReadIsAtomicAndStrict(t *testing.T) {
	sessionDir := filepath.Join(t.TempDir(), recoveryTestID)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := recoveryTestManifest()
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}
	got, err := ReadManifest(sessionDir)
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	if got.SessionID != manifest.SessionID || got.Phase != PhasePreflight {
		t.Fatalf("manifest=%+v", got)
	}
	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != ManifestFileName {
		t.Fatalf("unexpected manifest directory entries: %+v", entries)
	}

	// A second update replaces the prior manifest rather than leaving temp files.
	manifest.Phase = PhaseCapturing
	manifest.UpdatedAt = time.Now().UTC()
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("update manifest: %v", err)
	}
	got, err = ReadManifest(sessionDir)
	if err != nil || got.Phase != PhaseCapturing {
		t.Fatalf("updated manifest=%+v err=%v", got, err)
	}
}

func TestManifestRejectsUnknownFieldsAndIdentityMismatch(t *testing.T) {
	sessionDir := filepath.Join(t.TempDir(), recoveryTestID)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := recoveryTestManifest()
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sessionDir, ManifestFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data[:len(data)-1], []byte(",\"unexpected\":true}")...)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadManifest(sessionDir); err == nil {
		t.Fatal("expected unknown manifest field to be rejected")
	}

	otherDir := filepath.Join(filepath.Dir(sessionDir), "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err := os.MkdirAll(otherDir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest = recoveryTestManifest()
	if err := WriteManifest(otherDir, manifest); err == nil {
		t.Fatal("expected manifest/session directory identity mismatch")
	}
}

func TestInspectRecoveryRootAcceptsEquivalentShortAndLongWindowsPaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows 8.3 path behavior")
	}
	root := filepath.Join(t.TempDir(), "sessions root")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	commandFile := filepath.Join(t.TempDir(), "resolve-short-path.cmd")
	command := "@echo off\r\nfor %%I in (\"" + root + "\") do @echo %%~sI\r\n"
	if err := os.WriteFile(commandFile, []byte(command), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("cmd", "/d", "/c", commandFile).Output()
	if err != nil {
		t.Fatalf("resolve 8.3 alias for %q: %v", root, err)
	}
	shortRoot := strings.TrimSpace(string(output))
	if shortRoot == "" {
		t.Fatal("cmd returned an empty short path")
	}
	if strings.EqualFold(filepath.Clean(shortRoot), filepath.Clean(root)) {
		t.Skipf("8.3 aliases are unavailable for temporary path %q", root)
	}
	if _, err := os.Stat(shortRoot); err != nil {
		t.Fatalf("short path %q does not address the same directory: %v", shortRoot, err)
	}
	if _, err := InspectRecoveryRoot(shortRoot); err != nil {
		t.Fatalf("InspectRecoveryRoot rejected equivalent 8.3 path %q (long path %q): %v", shortRoot, root, err)
	}
}

func TestInspectRecoveryRootRejectsWindowsJunctionRoot(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows junction behavior")
	}
	parent := t.TempDir()
	target := filepath.Join(parent, "real-sessions")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	junction := filepath.Join(parent, "sessions-junction")
	command := exec.Command("cmd", "/d", "/c", "mklink", "/J", junction, target)
	if output, err := command.CombinedOutput(); err != nil {
		t.Skipf("directory junction creation is unavailable: %v (%s)", err, output)
	}
	t.Cleanup(func() { _ = os.Remove(junction) })

	if _, err := InspectRecoveryRoot(junction); err == nil {
		t.Fatalf("InspectRecoveryRoot(%q) accepted a directory junction as a sessions root", junction)
	}
}

func TestInspectRecoveryRootClassifiesSafePhasesReadOnly(t *testing.T) {
	root := t.TempDir()

	preflightDir := filepath.Join(root, recoveryTestID)
	if err := os.MkdirAll(filepath.Join(preflightDir, "captures"), 0o700); err != nil {
		t.Fatal(err)
	}
	preflight := recoveryTestManifest()
	if err := WriteManifest(preflightDir, preflight); err != nil {
		t.Fatal(err)
	}

	capturingID := "1123456789abcdef0123456789abcdef"
	capturingDir := filepath.Join(root, capturingID)
	if err := os.MkdirAll(capturingDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeRecoveryCaptures(t, capturingDir, 1)
	capturing := recoveryTestManifest()
	capturing.SessionID = capturingID
	capturing.Phase = PhaseCapturing
	capturing.CompletedShots = 1
	capturing.UpdatedAt = time.Now().UTC()
	if err := WriteManifest(capturingDir, capturing); err != nil {
		t.Fatal(err)
	}

	renderedID := "2123456789abcdef0123456789abcdef"
	renderedDir := filepath.Join(root, renderedID)
	if err := os.MkdirAll(renderedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeRecoveryCaptures(t, renderedDir, 3)
	writeRecoveryJPEG(t, filepath.Join(renderedDir, "rendered.jpg"))
	rendered := recoveryTestManifest()
	rendered.SessionID = renderedID
	rendered.Phase = PhaseRendered
	rendered.CompletedShots = 3
	rendered.RenderedAt = time.Now().UTC()
	rendered.UpdatedAt = rendered.RenderedAt
	if err := WriteManifest(renderedDir, rendered); err != nil {
		t.Fatal(err)
	}

	finalID := "3123456789abcdef0123456789abcdef"
	finalDir := filepath.Join(root, finalID)
	if err := os.MkdirAll(finalDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeRecoveryCaptures(t, finalDir, 3)
	writeRecoveryJPEG(t, filepath.Join(finalDir, "rendered.jpg"))
	final := recoveryTestManifest()
	final.SessionID = finalID
	final.Phase = PhaseOutputFinalized
	final.CompletedShots = 3
	final.RenderedAt = time.Now().UTC()
	final.OutputPath = filepath.Join(root, "output", finalID, "photo.jpg")
	final.OutputFinalizedAt = final.RenderedAt.Add(time.Second)
	final.UpdatedAt = final.OutputFinalizedAt
	if err := WriteManifest(finalDir, final); err != nil {
		t.Fatal(err)
	}

	missingID := "4123456789abcdef0123456789abcdef"
	missingDir := filepath.Join(root, missingID)
	if err := os.MkdirAll(filepath.Join(missingDir, "captures"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeRecoveryCaptures(t, missingDir, 1)

	unknownID := "5123456789abcdef0123456789abcdef"
	unknownDir := filepath.Join(root, unknownID)
	if err := os.MkdirAll(filepath.Join(unknownDir, "captures"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unknownDir, "operator-notes.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	unknown := recoveryTestManifest()
	unknown.SessionID = unknownID
	if err := WriteManifest(unknownDir, unknown); err != nil {
		t.Fatal(err)
	}

	before := make(map[string][]byte)
	for _, dir := range []string{preflightDir, capturingDir, renderedDir, finalDir, missingDir, unknownDir} {
		filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				data, readErr := os.ReadFile(path)
				if readErr == nil {
					before[path] = data
				}
			}
			return nil
		})
	}

	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatalf("InspectRecoveryRoot: %v", err)
	}
	got := make(map[string]RecoveryItem)
	for _, item := range scan.Items {
		got[item.SessionID] = item
	}
	for id, want := range map[string]RecoveryStatus{
		recoveryTestID: RecoveryResumeAvailable,
		capturingID:    RecoveryResumeAvailable,
		renderedID:     RecoveryOutputPending,
		finalID:        RecoveryFinalized,
		missingID:      RecoveryInspectOnly,
		unknownID:      RecoveryInspectOnly,
	} {
		if item, ok := got[id]; !ok || item.Status != want {
			t.Fatalf("session %s item=%+v exists=%v, want status %s", id, item, ok, want)
		}
	}

	for path, prior := range before {
		after, readErr := os.ReadFile(path)
		if readErr != nil || string(after) != string(prior) {
			t.Fatalf("discovery modified or removed %s: err=%v", path, readErr)
		}
	}
	for _, dir := range []string{preflightDir, capturingDir, renderedDir, finalDir, missingDir, unknownDir} {
		entries, readErr := os.ReadDir(dir)
		if readErr != nil {
			t.Fatal(readErr)
		}
		for _, entry := range entries {
			if len(entry.Name()) >= len(".manifest-") && entry.Name()[:len(".manifest-")] == ".manifest-" {
				t.Fatalf("discovery left/created a temporary manifest: %s", entry.Name())
			}
		}
	}
}

func TestReadDirectoryLimitedStopsAfterLimitPlusOne(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c", "d"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	entries, tooMany, err := readDirectoryLimited(dir, 2)
	if err != nil {
		t.Fatalf("readDirectoryLimited: %v", err)
	}
	if !tooMany || len(entries) != 2 {
		t.Fatalf("entries=%d tooMany=%v, want 2 entries and tooMany=true", len(entries), tooMany)
	}
	if entries[0].Name() >= entries[1].Name() {
		t.Fatalf("limited entries are not sorted: %+v", entries)
	}
}

func TestValidateManifestRejectsInconsistentPhaseTimestamps(t *testing.T) {
	base := recoveryTestManifest()
	base.Phase = PhaseRendered
	base.CompletedShots = base.ExpectedShots
	base.RenderedAt = base.UpdatedAt
	if err := ValidateManifest(base); err != nil {
		t.Fatalf("valid rendered manifest rejected: %v", err)
	}

	preflightWithRender := recoveryTestManifest()
	preflightWithRender.RenderedAt = preflightWithRender.UpdatedAt
	if err := ValidateManifest(preflightWithRender); err == nil {
		t.Fatal("preflight manifest with render timestamp was accepted")
	}

	futureRender := base
	futureRender.RenderedAt = futureRender.UpdatedAt.Add(time.Second)
	if err := ValidateManifest(futureRender); err == nil {
		t.Fatal("render timestamp after updated_at was accepted")
	}

	finalized := base
	finalized.Phase = PhaseOutputFinalized
	finalized.OutputPath = filepath.Join(t.TempDir(), "photo.jpg")
	finalized.OutputFinalizedAt = finalized.RenderedAt.Add(-time.Second)
	if err := ValidateManifest(finalized); err == nil {
		t.Fatal("output finalization before render was accepted")
	}
}

func TestInspectRecoveryRootRejectsManifestCaptureCountMismatch(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, recoveryTestID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeRecoveryCaptures(t, dir, 2)
	m := recoveryTestManifest()
	m.Phase = PhaseCapturing
	m.CompletedShots = 0
	m.UpdatedAt = time.Now().UTC()
	if err := WriteManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryInspectOnly {
		t.Fatalf("scan=%+v, want inspect-only", scan)
	}
}

func TestInspectRecoveryRootRejectsRedirectedSessionDirectory(t *testing.T) {
	if os.PathSeparator != '\\' {
		t.Skip("Windows junction behavior is covered by Windows-specific storage path tests")
	}
	root := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, recoveryTestID)
	if err := os.MkdirAll(filepath.Join(target, "captures"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, recoveryTestID)
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink/junction creation unavailable: %v", err)
	}
	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryInspectOnly {
		t.Fatalf("scan=%+v, want inspect-only redirected entry", scan)
	}
}
func TestInspectRecoveryRootTreatsPartialStagingArtifactsAsResumableAndReadOnly(t *testing.T) {
	root := t.TempDir()
	const id = "6123456789abcdef0123456789abcdef"
	sessionDir := filepath.Join(root, id)
	capturesDir := filepath.Join(sessionDir, "captures")
	stagingAttempt := filepath.Join(capturesDir, CaptureStagingDirectoryName, "shot-01-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if err := os.MkdirAll(stagingAttempt, 0o700); err != nil {
		t.Fatal(err)
	}
	partial := []byte("interrupted camera write; not a complete JPEG")
	partialPath := filepath.Join(stagingAttempt, "capture.jpg")
	if err := os.WriteFile(partialPath, partial, 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := recoveryTestManifest()
	manifest.SessionID = id
	manifest.Phase = PhaseCapturing
	manifest.UpdatedAt = time.Now().UTC()
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatal(err)
	}

	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryResumeAvailable || scan.Items[0].CompletedShots != 0 {
		t.Fatalf("scan=%+v, want resumable session with zero committed captures", scan)
	}
	after, err := os.ReadFile(partialPath)
	if err != nil || string(after) != string(partial) {
		t.Fatalf("read-only discovery changed staged bytes: got=%q err=%v", after, err)
	}
	if exists, err := ValidateCaptureStagingDirectory(capturesDir); err != nil || !exists {
		t.Fatalf("ValidateCaptureStagingDirectory exists=%v err=%v", exists, err)
	}
}

func TestInspectRecoveryRootRejectsUnknownCaptureStagingArtifacts(t *testing.T) {
	root := t.TempDir()
	const id = "7123456789abcdef0123456789abcdef"
	sessionDir := filepath.Join(root, id)
	attemptDir := filepath.Join(sessionDir, "captures", CaptureStagingDirectoryName, "shot-01-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
	if err := os.MkdirAll(attemptDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(attemptDir, "operator-data.txt"), []byte("do not delete"), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := recoveryTestManifest()
	manifest.SessionID = id
	manifest.Phase = PhaseCapturing
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatal(err)
	}
	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryInspectOnly {
		t.Fatalf("scan=%+v, want inspect-only unknown staging artifact", scan)
	}
}

func TestFrameSnapshotIsImmutableAndManifestBound(t *testing.T) {
	sessionDir := filepath.Join(t.TempDir(), recoveryTestID)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	frameBytes := []byte("{\"schema_version\":1,\"frame\":\"original\"}")
	manifest := recoveryTestManifest()
	manifest.Version = ManifestVersion
	frameDigest := sha256.Sum256(frameBytes)
	manifest.FrameConfigSHA256 = hex.EncodeToString(frameDigest[:])

	path, digest, err := WriteFrameSnapshot(sessionDir, frameBytes)
	if err != nil {
		t.Fatalf("WriteFrameSnapshot: %v", err)
	}
	entries, err := os.ReadDir(sessionDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != FrameSnapshotFileName {
		t.Fatalf("snapshot publication left temporary entries: %+v", entries)
	}
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = digest
	if err := ValidateManifest(manifest); err != nil {
		t.Fatalf("snapshot manifest validation: %v", err)
	}
	gotPath, gotBytes, err := ReadFrameSnapshot(sessionDir, manifest)
	if err != nil {
		t.Fatalf("ReadFrameSnapshot: %v", err)
	}
	if gotPath != path || !bytes.Equal(gotBytes, frameBytes) {
		t.Fatalf("snapshot path/bytes mismatch: path=%q bytes=%q", gotPath, gotBytes)
	}

	replacement := []byte("{\"schema_version\":1,\"frame\":\"changed\"}")
	if _, _, err := WriteFrameSnapshot(sessionDir, replacement); err == nil {
		t.Fatal("WriteFrameSnapshot replaced an existing immutable snapshot")
	}
	gotBytes, err = os.ReadFile(path)
	if err != nil || !bytes.Equal(gotBytes, frameBytes) {
		t.Fatalf("existing snapshot changed: bytes=%q err=%v", gotBytes, err)
	}

	if err := os.WriteFile(path, replacement, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadFrameSnapshot(sessionDir, manifest); err == nil {
		t.Fatal("ReadFrameSnapshot accepted bytes with a mismatched manifest digest")
	}
}

func TestInspectRecoveryRootUsesVerifiedFrameSnapshot(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, recoveryTestID)
	if err := os.MkdirAll(filepath.Join(sessionDir, "captures"), 0o700); err != nil {
		t.Fatal(err)
	}
	frameBytes := []byte("{\"schema_version\":1,\"frame\":\"snapshot\"}")
	manifest := recoveryTestManifest()
	manifest.Version = ManifestVersion
	frameDigest := sha256.Sum256(frameBytes)
	manifest.FrameConfigSHA256 = hex.EncodeToString(frameDigest[:])
	path, digest, err := WriteFrameSnapshot(sessionDir, frameBytes)
	if err != nil {
		t.Fatal(err)
	}
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = digest
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatal(err)
	}

	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 {
		t.Fatalf("recovery items=%d, want 1", len(scan.Items))
	}
	item := scan.Items[0]
	if item.Status != RecoveryResumeAvailable || item.FrameConfigPath != path {
		t.Fatalf("recovery item=%+v, want resume with snapshot path %q", item, path)
	}
}

func TestInspectRecoveryRootRejectsCorruptDeclaredFrameSnapshot(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, recoveryTestID)
	if err := os.MkdirAll(filepath.Join(sessionDir, "captures"), 0o700); err != nil {
		t.Fatal(err)
	}
	frameBytes := []byte("{\"schema_version\":1,\"frame\":\"snapshot\"}")
	manifest := recoveryTestManifest()
	manifest.Version = ManifestVersion
	frameDigest := sha256.Sum256(frameBytes)
	manifest.FrameConfigSHA256 = hex.EncodeToString(frameDigest[:])
	path, digest, err := WriteFrameSnapshot(sessionDir, frameBytes)
	if err != nil {
		t.Fatal(err)
	}
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = digest
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}

	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryInspectOnly {
		t.Fatalf("corrupt snapshot should be inspect-only: %+v", scan.Items)
	}
}

func TestManifestV2RequiresExplicitDeliveryAndPaymentPolicies(t *testing.T) {
	manifest := recoveryTestManifest()
	manifest.Version = ManifestVersion
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = manifest.FrameConfigSHA256
	if err := ValidateManifest(manifest); err != nil {
		t.Fatalf("valid v2 policy metadata rejected: %v", err)
	}

	missingDelivery := manifest
	missingDelivery.MediaDeliveryMode = ""
	if err := ValidateManifest(missingDelivery); err == nil || !strings.Contains(err.Error(), "media_delivery_mode") {
		t.Fatalf("missing delivery policy error=%v, want media_delivery_mode rejection", err)
	}

	missingPayment := manifest
	missingPayment.PaymentMode = ""
	if err := ValidateManifest(missingPayment); err == nil || !strings.Contains(err.Error(), "payment_mode") {
		t.Fatalf("missing payment policy error=%v, want payment_mode rejection", err)
	}
}

func validModularProfileSnapshotForTest() *ModularProfileSnapshot {
	return &ModularProfileSnapshot{
		SchemaVersion: ModularProfileSchemaVersion,
		Modules: ModuleSettingsSnapshot{
			PhotoSession:  ModulePolicySnapshot{Enabled: true, Locked: true},
			OutputEditing: ModulePolicySnapshot{Enabled: true, Locked: false},
			SaveExport:    ModulePolicySnapshot{Enabled: true, Locked: true},
		},
		PhotoSession: PhotoSessionSnapshot{
			DurationNanoseconds: int64(60 * time.Second), StillPhotoQuota: 3,
			CountdownNanoseconds: int64(3 * time.Second), IntervalNanoseconds: int64(time.Second),
			TriggerSources: []string{"touch", "mouse"},
		},
		Camera: CameraProfileSnapshot{
			Provider: "fake", Width: 1280, Height: 720, FPS: 30,
			StillCaptureAvailable: true,
		},
		Frames: FrameSelectionSnapshot{
			UsingLegacyFrame:       true,
			LegacyDefinitionSHA256: strings.Repeat("a", 64),
		},
		Payment: PaymentProfileSnapshot{Mode: "not_required"},
		SaveExport: SaveExportProfileSnapshot{
			SessionsRoot:    "C:\\PhotoBooth\\sessions",
			LocalOutputRoot: "C:\\PhotoBooth\\output",
			LocalEnabled:    true, MediaDeliveryMode: "local",
		},
	}
}

func TestVersion4ManifestPersistsImmutableModularProfileSnapshot(t *testing.T) {
	sessionDir := filepath.Join(t.TempDir(), recoveryTestID)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := recoveryTestManifest()
	manifest.Version = ModularManifestVersion
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = manifest.FrameConfigSHA256
	manifest.ProfileSnapshot = validModularProfileSnapshotForTest()
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = manifest.FrameConfigSHA256
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("write modular manifest: %v", err)
	}
	got, err := ReadManifest(sessionDir)
	if err != nil {
		t.Fatalf("read modular manifest: %v", err)
	}
	if got.Version != ModularManifestVersion || got.ProfileSnapshot == nil {
		t.Fatalf("modular profile snapshot was not persisted: %+v", got)
	}
	if got.ProfileSnapshot.PhotoSession.StillPhotoQuota != got.ExpectedShots {
		t.Fatalf("snapshot quota does not match expected shots: %+v", got.ProfileSnapshot.PhotoSession)
	}
}

func TestVersion4ManifestRejectsMissingOrInvalidProfileSnapshot(t *testing.T) {
	manifest := recoveryTestManifest()
	manifest.Version = ModularManifestVersion
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = manifest.FrameConfigSHA256
	if err := ValidateManifest(manifest); err == nil {
		t.Fatal("version-4 manifest without a modular profile snapshot must be rejected")
	}
	manifest.ProfileSnapshot = validModularProfileSnapshotForTest()
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = manifest.FrameConfigSHA256
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = "invalid"
	if err := ValidateManifest(manifest); err == nil {
		t.Fatal("version-4 manifest with an invalid frame digest must be rejected")
	}
}

func TestModularProfileAllowsSecondaryFrameSlotCountDifferentFromQuota(t *testing.T) {
	snapshot := validModularProfileSnapshotForTest()
	snapshot.Frames = FrameSelectionSnapshot{
		DefaultPackageID: "strip-classic",
		AllowedPackages: []FramePackageSnapshot{
			{PackageID: "strip-classic", Version: "1.0.0", DefinitionPath: "frames/strip/1/definition.json", AssetFile: "frame-package-000.json", DefinitionSHA256: strings.Repeat("a", 64), SlotCount: 3},
			{PackageID: "grid-five", Version: "2.0.0", DefinitionPath: "frames/grid/2/definition.json", AssetFile: "frame-package-001.json", DefinitionSHA256: strings.Repeat("b", 64), SlotCount: 5},
		},
	}
	if err := ValidateModularProfileSnapshot(snapshot, 3); err != nil {
		t.Fatalf("secondary frame with a different slot count should be accepted: %v", err)
	}
	snapshot.Frames.AllowedPackages[0].SlotCount = 4
	if err := ValidateModularProfileSnapshot(snapshot, 3); err == nil {
		t.Fatal("default frame slot count must match the still-photo quota")
	}
}

func TestModularProfileDoesNotInventSessionDurationMaximum(t *testing.T) {
	snapshot := validModularProfileSnapshotForTest()
	snapshot.PhotoSession.DurationNanoseconds = int64(30 * time.Minute)
	if err := ValidateModularProfileSnapshot(snapshot, 3); err != nil {
		t.Fatalf("positive duration beyond countdown/interval limit should remain valid until product maximum is decided: %v", err)
	}
}

func TestVersion4ManifestPersistsTimedPhotoSessionRuntime(t *testing.T) {
	manifest := recoveryTestManifest()
	manifest.Version = ModularManifestVersion
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = manifest.FrameConfigSHA256
	manifest.ProfileSnapshot = validModularProfileSnapshotForTest()
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = manifest.FrameConfigSHA256
	started := manifest.CreatedAt.Add(time.Minute)
	manifest.UpdatedAt = started
	manifest.PhotoSession = &PhotoSessionRuntimeSnapshot{
		Status:              PhotoSessionActive,
		DurationNanoseconds: manifest.ProfileSnapshot.PhotoSession.DurationNanoseconds,
		StillPhotoQuota:     manifest.ExpectedShots,
		CameraReadyAt:       started,
		StartedAt:           started,
	}
	if err := ValidateManifest(manifest); err != nil {
		t.Fatalf("validate active timed session: %v", err)
	}
	dir := filepath.Join(t.TempDir(), manifest.SessionID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(dir, manifest); err != nil {
		t.Fatalf("write timed manifest: %v", err)
	}
	got, err := ReadManifest(dir)
	if err != nil {
		t.Fatalf("read timed manifest: %v", err)
	}
	if got.PhotoSession == nil || got.PhotoSession.Status != PhotoSessionActive ||
		!got.PhotoSession.StartedAt.Equal(started) || got.PhotoSession.StillPhotoQuota != manifest.ExpectedShots {
		t.Fatalf("timed photo-session runtime was not persisted: %+v", got.PhotoSession)
	}
}

func TestVersion4ManifestValidatesTimedPhotoSessionRuntime(t *testing.T) {
	base := recoveryTestManifest()
	base.Version = ModularManifestVersion
	base.FrameSnapshotFile = FrameSnapshotFileName
	base.FrameSnapshotSHA256 = base.FrameConfigSHA256
	base.ProfileSnapshot = validModularProfileSnapshotForTest()
	base.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = base.FrameConfigSHA256
	started := base.CreatedAt.Add(time.Minute)
	base.PhotoSession = &PhotoSessionRuntimeSnapshot{
		Status:                PhotoSessionFinalized,
		DurationNanoseconds:   base.ProfileSnapshot.PhotoSession.DurationNanoseconds,
		StillPhotoQuota:       base.ExpectedShots,
		CameraReadyAt:         started,
		StartedAt:             started,
		EndedAt:               started.Add(time.Duration(base.ProfileSnapshot.PhotoSession.DurationNanoseconds)),
		TerminationReason:     PhotoSessionDurationExpired,
		SuccessfulStillPhotos: 1,
		TriggerEvents: []PhotoTriggerRecord{{
			EventID: "touch-001", Source: "touch", OccurredAt: started.Add(time.Second),
			Shot: 1, Status: PhotoTriggerSucceeded, CompletedAt: started.Add(2 * time.Second),
		}},
	}
	base.Phase = PhaseCapturing
	base.CompletedShots = 1
	base.UpdatedAt = base.PhotoSession.EndedAt
	if err := ValidateManifest(base); err != nil {
		t.Fatalf("valid finalized timed session rejected: %v", err)
	}

	bad := base
	copyRuntime := *base.PhotoSession
	bad.PhotoSession = &copyRuntime
	bad.PhotoSession.DurationNanoseconds++
	if err := ValidateManifest(bad); err == nil {
		t.Fatal("runtime duration differing from immutable profile was accepted")
	}

	bad = base
	copyRuntime = *base.PhotoSession
	bad.PhotoSession = &copyRuntime
	bad.PhotoSession.TriggerEvents = append([]PhotoTriggerRecord(nil), copyRuntime.TriggerEvents...)
	bad.PhotoSession.TriggerEvents[0].Source = "keyboard"
	if err := ValidateManifest(bad); err == nil {
		t.Fatal("unsupported trigger source was accepted")
	}
}

func TestTimedPhotoSessionManifestAllowsInFlightCaptureAcrossExpiry(t *testing.T) {
	manifest := recoveryTestManifest()
	manifest.Version = ModularManifestVersion
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.FrameSnapshotSHA256 = manifest.FrameConfigSHA256
	manifest.ProfileSnapshot = validModularProfileSnapshotForTest()
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = manifest.FrameConfigSHA256
	started := manifest.CreatedAt.Add(time.Minute)
	deadline := started.Add(time.Duration(manifest.ProfileSnapshot.PhotoSession.DurationNanoseconds))
	manifest.UpdatedAt = deadline
	manifest.Phase = PhaseCapturing
	manifest.PhotoSession = &PhotoSessionRuntimeSnapshot{
		Status:              PhotoSessionFinalizing,
		DurationNanoseconds: manifest.ProfileSnapshot.PhotoSession.DurationNanoseconds,
		StillPhotoQuota:     manifest.ExpectedShots,
		CameraReadyAt:       started,
		StartedAt:           started,
		EndedAt:             deadline,
		TerminationReason:   PhotoSessionDurationExpired,
		TriggerEvents: []PhotoTriggerRecord{{
			EventID: "touch-in-flight", Source: "touch", OccurredAt: deadline.Add(-time.Second),
			Shot: 1, Status: PhotoTriggerReserved,
		}},
	}
	if err := ValidateManifest(manifest); err != nil {
		t.Fatalf("in-flight capture at timer expiry must remain recoverable: %v", err)
	}

	manifest.CompletedShots = 1
	manifest.PhotoSession.Status = PhotoSessionFinalized
	manifest.PhotoSession.SuccessfulStillPhotos = 1
	manifest.PhotoSession.TriggerEvents[0].Status = PhotoTriggerSucceeded
	manifest.PhotoSession.TriggerEvents[0].CompletedAt = deadline.Add(time.Second)
	manifest.UpdatedAt = deadline.Add(time.Second)
	if err := ValidateManifest(manifest); err != nil {
		t.Fatalf("capture committed after timer cutoff must remain valid: %v", err)
	}
}

func newTimedReservationRecoveryFixture(t *testing.T, actualCaptures int) (string, string, Manifest) {
	t.Helper()
	return newTimedReservationRecoveryFixtureAt(t, t.TempDir(), actualCaptures)
}

func newTimedReservationRecoveryFixtureAt(t *testing.T, root string, actualCaptures int) (string, string, Manifest) {
	t.Helper()
	const id = "8123456789abcdef0123456789abcdef"
	sessionDir := filepath.Join(root, id)
	captureDir := filepath.Join(sessionDir, "captures")
	if err := os.MkdirAll(captureDir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := recoveryTestManifest()
	manifest.SessionID = id
	manifest.Version = ModularManifestVersion
	manifest.Phase = PhaseCapturing
	manifest.ProfileSnapshot = validModularProfileSnapshotForTest()
	frameBytes := []byte(`{"schema_version":1,"frame":"immutable"}`)
	frameDigest := sha256.Sum256(frameBytes)
	frameHash := hex.EncodeToString(frameDigest[:])
	manifest.FrameConfigSHA256 = frameHash
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = frameHash
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	_, snapshotHash, err := WriteFrameSnapshot(sessionDir, frameBytes)
	if err != nil {
		t.Fatal(err)
	}
	manifest.FrameSnapshotSHA256 = snapshotHash
	started := manifest.CreatedAt.Add(time.Minute)
	firstTrigger := started.Add(time.Second)
	firstCompleted := firstTrigger.Add(time.Second)
	reservedAt := firstCompleted.Add(time.Second)
	manifest.CompletedShots = 1
	manifest.UpdatedAt = reservedAt.Add(time.Second)
	manifest.PhotoSession = &PhotoSessionRuntimeSnapshot{
		Status:              PhotoSessionActive,
		DurationNanoseconds: manifest.ProfileSnapshot.PhotoSession.DurationNanoseconds,
		StillPhotoQuota:     manifest.ExpectedShots,
		CameraReadyAt:       started, StartedAt: started, SuccessfulStillPhotos: 1,
		TriggerEvents: []PhotoTriggerRecord{
			{EventID: "committed-trigger-1", Source: "touch", OccurredAt: firstTrigger, Shot: 1, Status: PhotoTriggerSucceeded, CompletedAt: firstCompleted},
			{EventID: "pending-trigger-2", Source: "mouse", OccurredAt: reservedAt, Shot: 2, Status: PhotoTriggerReserved},
		},
	}
	for i := 1; i <= actualCaptures; i++ {
		writeRecoveryJPEG(t, filepath.Join(captureDir, captureFileName(i)))
	}
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("write timed recovery fixture: %v", err)
	}
	return root, sessionDir, manifest
}

func TestInspectRecoveryRootRejectsAmbiguousTimedReservationEvidence(t *testing.T) {
	tests := []struct {
		name           string
		actualCaptures int
		prepare        func(t *testing.T, sessionDir string, manifest Manifest)
	}{
		{
			name: "multiple in-flight reservations",
			prepare: func(t *testing.T, sessionDir string, manifest Manifest) {
				manifest.PhotoSession.TriggerEvents = append(manifest.PhotoSession.TriggerEvents, PhotoTriggerRecord{
					EventID: "pending-trigger-3", Source: "touch", OccurredAt: manifest.UpdatedAt.Add(-time.Second),
					Shot: 3, Status: PhotoTriggerReserved,
				})
				manifest.UpdatedAt = manifest.UpdatedAt.Add(time.Second)
				if err := WriteManifest(sessionDir, manifest); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name:           "two unexpected extra JPEGs",
			actualCaptures: 3,
			prepare: func(t *testing.T, sessionDir string, manifest Manifest) {
				writeRecoveryJPEG(t, filepath.Join(sessionDir, "captures", "capture-03.jpg"))
			},
		},
		{
			name: "published JPEG has a valid header but corrupt scan data",
			prepare: func(t *testing.T, sessionDir string, manifest Manifest) {
				path := filepath.Join(sessionDir, "captures", "capture-02.jpg")
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, truncateJPEGScanPayload(t, data), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "non-empty staging attempt after atomic publish",
			prepare: func(t *testing.T, sessionDir string, manifest Manifest) {
				attempt := filepath.Join(sessionDir, "captures", CaptureStagingDirectoryName, "shot-02-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
				if err := os.MkdirAll(attempt, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(attempt, "capture.jpg"), []byte("unreconciled staging bytes"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "reservation sequence does not match next shot",
			prepare: func(t *testing.T, sessionDir string, manifest Manifest) {
				manifest.PhotoSession.TriggerEvents[1].Shot = 3
				if err := WriteManifest(sessionDir, manifest); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := 2
			if tt.name == "two unexpected extra JPEGs" {
				actual = 2
			}
			root, sessionDir, manifest := newTimedReservationRecoveryFixture(t, actual)
			if tt.prepare != nil {
				tt.prepare(t, sessionDir, manifest)
			}
			before, err := os.ReadFile(filepath.Join(sessionDir, ManifestFileName))
			if err != nil {
				t.Fatal(err)
			}
			scan, err := InspectRecoveryRoot(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryInspectOnly {
				t.Fatalf("ambiguous evidence was not fail-closed: %+v", scan.Items)
			}
			after, err := os.ReadFile(filepath.Join(sessionDir, ManifestFileName))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("read-only recovery discovery mutated the manifest")
			}
		})
	}
}

func TestInspectRecoveryRootClassifiesCommittedTimedInterruption(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, recoveryTestID)
	captureDir := filepath.Join(sessionDir, "captures")
	if err := os.MkdirAll(captureDir, 0o700); err != nil {
		t.Fatal(err)
	}
	frameBytes := []byte(`{"schema_version":1,"frame":"immutable"}`)
	frameDigest := sha256.Sum256(frameBytes)
	frameHash := hex.EncodeToString(frameDigest[:])
	manifest := recoveryTestManifest()
	manifest.Version = ModularManifestVersion
	manifest.Phase = PhaseCapturing
	manifest.FrameConfigSHA256 = frameHash
	manifest.FrameSnapshotFile = FrameSnapshotFileName
	manifest.ProfileSnapshot = validModularProfileSnapshotForTest()
	manifest.ProfileSnapshot.Frames.LegacyDefinitionSHA256 = frameHash
	_, snapshotHash, err := WriteFrameSnapshot(sessionDir, frameBytes)
	if err != nil {
		t.Fatal(err)
	}
	manifest.FrameSnapshotSHA256 = snapshotHash
	started := manifest.CreatedAt.Add(time.Minute)
	committedAt := started.Add(2 * time.Second)
	manifest.CompletedShots = 1
	manifest.UpdatedAt = committedAt
	manifest.PhotoSession = &PhotoSessionRuntimeSnapshot{
		Status: PhotoSessionActive, DurationNanoseconds: manifest.ProfileSnapshot.PhotoSession.DurationNanoseconds,
		StillPhotoQuota: manifest.ExpectedShots, CameraReadyAt: started, StartedAt: started,
		SuccessfulStillPhotos: 1,
		TriggerEvents: []PhotoTriggerRecord{{
			EventID: "trigger-1", Source: "touch", OccurredAt: started.Add(time.Second),
			Shot: 1, Status: PhotoTriggerSucceeded, CompletedAt: committedAt,
		}},
	}
	writeRecoveryJPEG(t, filepath.Join(captureDir, "capture-01.jpg"))
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("write interrupted timed manifest: %v", err)
	}
	before, err := os.ReadFile(filepath.Join(sessionDir, ManifestFileName))
	if err != nil {
		t.Fatal(err)
	}
	scan, err := InspectRecoveryRoot(root)
	if err != nil {
		t.Fatalf("InspectRecoveryRoot: %v", err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryTimedInterrupted ||
		scan.Items[0].CompletedShots != 1 || len(scan.Items[0].CapturePaths) != 1 {
		t.Fatalf("timed interruption recovery item=%+v", scan.Items)
	}
	after, err := os.ReadFile(filepath.Join(sessionDir, ManifestFileName))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("read-only discovery changed the manifest: err=%v", err)
	}

	// Simulate the explicit operator recovery transition. Partial editing must
	// remain discoverable after the old timer has been closed permanently.
	manifest.PhotoSession.Status = PhotoSessionFinalized
	manifest.PhotoSession.EndedAt = committedAt.Add(time.Second)
	manifest.PhotoSession.TerminationReason = PhotoSessionInterrupted
	manifest.Phase = PhaseEditing
	manifest.UpdatedAt = manifest.PhotoSession.EndedAt
	if err := WriteManifest(sessionDir, manifest); err != nil {
		t.Fatalf("write recovered editing manifest: %v", err)
	}
	scan, err = InspectRecoveryRoot(root)
	if err != nil {
		t.Fatalf("InspectRecoveryRoot after timed recovery: %v", err)
	}
	if len(scan.Items) != 1 || scan.Items[0].Status != RecoveryEditingPending ||
		scan.Items[0].CompletedShots != 1 {
		t.Fatalf("partial timed editing item=%+v", scan.Items)
	}
}

// TestTimedRecoveryCrashChild is a subprocess fixture. The parent terminates
// this process after the selected durable filesystem boundary is reached.
func TestTimedRecoveryCrashChild(t *testing.T) {
	if os.Getenv("PHOTOBOOTH_CRASH_CHILD") != "1" {
		return
	}
	root := os.Getenv("PHOTOBOOTH_CRASH_ROOT")
	mode := os.Getenv("PHOTOBOOTH_CRASH_MODE")
	_, sessionDir, _ := newTimedReservationRecoveryFixtureAt(t, root, 1)
	captureDir := filepath.Join(sessionDir, "captures")
	switch mode {
	case "reserved-before-capture":
		// The durable manifest contains one committed shot and one reservation.
	case "during-staging-write":
		attempt := filepath.Join(captureDir, CaptureStagingDirectoryName, "shot-02-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
		if err := os.MkdirAll(attempt, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(attempt, "capture.jpg"), []byte("partial camera output"), 0o600); err != nil {
			t.Fatal(err)
		}
	case "after-jpeg-publish-before-manifest":
		writeRecoveryJPEG(t, filepath.Join(captureDir, "capture-02.jpg"))
	default:
		t.Fatalf("unknown crash mode %q", mode)
	}
	if err := os.WriteFile(filepath.Join(root, "child-ready"), []byte(mode), 0o600); err != nil {
		t.Fatal(err)
	}
	// Hold the child open after the durable boundary. The parent test uses
	// Process.Kill (TerminateProcess on Windows) rather than a cooperative exit.
	for {
		time.Sleep(time.Hour)
	}
}

func TestTimedRecoverySurvivesAbruptChildProcessTermination(t *testing.T) {
	tests := []struct {
		name           string
		wantStatus     RecoveryStatus
		wantShots      int
		wantCaptureNum int
	}{
		{name: "reserved-before-capture", wantStatus: RecoveryTimedInterrupted, wantShots: 1, wantCaptureNum: 1},
		{name: "during-staging-write", wantStatus: RecoveryInspectOnly, wantShots: 1, wantCaptureNum: 1},
		{name: "after-jpeg-publish-before-manifest", wantStatus: RecoveryTimedInterrupted, wantShots: 2, wantCaptureNum: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			cmd := exec.Command(os.Args[0], "-test.run=^TestTimedRecoveryCrashChild$")
			cmd.Env = append(os.Environ(),
				"PHOTOBOOTH_CRASH_CHILD=1",
				"PHOTOBOOTH_CRASH_ROOT="+root,
				"PHOTOBOOTH_CRASH_MODE="+tt.name,
			)
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			if err := cmd.Start(); err != nil {
				t.Fatalf("start crash child: %v", err)
			}
			wait := make(chan error, 1)
			go func() { wait <- cmd.Wait() }()
			readyPath := filepath.Join(root, "child-ready")
			deadline := time.NewTimer(10 * time.Second)
			defer deadline.Stop()
		waitForBoundary:
			for {
				if _, err := os.Stat(readyPath); err == nil {
					break
				} else if !errors.Is(err, os.ErrNotExist) {
					_ = cmd.Process.Kill()
					<-wait
					t.Fatalf("inspect child readiness marker: %v", err)
				}
				select {
				case err := <-wait:
					t.Fatalf("child exited before the kill boundary: err=%v output=%s", err, output.String())
				case <-deadline.C:
					_ = cmd.Process.Kill()
					<-wait
					t.Fatalf("child did not reach durable boundary; output: %s", output.String())
				case <-time.After(10 * time.Millisecond):
				}
				continue waitForBoundary
			}
			if err := cmd.Process.Kill(); err != nil {
				<-wait
				t.Fatalf("terminate child process at durable boundary: %v", err)
			}
			if err := <-wait; err == nil {
				t.Fatal("child process exited successfully; expected an OS-level forced termination")
			}

			scan, err := InspectRecoveryRoot(root)
			if err != nil {
				t.Fatalf("inspect recovery after process termination: %v", err)
			}
			if len(scan.Items) != 1 {
				t.Fatalf("expected one recovery item, got %+v", scan.Items)
			}
			item := scan.Items[0]
			if item.Status != tt.wantStatus || item.CompletedShots != tt.wantShots || len(item.CapturePaths) != tt.wantCaptureNum {
				t.Fatalf("unexpected recovery after %s: status=%s shots=%d captures=%d reason=%q", tt.name, item.Status, item.CompletedShots, len(item.CapturePaths), item.Reason)
			}
			if tt.name == "after-jpeg-publish-before-manifest" && !strings.Contains(item.Reason, "reconcile it once") {
				t.Fatalf("published-but-uncommitted JPEG was not offered for one-time reconciliation: %q", item.Reason)
			}
		})
	}
}
