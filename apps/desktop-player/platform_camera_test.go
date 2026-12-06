package main

import (
	"os"
	"runtime"
	"testing"

	stationconfig "github.com/dongsinhho/PhotoBooth/internal/booth/config"
)

func TestPlatformCameraProviderMatchesNativeBackend(t *testing.T) {
	want := "windowsmf"
	if runtime.GOOS == "linux" {
		want = "v4l2"
	}
	if got := platformCameraProvider(); got != want {
		t.Fatalf("platformCameraProvider() = %q, want %q", got, want)
	}
}

func TestApplyPlatformCameraDefaultsSelectsNativeProvider(t *testing.T) {
	t.Setenv("PHOTOBOOTH_CAMERA_DEVICE", "/dev/video7")
	cfg := stationconfig.Defaults()
	if platformCameraProvider() == "v4l2" {
		cfg.Camera.Provider = "windowsmf"
	} else {
		cfg.Camera.Provider = "v4l2"
	}
	cfg.Camera.Device = "old-device"
	applyPlatformCameraDefaults(&cfg)
	if cfg.Camera.Provider != platformCameraProvider() {
		t.Fatalf("provider = %q", cfg.Camera.Provider)
	}
	if cfg.Camera.Device != os.Getenv("PHOTOBOOTH_CAMERA_DEVICE") {
		t.Fatalf("device = %q", cfg.Camera.Device)
	}
	if runtime.GOOS == "linux" && (cfg.Camera.Width != 640 || cfg.Camera.Height != 480 || cfg.Camera.FPS != 15) {
		t.Fatalf("Linux defaults = %dx%d@%.1f, want 640x480@15", cfg.Camera.Width, cfg.Camera.Height, cfg.Camera.FPS)
	}
	if runtime.GOOS == "windows" && (cfg.Camera.Width != 1280 || cfg.Camera.Height != 720 || cfg.Camera.FPS != 30) {
		t.Fatalf("Windows defaults = %dx%d@%.1f, want 1280x720@30", cfg.Camera.Width, cfg.Camera.Height, cfg.Camera.FPS)
	}
}

func TestApplyPlatformCameraDefaultsPreservesNativeProfile(t *testing.T) {
	cfg := stationconfig.Defaults()
	cfg.Camera.Provider, cfg.Camera.Device = platformCameraProvider(), "configured-device"
	cfg.Camera.Width, cfg.Camera.Height, cfg.Camera.FPS = 800, 600, 20
	applyPlatformCameraDefaults(&cfg)
	if cfg.Camera.Device != "configured-device" || cfg.Camera.Width != 800 || cfg.Camera.Height != 600 || cfg.Camera.FPS != 20 {
		t.Fatalf("native camera settings unexpectedly changed: %+v", cfg.Camera)
	}
}

func TestCameraProviderFactorySelectsV4L2OnLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("V4L2 selection is Linux-specific")
	}
	cfg := stationconfig.Defaults()
	cfg.Camera.Provider, cfg.Camera.Device = "v4l2", "/dev/video0"
	info := newCameraProviderForConfig(cfg).Info()
	if info.Backend != "v4l2" || info.OS != "linux" {
		t.Fatalf("provider info = %+v, want Linux V4L2", info)
	}
}
