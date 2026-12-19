# Output Targets

**Status (2026-12-13 audit):** The durable local JPEG publication/recovery foundation is implemented and has passed software/UI acceptance paths. This does not yet close the broader Local Save & Export product scope: a separate user-directed export operation is not implemented. Retention is an explicit operator preview/confirmation workflow. LAN is contract-only (ADR 0039); no listener, grants, QR or guest download exists. Cloud implementation is paused until local save/export and LAN are accepted. Physical printer/media acceptance remains open.

## Intent

The finalized photo produced by the renderer is one immutable input to the output stage. Storage and printing are independent targets: a failure in one must not prevent the other from trying. Output targets are also separate from guest media delivery through LAN or cloud.

## Current implementation

The Go package is internal/booth/output.

- `Job` identifies the session and read-only rendered source file.
- `Target` exposes a stable name and an `Execute` operation for one destination.
- `Coordinator` validates the common job, rejects duplicate target names, limits configuration to four targets, starts target operations concurrently, and returns per-target results in configuration order.
- The `LocalProvider` implements the target interface and persists the finalized image in a session-scoped folder using a same-directory temporary file, sync/close and final rename.
- Disk-full/quota errors are classified as `output.ErrInsufficientStorage` on Windows (`ERROR_DISK_FULL`/`ERROR_HANDLE_DISK_FULL`) and non-Windows (`ENOSPC`/`EDQUOT`). Partial temp output is removed; captures and `rendered.jpg` are retained. See [LOCAL_STORAGE_RECOVERY.md](LOCAL_STORAGE_RECOVERY.md).
- Target results include status, elapsed duration, human-readable error text, an in-process typed cause (excluded from JSON), optional local output path, and optional external job ID.
- The workflow records all target results and the local output path if local storage succeeded.
- WindowsPrinter uses GDI/Winspool to submit the finalized JPEG through the installed driver; it is an isolated Windows target.
- DurablePrinter persists a manifest-v3 intent before submission and the queued/job ID afterward; known pre-acceptance failures are failed, ambiguous outcomes are uncertain and block resubmission.

The root CLI and demo sessions remain local-only. Wails real-camera sessions can opt into a local-plus-durable-printer coordinator through operator-managed StoreConfig; the printer remains disabled by default. The Windows GDI target has been exercised through synthetic smoke tests against the DS-RX1 virtual queue. This is software/virtual-port evidence only, not physical printer integration.

## Status and lifecycle semantics

- `succeeded`: the target completed its synchronous operation. For local storage this means the file was saved.
- `queued`: the Windows printer target completed EndDoc and Windows returned a spooler job ID. This means the spooler accepted the job, not that paper has physically emerged. DurablePrinter persists the attempt/job ID before returning.
- `failed`, `cancelled`, `timed_out`: the individual target did not complete its operation.

Session outcomes:
- `completed`: every configured output target completed or accepted its job.
- `partial_success`: at least one target completed/queued, while another target failed, was cancelled, or timed out.
- `failed`: no output target completed or accepted its job.

No successful target is rolled back if a sibling target fails. The coordinator does not silently retry printing; duplicate-print policy must be designed with the actual printer/provider because retrying a spool operation can create duplicate paper output. For a failed local save, `go run ./apps/output-retry --config <station-config> --session-id <id>` copies the preserved `rendered.jpg` without reopening the camera; it refuses to overwrite an existing `photo.jpg`. This recovery path is separate from printer retry.

## Performance and failure behavior

- A maximum of four configured targets bounds concurrent work; the common local-plus-printer use case launches both independently.
- Target results carry per-target durations; the coordinator duration is recorded by the workflow.
- Target implementations must honor the supplied context where possible. Native printer APIs should avoid blocking the capture/UI thread.
- A printer adapter should normally enqueue/spool the job and return a job ID plus `queued` status, rather than holding the capture session open until physical printing finishes.
- The UI event callback runs on the session goroutine. UI adapters must enqueue events and return quickly.
- Target errors are retained in session results and exposed through events. Avoid logging photo contents, credentials, or sensitive printer/network paths unnecessarily.

## Remaining work

1. Select/obtain a physical printer model and media kit; the DS-RX1 virtual queue does not close this gate.
2. Run physical acceptance for layout/crop, dimensions, color, margins, cut, repeatability, paper-out/cover-open, disconnect/offline behavior and recovery.
3. Only after physical acceptance, decide whether to wire DurablePrinter into the approved Windows Preview guest workflow. Keep printer configuration disabled by default and do not auto-retry. The Windows version-1 lock reconciliation path is implemented; pre-lease/legacy/corrupt/partial locks remain inspect-only.
4. Evaluate native Ubuntu/Linux printer driver support on a native Ubuntu host separately.
5. Implement LAN/self-hosted cloud delivery only after defining the server API, authentication, token scope/expiry/revocation, TLS/trusted-network exposure, retention/deletion, quotas and guest-consent policy. It must remain independent from local saving and printer output.


