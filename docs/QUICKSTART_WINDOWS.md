# PhotoBooth Windows Quickstart (Development Alpha)

**Status:** Self-build/development quickstart; not a signed end-user installer\
**Reference setup:** Windows 11 Pro 64-bit build 26200, AMD Ryzen 5 8600G / Radeon 760M, Logitech B525 HD Webcam, Windows Media Foundation, local JPEG output\
**Last reviewed:** 2026-12-20 (status and preview availability)

This guide takes a developer or self-builder from a repository checkout through a synthetic demo and, optionally, a real B525 capture. It covers the implemented local workflow; it does not claim support for every Windows camera, laptop camera, printer or Linux distribution.

## 1. What works today

| Capability | Current status |
|---|---|
| Synthetic camera → 3 captures → frame render → local JPEG | Implemented in root Go core |
| Logitech B525 on the reference Windows machine | Experimental Windows Media Foundation provider; repeated tests passed on the stated host |
| Recovery after camera contention / USB reconnect | Bounded recovery implemented; test evidence is scoped to the recorded B525 runs |
| Local station config schema v2 and schema-v1 frame | Implemented; schema-v1 station profiles migrate in memory |
| Local .pbframe validate/install/activate/rollback/uninstall | Implemented |
| Wails touch-first kiosk shell | Selected production UI framework; target-hardware and installer acceptance pending |
| Physical printer | Optional Windows printer integration has virtual-queue and test-fixture evidence only; no physical printer/media acceptance |
| LAN photo sharing | Optional, operator-started session-scoped delivery; Windows/iPhone testing is documented, broader device and native Ubuntu acceptance remain open |
| Cloud photo upload, QR payment | Not available in the guest workflow |
| Laptop integrated camera and Linux hardware | Not validated |

