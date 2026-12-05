# HANDOFF 2026-12-04 - Linux V4L2 Wails runtime wiring

## Scope completed

- Added `v4l2` to station camera-provider validation.
- Added a Wails camera-provider factory that selects Windows Media Foundation (`windowsmf`) or Linux V4L2 (`v4l2`) from the station profile.
- The selected provider is used by both idle camera preview and the photo-session capture runner through the existing bounded recovery wrapper. Preview/capture still share the provider lifecycle.
- New Linux station profiles default to `/dev/video0`, 640x480 MJPEG at 15 FPS and a one-second warm-up. `PHOTOBOOTH_CAMERA_DEVICE` can override the device node.
- New Windows station profiles default to 1280x720 at 30 FPS. When a profile is loaded on a different OS, the OS-specific camera provider/device/mode defaults are normalized in memory; booth/frame/storage/delivery/payment settings are retained. Saving settings persists the platform-native provider.
- Added platform camera tests and updated camera integration / Wails spike documentation.

## Validation

- Windows root `go test -count=1 ./...`: PASS.
- Windows Wails module `go test -count=1 ./...`: PASS.
- Linux root `go test -count=1 ./...`: PASS.
- Linux Wails module `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Linux Wails build with Go 1.25.0 / Wails v2.17.0 / GTK3 / WebKit2GTK 4.1: PASS; ELF x86-64; `ldd` found no missing shared libraries.
- `git diff --check`: PASS.

## Hardware / acceptance still pending

- Current WSL Ubuntu host exposes no `/dev/videoN` nodes; no Linux camera was opened during this task.
- Native Ubuntu B525 preview/capture and physical USB unplug/replug recovery still require a native Ubuntu host with the webcam attached.
- Physical printer, kiosk/fullscreen startup and production UI/platform acceptance remain pending. Wails remains an engineering spike, not the selected production UI.
- Do not describe Linux camera capture as accepted until native hardware validation passes.

## Git checkpoint

- Branch: `feat/linux-camera-provider` based on `origin/main` at `6292d1f74adb549859f986347c630adafcde623b`.
- This handoff accompanies the Linux camera runtime wiring commit. The branch is not merged into `main`; review the PR and CI before merging.