## Hardware inventory update (2026-11-01)

ShinPc currently exposes only Microsoft Print to PDF and Microsoft OneNote virtual printer queues. No physical printer model/driver is installed or available for validation. Do not describe this as physical print support. Local JPEG storage/export remains the tested output path. Select a named printer, connection and Windows driver target before implementing or claiming a physical printer adapter.


## Hardware inventory revalidation and selection research (2026-11-18)

A new read-only inventory of Windows printer queues, PnP Printer-class devices and Win32_Printer on ShinPc again found only Microsoft Print to PDF and two Microsoft OneNote virtual queues. No physical printer was attached/installed and no print job was submitted.

A candidate comparison and proposed first acceptance path are now documented in [PRINTER_SELECTION_AND_ACCEPTANCE.md](PRINTER_SELECTION_AND_ACCEPTANCE.md). HiTi P525L is the preferred first evaluation candidate (Proposed), primarily for its observed lower Vietnam listing prices, booth-oriented formats and listed Linux source-driver package. DNP DS620A is the faster Windows-oriented alternative. Neither model is selected or accepted. Confirm Windows 11 driver, consumables, local service and exact media kit before purchase; Linux support must be validated on Ubuntu 26.04.1, not inferred from a download listing.

**Gate remains blocked:** the operator must select and supply/borrow a physical model. Do not implement a model-specific adapter or claim print support before the physical acceptance path passes.


## DS-RX1 Windows virtual queue and GDI target spike (2026-11-19)

A DNP DS-RX1 x64 printer driver/queue is now installed on ShinPc. This is a **virtual queue**, not a connected physical DS-RX1 printer: it points to the local Multi File Port Monitor named Photobooth-port rather than a USB/printer hardware port. The monitor writes DNP raster spool data to the configured local Printer folder and invokes a local converter that decodes it to JPEG. The converter script was inspected before submitting any job; the synthetic smoke used no guest images or network delivery.

Implemented an isolated Windows GDI target:
- internal/booth/output/printer.go, printer_windows.go and printer_other.go expose NewWindowsPrinter.
- It decodes the finalized JPEG, prepares a 32-bit BGRA DIB, obtains a driver DEVMODE with DocumentPropertiesW, applies orientation to that job only, and submits through CreateDCW / StartDocW / StartPage / StretchDIBits / EndPage / EndDoc.
- The target returns queued with the Windows job ID only after EndDoc succeeds. It does not claim physical print completion.
- FlipVertical is an explicit option. The tested virtual converter required Landscape=true and FlipVertical=true; do not generalize this transform to a physical printer without a physical test.
- The adapter uses the queue's current default form/media configuration. It does not yet expose paper/form selection and is not wired into StoreConfig, delivery.NewDispatcher or the Wails Settings UI.

### Synthetic validation evidence

- A four-variant System.Drawing/GDI+ test identified the correct orientation for the virtual converter: landscape page plus vertical-only source flip. Output JPEG was 1200x1800 and visually reviewed; color patch samples were stable but are not a calibrated color proof.
- The Go target was exercised against DS-RX1 virtual queue. One GDI job returned spooler job ID 6 and generated a 1200x1800 JPEG.
- A 10-job sequential run directly through the printer target passed 10/10 spooler submissions and 10/10 virtual JPEG conversions; all converted images were 1200x1800 with the same SHA-256. Queue returned to Normal / JobCount 0.
- The smoke was then upgraded to use output.NewCoordinator(output.NewLocal(...), WindowsPrinter). A 10-job coordinator run passed 10/10 local saves (each byte-identical to the source fixture), 10/10 queued printer results with job IDs 18-27, and 10/10 converted JPEGs (1200x1800, same SHA-256). Final queue state was Normal / JobCount 0. Report: %TEMP%\\photobooth-dsrx1-coordinator-10copy-20261119.json.
- All jobs used a generated synthetic color/alignment fixture. No physical paper output occurred; physical_print_confirmed=false.

### Integration boundary

The GDI target is available to the Wails Windows Preview only through an opt-in StoreConfig v2 profile. The operator must explicitly enable printer.enabled and supply the selected Windows queue, exact driver media form and per-queue orientation/flip settings. DurablePrinter/manifest v3 adds the audit and kernel-lock recovery boundary, and the recovery card supports queue inspection plus operator resolution. A queued job or a missing queue entry is not proof of physical output. StartDocW/EndDoc are synchronous and cannot be forcibly interrupted while a driver call is blocked. This remains prototype software integration, not physical-device certification.

Physical printer model/media acceptance, color calibration, paper feed/cut, paper-out, disconnection and native Ubuntu printer testing remain OPEN. A virtual DS-RX1 queue does not close those hardware gates.


## Durable printer intent and recovery (2026-11-19)

