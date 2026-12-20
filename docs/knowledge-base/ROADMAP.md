# Roadmap and Validation Gates

**Status:** Proposed sequence; dates intentionally unset

## Stage 0 - Self-service readiness and hardware selection
- Select a reference camera/PC/output configuration likely to be available to new booth builders.
- Prepare quickstart, troubleshooting, sample configuration, and voluntary issue/compatibility-report templates.
- Use optional user feedback when it arises; do not require formal interviews or incumbent-store migration.
- Select one camera model, one output path, a Windows baseline, and a specific Linux distribution for the technical spike.
- Verify SDK operations, supported model/OS combinations, license terms, and redistribution rules.
- Validate kiosk behavior, camera trigger/transfer, printing, auto-start, and updates.
- Decide how the pilot will configure local/LAN/cloud delivery and free/paid sessions.
- Choose a verifiable payment-confirmation method before accepting money.

**Exit gate:** self-service setup path is documented, reference hardware/OS test matrix is selected, and a measurable capture-to-output acceptance test is defined. Formal interviews are not required.

**Implementation note (2026-10-30):** added a Windows-first quickstart, symptom-based troubleshooting, a read-only environment inspector, a compatibility report template and GitHub issue forms for compatibility/bug/feature reports. The docs distinguish the exact experimental B525/Windows 11 reference from untested laptop cameras, printers and Linux. This improves the self-service/documentation/reporting portion of Stage 0; it does not complete the stage exit gate. A production installer/update path, a chosen Linux distro and printer hardware/driver target still require explicit selection and validation. See [QUICKSTART_WINDOWS.md](../QUICKSTART_WINDOWS.md), [WINDOWS_TROUBLESHOOTING.md](../troubleshooting/WINDOWS_TROUBLESHOOTING.md), [COMPATIBILITY_REPORT_TEMPLATE.md](../COMPATIBILITY_REPORT_TEMPLATE.md) and [inspect-environment.ps1](../../tools/self-service/inspect-environment.ps1).

## Stage 1 - Reliable local player
- Kiosk startup and session workflow.
- One camera provider and source-image transfer.
- Static frame/render pipeline.
- Preview and one tested output path.
- Local persistence, diagnostics, recovery, and offline operation.
- First deployment package and update/rollback plan.

**Exit gate:** repeated end-to-end sessions pass on target hardware, including failure/recovery tests.

**Implementation note (2026-11-07, crash/restart recovery and atomic capture staging):** the root Go workflow/session packages persist a strict schema-v2 session manifest for new sessions (schema-v1 remains readable) with phase, expected/completed shots, frame digest, immutable `frame.json` snapshot declaration, run-config fingerprint and timestamps. Windows Preview startup performs bounded read-only discovery before idle camera preview and surfaces only verified Continue/output-retry states; legacy, corrupt, redirected, unknown or mismatched workspaces remain inspect-only. Camera providers now write into a unique `captures/.staging/shot-NN-<random>/capture.jpg` directory. The workflow fully decodes and syncs that JPEG, then publishes to `capture-NN.jpg` using an atomic no-replace operation (Unix hard link + staged-name removal; Windows `MoveFileExW` without `REPLACE_EXISTING`, with `WRITE_THROUGH`). An interrupted partial file therefore never enters the committed capture namespace; only explicit Continue removes validated stale staging and retakes the missing shot. If a complete capture was published just before the manifest progress update, exactly one committed JPEG may be ahead of the capturing manifest; Continue fully decodes it, reconciles the count, and captures only remaining shots. Larger gaps remain inspect-only. A full-capture recovery skips camera creation and renders from preserved files. A separate output-only retry republishes rendered.jpg without camera/rendering and is claimed atomically against concurrent session starts. A new-session restart uses a new ID and leaves the interrupted directory untouched. The synthetic-only smoke uses `PHOTOBOOTH_SYNTHETIC_ONLY=1`, which disables idle preview and rejects real-camera Start/Continue/Restart; `PHOTOBOOTH_DISABLE_CAMERA_PREVIEW=1` remains a narrower preview-only control. Startup discovery performs bounded JPEG-header checks and verifies the declared frame snapshot digest, while Continue and output-only retry fully decode their preserved JPEG payloads before camera open/publication. Schema-v2 Continue renders from the session-local frame snapshot even if the active Settings frame was changed or removed; legacy schema-v1 recovery retains the original frame-path/digest requirement. Root/Wails tests and vet, root Windows build, Linux compile-only build, Windows Preview production build and a dedicated UI Automation smoke passed. The synthetic UI smoke covered five generated sessions and all recovery actions; it did not open the physical camera and cleaned its isolated TEMP profile. Stage 1 remains open pending physical/target-hardware and broader acceptance. See [SESSION_CRASH_RECOVERY.md](SESSION_CRASH_RECOVERY.md), [ADR 0028](../adr/0028-local-session-crash-recovery.md) and [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md).

**Implementation note (2026-10-31):** the Wails prototype now has an idle-only B525 live preview using the same Windows Media Foundation worker as capture. The UI smoke saw a real preview image, then a clean stop/close before the same three-shot session opened the camera, completed capture/render/local-save, and restarted preview when returning to idle. Preview is capped at 5 FPS with one acknowledged frame in flight and fails closed if worker cleanup is uncertain. The reference B525 also completed one physical unplug/replug during an active Wails UI session; PnP disappearance/return and the Wails recovery state were observed, and the same three-shot session auto-completed render/local-save without Continue or app restart. Three real Wails image-quality sessions also passed 9/9 captures at 1280x720. Repeat recovery cycles/ports, full-day preview/kiosk soak and production UI selection, printer/export selection and laptop/Linux hardware remain open. The current-scene image-quality gate subsequently passed on 2026-11-07 (3 Wails sessions, 9/9 captures, unchanged thresholds); portrait-specific face/skin-tone/framing review is an optional later refinement, not a blocker for the defined capture-quality gate. A root-level `run-photobooth.ps1` now builds and launches the Wails-based Windows MVP UI candidate as `PhotoBooth.exe`, while keeping its Go 1.26.0 module separate from the Go 1.24.8 core. The app is clearly labeled Windows Preview; this makes the latest GUI path directly runnable but does not approve production adoption. See [ADR 0021](../adr/0021-windows-mvp-ui-candidate.md). An opt-in native Wails fullscreen mode is now available through `run-photobooth.ps1 -Kiosk`; `Esc` exits fullscreen without closing the app and `F11` toggles it. The Windows display smoke passed startup-fullscreen, Escape-to-windowed, F11-to-fullscreen and Escape-after-toggle, with the disposable profile removed. This is application fullscreen only, not Windows shell lockdown, auto-start or a secured kiosk account; see [ADR 0022](../adr/0022-windows-kiosk-mode.md). A follow-up six-pair current-scene warm-up A/B on 2026-11-07 found no meaningful first-shot brightness benefit from one second (median paired effect +0.028 pp against warm-up); retain the one-second default as a bounded stream-settling precaution, but do not increase or tune camera controls. See [ADR 0014](../adr/0014-warm-up-webcam-stream.md) and [CAMERA_RELIABILITY_RESULTS.md](CAMERA_RELIABILITY_RESULTS.md).

**Implementation note (2026-11-01):** the B525/Windows 11 Wails idle-preview kiosk candidate passed a 10.26-minute soak with 195 two-second samples, 2,825 ACKs in the initial progress counter (not the exact backend event total; this counter was later found to undercount across display-mode lifecycle resets), five Settings stop/resume cycles and five F11 fullscreen/windowed cycles. Mean/min preview rate was 4.71/4.07 FPS; there were no ACK timeout or decode-failure events. CPU process-tree mean/peak was 15.28/25% of one logical core. PhotoBooth.exe private bytes stayed around 29 MB; WebView2 private bytes peaked at 1,418 MB and ended at 1,315 MB. The WebView2 footprint rose during initial allocation then varied around 1.3–1.45 GB during the remaining run: no unbounded growth was observed in this 10-minute sample, but the footprint is high for low-RAM booth PCs and should be optimized/validated on target hardware. A post-run exact JSONL audit found 2,882 published / 2,872 ACK events (10 unmatched published sequences), despite zero ACK-timeout/decode-failure events. The old summary progress counter undercounted ACKs across lifecycle resets (reported 2,825), and the old harness inferred success from later publications; that inference was removed. The finding triggered a persistent shared-read diagnostics writer, explicit cancellation events and a stricter final JSONL audit. This initial run is superseded by the rerun documented below. The disposable profile was removed and no photo session was created. Full-day/overnight soak, low-RAM target, repeated USB recovery cycles/ports, representative portrait lighting, printer, Linux and production UI selection remain open. See [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md) and [CAMERA_RELIABILITY_RESULTS.md](CAMERA_RELIABILITY_RESULTS.md).

**Implementation note (2026-11-01, rerun after preview/diagnostics hardening):** the frontend now decodes each preview JPEG to an `ImageBitmap`, draws into one persistent canvas and explicitly closes the bitmap before ACK; the canvas backing store is resized only when dimensions change. The backend keeps one mutex-serialized JSONL append handle with Windows read sharing, records explicit in-flight cancellation and closes the log on shutdown. The soak harness reads concurrent snapshots with `FileShare.ReadWrite` and performs an exact post-shutdown sequence audit; no ACK is inferred from later publications. The 10.24-minute B525 fullscreen-kiosk rerun passed 195 samples, five Settings cycles and five display cycles: 2,828 frame publications = 2,828 ACK events; zero cancellations, timeouts, decode failures, unmatched sequences, orphan ACKs, duplicates or invalid JSON lines. Average/min preview FPS 4.73/4.70; CPU process-tree mean/peak 14.50/22% of one logical core. Process-tree private bytes first/last/peak 344.54/1,130.56/1,285.69 MB; WebView2 private bytes 315.20/1,098.87/1,254.63 MB; PhotoBooth.exe private bytes peak 31.86 MB. Compared with the earlier independent 10.26-minute baseline, WebView2 private-byte peak was 11.5% lower and process-tree peak 11.2% lower; this is indicative, not a controlled A/B, and WebView2 still uses over 1.2 GB at peak. Report: `%TEMP%\photobooth-preview-soak-d9ce78c26007467fac0cee06e3f4ebb1\summary.json`. This is one 10-minute single-host/single-camera run, not full-day/low-RAM target certification. See [ADR 0023](../adr/0023-preview-renderer-and-soak-diagnostics.md).

**Implementation note (2026-11-01, WebView2 subprocess memory profiling):** the preview soak harness now classifies WebView2 subprocesses and records per-role private bytes. A diagnostic-only Wails option can disable GPU acceleration via `PHOTOBOOTH_DISABLE_WEBVIEW_GPU=1` / `-DisableWebViewGPU`; normal launches retain GPU acceleration. On ShinPc / Windows 11 / B525, one 3.15-minute GPU-disabled run recorded a 612.53 MB process-tree private-byte peak and 582.54 MB WebView2 peak, versus 1,003.94 MB and 977.52 MB in a 3.06-minute GPU-enabled run. FPS and mean CPU were similar; GPU-process private bytes fell substantially, but renderer private bytes remained about 493 MB. Both exact event audits passed and disposable profiles were removed. This is a short, single-host diagnostic comparison, not controlled benchmarking, leak diagnosis, low-RAM certification or a production default decision. Keep GPU on by default; Stage 1 remains open pending representative low-RAM hardware and broader acceptance. See [ADR 0024](../adr/0024-webview2-preview-memory-profiling.md) and [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md).

**Implementation note (2026-11-01, low-RAM validation tooling):** the Wails preview soak harness now has a read-only host preflight, an 8 GiB visible-RAM candidate filter (`-RequireLowRamHost`) and host-wide available-memory, commit and page-read telemetry in CSV/JSON/Markdown. ShinPc reports 15,484 MiB visible RAM and is correctly rejected as above the low-RAM target. A 1.02-minute instrumentation smoke verified 23 samples, but the normal soak gate failed because the short run did not complete Settings/display lifecycle cycles; it is not a passing soak. During the sample, host-wide available RAM minimum was 1,361.88 MB, commit peaked at 96.67%, `PagesInputPersec` at 4,585 and `PageReadsPersec` at 47. These counters are system-wide, not PhotoBooth-specific. An actual 8 GiB host is not connected/validated; the 8 GiB profile is a test target, not a declared product minimum. See [ADR 0025](../adr/0025-low-ram-host-readiness-and-memory-pressure.md) and [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md).

**Implementation note (2026-11-01, physical idle-preview USB recovery):** one physical Logitech B525 unplug/replug was tested while the Wails player was actively showing idle preview on ShinPc / Windows 11 build 26200. Windows PnP observed removal and return of the same device instance; the backend emitted seven `reconnecting` statuses followed by `ready`; preview advanced from 11 baseline frames/ACKs to 48/48 after reconnect. The exact post-shutdown JSONL audit found 48 frame publications = 48 ACKs, with zero cancellations, ACK timeouts, decode failures, invalid lines, duplicates, unmatched publishes or orphan terminals. No photo session was started; app shutdown was graceful and the temporary profile was cleaned. The first harness attempt had a UI Automation false negative for the transient reconnect label; the corrected harness now asserts the backend status event log. This is one reference camera/USB port/host cycle, not repeated-reliability or broad compatibility certification. See [ADR 0026](../adr/0026-idle-preview-physical-usb-recovery-validation.md), [ADR 0020](../adr/0020-idle-only-camera-preview.md) and [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md).

**Implementation note (2026-11-01, alternate USB controller coverage):** the idle-preview hotplug harness now captures Windows USB LocationPaths and parent host-controller identity. It supports `-BaselineLocationPath` to assert the current port differs from a previously validated port and `-RequireSamePortOnReconnect` to isolate recovery on that same alternate path. The original passing cycle used XHC0 / AMD USB 3.10 at `PCI(0801)#PCI(0003)#...`; Windows now reports the B525 on XHC1 / AMD USB 2.0 at `PCI(0801)#PCI(0004)#...`. Preflight confirms the paths differ. One XHC0 attempt timed out after 45s without PnP removal; two XHC1 attempts reached idle preview but Windows did not report PnP removal within 90s each, so neither exercised XHC1 recovery. Apps exited and temporary profiles were cleaned. Do not mark XHC1 recovery as pass or fail: the physical unplug precondition was not observed. See [ADR 0027](../adr/0027-usb-topology-aware-port-validation.md) and [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md).

**Implementation note (2026-11-01, post-retry next-gate validation):** the user confirmed Retry local save is operationally stable; no further retry implementation was performed. A fresh real B525 Wails batch passed 3/3 sessions, 9/9 1280x720 captures, 3/3 renders and 3/3 local outputs. First-shot drops were 0.017%, 0.110% and 0.231% (mean approximately 0.119%); the existing gross-darkness/relative-consistency validator passed without threshold changes. This is current-scene evidence only, not representative portrait/framing certification; temporary photos were deleted. Root and Wails Go tests/vet, root Windows build, root Linux/amd64 CGO-disabled compile, Vite production build and Wails Windows/amd64 production build all passed. Linux validation is compile-only. ShinPc exposes only PDF/OneNote virtual printers, so physical printing remains blocked until a target printer is selected. A real disk-full/quota VHD test was not run because the connected PowerShell identity is not Administrator; no system volume/quota settings were altered. The user-requested 8 GiB host test remains skipped and is not the next gate. See [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md), [CAMERA_RELIABILITY_RESULTS.md](CAMERA_RELIABILITY_RESULTS.md) and [ADR 0019](../adr/0019-local-output-disk-full-recovery.md).

**Implementation note (2026-11-01, settings/package/restart acceptance):** the Wails Settings UI smoke now waits for `OPERATOR CONFIGURATION` and `Frame packages` after opening Settings instead of using a fixed delay that raced the idle-preview stop barrier; 8 UI assertions passed and Cancel did not save or alter the operator profile. A temporary local `.pbframe` UI workflow passed validate → install immutable version → activate / update shot count → rollback to the prior 3-shot frame → uninstall inactive package (7 checks). A two-process settings persistence smoke saved 3 shots / 4s countdown / 750ms interval, closed PhotoBooth gracefully, relaunched against the same disposable profile and verified the values reloaded in Settings. Both processes exited gracefully, no photo session was created, and temp profile/fixture were cleaned. This closes the prototype's basic settings and local frame-package UI acceptance path, and demonstrates config persistence across app restart; it does not validate installer upgrades/schema migration or production kiosk deployment. See [STORE_CONFIG.md](STORE_CONFIG.md) and [UI_SPIKE_RESULTS.md](../../apps/desktop-player/UI_SPIKE_RESULTS.md).

## Stage 2 - Configuration and local output
- Explicit store configuration schema and validation.
- Local-only media delivery and opt-in retention/cleanup with dry-run by default.
- Disabled/free payment path.
- Local asset/package installation and rollback.
- Payment/media modules remain replaceable and separate from capture.

**Exit gate:** settings can change modes without modifying capture/provider code; local mode never exposes photos on a network accidentally.

**Implementation note (2026-10-31):** local output now has explicit disk-full/quota classification, temporary-file cleanup and a shared save-only recovery API used by both `apps/output-retry` and the Wails **Retry local save** result-screen action. The retry republishes the preserved render without camera access, uses no-overwrite publication, and is covered by core/Wails API tests and fresh Windows builds. The Wails Retry local save button passed a disposable Windows UI Automation smoke; real ERROR_DISK_FULL/ENOSPC hardware testing remains pending. The B525 also passed one active-session USB unplug/replug cycle through Wails, while representative booth-lighting quality and repeated unplug cycles remain open. See [LOCAL_STORAGE_RECOVERY.md](LOCAL_STORAGE_RECOVERY.md), [CAMERA_RELIABILITY_RESULTS.md](CAMERA_RELIABILITY_RESULTS.md) and [ADR 0019](../adr/0019-local-output-disk-full-recovery.md).

**Implementation note (2026-10-29):** schema-v1 local station configuration and CLI loading are implemented in the root Go core. Local .pbframe validate/install/activate/rollback is available through the package manager and Wails prototype. Opt-in session/output retention is implemented as a separate CLI with dry-run-by-default and a reviewed plan digest required for apply; it does not run during player startup. Full themes/catalog/signatures, LAN delivery, payment and production UI adoption remain separate work. See [STORE_CONFIG.md](STORE_CONFIG.md), [FRAME_PACKAGE_FORMAT.md](FRAME_PACKAGE_FORMAT.md), [LOCAL_DATA_RETENTION.md](LOCAL_DATA_RETENTION.md), [ADR 0015](../adr/0015-versioned-local-station-config.md), [ADR 0017](../adr/0017-local-frame-packages-and-rollback.md) and [ADR 0018](../adr/0018-opt-in-local-data-retention.md).

**Implementation note (2026-11-07, delivery/payment policy boundaries):** added `internal/booth/delivery` to resolve the schema-v1 media-delivery policy into the existing `output.Dispatcher` contract, and `internal/booth/payment` to expose a `Gate` checked after frame/config validation but before session-workspace claim or camera open. The only implementations remain local delivery and disabled/free payment; CLI and Wails now construct them from the loaded station profile. Unsupported LAN/cloud/QR values fail closed, with no silent fallback and no new network listener/provider. New schema-v2 manifests persist both policy modes and include them in the run-config fingerprint, so Continue refuses policy drift; schema-v1 remains backward-readable. Regression tests cover factory resolution, unsupported modes, payment denial before workspace/camera and policy metadata validation. This establishes replaceable boundaries but does not implement LAN access or paid sessions. Stage 2 remains OPEN pending the full mode-change and local-network-exposure exit gate. See [STORE_CONFIG.md](STORE_CONFIG.md), [SYSTEM_ARCHITECTURE.md](SYSTEM_ARCHITECTURE.md) and [ADR 0029](../adr/0029-media-delivery-and-payment-policy-boundaries.md).

