# System Architecture

**Status:** Tested local Go vertical slice, experimental Windows Media Foundation provider, independent output coordinator and adaptive renderer. One hundred same-process B525 sessions passed following native resource-lifecycle cleanup; the bounded provider recovery wrapper also passed a physical USB hot-unplug/replug test in one process. The isolated Wails UI spike now calls the root Go workflow runner for real Windows webcam capture, frame rendering and local output, and supports continuing a failed session from existing captures. On 2026-10-28, a UI-automation smoke test completed three real captures, frame rendering and local output. The scene was near-black, and a three-session same-provider CLI quality batch measured mean luminance around 2.52-2.54/255, so capture-to-output wiring is verified but acceptable image quality is not for the night-time scene. A 2026-10-29 morning retest passed the gross-darkness/relative-first-shot gate on 9/9 captures, but the inspected frame still lacks representative booth/portrait lighting. A repeatable two-trial Wails UI harness also passed both same-session Continue and fresh-session restart flows after forced initial contention, all in one app process; test photos were removed afterward. This is stronger repeated recovery evidence, but not a full-day soak. The app remains a UI prototype rather than a selected production framework; representative booth-lighting quality, continuous live preview, long-duration GUI recovery/soak, physical printer integration, cloud modules and Linux hardware remain incomplete.

## Architecture approach
Start with a modular player and a Go modular-monolith backend. Do not introduce microservices or message brokers before operational needs justify them. Preserve boundaries that permit future extraction.

The critical capture path is local. Catalog, asset sync, optional cloud photo delivery, and payment verification may use the network, but network loss must not block a session that does not require payment.

## UI framework evaluation

Wails v2.17.1 is the selected production desktop UI. The shared Wails application under apps/desktop-player validates the desktop WebView-to-Go binding and now calls the root Go workflow runner for real Windows webcam capture, frame rendering and local save. It also includes a synthetic-camera mode using the same workflow, a failed-session recovery screen, continue-from-existing-shots, fresh-session restart, final-strip preview and an Explorer action. The prototype now includes a local operator settings view backed by the root schema-v1 config package (shot count, countdown, interval and frame JSON path) with save-time frame-slot validation and persistence. Native target-hardware and installer acceptance remain pending; continuous live preview, physical printer, Linux UI runtime, representative booth-lighting image quality, long-duration GUI recovery/soak and blocked-native-read cancellation remain open. The two-trial recovery/fresh-session smoke suite has passed, but does not replace a full kiosk soak. The same prototype now has a narrow offline frame-package manager: .pbframe manifest/definition validation, content digests, immutable local install, explicit activation with slot-count alignment, and a verified rollback copy. The full validate/install/activate/rollback UI smoke passes in an isolated profile without opening the camera. This is the implemented frame-only subset; theme catalog, signatures/publisher trust and network downloads remain proposed. See FRAME_PACKAGE_FORMAT.md and ADR 0017. Wails v2.17.1 requires Go 1.26.0, so the spike lives in a separate module and does not change the Go 1.24.8 core. Three hidden-mode runs measured a mean p50 round trip of 0.233 ms and mean p95 of 0.400 ms, with sampled working-set maximum 25.93 MB. These do not establish visible input latency, low-cost hardware performance, or Linux support. See UI_SPIKE_RESULTS.md and ADR 0012.

## Player modules

### Presentation / Kiosk UI
Renders guest and operator experiences using a theme schema and supported components. It does not own device or payment control.

### Session Orchestrator
Owns session state, cancellation, deadlines, recovery, and sequencing. Coordinates capture, render, output, payment policy, and selected media-delivery behavior through interfaces.

The Windows Preview now persists a versioned local session manifest and completes read-only crash/restart discovery before the separate idle-preview lifecycle runs. Camera providers write into per-shot `.staging` directories; the workflow fully decodes and syncs each JPEG before atomic no-replace publication under its final numbered filename. Discovery preserves known staging artifacts, while explicit Continue cleans them and retakes missing shots; a single post-publication manifest lag can be reconciled after full decode. Recovery requires explicit operator action; rendered sessions can retry local output only, and ambiguous/legacy layouts remain inspect-only. New schema-v2 sessions preserve their exact declarative frame definition as a SHA-256-verified session-local frame.json; schema-v1 manifests remain readable and still depend on the original frame file. Startup performs bounded JPEG-header checks and verifies snapshot identity; Continue fully decodes preserved captures before opening the camera and renders from the snapshot even when the current Settings frame has changed or disappeared. Recovered output retry fully decodes the preserved render before publication while serialized with preview shutdown. See [SESSION_CRASH_RECOVERY.md](SESSION_CRASH_RECOVERY.md) and [ADR 0028](../adr/0028-local-session-crash-recovery.md).

Suggested state model: Idle -> Preflight -> AwaitingPayment (optional) -> Capturing -> Rendering -> Output -> Delivery -> Completed. Include PartialSuccess, Failed, Cancelled, TimedOut, and recovery paths. Payment and delivery states may be skipped according to configuration.

### Camera Provider Layer
A stable internal contract with provider-specific implementations. Each provider advertises capabilities and supported camera/OS combinations. Do not assume every camera exposes trigger capture, live view, focus, or settings equally.

### Render Pipeline
Produces deterministic static output from captured photos, frame definition, and versioned settings. Keep layout, crop, color/output dimensions, and error handling separate from UI.

### Output Coordinator and Targets
The output coordinator receives the finalized photo and invokes configured output targets independently. The coordinator bounds concurrency, preserves a result for each target, and reports per-target status/duration/error. A failed target does not cancel or roll back a sibling target. The current implementation supports the local-storage target and a tested target contract; the physical printer adapter remains unimplemented.