The Windows printer target has an isolated durable wrapper in internal/booth/output/durable_printer.go. The root CLI remains local-only. The Wails Windows Preview now wires an opt-in local-plus-durable-printer coordinator when operator-managed StoreConfig sets printer.enabled=true; demo sessions and local-output retries remain local-only. Physical acceptance is still pending.

- Session manifest v3 adds an append-only PrintAttempts list (maximum 8). Manifest v1 and v2 remain readable; v2 can be upgraded to v3 on first explicit durable print submission when its immutable frame snapshot is verified. Legacy v1 sessions are not upgraded automatically.
- Each attempt records a random attempt ID, queue name, deterministic document name (session ID + attempt ID), rendered-source SHA-256, requested/updated timestamps, status, spooler job ID and error.
- States: submitting (intent saved before calling driver), queued (Windows accepted and returned a job ID), failed (typed definite pre-acceptance failure), uncertain (the job may have reached the spooler or the result could not be persisted).
- Only the latest failed attempt permits a later explicit attempt. Queued, submitting and uncertain block resubmission. Unknown errors are classified uncertain.
- A per-session .print.lock prevents parallel submissions. New Windows submissions hold a version-1 kernel lease; after an abrupt process exit, an exclusive claim proves that the prior handle was released. Read-only discovery never removes the marker; a separate explicit orphan-reconciliation action handles eligible version-1 locks.
- Windows GDI document name is populated with the durable attempt document name so an operator can search it in the Windows queue.
- Wails recovery DTO displays queue/document/job/status using string-safe timestamps. An explicit Inspect Windows queue action performs a read-only EnumJobsW lookup using the exact persisted document/job identity. It has no print-retry or mark-completed action. Local-output recovery remains independent and never re-submits the printer target.

### Durable virtual smoke evidence

On 2026-11-19 a synthetic manifest-v3 session was dispatched through output.Coordinator with LocalProvider + DurablePrinter against the DS-RX1 virtual queue. Result: local save PASS with source-matching SHA-256; durable attempt persisted as queued with attempt ID 5d3abb11e1b8b90a4c6fa7cba7302040, document name PhotoBooth-e3b06bc2e3319b48f25b692647e3a1b2-5d3abb11e1b8b90a4c6fa7cba7302040, spooler job ID 29; the virtual port generated a 1200x1800 JPEG. Queue returned Normal / JobCount 0.

The smoke tool then added exact read-only queue inspection. A second synthetic manifest-v3 session produced spooler job ID 30 and a 1200x1800 JPEG; immediately afterward EnumJobsW returned Found=false because the virtual converter had already removed the job from the queue. This was correctly treated as "not currently listed", not as printed/completed or failed. The smoke inspection completed without error; the new JPEG was removed after verification. The previously retained representative synthetic image and pre-existing files were left alone. No physical paper was produced.

Fault-injection/unit coverage verifies: durable intent exists before the target is called; definite pre-acceptance error permits a later explicit attempt; unclassified error is uncertain and blocks retries; failure to persist a post-acceptance result leaves the on-disk attempt submitting; stale crash lock prevents another submission; schema-v2 snapshot sessions upgrade to v3 while preserving their prior data; recovery discovery reads attempt/lock metadata without mutation.

**Windows Preview opt-in only; not production-certified:** StoreConfig v2 controls the Windows Preview integration. Printer remains disabled by default and settings are not exposed as guest-facing controls; the operator must edit the local profile explicitly. When enabled, a real-camera session runs LocalProvider and DurablePrinter independently. The demo path and local-output retry cannot submit a printer job. Results distinguish local save from Windows spooler acceptance; queued never means physical paper. The Wails recovery panel supports exact queue inspection, printed/not_printed/unknown closure and kernel-verified orphaned-lock reconciliation. There is no automatic print retry or background queue polling. Physical acceptance, driver/media behavior, duplicate policy under real paper handling and production certification remain pending. See ADR 0033.


### Pre-manifest crash-lock identity

The exclusive .print.lock now stores a bounded JSON record with attempt ID, queue, deterministic document name and creation time before manifest intent publication. The recovery scanner validates and surfaces this data. If the process exits between lock creation and manifest update, the Wails recovery card can still run the exact read-only queue inspection using the lock identity. A corrupt lock stays uncertain but has no Inspect action. Test coverage includes lock-only recovery with no PrintAttempt entry.

A final smoke after this refinement passed through DurablePrinter/Coordinator against DS-RX1 virtual queue: job ID 31, attempt ID 983bdd1b9702439ed04666703969e909, manifest queued, local hash matched source, JPEG 1200x1800; EnumJobsW found no current queue entry after conversion. Queue returned Normal / JobCount 0; no physical paper was produced.


## Operator resolution for queued/uncertain printer attempts (2026-11-19)