PhotoBooth-owned code is licensed under MIT; third-party components retain their own licenses. An [unsigned Windows preview installer](https://github.com/dongsinhho/PhotoBooth/releases/tag/v0.1.0-preview.2) is available for testing, not production use. Its first-install provisioning can change system-wide SMB settings after confirmation; review the release warnings before installation. The SignPath Foundation application was declined for insufficient public visibility; production signing is not configured. See [licensing strategy](knowledge-base/LICENSE_STRATEGY.md), [third-party notices](../THIRD_PARTY_NOTICES.md) and [code signing policy](CODE_SIGNING_POLICY.md).

## 2. Reference hardware and software

The tested reference configuration is:

- **OS:** Windows 11 Pro 64-bit, build 26200.
- **PC:** AMD Ryzen 5 8600G with Radeon 760M Graphics.
- **Camera:** Logitech B525 HD Webcam connected by USB.
- **Camera provider:** experimental Go 1.24.8 Windows Media Foundation (windowsmf).
- **Stream request:** 1280×720 at 30 FPS.
- **Frame:** schema v1, 1200×1800 canvas, three photo slots.
- **Output:** session-scoped local JPEG copy.
- **Root Go module:** go 1.24.8 in go.mod.

The selected Wails desktop application is a separate module: Wails v2.17.1, Go 1.26.0 or newer, Node.js 22 and WebView2 Runtime. Keep its toolchain separate from the root module. Linux has a shared Wails build, but native Ubuntu 24.04 hardware acceptance remains a separate gate.

No physical printer is part of the reference configuration. The optional Windows printer target and durable intent wrapper have fixture and virtual-queue evidence but have not passed physical printer/media acceptance. The validated guest output target remains local file storage.

## 3. Prerequisites

For the root Go workflow:

1. Windows 11 64-bit.
2. Go 1.24.8 or a compatible newer Go toolchain.
3. A repository checkout with the bundled sample config and frame.
4. For a real-camera test, connect the B525 and close Camera, Teams, Zoom, browser tabs, OBS and other processes that could use it.

Open PowerShell in the repository root and check:

~~~powershell
go version
go env GOOS GOARCH
Test-Path .\examples\store-config-v2.json
Test-Path .\examples\frames\photo-strip-v1.json
~~~

The root go.mod declares Go 1.24.8. Do not upgrade the root toolchain just to build the separate Wails desktop module.

## 4. First run: synthetic demo (does not access a webcam)

Run from the repository root:

~~~powershell
go run ./apps/booth-player --config ./examples/store-config-v2.json
~~~

The sample selects camera.provider = fake; it is safe for a synthetic demo and should not open a physical camera. It captures synthetic images, renders the sample three-photo strip and writes the output locally.

The schema-v2 sample resolves its paths relative to examples/store-config-v2.json. The original store-config-v1.json remains a supported legacy migration example:

- Working session files: data/sessions/<session-id>/
- Final local copy: data/output/<session-id>/photo.jpg

The command prints the actual paths. Open the rendered or locally saved JPEG to check the result. Do not commit generated images; if you later use a real camera, they may show private surroundings.

## 5. Optional: real Logitech B525 capture

Once the synthetic run works, close any other application that might be using the camera.

~~~powershell
go run ./apps/booth-player --config ./examples/store-config-v2.json --camera=windowsmf --device="B525 HD Webcam"
~~~

This uses the sample's three shots, 3-second countdown and 1-second interval, 1280×720 request and 30 FPS. For a controlled operator test with no countdown/delay, explicitly add --countdown=0s --interval=0s.

The provider warms up the stream for one second before the first guest photo and discards the initial frames. It does not brighten or otherwise post-process the first image.

**Privacy:** this command opens the physical camera and saves real photographs. Check the camera view and surroundings first. Keep the resulting JPEGs local and remove them after inspection if they are not needed. No automatic upload is implemented.

A successful capture alone does not establish production-ready image quality. The recorded morning B525 check passed a coarse darkness/first-shot consistency gate (9/9 frames), but the inspected scene was not representative booth/portrait lighting. Repeat the controlled image-quality test with the intended booth lighting and camera mount.

## 6. Wails Windows desktop application

Wails v2.17.1 is the selected production UI framework. This guide remains a developer/self-build quickstart; unsigned internal installers are not production-signed releases. The desktop module requires Go 1.26.0 or newer and its toolchain details are in apps/desktop-player/README.md.

~~~powershell
Set-Location .\apps\desktop-player
wails dev
~~~

Use **Try without a webcam** first. It exercises the same workflow with synthetic images. **Start with webcam** opens the physical Windows camera. The result screen shows the saved strip; the current app displays the latest captured still during capture, not a continuous live preview.

### First-time Operator Mode setup

Every application start opens Customer Mode. To configure the station PIN, tap the PB brand mark in the top-left corner five times within 2.5 seconds. On a station without a PIN, the Operator screen asks you to create an 8-digit PIN and enter it again to confirm. After the PIN is saved, PhotoBooth opens Operator Settings immediately. On later visits, the same gesture asks for the existing PIN instead.

The PIN is station-local and stored as an Argon2id verifier; it is never saved in plaintext. Keep the PIN private. Operator Mode locks after five minutes without activity. Use Change station PIN from Operator Settings to change it. If the PIN is forgotten, close PhotoBooth and use the OS-account recovery command documented in the Operator Authentication ADR.

The Windows Wails profile remains at %LOCALAPPDATA%\PhotoBooth\store-config-v1.json for path compatibility, but its JSON schema is now v2. Schema-v1 profiles migrate in memory and are only rewritten when settings are explicitly saved. If the existing profile is invalid, the UI reports a repair warning instead of silently replacing it. Back up the profile before manual edits.

When capture and rendering finish but the final local save fails, the result screen offers **Retry local save**. Free space or resolve the storage issue, then use that action; it reuses the preserved render and does not open the camera or repeat capture. The operator CLI below provides the same recovery action.

## 7. Local settings, frames and storage

The canonical sample config is examples/store-config-v2.json. It configures fake camera, three shots, a three-second countdown, one-second interval, local storage, local media delivery, disabled payment and printer.enabled=false. Schema-v1 sample profiles remain loadable through the in-memory migration.

A frame's slots count must exactly match capture.shots. Use Settings & frame in the Wails prototype or edit a local schema-v1 frame/config pair deliberately. The player does not silently resize or invent missing photo slots.

Local frame package operations are documented in knowledge-base/FRAME_PACKAGE_FORMAT.md. Package installation works offline. An installed frame is not activated until the operator chooses Activate.

Both retention settings default to 0 (disabled). Cleanup is a separate opt-in CLI and never runs on player startup. Before any deletion, run its dry-run, inspect every path and use the exact reviewed plan digest with --apply --confirm-plan. See knowledge-base/LOCAL_DATA_RETENTION.md.

When local output fails because the volume is full or a storage quota is exceeded, the player preserves captures and rendered.jpg and reports an insufficient-storage error. In the Wails result screen, use **Retry local save** after freeing space. Alternatively, use this operator CLI to recover without reopening the camera:

~~~powershell
go run ./apps/output-retry --config ./examples/store-config-v2.json --session-id 0123456789abcdef0123456789abcdef
~~~

Replace the example ID with the failed session's ID. The command checks all expected captures and the rendered JPEG, and refuses to overwrite an existing photo.jpg. See knowledge-base/LOCAL_STORAGE_RECOVERY.md.

## 8. Checks before a booth pilot

- [ ] Synthetic three-shot flow succeeds.
- [ ] The selected frame has the intended number of slots and visual layout.
- [ ] The exact camera is listed by Windows and is not in use by another application.
- [ ] Real-camera capture produces the expected number of JPEGs at the requested dimensions.
- [ ] Lighting, camera distance, framing and all shots have been visually reviewed.
- [ ] Final local photo.jpg exists and opens.
- [ ] The operator knows where session captures and final output are stored.
- [ ] Disk free space, profile backup and photo retention policy are understood.
- [ ] Enable optional LAN or printer features only after reviewing their documented limitations and testing the intended hardware/network; cloud delivery and payment remain unavailable in the guest workflow.

For compatibility evidence, use knowledge-base/CAMERA_COMPATIBILITY_MATRIX.md and submit a privacy-safe COMPATIBILITY_REPORT_TEMPLATE.md.

## 9. Automated development checks

From the repository root:

~~~powershell
go test -count=1 ./...
go vet ./...
go build ./...
~~~

These checks validate the root Go core. The Python/OpenCV camera POC is separate from production code; its setup and hardware commands are in tools/camera-poc/README.md. The Wails module has its own tests/build instructions.

---

**Support boundary:** successful local capture/render/save on the B525 reference machine does not certify a physical printer, all UVC cameras, integrated laptop cameras, kiosk auto-start, Linux, LAN sharing, cloud delivery, or payment. Report the exact tested combination rather than a generic “works on Windows” claim.