### Local Storage Target
The operator can run a separate retention CLI for local session/output folders. It never runs from the capture workflow or player startup; `0` disables each retention category, the default invocation is read-only dry-run, and deletion requires a matching plan digest plus `--apply`. Only complete recognized PhotoBooth layouts are eligible. This tool is intentionally outside the capture/session state machine. See [LOCAL_DATA_RETENTION.md](LOCAL_DATA_RETENTION.md) and [ADR 0018](../adr/0018-opt-in-local-data-retention.md).

Persists the finalized photo under a session-scoped path. A successful local save is reported independently from the printer outcome.

### Printer Target
A future adapter will submit a print job through the selected OS/driver integration. It should return a spool/job identifier and queued status when accepted, rather than block the capture/session thread until paper physically emerges. Retry and duplicate-print behavior must be provider-aware; do not blindly retry an uncertain spool operation.

### Payment Module
A policy/orchestrator plus provider adapters. The workflow now depends on a payment.Gate interface and invokes it after frame/config preflight but before claiming a session workspace or opening the camera. The only implemented policy is disabled/free: it performs no network request and grants no paid entitlement. A future required-payment provider must verify authoritative server/provider state before granting a durable session permit, reuse that permit on Continue, and use the session ID as an idempotency identity. Do not treat a client redirect, QR display, screenshot, or guest claim as proof of payment. See [ADR 0029](../adr/0029-media-delivery-and-payment-policy-boundaries.md).

### Media Delivery Module
A policy-based router is resolved from StoreConfig into the output.Dispatcher interface. The Local factory is implemented and used by CLI and Wails; it preserves the current local-only, session-scoped, no-overwrite output behavior. The policy boundary reserves future modes:
- **Local-only (implemented):** save photos at the booth; operator-managed access.
- **LAN (not implemented):** expose only the selected output to devices on the trusted store network via a short-lived session link/QR or controlled download endpoint.
- **Platform cloud (not implemented):** upload through a configured cloud service with explicit retention and access controls.

Unsupported modes fail closed rather than silently falling back to local. Capture/render remains independent of delivery providers; the dispatcher reports target outcomes separately. New schema-v2 session manifests include both delivery and payment modes in their run-config fingerprint so Continue refuses policy drift. Stage 2 still has not passed its exit gate; no network listener or payment provider is introduced by this boundary work.

### Local Persistence
SQLite is a candidate for session metadata, settings, package versions, and sync state. Photos/assets live on local storage. Define disk-full handling and retention. Do not store payment secrets in plaintext configuration.

### Update / Sync Agent
Runs outside active session critical sections. Downloads metadata/content to staging, validates integrity and compatibility, then activates when safe. Preserve rollback capability.

## Cloud backend modules (Go preferred)
- Identity/store/device configuration.
- Catalog/content versioning and signed package delivery.
- Payment intent/order/verification and webhook handling.
- Media upload/download authorization, retention and deletion.
- Optional cloud album/session access.
- Creator publishing, moderation, marketplace orders and entitlements.
- Device update metadata and non-sensitive diagnostics.

Prefer a modular monolith with explicit packages/domain boundaries. PostgreSQL and S3-compatible object storage/CDN are candidates, not final decisions.

## Cross-platform direction
Keep domain/session contracts independent of OS APIs. Implement camera, printing, secret storage, kiosk integration, and packaging behind platform/provider adapters when behavior differs. Cross-platform UI does not make vendor SDKs cross-platform automatically.

Candidate UI technologies:
- Avalonia (.NET): potential C# reuse and Windows/Linux desktop target.
- Qt: mature cross-platform UI ecosystem; licensing and tooling need evaluation.

Choose only after an engineering spike covering touch/kiosk UX, camera preview if needed, rendering performance, printer integration, deployment/update, and maintenance.

## Non-functional boundaries
- No network calls may block capture/render/output when payment is not required.
- Payment-required sessions fail closed if authoritative confirmation is unavailable; do not silently grant unpaid sessions.
- Optional upload failure must not erase local output.
- Failure of one configured output target must not suppress another target; aggregate session state must distinguish completed, partial_success, and total output failure.
- UI remains responsive during device, render, and network I/O.
- Package/app updates are staged, integrity-checked, and rollback-capable.
- Images and credentials are excluded from routine logs.


## External references to re-check before implementation

- [Avalonia supported platforms](https://docs.avaloniaui.net/docs/supported-platforms) and [Avalonia Desktop Linux guide](https://docs.avaloniaui.net/docs/platform-specific-guides/linux): useful when evaluating a .NET cross-platform kiosk UI. Support tiers and requirements can change between releases.
- [Sony Camera Remote SDK](https://support.d-imaging.sony.co.jp/app/sdk/en/) and [libgphoto2 supported cameras](https://gphoto.sourceforge.io/proj/libgphoto2/support.php): investigate exact operations and supported OS/model combinations; these are not blanket guarantees for every camera.


## Production desktop UI decision (2026-12-06)

Wails v2.17.1 is the selected production desktop UI for Windows 11 x64 and Ubuntu 24.04 LTS amd64. The shared desktop application is located at apps/desktop-player; it uses a separate Go 1.26.0 module while the root Go core remains at Go 1.24.8. Camera, startup, package and printer behavior remain behind platform-specific adapters. Wails is the single selected UI implementation for both initial platforms; performance misses are addressed by profiling/optimization before reopening the framework decision.

The application defaults to fullscreen Customer Mode and uses authenticated Operator Mode for settings and exit. This is application-level kiosk behavior. OS shell replacement/Assigned Access is not part of the first deployment implementation. Windows per-user startup/versioned package lifecycle and Linux .deb/desktop/XDG autostart packaging are being productized; target hardware and signed release acceptance remain separate gates.