Manifest v3 now stores append-only print_resolutions separately from print_attempts. The operator can explicitly record printed, not_printed or unknown after a fresh exact-identity Windows queue inspection.

- printed: matching queue job must be absent, and operator must affirm physical paper was observed. This closes the attempt and blocks any further attempt.
- not_printed: matching queue job must be absent, and operator must affirm the printer/output tray was checked and no paper emerged. Only this decision makes a future, separately invoked DurablePrinter.Execute eligible.
- unknown: can be recorded while the job remains listed or is absent. It permanently blocks retry and does not claim success/failure.

The Wails recovery panel exposes read-only Inspect Windows queue and explicit decisions only for persisted manifest attempts without an active .print.lock. It asks for confirmation and a required note. Resolve re-inspects the exact persisted queue/document/job immediately before saving, reloads the manifest and rechecks the lock. It records an append-only resolution and preserves the original PrintAttempt. It never mutates the Windows queue. No automatic or UI print retry was introduced; DurablePrinter remains disconnected from the standard guest dispatcher.

A lock-only crash with a version-1 Windows lease can now be reconciled after a kernel-exclusive claim proves the old handle is no longer held; the API creates one uncertain attempt if the manifest intent was never written. Pre-lease/unversioned, corrupt/partial and unsupported-platform locks remain inspect-only and are never removed based on PID or queue absence.

This is operator workflow groundwork, not physical printer acceptance. Queue absence remains distinct from physical output. Guest printing remains disabled/unwired.


## Windows printer lock owner verification and reconciliation (2026-11-19)

New durable printer submissions hold a version-1 kernel file lease on .print.lock from before manifest intent publication through result persistence. The lease metadata includes attempt ID, queue/document identity, rendered-source SHA-256 and owner PID; PID is informational, not proof of liveness.

Windows read-only recovery can inspect the metadata concurrently, then probes the kernel lease:
- active: another process still holds the lease; reconciliation is refused.
- orphaned: Windows allowed an exclusive claim, indicating the prior handle is no longer held. The recovery API claims again and retains exclusive ownership during the entire operation.
- unverifiable: legacy (lease version 0/omitted), corrupt/partial or unsupported-platform marker. It remains inspect-only.

Reconcile released printer lock verifies the rendered JPEG hash against the lock metadata, then either marks an existing submitting attempt uncertain, preserves an already persisted queued/uncertain/failed state, or creates exactly one uncertain attempt when the crash occurred before the manifest intent. A verified snapshot-backed v2 manifest is upgraded to v3 only when needed. It persists before deleting the marker through the held Windows handle, so a crash between the two operations can be retried idempotently.

This does not inspect or mutate the printer queue and does not retry printing. The operator must inspect the exact queue/document/job after reconciliation. Physical print outcome remains unknown until separately resolved. The workflow is Windows-only; non-Windows runtime claim/reconciliation is not implemented.


## Windows Preview opt-in printer integration and media-form smoke (2026-11-20)

The Windows GDI target is now wired into the Wails Windows Preview behind the operator-managed StoreConfig v2 `printer.enabled` flag. The default remains false. When explicitly enabled for a real-camera session, the Wails preview constructs `Coordinator(LocalProvider, DurablePrinter)`, so local save and printer submission are independent. Demo sessions always use LocalProvider only. The root CLI remains local-only. Local-output retries (normal and recovered) use the dedicated local-only publisher and cannot submit a printer job.

The output result DTO retains one row per target (name/status/job ID/error/duration). The result screen displays LOCAL + PRINTER when applicable and describes queued as Windows spooler acceptance only. It does not claim physical paper. If local save fails while Windows queues a job, the UI makes the independent outcomes clear and offers only the existing local-save recovery. Ambiguous printer submissions remain uncertain and are not retried automatically.

WindowsPrinterOptions now includes MediaForm. The adapter sets DEVMODEW.dmFormName for the current job only, validates the 31 UTF-16 code-unit limit and invokes DocumentPropertiesW to validate the modified DEVMODE. Vendor-private bytes after dmSize are preserved. StoreConfig validates the same length bound. The form name is driver-specific, not a friendly size alias.

Read-only DS-RX1 virtual driver inspection on ShinPc found exact forms including `(6x4)`, `(6x8)` and `(5x7)`. A single synthetic smoke using `media_form="(6x4)"` was accepted by the driver/spooler as job ID 32. Durable attempt was queued, local output hash matched the synthetic source, and the local converter created a 1200x1800 JPEG. Queue inspection after conversion returned Found=false; this only means the job was no longer listed. `physical_print_confirmed=false`. The new JPEG was verified and removed; all pre-existing output files were preserved. The virtual queue returned Normal with no jobs remaining.

Validation for this software step: config/output tests PASS; Wails dispatcher/demo/default/output-message tests PASS; DS-RX1 virtual media-form smoke PASS. Full root/Wails tests, vet, cross-builds and Wails production build are recorded in the 2026-11-20 handoff continuation.