## Stage 3 - LAN photo access and optional payment
- Session-scoped LAN download/QR with short-lived authorization.
- Network/interface binding and guest-to-guest access protections.
- One selected payment integration if the pilot requires it.
- Server/provider-verified payment state, idempotency, expiry, duplicate/late callback handling, and reconciliation.

**Exit gate:** tests prove that one session cannot access another session's output and unpaid sessions cannot start when payment is required.

## Stage 4 - Cross-platform validation and cloud delivery
- Linux build and installation on the selected distribution.
- Camera/printer integration checks on Linux; document differences from Windows.
- Optional authenticated cloud upload/download, retention, deletion, quotas, and cost model.
- Content catalog delivery and device sync.

**Exit gate:** Linux compatibility claims cover only tested camera/OS/driver/output combinations; cloud failures never destroy local output.

## Stage 5 - Marketplace and creators
- Creator publishing, validation, previews, versioning, and moderation.
- Free/paid listings, orders, entitlements, refunds, licensing, and creator attribution.
- Payment reconciliation, support, and operational monitoring.

**Exit gate:** purchases, refunds, takedowns, content rollback, and entitlement checks are repeatable and supportable.

## Stage 6 - Growth features
- Multi-booth/store management.
- Advanced theme editor.
- Animated digital exports, promotions, scheduling, and analytics.
- Additional camera/printer providers based on observed demand.

## Cross-stage rules
- Do not start later stages just because they are technically interesting; satisfy current validation gates first.
- Keep options documented, but implement only validated needs.
- Market sizing, pricing, creator economics, cloud cost, and reliability targets should be based on actual evidence.
- Formal interviews are optional. Real hardware tests and observed product behavior are still required.

See [ADR 0005](../adr/0005-greenfield-self-service-adoption.md) for the greenfield/self-service growth strategy.


See [ADR 0006](../adr/0006-webcam-first-technical-spike.md) for the webcam-first technical spike.

**Validation note (2026-11-02, alternate XHC1 idle-preview hotplug):** a physical B525 unplug/replug cycle on XHC1 was observed end-to-end at the Windows PnP layer: the device disappeared, Wails emitted `reconnecting`, and the same camera instance returned to the exact same alternate XHC1 location path. The preview itself **did not recover**: Windows Media Foundation reopen exhausted 30 attempts with `Windows Media Foundation found no camera devices`, and backend state became `unavailable`; harness exit code 1. The event audit still passed accounting (169 published = 169 ACKs; no cancellations, timeouts, decode failures, duplicates, unmatched publishes/orphan terminals or invalid JSON lines). No photo session started; the app was not force-stopped; the disposable profile was cleaned. This is a confirmed recovery failure after PnP re-enumeration, not a failed unplug precondition. Root cause is unknown; investigate the provider reopen lifecycle against the XHC0 passing run. Exact report `%TEMP%\photobooth-idle-preview-hotplug-35f48692d9e549f38eca89b68d54219d.json`; JSONL `%TEMP%\photobooth-idle-preview-hotplug-35f48692d9e549f38eca89b68d54219d.jsonl`. See ADR 0027 and `UI_SPIKE_RESULTS.md`.

**Implementation note (2026-11-02, portrait-quality review preparation):** the Wails camera-quality UI harness now has an explicit `-KeepArtifacts` option. It prefers the current `PhotoBooth.exe` launcher output, preserves the isolated TEMP data root only when explicitly requested, and records capture/render/local-output paths in a JSON artifact manifest (including partial sessions). Default behavior still deletes the test profile and images. Parser, report-serialization, retention/inventory simulations and `git diff --check` passed. This is validation-tooling preparation only; no new physical-camera batch or visual portrait review was performed, so the representative fixed-lighting portrait/framing gate remains open.


**Implementation note (2026-11-02, preview recovery error telemetry):** after the observed XHC1 reopen failure, the Wails opt-in preview JSONL was extended to preserve each recovery event's type, attempt number, retry budget and full error text. Previously the UI preview handler emitted only generic reconnecting status for each failed open and retained the detailed error only in the final unavailable message, making it impossible to compare errors across the 30 attempts from the audit. The new structured records are emitted only when the existing `PHOTOBOOTH_PREVIEW_METRICS_PATH` diagnostics are enabled. UI messaging, retry policy, Media Foundation provider lifecycle, warm-up and frame handling are unchanged. Unit coverage verifies attempt/error serialization; Wails submodule tests/vet and root camera recovery/Windows Media Foundation tests passed. The instrumented executable still needs a fresh Windows build and a repeat physical XHC1 cycle before selecting a functional fix. See `UI_SPIKE_RESULTS.md` and ADR 0027.


**Implementation note (2026-11-02, Media Foundation zero-source classification and third physical XHC1 cycle):** the improved vendored enumeration classification was exercised during a third physical idle-preview unplug/replug on alternate XHC1. Windows PnP observed the same B525 instance disappear and return to the exact same XHC1 path. Automatic reopen then failed all 30 attempts with the explicit result MFEnumDeviceSources returned zero video capture sources; the backend entered unavailable. The operator subsequently clicked Retry Connect and preview reopened in about 2.2 seconds, reaching 16 frames / 16 ACKs at 5.15 FPS. This confirms manual recovery after automatic recovery failure, not an automatic hotplug pass. The 30-attempt failure suggests enumeration was still unavailable during the automatic retry window, but the later manual success does not by itself establish when native enumeration became available or why. The harness initially treated any ready-after-reconnecting status as success; its audit now counts ordered recovery_succeeded/recovery_failed events and reports PARTIAL when preview only becomes ready after a later restart. Actual-log and synthetic-success audit checks passed. A standalone observer has now been added at tools/diagnostics/mf-enumeration-observer. Its Go tests, vet and Windows build pass; a 5-second connected-camera control returned the B525 in 11/11 samples at 500 ms intervals. This only validates the observer while the camera is attached. Next diagnostic: run it concurrently with another XHC1 unplug/replug and correlate when the external process first sees the B525 with each in-process reopen attempt. Keep manual Retry Connect untouched until the observer has recorded the transition. If the external process sees the device only after the 30-attempt window, assess a bounded retry adjustment; if it sees the device while PhotoBooth still sees zero sources, investigate per-process/native worker lifecycle and COM/thread ownership. Do not change retry timing before this evidence is available. Automatic XHC1 recovery, representative portrait quality, physical printer, Linux, and broader kiosk acceptance remain open. See ADR 0027, CAMERA_COMPATIBILITY_MATRIX.md and UI_SPIKE_RESULTS.md.

**Diagnostic note (2026-11-02, long-lived MF observer vs. fresh process):** an observer-only XHC1 cycle did not satisfy the Wails harness unplug precondition within 90 seconds, so it is not a PhotoBooth recovery failure. The external observer nevertheless crossed a physical removal/return: it went from 253 camera_found samples to zero_sources at sample 254 (16:48:11.256Z), then remained zero for 348 samples until its 5-minute run ended. After reconnect, Windows PnP reported the exact B525 MI_02 instance Present=True / Status=OK on the same XHC1 path, while that long-lived observer still saw zero. A newly launched observer process then found the B525 in all 21/21 samples over 10 seconds. This suggests stale state in the long-lived MF process/runtime or its original OS thread, but does not distinguish those scopes. The observer now supports a trigger-file probe on a distinct second locked OS thread; the connected-camera control passed (17 primary-thread samples plus one secondary-thread sample, all camera_found). Next: repeat one controlled XHC1 removal/return with the two-thread observer, then trigger the secondary-thread sample after PnP returns while the primary thread remains at zero_sources. Do not change production retry timing or provider lifecycle before this comparison.


**Implementation update (2026-11-03, MF thread-scope diagnostic and recovery lifecycle):** a trigger-file probe on a distinct locked OS thread in the same long-lived observer process found the B525 while the primary locked thread continued to return zero_sources after PnP had returned the exact MI_02 device. This strongly supports thread-scoped COM/Media Foundation state. A narrow recovery change now reuses the Windows MF provider across retryable failed Open attempts and pins each failed worker to its locked OS thread until the next worker has completed MF startup; retained threads are released on cancellation, exhaustion or final Close. The retain flag is atomic, cancelled-startup cleanup releases an already-retained thread, and failed final cleanup preserves the provider reference for a later Close retry. The existing 30-attempt recovery budget and delay, port validation and XHC0 behavior are unchanged. Root, vendored camera and Wails Go tests plus root/Wails vet pass; the Wails Windows executable has been rebuilt through `run-photobooth.ps1 -NoLaunch`. Physical Wails hotplug validation is still pending because B525 is disconnected at this checkpoint. Preserve the three confirmed automatic XHC1 failures; the most recent invalid Wails launch failed before initial preview/unplug and is not a fourth failure. Next: reconnect B525 to the same alternate XHC1 port, preflight the exact built PhotoBooth.exe, then test one same-port physical unplug/replug without manual Retry Connect.

**Validation update (2026-11-03, XHC1 recovery remains open):** the fifth physical B525 unplug/replug on alternate XHC1 returned to the exact same PnP instance and LocationPaths, but automatic recovery still exhausted 30/30 attempts with Media Foundation zero-source results. Code review found recovery had used ordinary Close for the active preview worker, releasing its original OS thread before the first retry. A new optional RecoveryCloseProvider.CloseForRecovery() now keeps that original worker thread pinned while tearing down the active stream; replacement attempts use fresh workers/threads, and retained threads are released on success, exhaustion, cancellation or final Close. Focused/full tests and vet pass. A new physical same-port cycle using the rebuilt binary is in progress; XHC1 automatic recovery is not closed until the Wails backend emits recovery success and preview frames/ACKs resume. The retry count/delay and XHC0 baseline are unchanged.

### Addendum - 2026-11-03: preserve provider instance across the first recovery Open

- Reviewing the new recovery-close implementation exposed an ownership gap: after CloseForRecovery, the decorator cleared p.active and called openFresh with no candidate, so its first recovery attempt could create a fresh provider instance. That would strand the original provider's retained OS-thread list and prevent that same backend from releasing the original preview thread after a replacement succeeded.
- Added openFreshWithCandidate(ctx, recovering, initialCandidate). Capture and Preview recovery seed it with the provider whose active stream was closed. When that provider implements RetryableOpenProvider, it is reused for the first replacement Open and for subsequent failed-open retries. Context cancellation or exhaustion invokes ordinary Close on that same candidate, releasing retained threads; successful startup releases the retained threads from inside the Windows backend.
- The recovery test now verifies the same provider is reopened (factory called once, provider Open called twice) after CloseForRecovery and returns a fresh preview frame. Windows thread-retention and focused tests pass.
- A pending harness using the previous binary was deliberately stopped before any USB unplug was observed; PhotoBooth was closed with WM_CLOSE and its disposable temp profile was manually cleaned. This is not a physical recovery attempt and does not change the five confirmed failure count.
- Latest full root/vendored/Wails tests, root and Wails vet all pass (CHECKS_FAILED=0). Latest Wails build is 13,029,888 bytes, PE header MZ, SHA-256 BF6B34306D10D70D9C8C414CBB79A994EAA558CF1E8FF6B670110F4E3DB744BB. Preflight passes with B525 MI_02 Status=OK on XHC1, distinct from the XHC0 baseline. No new physical cycle has started yet; camera remains connected.


## Checkpoint - 2026-11-04: close activated Media Foundation source correctly; XHC1 reconnect window inconclusive

### Implementation: explicit IMFMediaSource shutdown

- Investigation after the in-process post-failure probe found that the vendored `Device.CloseDevice()` released `IMFSourceReader`, media type, presentation descriptor and `IMFMediaSource`, but never invoked `IMFMediaSource::Shutdown()` on the activated source.
- Added `Device.CloseDeviceWithError()`: release source reader/media type/presentation descriptor first, call `IMFMediaSource.Shutdown()`, then release the source COM reference and activation reference. Cleanup continues to Release even if Shutdown reports an error; all cleanup errors are preserved with `errors.Join`. Existing `CloseDevice()` remains source-compatible and logs cleanup errors. Partially initialized `OpenDevice()` failures now use the same cleanup path.
- The Windows MF capture worker calls `CloseDeviceWithError()` on its owning locked OS thread before `mf.Shutdown()`; source cleanup errors are logged. Added unit tests proving Shutdown precedes Release and Release still runs when Shutdown fails.
- Important: this is a native lifecycle correction supported by API contract/code inspection, but its physical hotplug benefit is **not yet validated**.

### Production build and test status

- Root `go test -count=1 ./...`: PASS.
- Vendored camera module `go test -count=1 ./camera/v1 ./windows/mf`: PASS.
- Wails submodule `go test -count=1 ./...`: PASS.
- Root and Wails `go vet ./...`: PASS. Direct vendored-module vet still emits five existing `unsafe.Pointer` warnings in `windows/mf/IMFMediaBuffer.go`, `windows/mf/mf.go`, and `camera/v1/IMFSourceReaderCallback.go`; these are outside the lifecycle change.
- `git diff --check`: PASS (Git only warns about its configured LF-to-CRLF conversion).
- Rebuilt using `run-photobooth.ps1 -NoLaunch`, Wails CLI 2.17.0 / Go 1.26.0. Binary: `apps/desktop-player/build/bin/PhotoBooth.exe`, 13,046,784 bytes, PE header `4D-5A-90-00`, SHA-256 `213FD95900E8BF83A974E399BD3EE399C659394953A99574026029DB17E00E02`. Build-only; app not started by build.
- Added an early harness guard that rejects the mutually exclusive flags `-RequireDifferentPort` and `-RequireSamePortOnReconnect`. The guard's explicit negative test passed. A prior mistaken invocation with both flags was stopped before any unplug; PhotoBooth closed gracefully and its temporary profile/log/report were cleaned. It is not a physical test.

### Physical XHC1 cycle after source-shutdown change

- Correct harness invocation used the baseline XHC0 LocationPath plus `-RequireSamePortOnReconnect` only (not `-RequireDifferentPort`). Preflight passed: exact B525 MI_02 was healthy on the alternate XHC1 path, distinct from the XHC0 baseline; preflight did not start the app or open the camera.
- Wails idle preview reached 5 frames / 5 ACKs at 5.95 FPS; before unplug it reached 10 / 10 ACKs at 5.33 FPS. No ACK or decode failures occurred.
- Windows PnP removal was observed, and the backend emitted `reconnecting`. All 30 automatic reopen attempts returned `MFEnumDeviceSources returned zero video capture sources`. The post-failure probe ran on OS thread 5736, different from all 31 retained preview/retry worker threads, and returned `zero_sources devices=0`. Backend entered `unavailable`.
- Harness then waited 60 seconds for PnP to report a healthy B525 but timed out: report fields `physical_replug_observed=false`, `camera_instance_id_after=null`, `camera_topology_after=null`, `same_port_reconnect_verified=false`. Thus the test did **not** establish when the camera reappeared relative to the 30 retries or within that 60-second replug-observation window. Treat this as an inconclusive replug gate, not as a confirmed post-reconnect automatic-recovery failure. No photo session started, app was not force-stopped, and temporary profile was cleaned. The frame audit remained consistent: 114 published = 114 ACKs, zero ACK timeout/decode failures/duplicates/orphans.
- After the harness ended, a fresh PnP query found the exact B525 MI_02 instance `Status=OK`; its current LocationPaths still matched the same XHC1 socket recorded before unplug (`PCI(0004)...USB(4)#USB(3)...` and the ACPI XHC1 path). A fresh standalone Media Foundation observer then found `B525 HD Webcam` in 21/21 samples over 10 seconds (first sample 7.4 ms; subsequent samples roughly 1.6–3.0 ms). This proves the camera was available to PnP and a new MF process after the harness window, but not that it was available during the automatic retry window.
- Report: `%TEMP%\\photobooth-idle-preview-hotplug-224f91e3673c4e7f886c61a19ffd2a0f.json`; JSONL: `%TEMP%\\photobooth-idle-preview-hotplug-224f91e3673c4e7f886c61a19ffd2a0f.jsonl`. Independent observer: `%TEMP%\\photobooth-mf-fresh-after-shutdown-fix-20261104.jsonl`.

### Next diagnostic gate

- Do not claim the source-shutdown fix passed physical hotplug, and do not count this cycle as a confirmed same-port post-reconnect failure: PnP did not return within the harness's 60-second window.
- Camera is currently connected and healthy on the same XHC1 path. Before another unplug, inspect the recorded cleanup warning output if available and verify a fresh Wails process can open the now-present camera. For the next controlled cycle, run an independent MF observer concurrently before unplug and extend the harness reconnect observation to `-ReconnectTimeoutSeconds 120`; correlate the observer's first `camera_found` timestamp with all 30 in-process retries. Keep recovery budget/timing unchanged until this timing is measured.
- All changes remain uncommitted/unpushed. No user changes were reset or discarded.


### Follow-up smoke after the delayed PnP return (2026-11-04)

- After the preceding harness had timed out waiting for reconnect, Windows PnP reported the same exact B525 MI_02 healthy on the XHC1 LocationPaths. A new standalone MF observer found the camera in 21/21 samples.
- A separate fresh PhotoBooth Wails process was then launched against an isolated disposable profile while that same B525 remained on XHC1. It reached `FRESH_PROCESS_PREVIEW_READY=True` with 30 frames / 30 decoded / 30 ACK, 4.99 FPS, zero ACK failures and zero decode failures. No photo session directory was created. The app closed gracefully and the temporary profile was cleaned; smoke process exit code 0.
- This confirms a fresh PhotoBooth process can open a capture stream after the delayed device return. It does not prove the original long-lived process could have recovered automatically, and it does not establish whether the camera returned just after or later than the harness's 60-second replug observation limit.
- The remaining discriminating experiment is one controlled physical cycle with a standalone MF observer started before unplug, recording the first post-return `camera_found` timestamp, and a longer 120-second harness reconnect-observation window. Keep the 30-attempt policy unchanged until the correlated timeline is available.


**Implementation note (2026-11-05, internal Windows Preview packaging/update/rollback prototype):** added offline ZIP packaging and local version-switch tooling under tools/release/windows. A package contains the Windows Preview executable, a versioned JSON manifest and a README; the build script records source revision/dirty state, toolchain metadata, binary size and SHA-256, and emits an adjacent ZIP checksum. Installation accepts only the three expected root-level files, validates the manifest and PE header/hash, stages immutable releases/<version> directories, then atomically replaces active.json. Launch revalidates the selected binary; rollback verifies both current and previous versions before switching the active pointer. The installer refuses to run while a PhotoBooth process from that installation is active and rejects installation roots that overlap %LOCALAPPDATA%\PhotoBooth, preserving settings, frames, sessions and photos. PowerShell AST validation passed; the synthetic lifecycle smoke passed install → update → rollback, active-binary verification, rejection of an executable/manifest hash mismatch, rejection of a bad ZIP checksum, user-data-path protection and preservation of both release folders. The existing 13,046,784-byte Wails binary was also packaged and installed into a disposable TEMP root; its SHA-256 remained 213fd95900e8bf83a974e399bd3ee399c659394953a99574026029db17e00e02. That disposable real-binary package/install was removed after verification; no app launch was performed. This is an internal unsigned deployment prototype, not a public installer or automatic updater. Code signing, publisher-authenticated update metadata, configuration migration, production UI selection and final legal terms remain open. See [tools/release/windows/README.md](../../tools/release/windows/README.md).

**Validation note (2026-11-05, Wails current-scene image quality):** a short real B525 Wails UI batch completed all 3 sessions, 9 captures, 3 renders and 3 local outputs, but all nine captures failed the unchanged gross-darkness threshold (session mean luminance 2.504–2.530/255 versus 20/255 minimum). First-shot drops were only 0.000–0.296%, so the batch did not reproduce a meaningful first-shot inconsistency. The inspected image was nearly black; lighting/framing were not instrument-controlled. The full artifacts were retained for operator review. Do not tune warm-up/exposure from this result; representative fixed-lighting portrait/framing remains OPEN. No USB recovery or long-run validation was run in this continuation.