**Still pending:** physical printer/model and media kit selection, paper/color/cut/repeatability/offline/failure/duplicate acceptance, and native Ubuntu printer-driver runtime evaluation. DS-RX1 virtual evidence does not close any of those gates. Keep `printer.enabled=false` in the default StoreConfig.


## Customer result delivery status (2026-12-13)

The Customer Mode result screen now renders per-target outcomes using a deliberately small guest-safe vocabulary. Local storage is shown as saved or needing operator recovery. A printer target is shown as sent to the Windows printer queue, explicitly noting that queue acceptance does not confirm paper output; failed/cancelled/timed-out printer outcomes ask the guest to contact the operator. The screen does not expose local filesystem paths, queue names, spooler job IDs, driver errors or operator recovery actions. Operator Mode retains the detailed printer attempt/reconciliation panel.

The Wails real-camera path already constructs the independent local + durable printer coordinator when the operator explicitly enables the Windows printer profile. Demo and CLI paths remain local-only; default printer configuration remains disabled. Physical paper/media acceptance remains pending.


## LAN session delivery contract (2026-12-13)

ADR [0039](../adr/0039-lan-session-media-delivery-contract.md) now defines the first LAN/self-hosted delivery boundary: local save first; one finalized JPEG per opaque session-scoped token; digest-only token persistence; short expiry/revocation; no directory listing or public grant-management API; opt-in selected-interface binding; and no automatic media deletion. LAN delivery failure is independent from local save and must never trigger recapture/re-render.

This is a contract decision, not an implemented feature. Product owner confirmed two optional paths: (1) direct LAN delivery over HTTP for stores that explicitly accept the trusted/isolated-LAN risk, with no domain or Internet requirement; and (2) an additional PhotoBooth-hosted cloud storage/download service using trusted HTTPS on a shared PhotoBooth domain. A store-owned custom domain is optional, not mandatory. LAN and cloud may be enabled together; local save remains mandatory. The shared cloud domain does not make private LAN addresses reachable or solve LAN DNS. LAN hosting topology, trusted-client/firewall UX and explicit HTTP-risk acknowledgement remain pre-implementation gates. The hosted-cloud service boundary is now defined in [ADR 0040](../adr/0040-photobooth-hosted-cloud-media-service.md): one-time station enrollment, tenant isolation, immutable JPEG upload with digest/idempotency, shared-domain short-lived guest grants, private object storage, quota/hard-stop billing, retention/deletion and durable retry/outbox. Provider, hosting region, exact API schemas and implementation remain future decisions. Runtime remains local-only: no listener, QR endpoint or cloud uploader exists.


## Self-hosted cloud deployment boundary

The optional PhotoBooth cloud service is self-hosted 100% by the project owner. API, database, media storage, workers and backups are under project-owner control; no managed cloud storage/database/SaaS dependency is required. Shops consume the service without operating it. See ADR 0041; exact deployment technologies remain proposed, not selected.


### Self-hosted cloud identity implementation (2026-12-13)

The first identity API slice exists in `cmd/cloud-service` / `internal/cloudservice`: tenant bootstrap and private platform provisioning, account Argon2id authentication, tenant-scoped store management, one-time station pairing, Ed25519 challenge authentication, short-lived digest-only bearer sessions and station revocation. The service defaults to loopback. This is not yet a booth-enabled or public production feature: booth OS key storage, shop account UI, PostgreSQL-backed tenant-isolation/concurrency tests, TLS reverse proxy, media storage and guest download are still pending. See ADR 0040 and ADR 0041.


## Local Save & Export readiness audit (2026-12-13)

### Local Save ? implemented foundation, not yet full product acceptance

Verified in source:
- `internal/booth/output/local.go` publishes the finalized JPEG into a session-scoped output directory. It validates the session ID and source file, validates local storage roots/children, writes to a same-directory temporary file, copies with context cancellation, syncs and closes before publication, and uses no-replace publication for the normal dispatcher path.
- The workflow preserves capture JPEGs and `rendered.jpg` in the session workspace. A local-output failure does not delete those sources or roll back a successful sibling target.
- `internal/booth/output/retry.go` validates the session/capture/render files and retries only the local copy; it rejects symlinks, overlapping roots and overwrites, and does not recapture or rerender.
- Disk-full/quota errors are classified and surfaced with recovery guidance. Fault-injection tests cover create/write/sync/close/rename failures and source preservation.
- The Wails customer flow has already passed a physical B525 capture/edit/local-save journey. A separate UI retry smoke has exercised a controlled output-path failure and save-only recovery.