**Implementation note (2026-11-05, installed Windows Preview package lifecycle):** the kiosk UI smoke now accepts an explicit -ExecutablePath, so it can test the versioned executable under an install root instead of only the build-tree binary. Added tools/release/windows/installed-package-kiosk-smoke.ps1: it builds a current Windows Preview ZIP, installs version 1 under a disposable TEMP root, installs a second version label from the same real executable, verifies active/previous pointers, rolls back to version 1, checks PE/size/SHA-256, and launches the installed/rolled-back executable for fullscreen/Esc/F11/Esc UI Automation. Result: PASS. Both immutable releases remained until test cleanup; the app exited gracefully; no photo session/capture was started; temporary package/install/player data was removed; only the JSON kiosk report remains in TEMP. This verifies the internal unsigned package/update/rollback + application-kiosk path on the reference Windows host. It does not test physical printing, photo quality, camera recovery, full-day behavior, Windows Assigned Access, code signing or production distribution. See [tools/release/windows/README.md](../../tools/release/windows/README.md).

**Implementation note (2026-11-05, Linux evaluation target selected):** select **Ubuntu 26.04.1 LTS x86_64** as the first Linux UI evaluation target for the isolated Wails v2.17.1 candidate. Ubuntu's release table lists 26.04 LTS standard support through May 2031; Ubuntu's Resolute package index lists libwebkit2gtk-4.1-dev for amd64. Wails v2.17.1 documents Linux AMD64 support and the webkit2_41 build tag for Ubuntu 24.04+ systems that use WebKit2GTK 4.1; the pinned local Wails v2.17.1 source selects webkit2gtk-4.1 when this tag is present. This is a **target selection**, not a Linux validation result. ShinPc has no WSL installation; no VirtualBox CLI was found; SSH to the previously used Ubuntu VM endpoint was not reachable on port 22. Linux UI build, launch, camera and printer remain untested. References: [Ubuntu release table](https://wiki.ubuntu.com/Releases), [Wails v2.17.1 installation guide](https://v2.wails.io/docs/gettingstarted/installation/), [Ubuntu 26.04 WebKit2GTK 4.1 dev package](https://packages.ubuntu.com/resolute/libwebkit2gtk-4.1-dev).


**Documentation note (2026-11-05, Ubuntu Linux evaluation runbook):** added [QUICKSTART_LINUX_EVALUATION.md](../QUICKSTART_LINUX_EVALUATION.md) for the selected Ubuntu 26.04.1 LTS x86_64 target. It records the exact GTK3/WebKit2GTK 4.1 dependencies, Go 1.26.0 / Wails v2.17.1 toolchain boundary, webkit2_41 build command, basic UI launch smoke and evidence checklist. It explicitly excludes Linux camera capture, printing, kiosk hardening and production support claims. No Linux build/runtime test is claimed until an accessible target environment is available.


**Implementation note (2026-11-06, installed Windows Preview settings persistence):** extended the installed-package smoke to run the real Settings persistence UI test against the installed/rolled-back executable (not the build-tree binary). It saved 3 shots / 4s countdown / 750ms interval in the disposable station profile, closed the first app process gracefully, relaunched a second process against the same profile and verified all values reloaded in the Settings controls. The schema-v1 JSON matched; no session directory/photo capture was created; the disposable profile, package and install root were removed. The combined installed-package smoke therefore passes package install -> update -> rollback -> active-binary integrity -> kiosk fullscreen/Esc/F11/Esc -> settings save/restart persistence. This is still one Windows 11 reference host and an internal unsigned Preview, not a production installer, all-hardware compatibility or camera-quality/recovery/long-run certification. Reports retained in TEMP: photobooth-kiosk-smoke-352c679e2ef0435996eac961f659e303.json and photobooth-settings-restart-083b7ea1925a4293aa18af1502e00086.json.


**Host preflight note (2026-11-06):** Added read-only tools/release/windows/linux-evaluation-host-preflight.ps1. On ShinPc it confirmed Windows 11 Pro, Ryzen 5 8600G, 16 GB RAM and 43.2 GB free C:; WSL is not installed, and Docker Desktop 4.35.1's Linux engine is not running. The process is not elevated, so Windows optional-feature state is unknown. No system settings were changed. The Linux evaluation gate is blocked on an elevated WSL installation plus reboot, or access to an existing Ubuntu 26.04.1 LTS desktop/VM. The preflight JSON is retained in TEMP; see HANDOFF_LATEST.md.

**Implementation note (2026-11-06, operator retention UI):** the Wails Windows Preview Settings screen now exposes independent session/output retention days (both default to 0/disabled) and a manual Review old local data flow. The preview is read-only and displays exact paths/metadata; Apply requires a non-empty untruncated list, explicit confirmation, the latest one-use digest and unchanged policy/roots. The core re-scans and verifies every candidate before deletion; policy changes invalidate the plan. More than 100 candidates disables UI Apply and directs the operator to the full retention CLI. No startup/automatic cleanup was introduced. Wails Go tests, root Go tests, Wails vet, Vite build, Windows Wails build and the isolated two-process Settings/retention UI smoke passed. Synthetic tests only; no real guest photo/session data was deleted. Stage 2 advances but its exit gate is not declared complete; LAN delivery/payment and the broader configuration-mode separation remain future work. See LOCAL_DATA_RETENTION.md, STORE_CONFIG.md and UI_SPIKE_RESULTS.md.

**Implementation note (2026-11-06, platform-aware local-storage guard):** Windows validation now follows existing junction/symlink targets with CreateFileW/GetFinalPathNameByHandleW before checking the target path and drive type. Linux validation resolves symlinks through the nearest existing ancestor and classifies the backing mount by parsing /proc/self/mountinfo, rejecting known network filesystem types (NFS, CIFS/SMB, SSHFS, 9p, Ceph, GlusterFS, Lustre, AFS, Coda, DAVFS and selected remote FUSE types). The same platform validator is exposed to LocalProvider: it validates the configured root before creating output folders and re-validates the concrete session output directory before creating any temporary photo bytes. Windows tests exercised a real local directory junction; generic tests cover final-path normalization and mountinfo parsing/type selection; output tests inject network detection at both validation points and prove no photo bytes are written. Root tests/vet and Windows build passed; Linux/amd64 CGO-disabled application build plus config/output test-binary compilation passed, but Linux code has not been executed on a Linux host. Unknown FUSE types, macOS and a narrow mount-change TOCTOU window remain limitations; this is not a filesystem sandbox. Stage 2 exit gate remains OPEN.

**Implementation note (2026-11-06, session/output isolation):** storage roots must now be distinct and non-overlapping after canonical path resolution; config Validate/Load/Save, retry and retention planning all enforce this. Workflow and LocalProvider validate each session-ID child remains directly beneath its assigned root with the same identity, rejecting junction/symlink redirection. New sessions claim workspaces atomically and refuse an existing ID; resume is explicit and accepts only a verified workspace with the exact expected completed captures (including an empty captures folder for a failure before shot 1). Normal output dispatch uses exclusive publication and never replaces an existing session photo. Wails start/continue snapshot the complete runtime station config, frame path, roots and capture timing; Continue is blocked during config save or while the profile is invalid. Tests cover overlap, junction/symlink aliasing, session collision preservation, resume allow/refuse cases, output no-overwrite and Wails config snapshot. Root tests/vet, Windows builds, Linux/amd64 compile and Linux config/workflow/output/retention test-binary compilation pass. Linux test binaries were not executed; Linux GUI/runtime and mount tests remain pending. Stage 2 exit gate remains OPEN.

**Implementation note (2026-11-08, Stage 2 local/offline policy acceptance):** extended the policy-boundary validation beyond factories/unit tests. The CLI now has an end-to-end fake-camera acceptance test for local delivery + disabled payment, verifying three committed captures, local session-scoped output and a finalized schema-v2 manifest containing both modes. Full CLI invocations supplied with invalid LAN/cloud/QR profiles fail before output/capture starts or the sessions root is created; Config Save refuses those unsupported values too. Workflow tests verify the payment gate receives the stable session ID plus the correct Resume flag for new and continued sessions, and reject an unsupported policy change before camera open while preserving the interrupted manifest unchanged. Wails Settings/runtime tests confirm that profile saves preserve the policy fields not exposed as UI controls and that running sessions keep an immutable policy snapshot. Root CLI/config/delivery/payment/workflow tests and the Wails Go suite pass. This is synthetic-only; it does not add a network listener, LAN/cloud delivery, QR, paid mode or provider integration. Stage 2 remains OPEN pending an explicit deployed local-network exposure audit and Linux runtime/mount validation. See [ADR 0029](../adr/0029-media-delivery-and-payment-policy-boundaries.md) and [STORE_CONFIG.md](STORE_CONFIG.md).


**Implementation note (2026-11-08, Windows local-network exposure audit):** added tools/self-service/audit-local-network-exposure.ps1 and NETWORK_EXPOSURE_AUDIT.md. The read-only check reviews configured local/free policy, fixed local storage roots and overlap, broad NTFS allow principals, intersecting SMB shares/share ACLs, SMB protocol/service/listeners, active Windows network categories, firewall defaults and named SMB-related inbound rules; it attempts SMB session enumeration when permitted. On ShinPc, the actual station profile was local + disabled/free; both PhotoBooth roots were distinct folders on fixed local C: with no broad NTFS allow ACE, and no ordinary SMB share directly overlapped them. The Windows C$ administrative share covers both roots and grants Full to Administrators, Backup Operators and INTERACTIVE; this is recorded as a warning for elevated review. SMB1 is disabled, SMB2/LanmanServer are enabled, listeners exist on 445/139, and the active Public firewall profile is enabled with default inbound Block. The initial name-scoped SMB rule query found no named allow rule, but a follow-up full effective firewall port-filter inventory query returned Access Denied; the updated audit correctly records this as WARN rather than PASS. SMB session enumeration also returned Access Denied. Script AST parse and real-profile run passed; the current result is 0 FAIL / 4 WARN. No settings, shares, services, firewall rules, photos or sessions were changed/opened. A follow-up broadened the effective firewall query to inspect port filters for 445/139/137/138 and broad Any-port/LanmanServer rules. ShinPc's non-elevated account received Access Denied for the full port-filter inventory and SMB-session query; the updated audit reports these as WARN, giving 0 FAIL / 4 WARN. Only ShinPc is currently registered online, so no second-device reachability check was possible. This is a partial host-local audit, not an external reachability test; Stage 2 remains OPEN pending elevated SMB review, second-device reachability and Linux runtime/mount validation. See [NETWORK_EXPOSURE_AUDIT.md](NETWORK_EXPOSURE_AUDIT.md).


**Implementation note (2026-11-08, Linux V4L2 environment preflight):** selected the kernel V4L2 userspace API as the Linux UVC backend target, but deferred an actual provider because the WSL2 Ubuntu 26.04.1 host currently does not receive the reference B525. Windows PnP reports the B525 healthy, while WSL has no USB bus sysfs, no `/sys/class/video4linux`, and no `/dev/videoN`/media nodes. The WSL kernel has the `uvcvideo.ko` module file but it is not loaded; the current user is not in the `video` group; `usbipd-win` is not installed on Windows. Added a read-only inventory package under `internal/booth/camera/v4l2` and CLI `tools/camera-poc/v4l2-preflight`; it reports the current kernel/module/sysfs/device-node state without opening nodes, changing permissions or loading modules. Package tests, `go vet` and CLI build pass using the root Go 1.24.8 toolchain. The actual preflight returned zero devices. The root toolchain/dependency set is unchanged: the inspected go4vl v0.5.0 requires Go 1.25, and the older blackjack/webcam library needs additional MMAP buffer/timeout/negotiation cleanup before it is suitable. No production `camera.provider=v4l2` option or Wails Linux camera path was added. Next gate: install usbipd-win on Windows, bind/attach the B525 to WSL (Administrator required; attached camera is unavailable to Windows), rerun preflight and then validate exact format negotiation/stream/capture/recovery. Do not claim Linux webcam support before capture-to-render-local-output and recovery pass. See [ADR 0030](../adr/0030-linux-v4l2-backend-evaluation.md), [V4L2 preflight](../../tools/camera-poc/v4l2-preflight/README.md) and [Linux evaluation runbook](../QUICKSTART_LINUX_EVALUATION.md).


**Linux V4L2 follow-up (2026-11-08):** the previous USB-passthrough blocker has been cleared for the WSL2 evaluation host. The reference Logitech B525 is attached through usbipd-win and visible to Ubuntu 26.04.1; V4L2 reports the actual capture node and a separate metadata-only node. At 640x480 MJPEG @15 configured FPS, 3/3 single captures, 30-frame burst, 100-frame burst (100/100 JPEGs fully decoded) and 10 independent process open/capture/close cycles passed. User also confirmed a fresh JPEG capture after manual usbipd detach/attach. Effective WSL USB/IP throughput settled around 12.3–12.4 FPS. Other tested combinations (640x480 @30, 1280x720 @15 and @30) emitted error-flagged buffers/timeouts. Root Go 1.24.8 tests/vet and the read-only V4L2 preflight passed on WSL. This clears only the environment and raw-capture gates; no Go-owned Linux provider, in-process recovery or capture→render→local-output workflow acceptance exists yet. Next slice: implement an experimental Linux provider limited initially to the proven mode, test it on the attached camera and complete workflow acceptance. Keep it unselectable in station config and keep Wails' current camera platform guard unchanged until all gates pass. See [ADR 0030](../adr/0030-linux-v4l2-backend-evaluation.md) and [HANDOFF_LATEST.md](../../HANDOFF_LATEST.md).


**Linux V4L2 provider follow-up (2026-11-08):** an experimental Linux/amd64 V4L2 provider now exists in `internal/booth/camera/v4l2`, with bounded MMAP/DQBUF streaming, shared MJPEG normalization, JPEG validation and exclusive staging writes. WSL2 B525 @640x480 MJPEG/15 passed provider Preview + 10 captures and full JPEG decoding; a workflow smoke using the recovery decorator passed 3/3 capture→render→local-output. Root tests/vet and Windows/amd64 build passed; Linux/arm64 builds only the unsupported stub. The optional live hotplug smoke was started, but usbipd stayed Attached, so in-process detach/attach recovery is **not yet tested**. Keep the experimental provider out of StoreConfig and Wails UI until in-process recovery, longer lifecycle soak and native Linux direct-USB gates pass. See HANDOFF_LATEST.md, ADR 0030 and `tools/camera-poc/v4l2-workflow-smoke/README.md`.


**Linux V4L2 lifecycle + recovery update (2026-11-08):** supersedes the earlier 10-cycle/failed-hotplug note. On WSL2 Ubuntu 26.04.1 + usbipd-win 5.3.0 + Logitech B525 at 640x480 MJPEG / 15 FPS requested, the same Go provider instance passed 100/100 Open→warm-up→Preview→Capture/full-JPEG-decode→Close cycles; CLI emitted `SMOKE_PASS open_close_cycles=100 captures=100 total_elapsed=2m21.767121175s`. In a separate physical detach/reattach workflow test, V4L2 poll reported revents `0x18`, `/dev/video0` disappeared, recovery-open attempts 1–7 failed, attempt 8 reopened and emitted `recovery_succeeded`; the same workflow then completed 3/3 captures, render and local output (1m14.055s). This closes the first operator-assisted in-process recovery cycle and the 100-cycle repeated lifecycle smoke for this WSL2 USB/IP + B525 path. The follow-up 15-minute continuous single-stream soak passed with 1,800/1,800 preview and 1,800/1,800 capture JPEGs decoded, one Open/Close, elapsed 15m0.0106s and exit code 0 (`STREAM_SOAK_PASS`). The workflow smoke now supports `-hotplug-cycles=N` and asserts the number of actual `recovery_succeeded` events. On 2026-11-09, a three-cycle physical campaign passed in one workflow process on the WSL2 B525 path; recovery succeeded at attempts 9, 7 and 10, and 3/3 captures, render and local output completed (`HOTPLUG_RECOVERY_PASS`, exit 0). The smoke's failure exit path was also fixed to run deferred temp cleanup; a deliberate missing-device run returned the expected error and left no smoke temp directory. Still OPEN: longer soak beyond 15 minutes, broader repeated hotplug campaigns across sessions/days, native Ubuntu direct-USB validation, UI/printer and broader camera/mode acceptance. Keep V4L2 out of StoreConfig and do not change the Wails camera platform guard until those gates pass. See HANDOFF_LATEST.md, ADR 0030 and both V4L2 smoke READMEs.


**Linux V4L2 continuation (2026-11-11):** on ShinPc / Ubuntu 26.04.1 WSL2 kernel 6.18.58.1 with usbipd-win 5.3.0 + B525, read-only preflight found `/dev/video0` Video Capture + Streaming and `/dev/video1` metadata-only with `uvcvideo` loaded and non-root video-group access. Two MJPEG modes passed short end-to-end acceptance: 640x480@15 and 1280x720@5. The latter passed 3 captures, full capture→render→local-output and 10 same-instance lifecycle cycles. 1280x720@10/@15 and 640x480@30 failed during warm-up with five consecutive V4L2 error buffers; 1920x1080@5 was enumerated but not tested. The provider-smoke CLI failure path was corrected so errors return through deferred camera/temp cleanup; a deliberate missing-device run left no temp directory. Root tests/vet, Linux/amd64 build, Windows/amd64 cross-build and diff check pass. All evidence is WSL2 USB/IP + B525 only; native Ubuntu direct-USB and the new 1280x720@5 long-soak/hotplug gates remain OPEN. Provider stays experimental and is not selectable in StoreConfig.


**Linux V4L2 update (2026-11-11, 1280x720@5 endurance/recovery):** the B525 on ShinPc / Ubuntu 26.04.1 WSL2 kernel 6.18.58.1 / usbipd-win 5.3.0 passed a 15-minute one-stream provider soak at MJPEG 1280x720 / 5 FPS requested: 1,800 previews + 1,800 capture JPEGs fully decoded, one Open/Close, exit 0. A separate 3-shot capture→render→local-output workflow also passed one real in-process USB detach/reattach recovery at that mode: poll `revents 0x18`, provider reopened at attempt 7/60 after reattach, then 3/3 captures/render/local output completed (exit 0). Post-run checks found no camera owners or smoke temp directories. This is WSL2 USB/IP + B525 evidence only; repeated hotplug at this mode and native Ubuntu direct-USB remain OPEN. V4L2 remains experimental and unselectable in production config.


**Linux V4L2 update (2026-11-12, 1280x720@5 three-cycle recovery):** the B525 on ShinPc / Ubuntu 26.04.1 WSL2 kernel 6.18.58.1 / usbipd-win 5.3.0 passed three consecutive physical USB detach/reattach recovery cycles in one six-shot diagnostic workflow at MJPEG 1280x720 / 5 FPS. Every detach produced V4L2 poll `revents 0x18`; `/dev/video0` disappeared; reattach restored the provider at attempt 4/60 for each cycle. The workflow decoded all 6 captures, rendered the temporary six-slot diagnostic frame and validated local output (`HOTPLUG_RECOVERY_PASS requested_cycles=3 observed_successes=3`, `WORKFLOW_PASS`, exit 0). A first three-shot attempt yielded only one recovery because Capture may consume a final queued frame after USB detach; the six-shot diagnostic frame solved the test boundary issue without modifying the sample frame. The workflow-smoke test timeout was updated from a fixed 45s allowance to the calculated 115s maximum 60-attempt retry budget plus countdown/overhead; unit tests cover the calculation. Temp frame/orchestrator/build artifacts were removed. Native Ubuntu direct-USB and repeated campaigns across sessions/days remain OPEN; V4L2 remains experimental.


**Windows B525/XHC1 automatic idle-preview recovery (2026-11-12):** the previous 30-attempt recovery budget was shown to expire before Media Foundation enumeration returned on earlier physical cycles. Increased only the Wails idle-preview recovery budget to 120 attempts; initial open remains 3 attempts, 250ms retry delay and the existing backoff are unchanged. On ShinPc / Windows 11 Pro / Logitech B525, a controlled physical unplug/replug to the same AMD XHC1 port now passed end-to-end: Windows PnP confirmed the same MI_02 instance and identical LocationPaths; Wails detected MF_E_VIDEO_RECORDING_DEVICE_INVALIDATED, attempts 1–17 returned zero sources, attempt 18 opened the provider, and recovery_succeeded/ready followed without manual Retry Connect. Idle preview resumed with 58 received/decoded/ACKed frames in the harness sample; no photo session started and the temporary profile was cleaned. An independent MF observer showed its primary locked thread return from zero_sources to camera_found about 15.5 seconds after its first zero-source sample; a subsequent serialized secondary-thread probe also found the B525. Wails Go tests/vet and Windows Preview build pass. This is one physical XHC1 PASS on the reference setup, not repeat-reliability certification; prior failures remain valid evidence against the 30-attempt budget. Repeat physical campaigns across detach durations and separate sessions/days remain OPEN. Native Ubuntu direct-USB remains PENDING per user request; do not advance V4L2 production selection or Linux camera claims.


**Windows B525/XHC1 recovery follow-up (2026-11-12, second physical cycle):** the rebuilt Wails idle-preview binary passed a second controlled physical unplug/replug on the same AMD XHC1 port. PnP confirmed the same B525 MI_02 instance and identical before/after LocationPaths. Wails detected MF_E_VIDEO_RECORDING_DEVICE_INVALIDATED; attempts 1-80 returned zero Media Foundation sources, then attempt 81 opened the provider and emitted recovery_succeeded. An independent 500ms observer saw the primary locked thread return from zero_sources to camera_found after about 78.5 seconds; a sequential secondary-thread probe also found B525. Preview resumed with 120/120 frames received/decoded/ACKed; event audit recorded 121/121 publish/ACK, zero timeouts/decode failures/invalid/duplicate/orphan events. No photo session, forced stop or temp-profile leak. Harness result PASS, exit 0. This is the second physical same-port XHC1 PASS and supports the 120-attempt idle-preview budget; do not close repeat-reliability until testing across detach durations and separate sessions/days. Native Ubuntu direct-USB remains PENDING per user request. Linux V4L2 remains experimental and unselectable in StoreConfig/Wails production. See HANDOFF_LATEST.md, ADR 0027 and apps/desktop-player/UI_SPIKE_RESULTS.md.


**Windows B525/XHC1 recovery follow-up (2026-11-12, third physical cycle):** Wails passed a third controlled same-port physical B525 unplug/replug on ShinPc. PnP/harness confirmed the same MI_02 instance and identical XHC1 LocationPaths. MF invalidation was detected at 16:40:08.433Z; attempts 1-26 found zero sources and provider opened at attempt 27, with recovery_succeeded and no manual Retry Connect/restart. An independent 500ms MF observer saw zero_sources at 16:40:08.322Z and camera_found at 16:40:32.822Z (24.5s later); secondary-thread probe also found B525. Preview resumed with 244/244 frames received/decoded/ACKed; event audit 246/246 publish/ACK and zero timeouts, decode failures, invalid/duplicate/orphan events. No photo session, forced stop or temp-profile leak. Harness PASS, exit 0. **Important classification:** although this cycle was intended to hold the cable unplugged for 60 seconds, MF had enumerated the camera again by 24.5 seconds after invalidation and the harness does not persist an independent PnP replug timestamp. Therefore count it as a third same-port recovery PASS, NOT as a validated 60-second detach. Controlled duration and cross-day repeat reliability remain OPEN. Native Ubuntu direct-USB remains PENDING; V4L2 stays experimental/unselectable in production config.


**Windows B525/XHC1 recovery follow-up (2026-11-12, guarded 60-second unplug):** a fourth physical same-port idle-preview cycle passed on ShinPc / Windows 11 Pro / B525 / AMD XHC1. Harness `-MinimumUnplugHoldSeconds 60` began only after PnP confirmed device absence, satisfied the minimum after 60.155s, then allowed reconnect. Recorded PnP unplug/replug 16:45:53.1267176Z → 16:47:43.4765293Z (110.35s absent); exact MI_02 instance and XHC1 LocationPaths matched. An independent 500ms MF observer saw zero_sources at 16:45:52.613Z and camera_found at 16:47:43.612Z (~111s). Wails opened at attempt 114/120 and recovery_succeeded without manual retry/restart. Preview resumed with 131/131 frames decoded/ACKed; audit 133/133 publish/ACK, zero timeout/decode/invalid/duplicate/orphan events. Harness PASS, exit 0; no photo session, force-stop or temp-profile leak. Since only six attempts remained, increased the recovery package cap and Wails idle-preview budget to 180 (~177.5s configured backoff). Initial open remains 3; 250ms retry delay and existing bounded linear backoff remain unchanged. Added tests for the package cap and Wails preview budget; harness now enforces and records a configurable minimum PnP-absent duration and shows reconnect prompt only after the hold. Root/Wails tests/vet and Windows Preview build pass; diff check passes. Four physical same-port XHC1 recovery PASS cycles are now recorded, including one confirmed 60-second minimum unplug. Cross-day and wider hardware/port validation remain OPEN. Native Ubuntu direct-USB remains PENDING; Linux V4L2 remains experimental/unselectable.

**Plan disposition — reference Windows XHC1 recovery accepted (2026-11-12):** per the user's decision, the four physical B525 same-port XHC1 idle-preview recovery PASS cycles, including the PnP-gated 60-second minimum unplug, are sufficient for the current recovery test scope. Mark this specific reference-path subgate complete and do not schedule more XHC1 recovery cycles by default. This does not certify other cameras, ports, PCs or Linux, and does not close the broader Stage 1 exit gate. Reopen physical recovery testing only if a new target camera/PC/port is selected or a reproducible regression appears. Current Wails idle-preview retry budget is 180 attempts; initial open remains 3 attempts and 250ms retry delay.

**Remaining active roadmap gates after the recovery decision:** Stage 0/1 still need a final target booth PC/camera/printer matrix, physical printer selection and end-to-end print acceptance, an explicit production UI/deployment decision, and production-grade signed installer/update policy (the current Windows ZIP install/update/rollback is an unsigned internal Preview prototype). The current-scene image-quality gate is PASS; portrait-specific review is optional. The requested 8 GiB host and long-duration soak tests remain skipped per user instruction and are not scheduled. Stage 2 remains OPEN until the deployed-profile local network-exposure audit is completed with elevated firewall/SMB evidence and a separate trusted LAN device, and the Linux mount/runtime acceptance is reviewed for the selected target. Stage 3 LAN/QR/payment, Stage 4 native Ubuntu camera/printer plus optional cloud, and Stages 5-6 marketplace/growth work remain future stages; do not start them before their predecessor gates and a product decision.

**Continuation note (2026-11-16, WSL2 local-storage runtime revalidation):** revalidated the implemented Linux local-storage guard on ShinPc / Ubuntu 26.04.1 WSL2 (kernel 6.18.58.1, x86_64, Go 1.24.8) against the current repository source. The runtime probe called the production `config.ValidateLocalStoragePath` and `ValidateStorageChild` APIs: `/tmp` (tmpfs) and a not-yet-created path beneath `/home` (ext4) were accepted; the Windows checkout mount `/mnt/c` (9p) and a symlink redirecting to it were rejected; a regular file was rejected as a storage root; a direct session child passed and a child symlink redirected outside its root was rejected. The probe emitted `LINUX_STORAGE_MOUNT_RUNTIME_PASS`. Root `go test -count=1 ./...`, `go vet ./...`, and `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...` all passed on this WSL2 run. This closes the **WSL2 local-storage mount/runtime sub-gate only**; it is not native Ubuntu desktop evidence and does not establish support for unknown FUSE providers or close the filesystem TOCTOU limitation. No camera, USB, printer, session photo, or guest data was accessed.

**Stage 2 status after this continuation:** remains OPEN. Its Linux local-storage WSL2 sub-gate is now verified, but the deployed-profile Windows audit still needs an elevated run to inspect the effective inbound firewall port-filter inventory and SMB sessions/C$ ACL, and a separate trusted LAN host is still required for 445/139 reachability/access-boundary verification. The audit remains read-only; do not change Windows shares, firewall, services or ACLs without an explicit operator decision. Do not advance LAN/payment work.

**Next sequence:** (1) operator-run elevated `tools/self-service/audit-local-network-exposure.ps1` against the intended station profile; (2) independent trusted-host SMB reachability test without reading guest photos; (3) explicit decision on whether the booth image retains Windows administrative shares/SMB; (4) choose a printer model/connection/driver before implementing and accepting physical print output; (5) choose production UI and signed installer/update policy. Native Ubuntu direct-USB camera/printer validation remains separate and pending. The four-cycle Windows B525/XHC1 reference recovery sub-gate remains accepted per the user's 2026-11-12 decision; do not repeat it by default. The requested 8 GiB host and longer soak tests remain skipped. Stage 3+ remain deferred.


**Stage 2 network-exposure update (2026-11-16, elevated audit + independent Unix probe):** on ShinPc, the corrected elevated read-only audit against the intended station profile passed with 0 FAIL / 2 WARN / 15 checks (exit 0). Media delivery remained local; payment disabled; storage roots remained distinct on fixed local C: with no broad NTFS allow ACE; SMB1 disabled, SMB2 enabled, LanmanServer running; Public firewall enabled with default inbound Block; no effective inbound Allow rule matching TCP/UDP 445/139/137/138 or Any-port/LanmanServer matched the active profiles; no current SMB sessions were returned. Remaining warnings are the C$ administrative share overlapping C:\ (share ACL: Administrators Full, Backup Operators Full, INTERACTIVE Full; remote applicability of INTERACTIVE not established) and local SMB listeners. The audit script's false-positive classifier for arbitrary Ports=Any / Service=Any app rules was corrected to require an explicit LanmanServer service binding for the broad Any-port case; AST parsing, four classifier cases and diff check passed. From an independent Unix host, direct TCP 445/139 probes timed out over both physical paths: Wi-Fi 192.168.1.20 → ShinPc 192.168.1.11, and Ethernet 10.10.10.11 → ShinPc 10.10.10.10. Neighbor MACs resolved on each segment and exactly matched ShinPc's Intel AX200 and Realtek adapters; route selection used the expected directly connected interface/source address. This verifies no inbound SMB TCP reachability from this tested Unix client over those two paths at test time; it is not a universal network proof. No SMB authentication/share check was attempted because TCP did not connect. No photos/session contents or credentials were accessed, and no host policy was changed. The reachability sub-gate is complete for these tested paths; Stage 2 remains OPEN until the operator explicitly decides whether the deployed booth retains LanmanServer/C$ behind the inbound firewall or disables SMB/administrative shares through separately reviewed hardening. Keep Stage 3 LAN/payment deferred.


**Stage 2 Windows SMB policy decision and helper prototype (2026-11-16):** the product owner accepted SMB Server (LanmanServer) and workstation administrative shares disabled by default, with explicit UAC-approved opt-in for operator remote administration. The standalone tools/self-service/manage-smb-remote-admin.ps1 prototype exposes read-only Status and guarded Enable/Disable actions. Enable requires one physical Windows Private interface and explicit RFC1918 remote IPv4 allowlist; it opens inbound TCP 445 only on the selected local address/Profile=Private, while retaining a TCP 445 Block on Public/Domain; it keeps TCP 137/139 and UDP 137/138 blocked. Disable creates PhotoBooth-owned inbound blocks, removes its Allow rule, sets AutoShareWks=0 and stops/disables LanmanServer. The helper passed a parser check, RFC1918 allowlist positive/negative checks, and a read-only Status run on ShinPc. No Enable/Disable action was run; ShinPc still has LanmanServer running/Automatic and ADMIN$/C$/IPC$. No host setting was changed. Stage 2 remains OPEN pending disposable Windows 11 Pro validation, local capture/output regression with the Server service off, allowlisted/unlisted source and reboot tests, and provisioning/UI integration to establish the default for new booth images. See ADR 0031, NETWORK_EXPOSURE_AUDIT.md and tools/self-service/README.md.


**Stage 2 default-off helper follow-up (2026-11-16):** the operator executed Disable on ShinPc. Read-only verification confirms LanmanServer Stopped/Disabled, AutoShareWks=0, PhotoBooth Allow rule absent, and all three PhotoBooth ActiveStore Block filters effective (TCP 445, TCP 137/139, UDP 137/138). The first helper run returned a false failure because TCP listener endpoints remained under PID 4 (System); a second run failed because Get-SmbShare errors when LanmanServer is stopped. The helper was corrected to make stopped-service Status/repeated Disable safe, validate effective firewall blocks and service/registry state instead of requiring no kernel listener, and postpone SMB protocol CIM verification until after the Server service starts on Enable. Read-only parse, preflight, ActiveStore-rule and Status checks pass. Srv2/NetBT drivers and PID 4 listener endpoints remain and are not to be disabled by this helper. Repeat the Unix TCP 445/139 probe on both physical LAN interfaces and run a local PhotoBooth capture/render/save regression while LanmanServer is off. Stage 2 remains OPEN; disposable-VM reboot/enable tests and UI/provisioning integration are still pending.


**Stage 2 post-disable acceptance update (2026-11-16):** after the operator applied Disable, the independent Unix client repeated TCP 445/139 probes against ShinPc over both Wi-Fi (192.168.1.20→192.168.1.11) and Ethernet (10.10.10.11→10.10.10.10); all four timed out. The local Wails real-B525 preview/capture smoke also passed while LanmanServer was Stopped/Disabled: preview before, exclusive capture handoff, 3/3 captures, rendered strip, local output and preview after all passed; exit 0 and TEMP test data cleaned. Read-only status after smoke reconfirmed service Stopped/Disabled, AutoShareWks=0, allow absent and all managed Block rules present. PID 4 listener records for 445/139 remain locally, but tested remote TCP paths timed out; do not disable Srv2/NetBT drivers. The ShinPc-specific default-off, tested-client network isolation and local workflow sub-gates are now complete. Stage 2 remains OPEN pending disposable Windows 11 Pro UAC Enable/Disable/reboot/allowlist-boundary validation and deployment/provisioning + operator UI integration. Native Ubuntu direct-USB and printer acceptance remain separate gates.


**Updated host audit after default-off (2026-11-16):** the revised audit script now handles LanmanServer Stopped without calling Get-SmbShare or Get-SmbServerConfiguration; the non-elevated rerun completed with 0 FAIL / 2 WARN / 14 checks. It reported shares not served, Server endpoint inactive, service stopped and no Server sessions can be served. Warnings were the remaining PID 4 listener registrations and Access is denied for full ActiveStore port-filter enumeration under the non-elevated identity. The earlier elevated audit remains the authoritative full host firewall inventory; the updated run confirms the script's service-stopped branches. An elevated rerun remains available if a fresh post-disable inventory is desired.


**Stage 2 SMB opt-in/default-off acceptance (2026-11-17):** the managed helper was exercised on ShinPc itself (not a disposable VM). Enable used only Wi-Fi 192.168.1.11 / Private and explicit Unix source 192.168.1.20. Windows inspection confirmed LanmanServer Running/Automatic, AutoShareWks=1, ADMIN$/C$/IPC$ present, and an effective PhotoBooth TCP 445 Allow rule scoped to the selected local/remote addresses and Private profile; Public/Domain TCP 445 and NetBIOS TCP/UDP Block rules remained. From Unix, TCP 445 succeeded and authenticated `smbclient -L` listed ADMIN$, C$, IPC$; no files or guest photos were opened. Disable then completed through UAC. Windows verification confirmed LanmanServer Stopped/Disabled, AutoShareWks=0, the Allow rule absent and all three managed Block rules effective. The Wi-Fi profile was restored to Public. From Unix, TCP 445 failed and `smbclient` returned `NT_STATUS_IO_TIMEOUT`. This closes the helper's basic Enable -> authenticated allowlisted share-list -> Disable lifecycle for this one ShinPc/Wi-Fi/Unix path. It does not establish non-allowlisted-source denial, reboot persistence, failure-rollback, IPv6/other interfaces, NetBIOS UDP reachability or disposable-VM qualification. The PowerShell helper received Windows PowerShell 5.1 and NetSecurity API compatibility fixes; AST parse and `git diff --check` pass. Stage 2 remains OPEN pending disposable Windows 11 Pro/VM testing (including rollback and reboot), source-boundary validation, and provisioning/operator UI integration. The helper working-tree change is uncommitted; no commit/push was performed.


## Stage 2 Windows SMB default-off integration — 2026-11-17

The SMB default-off policy now has its operator and first-install integration in the internal Windows Preview flow.

- Settings & frame includes a Windows Security / Remote administration panel. It queries the machine's actual LanmanServer state, AutoShareWks, PhotoBooth-owned effective firewall rules, listener count and current Allow scope; it does not save this data in StoreConfig.
- The panel enumerates active physical adapters and IPv4 addresses. Enable is refused by the UI unless the chosen network profile is already Private and an explicit local IPv4 plus individually trusted RFC1918 remote IPv4 allowlist are provided. Disable remains available regardless of profile.
- Go delegates to the single PowerShell helper. The helper is the only component that changes Windows services, registry or firewall state, and it obtains UAC elevation. The UI confirms the machine-wide scope and refreshes authoritative status afterward.
- The Windows Preview release ZIP includes the helper beside PhotoBooth.exe. The release manifest pins its file size and SHA-256, and the installer validates the copy before activation.
- A first-time package install applies helper Disable through UAC before changing active.json; it fails closed when the helper is missing or rejects the operation. An upgrade preserves the operator's existing SMB state. `-SkipMachineProvisioning` is reserved for synthetic test fixtures.
- Verification: Wails Go tests and vet PASS; frontend Vite production build PASS; Wails Windows/amd64 build PASS; extended Settings UI Automation smoke PASS (live default-off status and controls, no machine mutation/session/save); synthetic release lifecycle PASS (including fail-closed rejection of a helper-less fresh install and upgrade/rollback); real package smoke PASS (four ZIP entries, colocated helper, manifest/helper hash validation and installed helper Status JSON).

**Accepted test scope:** the operator accepted the actual ShinPc Enable -> authenticated share-list from the allowlisted Unix host -> Disable test as sufficient for this integration. Final ShinPc state remains LanmanServer Stopped/Disabled, AutoShareWks=0, Allow rule absent, three Block rules active, and Wi-Fi Public. The tested Unix host's TCP 445 probe fails after Disable. That cycle did not verify a second unlisted host, reboot persistence, IPv6 or disposable-VM behavior; no such claims are made.

This completes the SMB default-off helper, internal Windows Preview operator UI and fresh-install provisioning integration for the current reference flow. It does not certify a signed production installer or all Windows deployment configurations. Stage 3 LAN photo delivery/payment remains deferred; Stage 0/1 printer and production deployment gates remain separate.


## 2026-11-18 — Remote administration scope accepted and paused

The product owner considers the Windows SMB Remote administration feature sufficient for the current scope and has asked to stop further qualification work here.

- **Use case:** optional operator/maintainer access to a Windows Booth from an explicitly trusted maintenance computer, using authenticated SMB administrative shares (`C$`, `ADMIN$`, `IPC$`) for permitted maintenance such as retrieving diagnostic logs, inspecting/updating application or configuration files, and compatible Windows administration tasks.
- It is **not** guest photo sharing, guest session delivery, anonymous file access, or the future session-scoped LAN delivery feature. Windows credentials plus share/NTFS permissions still govern access.
- **Accepted test scope:** happy path only — Enable with the selected already-Private physical adapter and explicit trusted RFC1918 source IP; authenticate from that allowlisted device and list the administrative shares; Disable and verify the default-off state returns. The ShinPc/Unix lifecycle test passed and was accepted by the product owner.
- Keep SMB Server default-off on fresh installs. Remote administration remains an explicit opt-in maintenance tool; leave it disabled when unused.
- Non-allowlisted-source denial, reboot persistence, IPv6/other interfaces, failure/rollback, NetBIOS UDP, and disposable-VM qualification are not required gates for this current scope. They remain unverified and must not be described as passed. Reopen only for a concrete deployment requirement or reproducible issue.

This closes the Remote administration feature's current Preview scope. It does not close unrelated Stage 0/1 work such as printer selection/acceptance, production UI/deployment and signed installer decisions, nor the separately pending native Ubuntu direct-USB evaluation. Stage 3 LAN photo delivery/payment remains deferred.


## 2026-11-18 - Printer selection is the next active Stage 0/1 gate

The current ShinPc printer inventory was rechecked read-only with Get-Printer, Get-PnpDevice -Class Printer and Win32_Printer. It contains only Microsoft Print to PDF and two Microsoft OneNote virtual queues; no physical printer or vendor driver is available. No print job was submitted.

A research shortlist and first acceptance sequence are recorded in [PRINTER_SELECTION_AND_ACCEPTANCE.md](PRINTER_SELECTION_AND_ACCEPTANCE.md). HiTi P525L is the preferred first evaluation candidate (Proposed), not an accepted hardware decision. DNP DS620A remains an alternative where faster 4x6/6x8 output and its listed Windows 11 driver justify the higher observed Vietnam listing price. Linux driver availability for HiTi is only a lead: Ubuntu 26.04.1 build, installation and physical output are unverified.

**Next action:** select the exact printer model/media kit and obtain or borrow the device. Then run the documented Windows 11 USB print acceptance path before implementing the physical output adapter. Keep local storage independent and follow ADR 0010's queued/job-ID and duplicate-print boundaries. Native Ubuntu direct-USB printer validation is a separate later gate. Remote administration remains frozen at its accepted happy path; Stage 3 LAN/payment and cloud/marketplace work remain deferred.


## 2026-11-19 - DS-RX1 virtual output target spike

The operator installed a Windows x64 DNP DS-RX1 driver queue on ShinPc. The queue uses the local Multi File Port Monitor Photobooth-port and a locally configured DNP raster-to-JPEG converter; no physical printer is connected.

Implemented a Windows GDI output.Target in internal/booth/output with job-scoped DEVMODE orientation and spooler job ID reporting. It was tested first alone, then through output.Coordinator alongside LocalProvider. A sequential 10-job coordinator run passed: 10/10 local saves byte-identical to the source fixture, 10/10 spooler-queued printer outputs with job IDs, and 10/10 virtual JPEG conversions at 1200x1800 with identical output hashes. Queue ended Normal / JobCount 0. The smoke tool and exact limits are documented in tools/printer-poc/dsrx1-virtual-smoke/README.md and OUTPUT_TARGETS.md.

This closes only the **Windows software virtual-queue integration sub-gate**. It does not close physical printer selection/acceptance or Stage 0/1. The adapter remains isolated: do not wire it into StoreConfig/Wails guest sessions until printer configuration, durable print intent/job status, crash recovery and duplicate-print policy are designed. The virtual-only FlipVertical setting must not be assumed for physical hardware. Native Ubuntu printer validation is separate.

**Next sequence:** (1) decide printer settings/config contract and whether the first app integration should remain Windows Preview-only; (2) design persistent print-intent/job-ID state and conservative recovery before enabling session printing; (3) connect a real printer/media kit and run physical format/color/cut/failure/offline acceptance; (4) only then consider native Ubuntu driver support. Keep Stage 3 LAN/payment and later stages deferred.


## 2026-11-19 - Durable printer intent and read-only recovery implemented

The isolated Windows output path now includes a durable wrapper and session manifest v3:
- Append-only printer attempt records capture unique attempt/document identity, queue, source hash, state, timestamps and returned Windows job ID.
- The intent is atomically persisted before the GDI target is called. A per-session exclusive .print.lock prevents concurrent submissions and gives read-only recovery a crash marker.
- Known pre-acceptance failures are persisted failed; only these allow a later explicit attempt. Unknown/post-StartDoc errors and result-persistence failures are uncertain and block resubmission.
- Manifest v1/v2 compatibility is preserved. Snapshot-backed v2 sessions can be upgraded to v3 when an explicit durable print is first attempted; legacy v1 sessions are not silently upgraded.
- Wails recovery cards can display queue/document/job/state from a string-safe DTO. No print retry or “mark as completed” action is exposed; local save recovery remains separate.

Validation: output/session unit tests pass, including fault-injection for failed/uncertain/post-acceptance-write-failure/stale-lock paths. Root tests/vet and Windows/Linux builds pass; Wails tests/vet and production build pass without binding-generation warnings. One end-to-end synthetic session through LocalProvider + DurablePrinter against the DS-RX1 virtual queue persisted attempt ID/document/job ID 29 as queued and generated the expected 1200x1800 JPEG. Queue ended Normal / JobCount 0. No paper output occurred.

**Still blocked:** DurablePrinter is not wired into StoreConfig, delivery.NewDispatcher or Wails guest sessions. The UI is read-only. No automated spooler reconciliation or manual uncertain-state resolution exists yet. Do not enable guest printing until configuration defaults, queue/form settings, durable job reconciliation, duplicate handling and physical printer acceptance are complete. Native Ubuntu printer validation is separate. See ADR 0033.


## 2026-11-19 - StoreConfig v2 printer policy contract

Implemented StoreConfig schema v2 with an operator-managed printer block: enabled (safe default false), queue_name, media_form, orientation (portrait/landscape) and transform.flip_vertical (false by default). Empty queue/form is valid only while disabled. Enabled profiles require queue and media form; names are bounded, trimmed and reject control characters.

Schema-v1 files migrate in memory when Load is called. Load never rewrites the source profile; an explicit Save persists v2. The canonical example is examples/store-config-v2.json; examples/store-config-v1.json remains a legacy migration fixture.

The Wails guest settings screen does not expose printer options, its SavePlayerSettings path preserves the operator-managed printer block, and delivery.NewDispatcher remains local-only. This is configuration groundwork only; it does not enable guest printing. StoreConfig v2 is independent from session manifest v3. See docs/knowledge-base/STORE_CONFIG.md and ADR 0015.


## 2026-11-19 - Operator-controlled printer resolution

Implemented a conservative operator resolution/closure path for persisted manifest-v3 queued/submitting/uncertain attempts.

- Added append-only print_resolutions with decisions printed, not_printed, unknown, exact queue-found observation, timestamps and required operator note. The original attempt is immutable.
- Wails recovery now offers read-only Inspect Windows queue and explicit confirmed decisions. Resolve re-inspects the exact persisted queue/document/job on the backend, refuses printed/not_printed while the job remains listed, and serializes with capture/output lifecycle operations.
- Only not_printed makes a separately invoked future DurablePrinter.Execute eligible. printed and unknown remain blocked. No auto retry, spooler mutation, guest dispatcher wiring or print submission UI was added.
- .print.lock is never cleared. A lock-present or lock-only crash remains inspect-only because current lock metadata cannot prove owner-process liveness. A future safe lock/process-liveness reconciliation remains required.

Validation for this step: session/output/Wails targeted tests passed; root go test ./..., go vet ./..., Windows and Linux/amd64 CGO-disabled builds passed; Wails tests/vet and production -NoLaunch build passed. Linux result is compile-only. See ADR 0033, OUTPUT_TARGETS.md and SESSION_CRASH_RECOVERY.md.

Next gates: (1) safe process-liveness handling for crash-only printer locks; (2) choose/obtain physical printer and media, then complete the physical acceptance protocol; (3) only after those gates decide whether to wire DurablePrinter into the Windows guest workflow. Native Ubuntu printer-driver acceptance remains separate.


## 2026-11-19 - Windows kernel-verified printer lock reconciliation

Implemented the next crash-recovery gate for newly created durable printer locks.

- New .print.lock markers are versioned and hold a Windows kernel file handle from pre-intent publication through result persistence. PID is diagnostic only; Windows handle ownership, not PID, is the liveness authority.
- Read-only discovery uses a compatible read-only Win32 handle and classifies locks active/orphaned/unverifiable. Reconciliation is offered only for orphaned version-1 leases and claims the lock again before acting.
- Reconciliation verifies the rendered JPEG SHA-256 and manifest/session identity. It converts a matching submitting attempt to uncertain, preserves already-persisted states, or creates one uncertain attempt for a lock-only pre-manifest crash. Snapshot-backed v2 upgrade is verified before use.
- Manifest persistence precedes lock deletion; deletion is performed through the held exclusive handle to avoid a close/remove race. Reconciliation is idempotent and never checks or resubmits the spooler job.
- Legacy/unversioned, corrupt/partial and unsupported-platform locks remain inspect-only. PID reuse does not affect the Windows lease result.

Validation: Windows subprocess test proved the kernel handle is released after abrupt child process exit without running defers; active lease cannot be claimed; released lease is exclusively claimed and removed; legacy marker is not modified. Root/Wails tests and vet plus Windows/Linux CGO-disabled builds and Wails production build pass. Linux is compile-only; no Linux runtime lease feature is claimed.

The remaining active hardware gate is physical printer/media selection and acceptance. The DS-RX1 remains a virtual queue only. Do not wire DurablePrinter into guest sessions or enable guest printing before physical acceptance and the duplicate-output policy are accepted. Native Ubuntu printer driver evaluation stays separate.


## 2026-11-20 - Windows Preview opt-in printer software path

Implemented the software-only integration step that can be completed without a physical printer.

- Wails Windows Preview now consumes operator-managed StoreConfig v2 printer settings when `printer.enabled=true`, creating an independent LocalProvider + DurablePrinter coordinator for real-camera sessions.
- Safe default remains disabled. Demo sessions are forced local-only. Root CLI remains local-only. Normal and recovered local-output retries bypass the printer dispatcher entirely and cannot re-submit printer jobs.
- Wails output snapshots expose one result per target (status/job ID/error/duration). The result screen distinguishes local save from Windows spooler acceptance and never describes a queued job as physical paper.
- GDI per-job DEVMODE now supports the exact Windows driver `dmFormName`. The value must fit 31 UTF-16 code units and is passed to DocumentPropertiesW for validation. Vendor-private DEVMODE bytes are preserved.
- Read-only DS-RX1 virtual driver inspection found form names including `(6x4)`, `(6x8)`, `(5x7)`. One synthetic virtual smoke with `(6x4)` passed: spooler job 32, durable manifest queued, local hash matched source, virtual converter produced 1200x1800 JPEG, and the queue returned Normal/no remaining jobs. Queue lookup after converter cleanup returned not-found, not physical success. The new smoke JPEG was removed and pre-existing files were preserved. PhysicalPrintConfirmed=false.

Validation: config/output/Wails targeted tests PASS; full root tests/vet, Windows/Linux CGO-disabled builds, Wails tests/vet and production `run-photobooth.ps1 -NoLaunch` are the final validation gates for this continuation. Linux is compile-only. No physical printer was connected.

**Current gate status:** physical printer/media acceptance = **PENDING / DEFERRED — no physical hardware available**. This is not marked done. Next external dependency is an operator-selected physical model plus media kit; after obtaining it, run PRINTER_SELECTION_AND_ACCEPTANCE.md. Native Ubuntu driver/runtime acceptance remains separate. Keep the canonical StoreConfig printer.disabled default and do not treat the virtual smoke as physical acceptance.


## 2026-11-20 - Windows release publisher-authenticity groundwork

Implemented the Windows release authenticity step that does not require booth hardware.

- Unsigned internal Preview packages are now explicit opt-in. Build requires `-AllowUnsignedPreview`; install, start and rollback each require the same switch. The installer refuses unsigned JSON-manifest packages by default and accepts them only on the `internal-alpha` channel.
- Signed candidates use a separate `release-manifest.ps1` envelope containing base64 JSON; the envelope is Authenticode-signed. The installer validates the envelope's Windows signature and requires its signer thumbprint to be in the PhotoBooth publisher allowlist before it parses trusted release metadata.
- The builder signs staged copies of `PhotoBooth.exe` and `manage-smb-remote-admin.ps1` with Authenticode SHA-256, signs the manifest envelope, then packages those copies. The repository/build-tree artifacts are never modified by signing.
- Signed EXE/helper signatures must match the manifest publisher and their size/SHA-256 must match the signed manifest. Mixed JSON+signed manifests, malformed envelope, modified binary/helper/manifest, an empty/untrusted publisher allowlist and signed/unsigned same-version collisions fail closed.
- Signed candidates use the `signed-candidate` channel. They are not marked production-approved. The production thumbprint allowlist in Release.Common.ps1 remains empty until a genuine publisher-owned Code Signing certificate and timestamp authority are selected and verified externally.

Validation:
- PowerShell AST parse PASS for all 9 release Windows scripts.
- Synthetic release lifecycle PASS: unsigned default-deny; explicit Preview opt-in; helper-less first-install refusal; immutable install/update/rollback; active no-launch verification; binary/manifest hash rejection; ZIP sidecar rejection; protected operator-data path rejection; fixture cleanup.
- Signing smoke PASS with a disposable TEST-ONLY Code Signing certificate: signed EXE/helper/envelope verification; rejection of tampered helper/manifest; rejection with empty or wrong publisher pin; rejection of unsigned Preview by default and acceptance only with explicit opt-in. Test certificate and TEMP files were removed; the test thumbprint was never placed in the production allowlist.
- Actual unsigned builder -> ZIP -> installer -> `Start-PhotoBooth.ps1 -NoLaunch` smoke PASS in a disposable TEMP install root; temporary package/install removed; app was not launched.
- Original build-tree PhotoBooth.exe and SMB helper remain NotSigned; signing happened only on copies in TEMP. No production certificate was used.

**Still pending / not claimed complete:** no genuine publisher certificate/TSA selected, no real signed-candidate builder package produced with a production certificate, no production trust pin, no public distribution or automatic update transport. Production UI/deployment decision remains open. Physical printer/media acceptance remains **PENDING / DEFERRED — no hardware available**. Native Ubuntu direct-USB camera acceptance remains separately PENDING; Linux package/install path is not validated on a native Ubuntu desktop. Stage 0/1 are not closed.

**Next dependencies:** choose the organization/legal publisher identity and obtain its Code Signing certificate + approved timestamp authority; independently confirm and pin the thumbprint; obtain/accept physical printer + media; and make the explicit production UI/deployment decision. Do not substitute a self-signed test certificate or virtual queue for these decisions.


## 2026-11-21 - Production UI and deployment direction accepted

Product decisions are now recorded in [ADR 0034](../adr/0034-production-kiosk-ui-and-installer-targets.md).

- **Platforms:** Windows 11 x64 and Ubuntu 24.04 LTS x86_64 are simultaneous first-class production targets. macOS is a possible future target, not an initial support promise.
- **Hardware targets:** Windows 8 GiB RAM minimum target; Linux 4 GiB RAM minimum target. These are not yet certified. Actual machines at/near each target are required.
- **UI:** one app with Customer Mode and authenticated Operator Mode. Customer Mode is fullscreen and fully touch-operable, hides all settings/admin actions, and is the default on every launch. Authenticated operator can return to Customer Mode or exit the app to the OS desktop. The current Preview Escape-to-windowed behavior is not the final customer-mode exit behavior.
- **Architecture:** share the Go core and isolate OS-specific camera/printer/runtime/deployment adapters. Separate per-OS UI implementations are acceptable where RAM/performance or native integration justify them. Wails v2.17 remains the incumbent prototype/benchmark candidate, not yet an unconditional production framework choice.
- **Deployment:** installer-only; no portable end-user package. Target a signed per-user Windows installer and Ubuntu 24.04 .deb. The operator logs into the OS; the app auto-starts in that interactive user session and enters Customer Mode. Update notifications are allowed, but installation requires operator approval.
- **Offline:** free/local capture, render and save must not require Internet. Update checks and provider-backed payment may use network services when available; their failure must not block free/local mode.
- **QR payment direction:** support both a provider-verified VietQR path and a static QR path with authenticated local operator confirmation. The latter is manual operator confirmation, not bank-verified payment. Both remain deferred until a separate payment design/acceptance step. No QR/payment code was implemented by this decision.
- **Remote configuration:** desired as a future separately authenticated LAN capability; it is not the paused SMB Remote administration feature and does not reopen that feature's scope.

**Why Wails is not finally approved yet:** one Windows 10-minute preview soak on the 16 GiB ShinPc host recorded a process-tree private-byte peak of about 1.29 GiB. This is insufficient to accept an 8 GiB Windows minimum, and there is no native Ubuntu 24.04 / 4 GiB UI soak. First benchmark the existing Wails candidate on actual target hardware; if it misses the RAM/headroom or touch-interaction gates, evaluate an OS-specific native UI while preserving the shared Go core.

**Next implementation sequence:**
1. Customer/Operator mode and authentication contract.
2. Touch-first customer workflow, authenticated settings and exit-to-desktop behavior.
3. Login auto-start and fullscreen lifecycle for both target OSes.
4. Low-RAM benchmarks on Windows 8 GiB and native Ubuntu 24.04 4 GiB; select/approve per-OS UI implementations from measured evidence.
5. Windows signed installer and Ubuntu .deb install/update/rollback/uninstall behavior.
6. Operator-approved update notification using the production publisher trust chain.

**Still separate / not closed:** genuine publisher certificate and production thumbprint; native Ubuntu direct-USB camera; Linux printer runtime/driver and physical printer/media acceptance; Stage 3 LAN delivery and payment integration; remote operator configuration. Existing SMB Remote administration remains paused. The existing Ubuntu 26.04.1 WSL2 evaluation stays an evaluation environment and is not substituted for Ubuntu 24.04 native acceptance.


## 2026-11-21 - Customer/Operator mode and authorization contract defined

The mode boundary is recorded in [ADR 0035](../adr/0035-customer-operator-mode-and-auth-boundary.md).

- Process startup always resolves to Customer Mode; operator authorization is process-local and never restored from disk.
- Customer Mode is limited to the current guest session and an allowlisted result projection. Settings, frame packages, retention, interrupted-session details, printer queue/job metadata, local file paths, SMB administration and application exit are operator-only.
- Backend Go authorization is mandatory for every operator-only Wails binding. The prototype binds the full App object into its WebView, so hiding navigation/buttons is not a security boundary.
- Operator Mode is available only after successful local authentication. Return/lock, timeout, OS lock/suspend, process restart and exit revoke the in-memory authorization context.
- Do not change modes during capture/finalization/printer submission/output retry. Wait for safe worker quiescence; do not silently cancel a guest session to open Settings.
- Startup recovery that needs operator action blocks new guest sessions with a generic customer-facing message. Recovery detail remains operator-only.
- Candidate credential UX is one station-level touch passcode, but credential form, inactivity timeout and failed-attempt/backoff policy remain open values before implementation. The current five-minute timeout is a proposal only.
- The app-mode boundary does not lock down the OS desktop or system shortcuts. OS kiosk lockdown remains separate.
- Remote administration remains unchanged and paused under ADR 0031.

**Next step:** choose credential form and timeout/backoff defaults, then implement the Go-owned mode/authorization controller and backend guards before adding the Operator Mode UI. Test direct binding calls, not only hidden buttons.


## 2026-11-21 - Initial Customer/Operator authentication implementation

The first implementation checkpoint for ADR 0035 is now present in the shared Go core and Wails v2 Preview.

- Added internal/operatorauth: local 8-digit station PIN, Argon2id verifier with unique salt (64 MiB / 3 iterations / 2 lanes / 32-byte output), strict versioned credential store, atomic writes, no-overwrite first setup, persistent failed-attempt/backoff state, 5-minute inactivity lock and revocable process-local Operator Mode.
- Backoff schedule: 2s, 5s, 15s, 30s, 1m, 2m, 5m, 10m, then capped at 15m. No permanent lockout.
- Added secure interactive CLI go run ./cmd/operator-setup for first provisioning. PIN is read without echo and must be confirmed. PHOTOBOOTH_DATA_DIR is honored; otherwise the CLI and Wails app use the current OS user's PhotoBooth data directory.
- Added authenticated OS-account recovery: close PhotoBooth and run go run ./cmd/operator-setup --reset from the interactive operator OS account. This is not a Wails binding and is not reachable in Customer Mode.
- Wails now displays a touch keypad for Operator authentication, has Change station PIN and authenticated Exit application controls, clears Operator-only UI state after lock, and only loads Settings/frame/recovery/SMB state after authentication.
- Go-side guards protect settings, frame packages, retention, recovery, printer maintenance, SMB administration, kiosk/window mode, preview stop, application exit and legacy DemoSession diagnostic bindings.
- Customer-facing session JSON now uses a random in-memory session token and safe status/result projection. Internal session IDs, filesystem paths, raw errors and printer queue/job metadata are omitted. Interrupted-session/recovery details were moved out of the guest idle screen and into Operator Settings.
- Customer/Operator transitions, capture, preview and output retry are serialized with the camera lifecycle lock. Operator login is refused while guest capture/finalization/output is active. Operator-initiated recovery transitions back to Customer Mode only after safe session handoff.
- F11/Escape are consumed in fullscreen Customer Mode and only change window mode when Operator Mode is active. This does not replace Windows Assigned Access/Shell Launcher or Linux desktop kiosk hardening.

**Automated verification on ShinPc (2026-11-21):**
- Root go test ./...: PASS.
- Wails module go test ./...: PASS, including direct-binding denial, Customer workflow blocked during Operator Mode, safe session JSON, customer token validation, legacy DemoSession binding denial, credential setup/reset/backoff/restart/timeout and corrupt-store fail-closed tests.
- Wails module go vet ./...: PASS.
- Wails wails build -clean: PASS (Windows/amd64; bindings generated; frontend compile and application compile passed).
- Linux/amd64 cross-compile of internal/operatorauth tests and cmd/operator-setup: PASS. This is package/CLI portability only, not native Ubuntu 24.04 UI, camera, printer or installer acceptance.

**Still open before treating this as production-ready:** manual touch UI acceptance on a booth display; actual wrong-PIN/backoff/restart and 5-minute timeout runtime exercise; authenticated Exit-to-desktop; operating-system session lock/suspend notification; OS-level kiosk hardening and shortcut policy; low-RAM Windows 8 GiB / Ubuntu 24.04 4 GiB benchmarks; native Ubuntu 24.04 Wails UI/package/camera/printer tests. No production PIN was provisioned on the user's real station profile by these automated tests. This checkpoint is uncommitted.


## Manual UI acceptance checkpoint - 2026-11-21

Partial Customer/Operator UI acceptance was performed on ShinPc using a disposable profile under the Windows user's %TEMP% directory and PHOTOBOOTH_SYNTHETIC_ONLY=1.

Passed:
- Fresh app launch opened Customer Mode.
- Idle Customer screen exposed guest actions only; no public Operator navigation button was present.
- Five taps on the PB brand mark opened the 8-digit PIN keypad; Cancel removed keypad/submit controls from the accessibility tree while guest Start remained visible.
- Camera preview reported disabled by synthetic-only mode; the physical webcam was not opened.
- Guest "Try without a webcam" flow completed three synthetic captures, rendered the strip and saved the local photo. The UI showed COMPLETED and the saved-photo/ready messages.
- Capture JPEGs, rendered JPEG, final photo and session manifest artifacts were verified under the disposable profile.
- The app closed and the disposable profile (including its test credential and synthetic photos) was deleted.

Not yet passed manually:
- Wrong/correct PIN entry and generic error/backoff UI.
- Authenticated Settings load, Change PIN, Return to booth, 5-minute UI inactivity lock and authenticated Exit.
- Fresh unconfigured-profile notice / first-time setup UX.
- Real hardware camera or printer behavior.

Backend automated tests for credential setup, wrong-PIN backoff persistence, restart-to-Customer, PIN reset, inactivity revocation, binding authorization and customer DTO projection remain PASS. These automated tests do not replace the outstanding UI checks. See HANDOFF_LATEST.md.


## Operator authentication acceptance runner - 2026-11-21

Added apps/desktop-player/run-operator-auth-acceptance.ps1. Run it from the repository root in an interactive PowerShell terminal:

powershell -ExecutionPolicy Bypass -File .\apps\desktop-player\run-operator-auth-acceptance.ps1

It creates a random disposable profile under %TEMP%, invokes the existing secure operator-setup CLI for a temporary test PIN, launches Wails with PHOTOBOOTH_SYNTHETIC_ONLY=1, allows repeat launches against the same test credential, and removes the complete profile at script exit. The PowerShell parser check passed. Manual execution and PIN entry remain pending; do not use the real booth PIN with this test runner.


## 2026-11-22 - Interactive-user startup and fullscreen Customer Mode

ADR 0034 step-3 groundwork is implemented and has passed isolated helper/UI tests.

- A normal Wails process defaults to fullscreen Customer Mode without PHOTOBOOTH_KIOSK or launch flags. --windowed / PHOTOBOOTH_KIOSK=0 are diagnostic opt-outs; --kiosk remains accepted. Benchmark mode still suppresses fullscreen.
- run-photobooth.ps1 and Start-PhotoBooth.ps1 launch fullscreen by default; -Windowed is an explicit diagnostic option.
- The versioned Windows PowerShell package install flow registers the active immutable release's PhotoBooth.exe --kiosk in the current user's HKCU Run key. Upgrades refresh it; rollback points it at the restored release; uninstall removes only an entry owned by that install root and preserves %LOCALAPPDATA%\PhotoBooth user data.
- The Windows package smoke has SkipAutoStart flags so temporary install/update/rollback tests do not touch the real user's HKCU Run key.
- Linux XDG autostart helper is present under tools/release/linux. It refuses root, writes one marked per-user desktop entry, updates/removes only its own entry, and protects unrelated launchers. The .deb installer is not yet implemented.
- UI kiosk smoke now verifies default Customer fullscreen, ESC/F11 blocked in Customer Mode, and restart returning to Customer fullscreen.

Verification on ShinPc: root/Wails tests, Wails vet, Wails clean Windows build, default-fullscreen UI smoke (camera preview disabled), Windows auto-start helper test using an isolated HKCU subkey, and Linux XDG helper test using a disposable WSL HOME all passed. PowerShell parser and Bash syntax checks passed.

Still pending: real Windows user logon/auto-start observation; native Ubuntu 24.04 login/session and fullscreen test; .deb integration; genuine signed per-user Windows installer; 8 GiB/4 GiB target benchmarks; OS-level desktop kiosk policy. No auto-start entry was enabled on the user's real account.


## 2026-11-22 - Windows auto-start lifecycle acceptance

The Windows current-user auto-start path now has an isolated end-to-end package lifecycle test. A temporary internal-alpha v1 package was installed into a TEMP release root and a unique HKCU test subkey; an update to v2 moved the Run value to v2; rollback moved it back to v1; uninstall removed the owned Run value and release files while leaving the separate user-data root unchanged. The smoke passed and cleaned both TEMP install root and test registry subkey. Set/remove helpers now reject non-HKCU registry paths.

A logon acceptance kit was prepared for a separate Standard account, then removed after the user selected the existing Administrator-group operator account and declined separate-account testing. The acceptance generator and guide now target the selected operator account. Actual sign-out/sign-in observation under that account remains pending; no real HKCU Run value was written.

WSL environment was inspected: Ubuntu 26.04.1 LTS / glibc 2.43 with GTK3, WebKit2GTK 4.1 and dpkg-deb present. This is not the selected Ubuntu 24.04 LTS target; no .deb was built on this mismatched distro. A matching Ubuntu 24.04 build environment and native device acceptance remain required.

## 2026-11-22 - Wails Customer Mode memory baseline

A 10.08-minute preview-only run on ShinPc / Windows 11 / 15,484 MiB visible RAM completed with 172 samples. Mean preview was 4.76 FPS; process-tree private bytes peaked at 900.18 MiB (WebView2 at 873.35 MiB); host available memory remained at least 5,706.58 MiB (36.85%). The raw event stream had 2,902 ACKs and one final frame still in flight at shutdown; the audit now reports this separately and continues to fail on any internal missing terminal event. A 1.02-minute regression under the updated audit passed 300/300 publish/ACK and cleaned its TEMP profile.

This is a baseline on a 16 GiB host, not an 8 GiB acceptance result. Windows 8 GiB and native Ubuntu 24.04 / 4 GiB hardware benchmarks remain pending. Do not manufacture memory pressure as a substitute for a target-class machine.

## 2026-11-23 - Selected-account Windows logon startup acceptance in progress

The acceptance flow now targets the existing `SHINPC\sinhv` account in the local Administrators group; no separate Standard account is used. A fresh unsigned internal Preview was built from the current source and installed at `%LOCALAPPDATA%\Programs\PhotoBooth` with `-SkipMachineProvisioning -AllowUnsignedPreview`.

- Package version: `0.0.0-logon-smoke.20261123205418`.
- The current user's `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` value `PhotoBooth` is present and exactly targets the active immutable `PhotoBooth.exe --kiosk`.
- The application is not running now. The actual sign-out/sign-in observation has not yet happened; after the next sign-in, run the kit's `Test-PhotoBoothLogonStartup.ps1 -AllowUnsignedPreview` without manually launching the app first.
- The install skipped machine-wide SMB provisioning. A read-only post-install check observed LanmanServer Running/Automatic; no SMB service, registry, firewall or share setting was changed by this install.
- The generated acceptance kit is under `C:\Users\Public\Documents\PhotoBoothLogonAcceptance-078355aa51364814a682b2a97e1f66c8`. After acceptance, close PhotoBooth, uninstall using the same kit/account, verify that the owned Run value is removed and that `%LOCALAPPDATA%\PhotoBooth` user data is preserved, then sign out/in once more to confirm it no longer starts.

This is an internal unsigned Preview acceptance only, not production signing/installer certification. See [WINDOWS_LOGON_ACCEPTANCE.md](../../tools/release/windows/WINDOWS_LOGON_ACCEPTANCE.md) and [HANDOFF_LATEST.md](../../HANDOFF_LATEST.md).


## 2026-11-23 - Windows logon acceptance PASS and Preview uninstall

The user confirmed all Windows logon acceptance checks passed. The generated report `photobooth-logon-acceptance-20261123-210410.json` independently records `status=PASS` for `SHINPC\\sinhv`, launched by `explorer.exe` in interactive session 3. It confirms the active release/`--kiosk` Run value, process in the interactive session, Customer start action visible, no public Operator entry and fullscreen primary-display bounds.

The auto-started app was then closed gracefully. The acceptance kit's `Uninstall-PhotoBoothWindowsPackage.ps1` completed and reported `CURRENT_USER_AUTO_START=REMOVED`, `PHOTOBOOTH_UNINSTALL=PASS`, and `USER_DATA_PRESERVED`. Follow-up checks confirmed:
- `%LOCALAPPDATA%\\Programs\\PhotoBooth` install/release root absent.
- The PhotoBooth value is absent from the current user's HKCU Run key.
- No PhotoBooth.exe process remains running.
- `%LOCALAPPDATA%\\PhotoBooth` still contains the existing `frames`, `photos`, `sessions` and `store-config-v1.json` user data.

**One final cleanup gate remains:** sign out and back into `SHINPC\\sinhv` once more to confirm PhotoBooth does not start after uninstall. Only then delete `C:\\Users\\Public\\Documents\\PhotoBoothLogonAcceptance-078355aa51364814a682b2a97e1f66c8`. Do not delete the kit before this final negative startup check.

This closes the positive Windows logon auto-start acceptance. It does not certify the production signed installer or OS-level shell lockdown. Next roadmap sequence remains target-class low-RAM acceptance (requires real Windows 11 8 GiB / Ubuntu 24.04 4 GiB machines), then signed Windows installer and Ubuntu 24.04 .deb gates when publisher credentials and matching target environment are available. The current WSL Ubuntu 26.04.1 is not a valid substitute for Ubuntu 24.04.


## 2026-11-24 - Windows logon acceptance and uninstall cleanup closed; low-RAM gate next

The user confirmed the complete Windows logon acceptance and post-uninstall negative startup check passed on `SHINPC\\sinhv`. The positive acceptance report `photobooth-logon-acceptance-20261123-210410.json` records all five checks as PASS. The user also confirmed that after uninstall/sign-out/sign-in PhotoBooth did not auto-start.

Cleanup was independently rechecked on ShinPc:
- No `PhotoBooth.exe` process remains.
- The PhotoBooth value is absent from `HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run`.
- `%LOCALAPPDATA%\\Programs\\PhotoBooth` is absent.
- `%LOCALAPPDATA%\\PhotoBooth` remains intact with `frames`, `photos`, `sessions` and `store-config-v1.json`.
- The temporary `PhotoBoothLogonAcceptance-*` kit directory was removed.

**Windows positive logon acceptance and uninstall/negative-startup cleanup are now closed.** This remains an unsigned internal Preview acceptance, not production installer certification or OS shell lockdown.

### Next gate: target-class low-RAM validation (ADR 0025 / ADR 0034)

Current available host is ASRock X600-ITX / Ryzen 5 8600G / Radeon 760M / Windows 11 with 15.12 GiB physical RAM. It is above the 8 GiB Windows candidate ceiling and must not be used to claim low-RAM acceptance. The only connected remote device is ShinPc. Its WSL distro is Ubuntu 26.04.1 LTS on WSL2, not native Ubuntu 24.04 and not valid for the Ubuntu 4 GiB target gate.

Required hardware:
- Windows 11 x64 machine reporting no more than 8,192 MiB visible RAM, with the reference B525 camera where possible.
- Native Ubuntu 24.04 LTS x86_64 machine with approximately 4 GiB RAM for the Linux UI/runtime/camera/package path.

Do not create artificial memory pressure, change pagefile settings, disable services or treat WSL as native Ubuntu acceptance. On a qualifying Windows host, first build the current Wails Preview and run `ui-preview-kiosk-soak.ps1 -PreflightOnly -RequireLowRamHost`; only if preflight passes, run the full soak with `-RequireLowRamHost` and collect process-tree plus host available-memory/commit/paging telemetry. Follow with separate capture/render/local-output workflow acceptance because the preview soak alone does not cover the complete booth workflow. On native Ubuntu 24.04, benchmark the same workflow and host headroom. Set numeric memory/headroom budgets from target-class measurements before declaring PASS.

If Wails misses the measured target budget or touch-interaction gate on either platform, evaluate an OS-specific native UI for that platform while retaining the shared Go core. Do not approve Wails solely from the 16 GiB ShinPc baseline.


## 2026-11-24 - Low-RAM acceptance deferred; isolated Windows NSIS per-user prototype compiled

Per the product owner's instruction, the real Windows 11 / 8 GiB and native Ubuntu 24.04 / 4 GiB target-hardware acceptance is **PENDING** until those machines are available. ShinPc remains 15.12 GiB and WSL Ubuntu 26.04.1; neither is substituted for the target machines.

While that gate is pending, an independent packaging investigation produced an isolated Wails NSIS per-user Preview template under `apps/desktop-player/build/windows/installer/project.nsi`:
- Defaults to `WAILS_INSTALL_SCOPE=user` and rejects any other scope at NSIS compile time.
- Defaults/requires `REQUEST_EXECUTION_LEVEL=user` and rejects an administrator execution level.
- Uses a dedicated Preview product identity and `%LOCALAPPDATA%\Programs\PhotoBooth NSIS Preview` install path.
- Registers a separate HKCU Run value named `PhotoBoothNSISPreview` with `--kiosk`; it does not collide with the versioned package's `PhotoBooth` value.
- Refuses to overwrite a non-owned or changed Preview Run value. Uninstall removes that value only if it still matches the installed executable command and deletes only this Preview installer's ownership metadata.
- Uses the existing Wails uninstaller and does not directly target `%LOCALAPPDATA%\PhotoBooth` operator data.

Verification on ShinPc:
- Wails v2.17.1 `wails build -clean -nsis -installscope user -o PhotoBooth -platform windows/amd64`: PASS; the NSIS compiler completed the build.
- NSIS compile with `WAILS_INSTALL_SCOPE=machine`: rejected as expected.
- NSIS compile with `REQUEST_EXECUTION_LEVEL=admin`: rejected as expected.
- Output: `apps/desktop-player/build/bin/PhotoBoothNSISPreview-amd64-installer.exe`, 7,189,122 bytes, SHA-256 `C751B5ABD63F0C8AAE6041FD03821B96090598D5B684A4F3E44B451F42FFDEC5`; Authenticode status `NotSigned`.
- The installer was **not executed**. No NSIS Preview install path or Run value was created on the real user profile. The versioned PowerShell package lifecycle remains untouched.
- NSIS 3.13 portable compiler was downloaded for build-only use and archive SHA-256 was verified before extraction. It resides under the user's `%LOCALAPPDATA%\Tools\NSIS-3.13`, not in the repository.

This is a **direct-binary prototype only**, not the final Windows installer. It does not yet wrap the existing immutable versioned release ZIP, package integrity checks, side-by-side activation/rollback or first-install SMB default-off provisioning. Do not install or redistribute it. The production signed per-user installer gate remains OPEN.

### Next packaging engineering sub-step (hardware-independent)

Design an NSIS bootstrapper that embeds or stages the existing versioned release package and invokes `Install-PhotoBoothWindowsPackage.ps1` / `Uninstall-PhotoBoothWindowsPackage.ps1`, retaining hash validation, immutable releases, rollback, current-user startup ownership and operator-data preservation. Explicitly reconcile the machine-wide SMB default-off first-install requirement with an unelevated per-user application install; do not silently skip that accepted policy or silently request full-installer elevation. Keep this as an engineering Preview until the complete installer lifecycle is exercised in a disposable account/profile and the target-hardware gates are resolved.


## 2026-11-24 - Versioned Windows NSIS bootstrapper implemented as internal Preview

Repository inspection found the project-owned installer path `tools/release/windows/New-PhotoBoothWindowsInstaller.ps1` + `PhotoBoothInstaller.nsi` (previously untracked in the working tree). It is the correct bootstrapper direction; do not build a second installer path around the Wails direct-binary NSIS spike.

The wrapper embeds the exact versioned release ZIP and adjacent `.sha256`, the package install/uninstall scripts and `Release.Common.ps1`. It delegates install to the established lifecycle, retaining ZIP checksum validation, manifest/publisher policy, binary size/hash/PE checks, immutable release directories, active pointer and rollback metadata, HKCU auto-start ownership and operator-data separation. NSIS `RequestExecutionLevel user` keeps the installer per-user. First install invokes the packaged SMB helper with `-Action Disable -WaitForElevation`; this intentionally requests UAC for the accepted machine-wide SMB default-off baseline. Cancellation/failure must stop activation. Upgrades preserve existing SMB configuration. Do not pass `-SkipMachineProvisioning` from the end-user bootstrapper.

Verification on ShinPc:
- `New-PhotoBoothWindowsInstaller.ps1` compiled the version `0.1.0-nsis-preview` internal Preview setup using NSIS 3.13. Output was built under TEMP, 5,513,522 bytes, SHA-256 `58289056F126FA094EA1A79223F664EA7ED086A6C6833AC98870EC9BFDF81496`, Authenticode `NotSigned`.
- The source package ZIP sidecar matched its SHA-256 and the ZIP contained exactly `PhotoBooth.exe`, `README.txt`, `release-manifest.json` and `manage-smb-remote-admin.ps1`.
- PowerShell parser checks passed for the installer builder, package installer, uninstaller and shared release library.
- Builder rejected the unsigned package when `-AllowUnsignedPreview` was omitted.
- `release-lifecycle-smoke.ps1` passed all synthetic package lifecycle, update, rollback, manifest hash, sidecar hash and operator-data-path checks.

A test-harness defect was found during the first smoke run: it wrote a temporary install path to the real HKCU Run key. That exact TEMP-owned value was removed immediately. The smoke script was fixed to pass `-SkipAutoStart` on initial install, update and rollback. A rerun passed and verified the real `HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run\\PhotoBooth` value remained absent/unchanged. Generated `artifacts/` is now ignored by Git and must not be committed.

**Acceptance boundary:** the NSIS setup has only been compiled, not executed. Runtime install/uninstall, first-install UAC approval/cancellation, SMB default-off verification, update/rollback through the setup wrapper, logon and user-data preservation remain pending in a disposable Windows profile. It is unsigned and not approved for distribution. Production signing/trust and target-class low-RAM acceptance remain separate pending gates.


## 2026-11-25 - NSIS first-install SMB custom-share blocker diagnosed and safely handled

The first runtime attempt with `0.1.0-nsis-preview` aborted during `Install-PhotoBoothWindowsPackage.ps1` before release activation. UAC itself was accepted. The exact elevated helper failure was `Custom SMB share(s) exist: Users. The helper will not expose or disrupt them implicitly.`

Read-only elevated audit of ShinPc found:
- Share `Users`, path `C:\\Users`, `Special=False`, currently 0 clients.
- Share ACL: `BUILTIN\\Administrators` Full and `Everyone` Full. The installer must not change these ACLs or delete the share definition.
- No active SMB sessions, open files or running `LanmanServer` dependent services.
- At the time of audit, `LanmanServer` was Running/Automatic; `AutoShareWks=1`; existing allow rule still permitted `192.168.1.20` to reach `192.168.1.11` on the Private profile. No SMB setting had been changed by the failed attempt.

The user explicitly authorized disconnecting the existing SMB path. The implementation was tightened before retry:
- The NSIS wizard now asks for explicit Yes/No confirmation on first install and clearly states that SMB server will stop, all shares become unavailable to network clients, but share definitions/paths/ACLs/data remain preserved.
- `manage-smb-remote-admin.ps1` still rejects custom shares by default. Only `-Action Disable -AllowStoppingCustomShares` allows custom shares to become unserved; `Enable` cannot use this switch. Active SMB sessions and running dependent services remain hard blockers.
- `-SuppressConfirmation` is a dedicated switch forwarded through UAC to avoid PowerShell 5.1 binding `-Confirm:$false` as a string. It is used only on the install flow after NSIS has already obtained explicit user confirmation.
- The helper now logs elevated action start, custom shares that will become unserved, completion and errors to a per-install `%TEMP%` result log. Failed installation surfaces the log path and contents.
- NSIS now uses `nsExec::ExecToLog` for the PowerShell install process so script output/errors are visible in the installer Details pane rather than only a generic `Execute:` line.

Safety preflight (elevated `-WhatIf`) passed using the updated source helper:
- `IS_ADMIN=True`.
- It identified `Users [C:\\Users]` and explicitly warned it would stop being served.
- It passed the no-active-session and no-running-dependent-service guards.
- `What if: Performing the operation Disable PhotoBooth SMB remote administration` completed with exit code 0.
- Post-WhatIf read-back still showed LanmanServer Running/Automatic, `AutoShareWks=1`, Users share present and the pre-existing allow rule enabled. **No real SMB change occurred in preflight.**

Updated internal package and setup:
- Version: `0.1.1-nsis-preview`.
- Package ZIP: `artifacts/windows/PhotoBooth-internal-alpha-0.1.1-nsis-preview-windows-amd64.zip` (generated, ignored by Git).
- ZIP SHA-256: `1AEE383DF5B05449785EE59ACFA277955058D4230AB9731B54DCF279A3F7FEBB`.
- Packaged SMB helper SHA-256 matches source exactly: `6120ca4d319142ab240549b3ce56b12a458d7adddfbc61b6ab8c807f6126dd35`.
- Installer: `%TEMP%\\PhotoBoothInstallerPreview-0.1.1\\PhotoBooth-0.1.1-nsis-preview-Setup.exe`, 5,517,940 bytes.
- Installer SHA-256: `7129B48B47B199388D82C6CCD7881C2AB77F46C23CFD32B2224CED41FBA70225`.
- NSIS 3.13 compilation passed; Authenticode status `NotSigned` (internal Preview only).
- PowerShell parser checks passed for helper, package installer, package builder and NSIS installer builder; `git diff --check` passed.

**Runtime status:** the 0.1.1 setup has not yet been executed. SMB remains unchanged until the user accepts the explicit NSIS warning and UAC prompt. Do not mark runtime acceptance PASS until we verify LanmanServer Stopped/Disabled, AutoShareWks DWORD 0, the PhotoBooth allow rule absent, effective inbound SMB/NetBIOS block rules active, custom share definitions and ACLs preserved, active pointer/HKCU Run created, and operator data intact. After install, also validate actual reachability/denial from a second client if available.


## 2026-11-25 - Upgrade and rollback runtime acceptance passed; NSIS uninstall confirmation hardened

On ShinPc, after first-install Preview `0.1.1-nsis-preview` was active:
- Built and installed `0.1.2-nsis-preview` through the NSIS bootstrapper. Verified active pointer moved to 0.1.2, previous pointer was 0.1.1, HKCU Run pointed to 0.1.2 `PhotoBooth.exe --kiosk`, and SMB remained Stopped/Disabled with `AutoShareWks=0` and three effective inbound block rules.
- Validated integrity of both releases and ran the versioned rollback script. Verified active pointer returned to 0.1.1, previous became 0.1.2, HKCU Run changed back to 0.1.1, both release directories remained intact, SMB did not change and user data remained present.
- A wrapper around the PowerShell rollback command reported a stale `$LASTEXITCODE`; the script itself completed successfully. The resulting pointer/Run/manifest integrity were independently verified, so rollback acceptance is PASS.

Before uninstall, inspection found NSIS `uninstall.exe` passed `-Confirm:$false` through `powershell.exe -File`, the same PowerShell 5.1 argument-binding hazard encountered in SMB provisioning. The NSIS uninstaller now passes a dedicated `-SuppressConfirmation` switch; the PowerShell uninstall script sets `$ConfirmPreference='None'` only when that explicit switch is supplied. NSIS also uses `nsExec::ExecToLog` and checks the child exit code so uninstall output is visible in its Details pane.

A real-install-root preflight with `Uninstall-PhotoBoothWindowsPackage.ps1 -SuppressConfirmation -WhatIf` completed without prompting, showed the expected ShouldProcess action, and verified no change to active pointer, Run entry or user data. This was a WhatIf only, not a real uninstall.

Built NSIS setup `0.1.3-nsis-preview` with the corrected uninstaller:
- Package ZIP SHA-256 `58625E5931B05D3E5E899210A6A2F58A4DCC774A33852C6448DF43EB725D9F73`.
- Setup `%TEMP%\\PhotoBoothInstallerPreview-0.1.3\\PhotoBooth-0.1.3-nsis-preview-Setup.exe`, 5,521,859 bytes.
- Setup SHA-256 `464F8B8EE9FE2AF85C40D3CC79AC253AA297F2AEA9B6A8B9A26DE93DC6D380DD`.
- NSIS 3.13 compilation and PowerShell parser checks passed. Setup is unsigned internal Preview only.

### Remaining gate in this runtime lifecycle

Upgrade and rollback are PASS. The current active release remains `0.1.1-nsis-preview`. Upgrade to 0.1.3 is needed to refresh the installed NSIS uninstaller with the corrected `-SuppressConfirmation`/ExecToLog path. Then run the actual uninstaller and verify install root, HKCU Run, bootstrapper registry/setup root are removed, while `%LOCALAPPDATA%\\PhotoBooth` (frames/photos/sessions/config) and SMB's Disabled baseline/share definitions remain intact. User-data deletion is not part of uninstall. Do not call uninstall PASS until the actual NSIS uninstaller completes.


## 2026-11-25 - Full NSIS Preview install/upgrade/rollback/uninstall lifecycle passed on ShinPc

Runtime sequence completed on `SHINPC\\sinhv`:

1. First install using `0.1.1-nsis-preview`: user accepted the explicit first-install SMB warning and UAC. Elevated helper log confirms `ACTION_START` with Admin=True, `CUSTOM_SHARES_WILL_BE_UNSERVED=Users [C:\\Users]`, and `SMB_DISABLE_COMPLETED=True`.
2. Verified the application release active and current-user Run command points to its immutable executable with `--kiosk`. Customer UI first-launch screenshot showed Customer Mode with Start with webcam / Try without a webcam. The camera preview was black in this screenshot; camera acceptance is not inferred from installer smoke.
3. Upgrade `0.1.1` -> `0.1.2` through NSIS: PASS (pointer active/previous, Run command correct, SMB configuration unchanged).
4. Rollback `0.1.2` -> `0.1.1` through the release rollback script: PASS (both release manifests/executable hashes validated; pointer and Run switched; SMB unchanged). A wrapper emitted a stale `$LASTEXITCODE` after successful PowerShell execution; direct state and integrity checks confirm rollback passed.
5. Found and fixed NSIS uninstaller `-Confirm:$false` Windows PowerShell 5.1 argument-binding hazard. The NSIS uninstaller now passes `-SuppressConfirmation` to the PowerShell uninstall script and uses `nsExec::ExecToLog` with exit-code handling. A `-WhatIf -SuppressConfirmation` preflight on the real install confirmed no prompting and no state change.
6. Built and installed setup refresh `0.1.3-nsis-preview` (unsigned internal Preview). Initial silent invocation exited 2 without updating; an interactive NSIS UI run completed successfully. Verified active pointer, registry DisplayVersion and Run all at `0.1.3`. Package 0.1.3 passed isolated direct install to a TEMP root; that diagnostic root was removed.
7. Captured a pre-uninstall snapshot of 82 files under `%LOCALAPPDATA%\\PhotoBooth` (relative path, size, SHA-256 each). Ran NSIS `uninstall.exe /S`: exit code 0.
8. Verified `%LOCALAPPDATA%\\Programs\\PhotoBooth` absent, `%LOCALAPPDATA%\\Programs\\PhotoBooth Setup` absent, HKCU `Software\\PhotoBooth\\Bootstrapper` and Uninstall registration absent, HKCU Run value `PhotoBooth` absent, and no PhotoBooth process.
9. Post-uninstall comparison: all 82 operator-data files remain with exact same relative paths, sizes and SHA-256 hashes. This is a byte-for-byte preservation PASS.
10. SMB after uninstall remains `LanmanServer Stopped/Disabled`, `AutoShareWks` DWORD 0, the Users share registry definition at `C:\\Users` preserved, PhotoBooth allow rule absent and all three effective inbound block rules active.

**NSIS Preview install/upgrade/rollback/uninstall lifecycle: PASS on ShinPc.** This does not close production signing, target-class low-RAM validation, native Ubuntu packaging, physical printer acceptance, or camera acceptance. The preview installer remains unsigned and non-distributable.

### Remaining confirmation for uninstall lifecycle

One OS-level negative startup check remains: sign out and sign back into `SHINPC\\sinhv` once after uninstall, then verify PhotoBooth does not start. The Run value and install/setup roots are already absent; this final sign-in test confirms Windows does not launch a stale entry. Cross-machine SMB reachability/denial from `192.168.1.20` was not directly tested from a second device in this session, though the service state, effective firewall filters and registry were validated.


## 2026-11-25 - Post-uninstall fresh-boot negative startup check closed

The final negative startup check after the NSIS uninstall is now verified on ShinPc:
- Windows TerminalServices-LocalSessionManager event 23 recorded session logoff for `SHINPC\\sinhv`, session 1, at 2026-11-25 00:48:09.
- Windows booted again at 2026-11-25 21:17:53.
- Event 21 recorded a fresh local session logon for `SHINPC\\sinhv`, session 1, at 2026-11-25 21:18:22.
- At 22:36 local time the profile was `SHINPC\\sinhv`, PhotoBooth process count was 0, the PhotoBooth HKCU Run value was absent, `%LOCALAPPDATA%\\Programs\\PhotoBooth` and `%LOCALAPPDATA%\\Programs\\PhotoBooth Setup` were absent, and the per-user uninstall registration was absent.

The pre-uninstall snapshot created at 2026-11-25 00:45:29 listed 82 files under `%LOCALAPPDATA%\\PhotoBooth`. Current post-uninstall verification matched all 82 relative paths, lengths and SHA-256 hashes (12,471,837 bytes total); missing files 0, mismatches 0.

Post-uninstall machine policy remains: LanmanServer Stopped/Disabled; `AutoShareWks` DWORD 0; SMB shares are not served; the `Users` share definition remains persisted; SMB inbound block policy remains in place. User data was not deleted or modified.

**Windows NSIS Preview install -> upgrade -> rollback -> uninstall -> fresh boot/login negative-startup lifecycle: PASS on ShinPc.** The setup remains unsigned internal Preview; this is not production signing or distribution approval. The 15.12 GiB ShinPc is not a substitute for the pending <=8 GiB Windows target. Native Ubuntu 24.04 / 4 GiB, production signing/trust and native Ubuntu packaging remain separate pending gates. Direct cross-machine SMB connection denial from `192.168.1.20` was not independently exercised from that second client; service, registry and effective Windows Firewall policy were verified locally.


## 2026-11-25 - Clarify post-disable NetBIOS listener state

A later listener audit found that stopping `LanmanServer` does not remove every kernel NetBIOS endpoint on this ShinPc:
- No TCP 445 listener was present.
- TCP 139 remained bound by PID 4 (`System`) on `192.168.226.1`, `192.168.74.1`, `192.168.1.11`, `172.29.128.1` and `10.10.10.10`.
- UDP 137 and UDP 138 likewise remained bound by PID 4 on those adapters.
- `LanmanServer` remains Stopped/Disabled; `LanmanWorkstation` is Running (SMB client role).

The effective firewall audit confirmed all three PhotoBooth inbound block rules in ActiveStore, enabled, with `RemoteAddress=Any` and `Profile=Any`: TCP 445; TCP 137/139; UDP 137/138. Domain, Private and Public profiles are all enabled with `DefaultInboundAction=Block`.

Do **not** report that all SMB/NetBIOS listeners are gone. The verified result is: SMB server service is disabled, no TCP 445 listener, NetBIOS kernel endpoints remain bound on 139/137/138, and inbound firewall policy blocks those ports on every profile. Actual connection-denial verification from the second machine `192.168.1.20` remains pending.


## 2026-11-25 - Cross-machine SMB denial verified from Raspbian

The previously pending negative network-client test was executed from Raspbian `192.168.1.20` to ShinPc `192.168.1.11`.

### Probe results

- TCP 139: `connect_ex` returned `errno=11` (no connection); Windows Firewall `pfirewall.log` recorded four matching `DROP TCP` packets from `192.168.1.20` to `192.168.1.11:139` at 22:54:51-22:54:54.
- UDP 137 and UDP 138: datagrams sent, no response; Windows Firewall log recorded matching `DROP UDP` packets to destination ports 137 and 138 at 22:54:55 and 22:54:58 respectively.
- TCP 445: Python connect timed out. A second probe used source port `56212`; Windows Packet Monitor (PktMon) captured the exact SYN flow `192.168.1.20:56212 -> 192.168.1.11:445`. It observed five SYN transmissions/retries entering the Wi-Fi/Ethernet receive path; each was dropped at IP component 130 with `DropReason INET: transport endpoint was not found` (with accompanying `Arbitration unhandled` events). No connection was established.

The TCP 445 PktMon capture was run with a temporary filter `PhotoBooth-SMB445`, no events lost. It was stopped elevated, converted to text and inspected. The temporary PktMon filter was removed; the elevated stop transcript confirms `Packet Monitor is not running` and `Packet Filters: None`.

### Interpretation / scope

**End-to-end SMB/NetBIOS inbound denial from Raspbian to ShinPc is PASS.** All four tested target ports failed to establish inbound access, and Windows-side packet/firewall evidence confirms the traffic was received and discarded. TCP 139 and UDP 137/138 have explicit Windows Firewall DROP records. For TCP 445, PktMon reports `transport endpoint was not found`; this is consistent with `LanmanServer` Stopped/Disabled and no TCP 445 listener. The exact TCP 445 probe did not have a matching `pfirewall.log` DROP entry, so do not attribute the PktMon drop reason itself specifically to Windows Firewall. The configured TCP 445 inbound Block rule is independently confirmed active in ActiveStore with `Profile=Any` and `RemoteAddress=Any`.

SMB server baseline at test time remains `LanmanServer Stopped/Disabled`, `AutoShareWks=0`; three ActiveStore inbound Block rules remain enabled on all profiles. NetBIOS kernel listeners remain bound locally on TCP 139 / UDP 137,138 but incoming probes were discarded. SMB client role remains available (`LanmanWorkstation` Running).

No SMB service, firewall, share or registry settings were changed during this test. Raspbian was used only to send probes. PktMon capture and its temporary filter were cleaned up after analysis.


## 2026-11-26 - Production code-signing provider evaluation

Added ADR 0036 and handoff `HANDOFF_LATEST.md` after checking the live public GitHub repository metadata, source licensing strategy, release pipeline, SignPath Foundation conditions, SignPath GitHub integration and Microsoft's current code-signing guidance.

### Decision

- Do not use a self-signed certificate for public/customer production releases. Keep the disposable certificate in `release-signing-smoke.ps1` strictly for local mechanics tests.
- 2026-11-26 decision reversal: PhotoBooth is transitioning to Open Source under MIT for project-owned code and will apply for SignPath Foundation's free certificate. The root LICENSE and draft `docs/CODE_SIGNING_POLICY.md` were added. SignPath acceptance is not guaranteed; all dependencies/assets, release page, team roles, MFA and trusted build requirements remain gates. See ADR 0037.
- A SignPath Foundation signature also identifies **SignPath Foundation** as the Windows certificate publisher, not PhotoBooth's rights holder. The Foundation route would additionally require a released project/download page, public Code signing policy/privacy statement, team roles, MFA, verified GitHub-hosted build provenance and per-release manual approval.
- Baseline before the transition: the public repository had no license and no release/workflow. The root MIT LICENSE and draft signing policy have now been added locally; GitHub will reflect the license after this commit is pushed. A public release/download page and GitHub Actions workflow are still absent.
- Preferred candidate preserving product intent: a publicly trusted Authenticode Code Signing certificate issued to the actual rights-holder/publisher identity. Use organization-validated/OV for a registered entity, or investigate an individual Code Signing certificate if the individual genuinely owns/publishes the product and the CA offers one. Use CA-backed HSM/hardware-token/remote signing, RFC 3161 timestamping and one consistent verified signer identity. A trusted signature does not guarantee a warning-free first download; SmartScreen reputation still accumulates over time.
- Microsoft Azure Artifact Signing Public Trust is not currently a fit for a Vietnam-based individual or Vietnam-registered organization under Microsoft's current geographic list. Do not misrepresent publisher location. Revisit only if an actual eligible legal entity owns the product and is in a supported jurisdiction.

### Implementation status

- Existing local release chain remains certificate-store based: signed EXE/helper, signed release-manifest envelope, NSIS Setup signature, embedded hashes and pinned publisher verification. Production thumbprint allowlist remains empty.
- SignPath GitHub integration is technically available via `SignPath/github-action-submit-signing-request@v3` and a GitHub-hosted workflow artifact; the old archived action is not to be used. No SignPath workflow was added because eligibility is not met.
- No GitHub Actions signing workflow has been added yet. The next implementation gate is a complete dependency/asset audit and release-chain refactor for SignPath's certificate subject, artifact metadata and origin verification. SignPath application acceptance, reviewer/approver assignments, MFA, and a public release/download page are also required.
- No certificate, private key, HSM account or GitHub signing secret was created or changed.

### Next dependency

The publisher identity and certificate-provider evaluation are superseded by the product owner's 2026-11-26 decision to use SignPath Foundation under MIT. Complete the source/dependency/asset audit, establish reviewer/approver roles and MFA, publish the initial release/download page, apply for SignPath acceptance, and refactor the current release chain to validate SignPath-signed artifacts. See ADR 0037.


## 2026-11-26 - Individual publisher identity and signing provider shortlist (superseded by open-source decision)

Product owner confirmed PhotoBooth's intended publisher identity is **Individual**. Signing research is now narrowed to individual-validated Authenticode (IV) certificates; organization OV is not the selected identity.

Primary candidate: SSL.com IV Code Signing + eSigner for Code cloud signing, pending written confirmation of Vietnam individual eligibility and security details. Public list pricing shows IV certificate $129/year and eSigner Tier 1 $15/month ($180/year annual subscription), 240 signing operations/year and one credential; approximate combined annual list cost $309 USD before tax/fees. SSL.com advertises IV enrollment in eSigner, cloud HSM private-key custody, eSigner CKA + SignTool GitHub Actions integration and a 30-day trial. These are list prices and technical claims, not a purchase or final quote. Certificate issuance validity is capped at about 459 days under current industry rules; multi-year terms involve reissue/renewal.

Alternative local reseller MuaSSL.com offers IV CodeSign with hardware-token/HSM storage, but exact issuer/chain and remote cloud signing/GitHub-hosted runner support remain unverified. Sectigo Individual Code Signing has documented individual validation but hardware-key requirements mean a USB token cannot be attached to GitHub-hosted runner without a separate signer architecture. Microsoft Azure Artifact Signing Public Trust remains geographically unavailable for a Vietnam-based individual under current Microsoft guidance.

Next gate: obtain written confirmation from SSL.com for Vietnam residency, exact Publisher/Subject name, IV + eSigner Tier 1 compatibility, GitHub-hosted Windows Actions authentication/MFA/TOTP security, total price and renewal, supported Authenticode file types, timestamp service, and CA chain/root. No certificate or signing workflow until these are confirmed. See ADR 0036 and `HANDOFF_LATEST.md`.


## 2026-11-26 - Open-source transition and SignPath Foundation decision

Product owner explicitly changed the project from controlled-core software to genuine Open Source and selected free SignPath Foundation signing. MIT was selected as the permissive license for PhotoBooth-owned code and root `LICENSE` was added. The draft public policy is `docs/CODE_SIGNING_POLICY.md`; ADR 0037 is authoritative. The previous individual CA/OV/IV route is superseded.

### Completed in this checkpoint

- Added root MIT license (copyright line currently `PhotoBooth contributors`; confirm ownership/attribution before release).
- Rewrote `LICENSE_STRATEGY.md` for open source, commercial use, modification, redistribution and optional paid support.
- Updated README, PRD, Product Brief, Product Plan, Windows Quickstart, ADR 0004 (marked superseded), ADR 0036 (marked superseded/history), ADR 0037 and this roadmap.
- Added draft Code signing policy with SignPath attribution, repository, privacy statement and explicit unassigned reviewer/approver status.
- `go test ./...` passed on ShinPc (exit code 0). This confirms code tests only, not license compliance or SignPath eligibility.

### Remaining gates before SignPath signing

1. Complete tracked source/dependency/asset/font/icon/sample-frame license audit; MIT applies only to project-owned material and does not relicense third-party content.
2. Confirm ownership/authority to license all project-owned code and the MIT copyright notice; add contribution policy/DCO or CLA if needed.
3. Create third-party notices and exclude/replace incompatible assets/components.
4. Establish independent reviewer and release approver; configure MFA and GitHub branch protection.
5. Publish an initial source-built release and official download page; SignPath requires the project to already be released in the form to be signed.
6. Apply to SignPath Foundation and wait for project acceptance; this requires the owner to use their SignPath account.
7. Refactor the existing Windows release pipeline. Current package/installer scripts rely on local certificate-store signing and pinned publisher identity; SignPath Foundation's publisher is SignPath Foundation and artifact signing/origin verification must be integrated without bypassing payload/manifest checks.
8. Add the GitHub-hosted trusted release workflow using `signpath/github-action-submit-signing-request@v3`, current artifact upload action, verified origin metadata and manual approval for each release. Pin all actions to reviewed full commit SHAs.
9. Test signed installer install/upgrade/rollback, Authenticode signature, timestamp, provenance, publisher and Windows warning behavior.

Official SignPath terms and GitHub workflow documentation were checked on 2026-11-26: https://signpath.org/terms.html and https://docs.signpath.io/trusted-build-systems/github.


## 2026-11-26 - MIT license audit checkpoint

### Active document consistency

- Updated AGENTS.md: it now follows MIT for PhotoBooth-owned code and explicitly preserves third-party license obligations; the prior controlled-core instructions were stale.
- Updated README's distribution model and license status. Removed the stale statement that root LICENSE selection was still pending; added links to the draft third-party inventory and public Code signing policy.
- Added MIT LICENSE files to the nested Wails player and camera diagnostics Go modules so license tooling can identify their local module license scope.
- Added THIRD_PARTY_NOTICES.md as an audit draft, explicitly not release-ready.

### Audit findings (preliminary)

- Root Go go-licenses report ./... exited 0 and identified the active root package dependencies as MIT/BSD-3-Clause plus the locally replaced windows-camera-go MIT dependency. The scanner could not resolve the local replacement's remote URL, so its local LICENSE was checked directly.
- Wails is a separate Go 1.26.0 module. Its dependency graph had 112 module records; preliminary file classification found MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC and MPL-2.0 licenses, plus three texts requiring exact classification. The legacy go-licenses v1.6.0 package report failed on Go 1.25 standard-library module metadata, so the Wails runtime closure and complete notices are not yet audited.
- npm dependency tree is Vite 7.3.7 and related build packages; package metadata indicates MIT/BSD-3-Clause/ISC, but lockfile-level notices remain to be verified.
- Tracked release icons: apps/desktop-player/build/appicon.png and build/windows/icon.ico. Their source/creator/license is not documented; confirm ownership or replace before release.
- SignPath's modified-upstream rule is a potential blocker: windows-camera-go is a locally modified vendored copy, not a visible GitHub fork; upstream signed-build status is unknown. Verify upstream signing and decide whether to create/maintain a visible fork, replace the dependency, or ask SignPath before application.
- The current release ZIP/installer does not yet produce a complete deterministic third-party notices bundle.

### Remaining audit gates

1. Confirm copyright holder/authority for PhotoBooth-owned contributions and replace the generic root notice if needed; decide contribution terms (DCO/CLA or equivalent).
2. Classify the three Wails license texts and verify the exact production/build dependency closure; resolve any module without a license/notice.
3. Verify npm package licenses and notices against the lockfile.
4. Confirm or replace the two tracked icons and inspect every generated/bundled asset.
5. Implement deterministic third-party notice collection and include notices in the release ZIP and installed package.
6. Resolve the modified windows-camera-go SignPath policy requirement before applying.

No SignPath project was created, no workflow/secrets were added, and no release was signed in this checkpoint.


## 2026-11-26 - Windows third-party notice collection and installer verification

### Completed

- Enumerated the actual non-standard-library runtime dependency closure of the Windows Wails app via `go list -deps`: 13 modules (MIT, BSD-2-Clause, BSD-3-Clause and yaml.v3's file-specific MIT/Apache-2.0 scope). The exact module paths/versions/licenses/notice files are pinned in `third_party/licenses/manifest.json`; original LICENSE/NOTICE/PATENTS files are preserved under `third_party/licenses/` or the vendored camera module.
- The Wails npm lockfile has 64 packages: 62 MIT, 1 ISC, 1 BSD-3-Clause; no unknown license metadata. Vite is a build-only devDependency.
- Verified the tracked Wails appicon.png and windows/icon.ico match the Wails v2.17.1 MIT source-tree assets by Git blob SHA. They are default Wails branding, not PhotoBooth artwork.
- Added a fail-closed collector that checks the actual Windows Wails runtime module closure and exact versions against the manifest, then concatenates required notices into `third_party/licenses/THIRD_PARTY_LICENSES.txt`.
- Windows package builder now collects root MIT LICENSE, THIRD_PARTY_NOTICES.md and THIRD_PARTY_LICENSES.txt; records each file's size and SHA-256 in manifest; includes all notices in the package ZIP.
- Installer validates notice declarations, exact file set, file sizes and SHA-256 before activating; copies the notice files into immutable version-specific release directories. Legacy packages without notices remain supported; partial/undeclared notices or same-version notice metadata collisions are rejected.
- Added `release-third-party-notices-smoke.ps1` and documented its use in the Windows release README.

### Verification

- Root `go test -count=1 ./...`: PASS.
- Wails module `go test -count=1 ./...`: PASS.
- Existing release lifecycle smoke: PASS.
- Temporary signing mechanics smoke: PASS; test certificate and TEMP folder were verified removed afterward. This is not production signing.
- End-to-end third-party notices smoke: PASS (temporary package build, 7 ZIP entries, isolated install, 3 notice files in immutable release, tampered notice rejected, TEMP files cleaned).
- AST parse for all affected PowerShell scripts: PASS.
- `git diff --check`: PASS (only normal line-ending conversion warnings).

### Remaining SignPath/legal blockers

- SignPath's modified-upstream policy is not satisfied yet: locally modified vendored `windows-camera-go v0.2.0` is not a visible fork, and upstream v0.1.0/v0.2.0 releases have no binary assets. GitHub-verified main commit signature does not prove upstream signed builds. Resolve by obtaining a written SignPath ruling or replacing/reimplementing the modified upstream dependency; do not create a cosmetic fork and claim it satisfies terms.
- Root MIT copyright attribution/ownership needs maintainer confirmation; define contribution process before outside contributions.
- Default Wails icons need replacement with original PhotoBooth branding before production if desired.
- Extend runtime dependency/notice manifest for Linux/other targets before packaging those targets.

See updated `THIRD_PARTY_NOTICES.md`, `HANDOFF_LATEST.md` and `tools/release/windows/README.md`. SignPath project/application/workflow is still not created; no production signing secrets or signed releases exist.


## 2026-11-26 - SignPath modified-upstream eligibility clarification

- Rechecked the current SignPath Foundation eligibility policy and official first-contact route. The modified-upstream rule requires upstream signed builds, visible fork usage, release branches based on upstream branches that are usually signed, and code review of upstream changes. The support page explicitly lists `support@signpath.io` for first interactions/single requests.
- Rechecked public `Kirizu-Official/windows-camera-go`: latest `main` commit and last push are 2025-08-20; releases v0.1.0/v0.2.0 both have zero binary assets; no `.github` workflow directory is present; only one closed release merge PR was found. Main tip's GitHub commit signature is verified, but that does not establish a signed upstream build.
- Determined PhotoBooth consumes the dependency as Go source from only its Windows Media Foundation adapter and builds it into PhotoBooth.exe; no separate upstream DLL/EXE is packaged. This exact source-only/static-link distinction is the key question for SignPath; do not infer an exception.
- Prepared `docs/licensing/SIGNPATH_ELIGIBILITY_INQUIRY.md` with a copy-ready email, precise questions and evidence. Not sent.
- Added ADR 0038 with the decision path: ask SignPath first; if missing signed upstream builds are a hard blocker, replace the dependency with PhotoBooth-maintained Media Foundation code or use another signing provider. Do not create a cosmetic fork.
- Native replacement is bounded by the existing `camera.Provider` adapter, but still needs COM ABI/resource ownership, source-reader streaming and locked-OS-thread lifecycle implementation; it requires Windows camera/hotplug hardware regression. Keep implementation unchanged until the policy interpretation is received.

**Next action:** Product owner sends the prepared email to `support@signpath.io` (or asks to use a connected mail provider). Keep SignPath application/workflow/secrets blocked until there is written clarification and, later, formal acceptance.


## 2026-12-02 - Temporary GitHub Actions self-signed Preview pipeline

- Product owner confirmed SignPath inquiry email sent; response pending.
- Added `.github/workflows/windows-selfsigned-preview.yml`: Windows 2022 GitHub-hosted runner, pinned full SHA actions (checkout/setup-go/setup-node/upload-artifact), root Go tests, Wails module tests, npm ci, Wails CLI v2.17.1 install, source build, third-party notice package smoke, self-signed portable ZIP creation, certificate/signature/SHA256 verification, 14-day Actions artifact retention.
- Added `tools/release/windows/New-PhotoBoothSelfSignedPreview.ps1`. It creates a temporary RSA-3072 Code Signing certificate, exports public CER only, signs PhotoBooth.exe and SMB helper, emits build metadata and hashes, packages license notices, and removes certificate from CurrentUser stores and temp stage in finally.
- Self-signed certificate is not added to `Release.Common.ps1` publisher trust pins; production installer trust remains unchanged. No PFX/private key is packaged. The self-signed preview is not production and may still trigger SmartScreen.
- Local self-sign smoke (2026-12-02, `-SkipBuild -TimestampServer ''`) passed. Authenticode for EXE/helper and internal SHA sums passed after temporary CurrentUser trust. Certificate and verification temp cleanup were checked.
- Root Go tests and Wails Go tests passed. Third-party notices package smoke passed. PowerShell AST parse and workflow YAML parse (Go yaml.v3) passed. Pinned Wails CLI installation was tested in isolated GOBIN and reported v2.17.0; test GOBIN removed.
- Local `release-signing-smoke.ps1` hung during a later regression attempt and was terminated; it is not included in the new workflow. Existing smoke had passed in a previous checkpoint, but this turn's attempt is not claimed as PASS.
- GitHub Actions itself has not run because the workflow is not yet pushed. First CI run remains pending.


## 2026-12-06 — Wails production deployment

**Decision:** Wails v2.17.1 is selected as the production UI for Windows 11 x64 and Ubuntu 24.04 LTS amd64. The former Wails UI spike has been promoted from tools/ui-spike/wails-v2 to apps/desktop-player. The root Go core remains Go 1.24.8; the Wails module requires Go 1.26.0 or newer. Do not start a second UI implementation unless the product owner explicitly reopens this decision.

**Implemented in the current deployment branch:**
- Promoted Wails module, frontend, generated bindings, build assets and tests to apps/desktop-player; updated active launch, release, workflow and knowledge-base paths.
- Updated Wails dependency/CLI to v2.17.1 and refreshed platform-specific third-party license manifests/notices.
- Retained fullscreen Customer Mode as the default; Operator Mode is PIN protected. Guest-accessible Escape/F11 exit is not part of the production contract.
- Added Ubuntu .deb packaging with ELF-derived GTK3/WebKit2GTK 4.1 dependencies, desktop entry, icon, license bundle and launcher.
- Added opt-in per-user XDG autostart wrapper; package install does not create a root service, enable startup for all accounts or delete user data.
- Updated Windows package validation for the complete license-notice payload while retaining compatibility with legacy 3/4-file packages.

**Local validation:** root Go tests pass; Wails module tests and go vet pass; Vite frontend build passes; Wails Linux amd64 executable builds; native Windows Wails amd64 build passes on Windows 11; versioned Windows release ZIP and third-party-notice install/tamper smoke pass; Linux third-party manifest audit passes; .deb package metadata/content/checksum smoke passes on WSL Ubuntu 26.04; Linux autostart helper tests pass. NSIS bootstrapper compilation is delegated to CI because NSIS is not installed locally. The WSL package reports Ubuntu 26.04 t64 dependencies and is not a valid Ubuntu 24.04 package candidate. CI builds the final .deb on ubuntu-24.04 to derive the correct dependency names for that target.

**Still pending before production deployment:**
1. Windows 11 / 8 GiB and native Ubuntu 24.04 / 4 GiB performance/headroom acceptance.
2. Native Ubuntu GUI login, touchscreen, B525 V4L2 preview/capture and unplug/replug recovery.
3. Physical printer acceptance on the chosen printer/media.
4. Actual clean install, upgrade, rollback, uninstall and data-preservation acceptance for the Ubuntu .deb; Windows NSIS bootstrapper acceptance.
5. Genuine publisher signing and trusted update/release pipeline; self-signed/unsigned preview is not production signing.
6. Sustained kiosk soak and power-loss/restart acceptance.

**Explicit boundary:** Wails fullscreen is application-level kiosk behavior. The first deployment target assumes the operator logs into an interactive OS account; OS shell replacement, Assigned Access, forced auto-login and a root/system GUI service are not part of this implementation.

**Photo effects capability audit:** dynamic filter processing (grayscale/sepia/LUT/brightness/contrast/saturation) is not implemented. Frame JSON selection/package activation is implemented for future capture sessions, but transparent PNG/JPEG decorative frame overlays are not composited onto output photos. Track a separate Photo Effects Engine scope rather than treating existing frame layout support as filter/overlay support.


## 2026-12-07 - Modular customer operation roadmap (authoritative for product flow)

The product owner has accepted payment option C: operator-configurable mandatory payment or not-required/free operation. PhotoBooth is now planned as four configurable modules: Payment, Photo Session, Output Editing and Save / Export. The detailed contracts and acceptance criteria are in [MODULAR_OPERATION_PLAN.md](MODULAR_OPERATION_PLAN.md).

### New execution sequence

1. **Product operation contract:** approve timer start/end semantics, early cancellation, video interval, frame/photo selection rules, direct-QR authorization, first payment provider and first cloud provider. Map every existing capability to implemented/planned/unavailable.
2. **Module and session contracts:** evolve StoreConfig with safe migration; define module enablement/locking, provider capability checks, payment policy, timed-session settings, trigger sources, editing presets, export targets and immutable per-session configuration/manifest.
3. **Photo Session engine:** timed lifecycle, shared trigger command for touch/mouse/accessory, atomic shot quota, expiry/cancel/recovery, then optional recording capability and synthetic tests before any real video backend.
4. **Output Editing engine:** customer media gallery API, frame-slot/preset metadata, versioned filter presets, decorative overlay/filter compositor, immutable edit recipe, preview/final-render parity.
5. **Customer Mode:** module-driven Ready → Payment-if-required → Photo Session → Editing → Save/Export → Delivery journey; preserve fullscreen Customer Mode and PIN-protected Operator Mode.
6. **Save / Export:** retain local save as durable baseline; harden independent printer outcomes; implement cloud upload and scoped short-lived QR only after provider, cost, retention, deletion and consent decisions.
7. **Payment providers:** implement one selected QR provider with trusted authorization first; add webhook service only if needed; coin/bill hardware waits for exact model/protocol selection.
8. **Station acceptance:** test exact Windows 11 / Ubuntu 24.04 and hardware/provider combinations, including touchscreen/mouse, camera, optional video, printer, offline behavior, low-RAM and long-run recovery.

### Scope and sequencing clarification

- The previous fixed-count capture/result experience is an existing MVP implementation, not the final product operation model.
- Do not continue visual-only redesign as a substitute for implementing the four-module operation flow.
- Do not implement payment, video, cloud or accessory UI as fake controls before their provider contracts and capabilities exist.
- Keep existing camera reliability, local atomic storage, crash recovery, printer attempt/recovery, kiosk security and deployment work. They are foundations reused by the modular flow, not discarded.
- Keep Wails v2.17.1, Go local-first modular monolith, Windows 11 x64 and Ubuntu 24.04 LTS amd64 as accepted architecture/platform decisions.
- Current code status and module-by-module implementation gates are maintained in MODULAR_OPERATION_PLAN.md. The deployment acceptance gates recorded under 2026-12-06 remain separate and still apply.