Not yet proven / remaining local acceptance:
- Full end-to-end local-save acceptance for every supported module combination and both editing-enabled/auto-compose modes after the latest modular changes.
- Restart/crash recovery at each local publication boundary in the actual Wails process, beyond existing targeted recovery tests; hard power-loss durability is not claimed.
- Destination-volume exhaustion and quota behavior on real target filesystems; current evidence is fault injection, not physically filling a disk.
- Operator-visible storage health/free-space warning and an explicit low-disk operational policy are not established by this audit.
- A documented, operator-understandable storage layout and backup/export recovery procedure should be finalized before release.

### Export ? currently only inspection/reveal, not a distinct export workflow

- `OpenPhotoOutputFolder` reveals the saved `photo.jpg` in Windows Explorer and requires Operator Mode.
- `OpenPhotoSessionFolder` opens the session workspace for read-only inspection and requires Operator Mode.
- These operations do not copy an image to a user-selected destination, provide a Save As flow, export multiple selected images, or offer a customer-facing file transfer.
- The finalized output currently produced by this pipeline is JPEG. PNG conversion, selectable export formats, bulk export and destination collision policy are not established as product decisions or implemented capabilities.

Proposed first export slice (requires product-owner confirmation before implementation):
1. Operator-initiated **Export image?** for the finalized JPEG, using a native Save File dialog and a user-selected destination (including removable storage when mounted/available).
2. Copy the already finalized local JPEG; do not recapture, rerender, mutate the source or invoke printer/network targets.
3. Validate the exact source under the configured output root; write to a temporary file in the destination directory and publish without overwriting an existing file unless the operator explicitly confirms replacement.
4. Report export success/failure independently; an export failure never changes the session's Local Save result.
5. Keep customer-to-phone transfer as LAN Delivery, not by exposing filesystem paths or a customer Save As dialog inside kiosk mode.
6. JPEG-only for the first slice. PNG conversion, originals/bulk selection and customer export remain out of scope until explicitly approved.

### Retention boundary

`internal/booth/retention` implements a conservative plan/apply flow. A zero-day policy disables cleanup; enabled cleanup validates distinct local roots, scans only recognized session IDs/layouts, skips unknown/symlinked entries, fingerprints candidates, and requires the exact plan to be rebuilt/confirmed before deletion. This is an explicit operator maintenance action, not automatic post-download cleanup. Retention settings and preview/confirmation remain authoritative; export or LAN token expiry must never delete local files.

### Required exit gates before LAN

- Local Save tests pass for editing ON and OFF, successful and failed target combinations, cancellation, restart recovery and no-overwrite.
- Verify all committed originals, edit recipe/session metadata, rendered output and final local JPEG remain consistent and recoverable.
- Operator can inspect/reveal the final image and session artifacts without exposing paths to Customer Mode.
- Retention dry-run and apply are validated against disposable fixtures; unknown files and unrelated sessions are preserved.
- The approved Export workflow (or explicit decision to defer standalone export) has implementation and acceptance evidence.

LAN implementation must start only after these gates. Cloud work is paused and must not be treated as a dependency for LAN.


### F1 targeted workflow verification ? 2026-12-13

Added explicit end-to-end workflow tests in `internal/booth/workflow/editing_test.go`:
- `TestEditingEnabledFiveCapturesThreeSelectedFinalizeAndSaveLocally`: captures five originals with Output Editing enabled, selects three for a three-slot frame, finalizes the immutable recipe, verifies all five originals remain, verifies `rendered.jpg`, checks manifest quota/recipe/finalized phase, and verifies the final local JPEG exists.
- `TestEditingDisabledAutoComposesAndSavesLocally`: disables Output Editing, captures the complete three-photo quota into the matching three-slot default frame, verifies automatic recipe selection, all originals, rendered artifact, finalized manifest and final local JPEG; compares published JPEG bytes with `rendered.jpg`.

Validation on ShinPc:
- `go test -count=1 ./internal/booth/workflow`: PASS.
- `go test -count=1 ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS (run before adding the two new workflow tests; workflow package was rerun after additions).
- Desktop Wails targeted tests `TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery` and `TestCustomerFlowConfigReflectsEnabledModulesWithoutOperatorLogin` with `-tags webkit2_41`: PASS.
- `go vet ./internal/booth/workflow ./internal/booth/output ./internal/booth/retention`: PASS.
- `git diff --check` on touched code/docs: PASS (only existing LF/CRLF normalization warning for OUTPUT_TARGETS.md).

This closes the targeted software-test gap for the two module branches, not the entire F1 release gate. Manual Wails kiosk acceptance for both module states, real-device restart/power-loss testing, actual low-disk behavior, and retention operator preview/apply acceptance remain open. No hard power-loss or physical disk exhaustion claim is made.

### F1 acceptance update ? 2026-12-13

Product-owner confirmation: the manual Wails kiosk journey for both Output Editing ON and OFF has now been run and works. The two branch-specific workflow tests added in checkpoint 59 remain passing.

Additional validation on ShinPc:
- `go test -count=1 ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS.
- `go vet ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS.
- Desktop Wails retention/recovery tests (`go test -count=1 -tags webkit2_41 -run 'Test.*(Retention|Recovery)' .`): PASS.
- Existing retention tests exercise dry-run non-mutation, exact digest confirmation, stale/changed candidate rejection, recognized-layout-only cleanup, symlink/unknown/incomplete/temp preservation and finalized-session snapshot verification. Wails app tests exercise preview/apply and confirmation guards using test fixtures.
- Existing workflow/Wails recovery tests exercise interrupted-session discovery/resume and output consistency. These are automated restart-recovery simulations; no hard power-loss durability claim is made.

F1 disposition: the requested editing ON/OFF kiosk acceptance is PASS; automated local publication, recovery and retention safeguards are PASS. F1 software/functional scope is accepted and work may proceed to F2. Remaining pre-release operational checks are actual destination-volume exhaustion/quota behavior, hard power-loss testing, and a human visual walkthrough of the retention settings/confirmation UI. These are explicitly residual operational acceptance, not claimed as passed. Physical printer acceptance remains independent and pending.

### F2 implementation foundation ? 2026-12-13

A first backend slice has been added, but F2 is not complete or accepted:
- `internal/booth/output.ExportJPEG` copies an existing finalized JPEG only, validates source/destination and JPEG extension, preserves the local source, checks cancellation, writes and syncs a same-directory temporary file, then atomically publishes with no-replace hard-link semantics.
- The Wails `ExportPhoto` method is Operator-only, validates the finalized session output, opens a native Save dialog and delegates to the export helper. A path-injected helper supports deterministic tests.
- Tests cover byte-identical export, source preservation, no-overwrite, source alias rejection, invalid extension, cancellation and missing/invalid session.

Important compatibility limitation discovered: atomic hard-link publication is not supported by every removable filesystem (notably some FAT/exFAT configurations). The current helper fails safely on unsupported filesystems rather than falling back to a non-atomic or overwrite-prone rename. Therefore removable-media compatibility is NOT yet accepted. A filesystem-independent no-replace publication strategy (or an explicitly approved alternative) and an Operator Mode UI entry point are still required. No PNG, bulk or original-capture export is included.

Validation on ShinPc:
- `go test -count=1 ./internal/booth/output`: PASS.
- `go test -count=1 ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS.
- Desktop `go vet .`: PASS.
- Desktop targeted tests including `TestExportPhotoToPath`, customer editing/recovery and retention/recovery (`-tags webkit2_41`): PASS.
- `go vet` for output/retention/workflow: PASS.

Next F2 tasks: design and test atomic no-replace publication on Windows and Ubuntu for common removable filesystems; add an Operator Mode UI action that selects a completed session and invokes Export; run native-dialog/manual acceptance with a removable drive; verify cancellation, existing-name collision and unplug/failure behavior. Keep F2 open until those gates pass.

## F2 implementation update - 2026-12-13 (supersedes earlier F2 foundation notes)

The current working tree now contains the next F2 implementation slice:
- `internal/booth/output.ExportJPEG` writes and syncs a temporary file in the destination directory, then calls a platform-specific no-replace publisher.
- Windows uses `MoveFile` for same-directory publication without replacing an existing target. Linux uses `renameat2(RENAME_NOREPLACE)`. Other platforms retain a conservative hard-link fallback.
- Operator Settings contains an Export saved photos panel with refreshable session selection. The list exposes session IDs, saved timestamps and file sizes, not filesystem paths. Both listing and export APIs enforce Operator Mode.
- The native Save dialog copies the already-finalized JPEG only. Cancellation is a no-op; export does not mutate local session state or Local Save status.

Validation on ShinPc (Windows): root full tests PASS; desktop Wails full tests PASS; root and desktop `go vet` PASS; frontend production build PASS; Windows desktop compile PASS; Linux/amd64 output-test cross-compile PASS (compile only, not runtime acceptance); `git diff --check` PASS after generated `models.ts` whitespace cleanup.

F2 remains OPEN. Windows removable-media runtime behavior and Linux FAT/exFAT runtime compatibility have not been manually verified. No physical removable drive was available in the inspected environment. Native Save-dialog cancellation, existing-name collision, unplug/failure recovery and visual Operator Mode acceptance still require a manual kiosk test. Do not claim USB acceptance or F2 completion. Keep F3 LAN and Cloud paused until F2 is accepted.
## F2 checkpoint and current delivery boundary — 2026-12-13

The current working tree contains the Operator-only standalone JPEG Export implementation. Operator Settings can list finalized local JPEG sessions and invoke a native Save dialog. Export copies the already-finalized JPEG, uses platform-specific no-replace publication, and does not mutate Local Save or session artifacts. Both listing and export APIs require Operator Mode.

Customer Mode intentionally has no standalone Export panel or arbitrary destination picker. This is the approved F2/F3 boundary, not a missing permission or UI regression. Customer-to-phone delivery belongs to F3 LAN Delivery: after local publication, the customer should receive a session-scoped QR/link to download only their finalized JPEG. Do not expose operator filesystem paths, session browsing or native Save dialogs to customers.

Validation on ShinPc (Windows): root go test -count=1 ./... PASS; root go vet ./... PASS; desktop Wails go test -count=1 -tags webkit2_41 ./... PASS; desktop Wails go vet -tags webkit2_41 ./... PASS; frontend npm run build PASS; Windows desktop go build -tags webkit2_41 PASS; git diff --check PASS after removing trailing whitespace in generated Wails models.ts. Linux/amd64 output test cross-compilation was previously verified, but it is not Linux runtime acceptance.

F2 remains OPEN pending manual kiosk/native Save dialog acceptance, cancellation, existing-target collision, removable-media write on Windows and Ubuntu FAT/exFAT, and unplug/failure behavior. Keep F3 LAN implementation paused until F2 acceptance. F1 Local Save software/functional scope remains accepted; physical printer acceptance and hard power-loss/actual disk-exhaustion checks remain separate pre-release operational items.
### F2 Operator Export manual test update and F3 backend start - 2026-12-16

The product owner manually tested Export from Operator Mode on the Windows kiosk and confirmed the exported image file is created normally and opens as an image. The primary Export happy path is accepted on this environment. This does not establish removable-media or Ubuntu FAT/exFAT compatibility; cancellation, existing-target collision and unplug/failure remain separate edge acceptance.

F3 backend foundation is now present in `internal/booth/delivery`: 256-bit opaque guest token generation, digest-only token persistence, one finalized JPEG per grant, 15-minute default / 24-hour maximum expiry, persistent revocation, three-download limit, JPEG digest/size verification, exact attachment streaming, trusted-subnet filtering, bounded concurrency/rate limits and explicit private-address listener binding. Unauthorized-subnet clients receive generic 404. Delivery tests/vet pass.

Not yet integrated: operator network-interface/subnet selection, HTTP risk acknowledgement, Windows/Linux firewall setup, Wails listener lifecycle, finalized-session resolver, customer QR/link UI and mobile-device acceptance. `media_delivery.mode` remains local; no listener or guest QR is active. F3 is only at backend-foundation stage. Keep Cloud paused.

### F3 topology and interface-discovery update — 2026-12-17

The first LAN release will be station-hosted on the booth computer; a separate store LAN node is deferred to avoid extra hardware and deployment complexity. This remains conditional on bounded-resource/kiosk-soak acceptance. LAN stays disabled by default and Local Save remains the mandatory first target.

The first discovery API lists active non-loopback private IPv4 interface candidates and their derived CIDRs. It is Operator-only and read-only: no listener, firewall rule or delivery mode is enabled. Generic discovery may include virtual adapters, so the Operator must explicitly select and confirm the intended guest network. Next work is the Operator selection/risk-acknowledgement UI, persisted policy, narrow platform firewall integration, and listener lifecycle. No customer QR is available yet.

### F3 Operator LAN network configuration — 2026-12-17

Operator Settings now expose active private IPv4 candidates and allow saving one booth interface/address/trusted subnet after explicit HTTP risk acknowledgement. The backend revalidates the current interface and subnet before saving; config validation rejects incomplete or public/mismatched selections. This is only a saved policy. LAN mode remains `local`; no port, firewall rule, listener, grant or Customer QR is created. Manual kiosk UI and restart-persistence acceptance remains pending.

The UI restores HTTP acknowledgement only when interface index, name, address and subnet still match the current network. Selecting a different network requires a fresh acknowledgement. Native Windows UI Automation verified saving and reloading the settings across a kiosk process restart and confirmed the controls are hidden from customers. The LAN service requires scoped firewall success before binding and has rollback and stop-order coverage using an injected firewall adapter. [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md)

### F3 scoped firewall and Operator listener controls

Live scope and cleanup tests passed on Windows Defender Firewall and Ubuntu 24.04 UFW/netfilter in an isolated WSL2 network namespace. Operator Settings can explicitly start and stop the listener for the current process on the saved private IPv4 address with TCP port 8765. Starting requires OS permission to manage the scoped rule. Normal startup stays local-only. Guest grants, links, QR codes and native Ubuntu kiosk acceptance remain open. [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md)

### F3 session-scoped guest QR

With the LAN listener explicitly running, the customer result screen shows a QR after successful Local Save. The grant can retrieve only the finalized JPEG for that session and expires after 15 minutes or three downloads. The listener verifies the finalized session manifest and the bytes bound to the grant. The QR disappears from the kiosk on expiry or when the customer leaves the result. LAN failures are independent of Local Save. Windows LAN downloads passed on iPhone Camera/Safari. Android is deferred and native Ubuntu kiosk acceptance remains open. [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md)
