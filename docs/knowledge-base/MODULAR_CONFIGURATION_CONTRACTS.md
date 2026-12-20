# Modular Operation — Phase B Configuration & Module Contracts

**Status:** StoreConfig v3 and pure workflow profile-readiness resolver are implemented/tested in the current working tree; runtime observation wiring, preflight enforcement and modular session snapshot remain pending.
**Date:** 2026-12-10
**Baseline:** StoreConfig schema v3; session Manifest v3; Go local-first modular monolith.
**Authority:** MODULAR_OPERATION_PLAN.md and the accepted Phase A audit. This document records the intended v3 semantics and tracks implementation gaps. It does not select payment, cloud, video or accessory providers.

## 1. Phase B scope and decisions

Phase B defines the configuration boundary required by the four-module workflow:

1. Payment — not-required/required policy and a provider-neutral verifier reference.
2. Photo Session — duration, still-photo quota, trigger sources and optional recording policy.
3. Output Editing — customer-visible frame/filter allowlists and selection limits.
4. Save / Export — mandatory local output plus independent optional cloud/printer targets.

It also defines safe migration from schema v1/v2 and the immutable effective profile snapshot recorded per session.

**No implementation starts from an unavailable provider.** This phase does not implement payment, webhook handling, cloud upload, QR download, accessory drivers, video recording, customer editor or new customer screens.

### 1.1 Contract invariants

- Operator station profile is authoritative. Customer commands cannot mutate station configuration.
- enabled=false means the module is not part of the customer journey. locked=true means the module remains enabled but its customer-selectable choices are fixed to the Operator's configured defaults. Operator may change the profile in Operator Mode.
- Photo Session is mandatory for a photobooth profile; Save / Export is mandatory and local save cannot be disabled.
- Payment disabled means not_required, not a claim that a payment provider exists. required is valid only when a selected verifier is configured and passes readiness checks.
- A configured QR is display content only. It never authorizes payment.
- Cloud and printer are independent optional targets. A failed optional target cannot invalidate committed local output.
- Effective configuration is validated before payment/camera initialization and copied into a session snapshot. Editing station settings later affects only the next session.
- Secrets and private signing credentials never belong in StoreConfig, session manifests or customer-facing APIs.

## 2. Proposed StoreConfig v3 shape

The following is a conceptual JSON contract. Exact Go names can follow the existing package conventions, but the JSON semantics and validation rules should remain stable.

~~~json
{
  "schema_version": 3,
  "camera": {"provider": "windowsmf", "device": "", "width": 1280, "height": 720, "fps": 30},
  "capture": {
    "shots": 3,
    "countdown": "3s",
    "interval": "1s",
    "session_duration": "60s",
    "trigger_sources": ["touch", "mouse"],
    "video": {"enabled": false}
  },
  "frame": {
    "config_path": "frames/photo-strip-v1.json",
    "allowed_packages": [],
    "default_package": "",
    "allowed_filter_presets": [],
    "default_filter_preset": ""
  },
  "storage": {"sessions_dir": "data/sessions", "output_dir": "data/output"},
  "media_delivery": {"mode": "local"},
  "payment": {
    "mode": "not_required",
    "qr": {"enabled": false, "payload": "", "label": ""},
    "verifier": {"provider": "none", "endpoint_ref": ""}
  },
  "printer": {
    "enabled": false, "queue_name": "", "media_form": "",
    "orientation": "portrait", "transform": {"flip_vertical": false}
  },
  "modules": {
    "payment": {"enabled": false, "locked": true},
    "photo_session": {"enabled": true, "locked": true},
    "output_editing": {"enabled": true, "locked": false},
    "save_export": {"enabled": true, "locked": true}
  },
  "export": {
    "local": {"enabled": true},
    "cloud": {"enabled": false, "provider": "none", "target_ref": ""},
    "printer": {"enabled": false}
  }
}
~~~

This is a design example, not a production-ready config. Empty allowlists/default references mean not configured, not wildcard access. The example does not imply that Windows camera, cloud or printer hardware has passed acceptance.

### 2.1 Module control semantics

| Field | Meaning | Validation |
|---|---|---|
| enabled | Include the module in the resolved customer journey. | Photo Session and Save / Export must be enabled. Payment is enabled iff policy is required. Editing is required for the first modular target. |
| locked | Keep the module enabled but prevent customer variation of its choices; use Operator defaults. | Does not lock Operator Mode or prevent an authorized Operator from changing station configuration. |
| module absent in v1/v2 | Legacy profile has no module flags. | Migration supplies documented safe defaults; it must not infer an optional provider. |

### 2.2 Keep existing configuration sections

Do not create parallel copies of camera, storage, frame path, printer queue or local media-delivery values. Existing v2 sections remain canonical and are extended only where required:

- camera: retain provider/device/resolution/FPS.
- capture: retain shots/countdown/interval; add session duration, trigger-source allowlist and optional video policy. In the timed engine, shots is the maximum successful still-photo quota, not an automatic fixed-count sequence.
- frame: retain config_path; add installed/allowed package IDs and filter-preset IDs/defaults. IDs must resolve to validated local package metadata.
- storage: retain local session/output roots and retention settings.
- media_delivery: retain local-only mode until a real cloud provider contract is selected.
- payment: replace v2 disabled semantic with explicit not_required / required; add QR presentation and verifier reference as separate concerns.
- printer: retain the current queue/media/orientation/transform contract. Do not duplicate printer details under export; export only controls target enablement/reference.

## 3. Proposed module contracts

### 3.1 Payment

Configuration:
- mode: not_required or required.
- qr: optional Operator-configured display payload and label; no authorization semantics.
- verifier.provider: none until a real provider is selected; otherwise a registered adapter identifier.
- verifier.endpoint_ref: non-secret reference to separately protected endpoint/credential configuration.

Runtime boundary:
- Payment creates/resumes a stable attempt correlated to a session intent.
- It returns display instructions and pending/authorized/declined/expired/cancelled/unknown status.
- Only a trusted verifier can produce authorization. Provider authenticity, amount, currency, reference, session/attempt identity and idempotency are checked before the state transition.
- API retry bounds and webhook timeout are provider policy/runtime configuration, not UI timers.
- A required profile with provider=none, missing endpoint reference or failed readiness is invalid before the guest can start a paid session.
- not_required remains usable offline. QR may be configured for display only, but it must not imply that the session is paid.

Not in this phase: choosing provider, retry numbers, webhook route, payment amount/currency model, local management service protocol or refund behavior. The cancellation rule 62–68 wording gap remains explicit; do not encode a guessed cancellation enum.

### 3.2 Photo Session

Configuration:
- session_duration: positive bounded duration for the active capture window.
- shots: maximum number of successfully committed still captures. Reaching it disables still triggers only; it does not end the session.
- trigger_sources: non-empty subset of touch, mouse and registered accessory adapter IDs. Unknown IDs are rejected.
- countdown / interval: retain only where the future capture UX uses them; the timed engine must not automatically take a fixed sequence merely because these fields exist.
- video.enabled: false by default. True is valid only if the resolved camera/provider capability advertises a validated recording implementation and resource policy.

Runtime boundary:
- Camera initialization and readiness happen before the session timer starts.
- One Go trigger command handles all input adapters; it serializes reservation, capture and commit, and deduplicates command IDs.
- Failed capture does not consume a successful-shot quota.
- Timer expiry or customer-confirmed early end finalizes the active session. Shot quota does not.
- If enabled and supported, one recording spans the active session and is finalized at session end. Camera preview/still capture remain active when recording is off.
- Operator has no separate early-end command under the accepted customer-flow rule.

### 3.3 Output Editing

Configuration:
- allowed_packages: explicit allowlist of installed, validated frame package IDs.
- default_package: one ID from that allowlist.
- allowed_filter_presets: explicit allowlist of registered, versioned filter preset IDs; empty means no filters offered, not all filters.
- default_filter_preset: optional ID from the allowlist.
- Selection bounds define the minimum/maximum number of successful captures the customer may select. The contract permits one or more and must not assume a fixed frame slot count.

Runtime boundary:
- Gallery API returns only successful immutable captures belonging to the active session.
- One chosen frame package/version applies to the selected photo set. Its validated slot layout controls count and per-slot dimensions.
- Customer may choose only allowlisted presets. A locked Editing module applies configured defaults without exposing customer choice.
- Preview and final render consume the same immutable edit recipe. Originals are never modified in place.
- A package/preset changed after session start does not alter the frozen session recipe.

### 3.4 Save / Export

Configuration:
- Local output is always enabled and remains the durable baseline.
- Cloud target is disabled until provider, target identity, auth, retention/deletion, consent and token policies are selected and implemented.
- Printer target references existing Operator-managed printer settings. The target is disabled unless the queue is configured and the software path is supported.
- Customers cannot enable/disable cloud or printer per session.

Runtime boundary:
- Rendered artifacts are committed locally before optional targets are dispatched.
- Each target has its own state and attempt identity. Retry is target-specific and never repeats capture/render or a successful target.
- Cloud delivery QR is shown only after upload and short-lived session-scoped token creation both succeed.
- Printer queue acceptance means queued, not physically printed. Unknown outcomes require reconciliation, not blind retry.
- Optional target failures result in partial success while preserving local output.

## 4. Validation and dependency resolution

Validate the complete station profile before accepting a session:

1. Schema version is supported and every section is strictly decoded; unknown fields remain errors.
2. Mandatory modules (Photo Session, Editing for the first modular release, Save / Export) are enabled.
3. Payment module enablement and policy agree: disabled ↔ not_required; enabled ↔ required. Required payment has a registered verifier and readiness succeeds.
4. QR payload is display-only and cannot satisfy verifier readiness.
5. Duration is positive and representable as a Go time.Duration. A product-level maximum is not defined yet and must be agreed before timed-session runtime rollout; still quota remains within supported storage/resource limits.
6. Trigger sources are known and at least one supported source remains after capability resolution.
7. Video enabled requires validated recording capability and bounded resource policy; otherwise reject, never silently switch it off.
8. Frame/filter defaults belong to their explicit allowlists and resolve to installed, validated versions.
9. Local export is enabled. Cloud/printer enabled only when their providers/configurations are registered and ready.
10. Resolved capabilities are checked against selected OS, camera and printer. A provider compiled into the binary does not itself prove runtime support on this machine.
11. No credentials, webhook secrets, tokens or private keys appear in ordinary StoreConfig.
12. Save validates the same invariants as Load; no invalid profile can be persisted through the Operator API.

Fail-closed examples:
- Required payment + no verifier → reject profile before payment/camera.
- Video enabled + unsupported camera → reject profile; do not silently run photo-only.
- Cloud enabled + no cloud adapter → reject profile; do not silently claim local-only export fulfills it.
- Printer enabled + no supported configured queue → reject profile or mark target unavailable during explicit Operator readiness; never claim printed.
- Unknown trigger/preset/package ID → reject profile; do not broaden to all sources/presets.

## 5. Migration contract: schema v1/v2 → v3

Current implementation supports schema v1 and v2, with v1 migrated in memory to v2. Schema v2 is the current persisted format. v3 migration must preserve existing strict JSON behavior, safe defaults, relative-path semantics, size limits and atomic Save behavior.

### 5.1 Migration rules

| Source field / state | v1 → v3 | v2 → v3 |
|---|---|---|
| Camera | Preserve values; inherit current safe defaults for omitted fields. | Preserve values. |
| Capture shots/countdown/interval | Preserve; shots becomes future still-photo quota when timed engine is active. | Preserve; same meaning transition documented. |
| Frame config path | Preserve and resolve relative to config directory. | Preserve and resolve relative to config directory. |
| Storage roots/retention | Preserve and validate local paths. | Preserve and validate local paths. |
| Media delivery | Map to local; no cloud target is inferred. | Preserve local; reject unsupported modes. |
| Payment mode disabled | Map to not_required; no verifier/provider is inferred. | Map to not_required; no verifier/provider is inferred. |
| Printer | Apply current disabled/portrait safe defaults because v1 has no printer section. | Preserve existing queue/media/orientation/transform values. |
| Module controls | Apply initial profile defaults explicitly; Photo Session, Editing and Save / Export enabled; Payment disabled. | Same defaults. |
| Session duration/triggers/video | Supply bounded default duration, supported local triggers and video disabled. | Same defaults. |
| Editing allowlists | Use installed/validated frame as sole default only if safely resolvable; otherwise require Operator setup before guest sessions. Filters default to none. | Same. |
| Export targets | Local enabled; cloud disabled; printer target follows existing v2 printer enablement only if adapter remains supported. | Same. |

Migration is deterministic and in-memory during Load, consistent with current behavior. Load must not rewrite the source file. An explicit successful Save writes schema v3 atomically. Preserve a recovery path before operator-initiated replacement; do not silently rewrite or discard the source during startup.

### 5.2 Migration acceptance cases

- v1 minimal config migrates to v3 with safe defaults and no paid/cloud/video capability.
- v1 containing printer fields remains rejected as today; v1 cannot smuggle v2 fields.
- v2 with printer disabled preserves queue-independent safe defaults.
- v2 with printer enabled preserves exact queue/media/orientation/transform.
- v1/v2 unsupported payment/media-delivery modes remain rejected; never map them to free/local.
- Unknown fields, wrong types, multiple JSON documents, oversized config and unsupported schema versions remain rejected.
- Relative frame/session/output paths resolve against config directory and remain portable on Save.
- Save→Load round trip preserves the effective profile.
- Failed validation or failed atomic Save leaves previous config intact.
- A migration that cannot resolve required default frame/provider blocks guest start and directs Operator to setup; it does not silently pick an arbitrary frame.

## 6. Session snapshot and manifest evolution

Current session manifest is schema v3 and already stores a run-config fingerprint, config schema version, camera parameters, capture settings, media/payment modes, frame snapshot metadata and printer attempts/resolutions. Extend this deliberately rather than adding an unbounded copy of StoreConfig.

Proposed manifest additions:

| Field group | Required content |
|---|---|
| Snapshot identity | Snapshot schema version, station profile revision, effective-config fingerprint and snapshot creation time. |
| Module resolution | Enabled/locked flags and resolved capability IDs/versions for all four modules. |
| Session policy | Active duration, start/deadline/end timestamps, termination reason, still-photo quota and committed count, trigger-source policy, recording enabled/capability. |
| Payment reference | Payment mode and opaque attempt/provider transaction references/status/timestamps; never credentials or webhook signing material. |
| Editing recipe | Selected original capture IDs, frame package ID/version/hash, slot mapping/dimensions, filter preset IDs/versions and recipe digest. |
| Artifact catalog | Immutable original/derived artifact IDs, relative paths, media type, size, hash and validation/finalization status. |
| Export targets | Local/cloud/printer target snapshot and independent attempt IDs/status/timestamps/error classification/reconciliation reference. |

Manifest invariants:
- Snapshot is immutable after session initialization; lifecycle/attempt records update only their controlled state.
- Never store private credentials or reusable cloud download tokens in the manifest.
- Paths are relative to the session root or validated by existing safe-path rules; never trust customer-supplied paths.
- Existing manifest v1/v2/v3 recovery remains readable. New fields are optional for legacy sessions; new sessions write the next manifest version only after migration/recovery tests pass.
- Preserve durable printer intent, append-only print resolution, no-overwrite output and recovery semantics.
- A legacy session without new snapshot fields remains recoverable under its original fixed-count policy; do not fabricate a timed-session snapshot.

## 7. Package boundaries and Go ownership

| Package boundary | Owns | Must not own |
|---|---|---|
| config | StoreConfig v3 decode/migrate/validate/save and capability-independent schema. | Provider I/O, session state, secrets. |
| workflow | Preflight, effective profile resolution, immutable snapshot creation and module orchestration. | UI presentation or provider-specific payment logic. |
| payment | Payment policy, attempt lifecycle and verifier adapter interface. | Camera lifecycle or customer UI. |
| session | Session identity, immutable snapshot, lifecycle/manifest and recovery. | Operator profile editing. |
| camera / input | Camera readiness, capability reporting and normalized trigger events. | Payment decisions or shot-quota policy. |
| render / framepackage | Safe package/preset resolution and deterministic composition. | Mutation of original captures. |
| output | Local/cloud/printer target dispatch, per-target attempts and recovery. | Re-running capture/render on target retry. |
| Wails bridge | Authenticated commands and DTOs for customer/operator presentation. | Authoritative state transitions or secrets. |

Keep the accepted local-first modular monolith. Interfaces belong at actual hardware/network boundaries; do not create an interface for every struct or introduce a plugin framework.

## 8. Phase B implementation sequence

1. Confirm this contract and the locked semantics; resolve any ambiguous rule 62–68 behavior before implementing cancellation/error policy.
2. Add schema-v3 types and pure validation tests without changing Wails UI.
3. Add deterministic v1/v2 → v3 migration tests and round-trip tests. Preserve old config fixtures.
4. Add effective capability resolution as a pure Go service. It reports ready/unavailable reasons and performs no provider side effects.
5. Extend session snapshot/manifest schema and backward-compatible recovery tests.
6. Add workflow preflight to reject invalid profiles before payment/camera initialization.
7. Expose read-only resolved capability/status DTOs to Operator Mode; do not expose unsupported settings as active controls.
8. Run root Go tests, Wails Go tests and frontend build; perform migration tests against copies of real v1/v2 config fixtures.

### Phase B exit gate

- v1 and v2 configs migrate deterministically to v3 and preserve all existing supported behavior.
- Invalid/unsupported required capabilities fail before payment/camera; no silent downgrade.
- Station settings changed in Operator Mode affect only the next session.
- New sessions persist an immutable effective profile snapshot; old sessions remain recoverable.
- Payment, Photo Session, Editing and Save / Export contracts have explicit validation and test coverage.
- No customer-facing UI advertises a provider/capability that has not been implemented and accepted.

## 9. Open decisions intentionally not guessed

- First payment verifier/provider, local-vs-cloud endpoint deployment, API polling/webhook strategy, retry/backoff numbers and timeout values.
- Amount/currency source and whether a local management service owns payment references.
- Exact frame package ID/version/hash schema and flexible slot rendering constraints.
- First supported filter preset registry and image-processing implementation.
- Accessory device IDs/protocols and duplicate-event guarantees.
- Video codec/container, max duration/size, hardware capability and resource limits.
- Self-hosted cloud API, authentication, token expiry/revocation, consent and retention/deletion policy.
- Exact rule text and intended configurable behavior for cancellation/error rules 62–68.

These remain technical/source dependencies. No provider, protocol, timeout value, codec or cancellation enum is invented by this design.
## 10. Implementation audit — 2026-12-10

The current working tree already contains a substantial StoreConfig v3 implementation. This section distinguishes what exists from the remaining Phase B work; it does not imply that the entire modular workflow is implemented.

### Implemented in the current working tree

- StoreConfig schema v3 types for camera, capture/session duration, trigger allowlist, video flag, frame/filter allowlists, storage, media delivery, payment QR/verifier references, module enabled/locked flags, printer and independent export switches.
- Safe defaults: not-required payment, Payment disabled, Photo Session/Editing/Save-Export enabled, local export enabled, cloud/printer export disabled, video disabled and touch/mouse triggers.
- Strict JSON loading, unknown-field rejection, size/version checks, one-document enforcement and rejection of v3-only fields in legacy v1/v2 files.
- In-memory v1/v2 migration to v3; v2 printer settings are preserved and mapped to the printer export switch. Load does not rewrite the source. Explicit Save persists v3.
- Validation that currently supported payment is only not_required, video/cloud are unavailable, local export remains enabled, printer export requires configured printer settings, trigger IDs are supported, and frame/filter identifiers/defaults obey allowlist constraints.
- Config tests for defaults, v2 migration, unsupported capabilities, legacy-field rejection and the canonical v3 example.
- STORE_CONFIG.md documents the current schema and sample configuration.

### Verification performed on ShinPc

- `go test -count=1 ./internal/booth/config` — PASS after removing a duplicate declaration of `TestCanonicalStoreConfigV3ExampleLoads` from `config_test.go`. The retained test uses the correct relative path to `examples/store-config-v3.json`.
- `go test -count=1 ./...` — PASS.
- `go test -count=1 -tags webkit2_41 ./...` in `apps/desktop-player` — PASS.
- `npm run build` in `apps/desktop-player/frontend` — PASS (Vite production build).
- `git diff --check` — PASS; Git emitted only LF/CRLF working-copy conversion warnings.

### Remaining Phase B gaps

- The pure resolver exists in `internal/booth/workflow/profile.go`; runtime observation wiring and invocation before customer-session side effects are still pending.
- Module `locked` is represented in the resolved profile and determines whether the customer can choose frame/filter options. Enforcement at the actual customer command/API boundary remains pending.
- The resolver blocks missing/unverified default frame packages and requires explicit verification of the legacy frame fallback. It is not yet invoked by the Wails customer flow.
- Session duration is parsed through a typed accessor and checked positive. No product-defined upper bound exists; do not invent one. Agree and document a maximum before timed-session runtime rollout.
- StoreConfig v3 is not yet frozen into a new immutable modular session snapshot. Existing manifest v3/recovery behavior must remain compatible while this is designed and tested.
- The schema's `Payment.required` and verifier references are represented, but validation currently rejects required payment until a trusted verifier is implemented. This is intentional fail-closed behavior, not provider support.
- Cloud export and video recording remain unavailable. Printer configuration and queue software integration do not establish physical printer acceptance.

**Phase B status:** StoreConfig v3 schema/migration/validation and a pure profile-readiness resolver are implemented and tested. Runtime observation wiring, preflight enforcement and immutable modular session snapshot remain open. Legacy frame fallback is accepted only when explicitly verified; otherwise Operator setup is required. No product-level session-duration maximum has been selected.

## 11. Capability resolver implementation — 2026-12-10

Added `internal/booth/workflow/profile.go` and `profile_test.go` as a pure, side-effect-free profile resolver.

Resolver inputs are the validated StoreConfig plus observed runtime facts supplied by the caller: selected camera provider/capabilities, available trigger sources, verified legacy-frame status/slot count, installed verified frame package metadata, supported filter IDs, local storage readiness, optional cloud/printer readiness, trusted payment verifier readiness and recording capability.

Resolver outputs include readiness and actionable problems, resolved session duration and still quota, supported trigger intersection, resolved default frame, default filter, module-lock-derived customer-choice flags and enabled output/payment/video policies. It does not open hardware, access disk/network, call a provider or mutate station settings.

Fail-closed behavior covered by tests:
- no still-capture capability, provider mismatch or explicitly unsupported camera resolution blocks readiness;
- no configured trigger source available blocks readiness;
- local storage not ready blocks readiness; enabled cloud/printer/payment/video features require their corresponding observed readiness;
- an empty frame-package allowlist never means wildcard: a legacy frame is accepted only when the caller explicitly reports the configured legacy frame was verified and supplies a positive slot count;
- when packages are allowlisted, every selectable package must be installed and verified, and the default package must resolve; no silent fallback to legacy;
- locked Editing requires an explicit default filter when filters are allowlisted and hides customer frame/filter choices.

Session duration policy: the product owner has not defined a maximum. The config accessor now returns a validated positive `time.Duration`; it does not invent a product cap. Go's parser rejects values outside its representable duration range. A product-level maximum remains an explicit decision before timed-session runtime rollout.

Important integration boundary: the resolver is not yet wired into Wails startup/customer-session preflight. Callers must construct observations from actual verified providers and the frame package manager; do not pass optimistic booleans. The next implementation slice is to build that observation adapter and invoke readiness before guest session/payment/camera side effects.

Verification: `go test -count=1 ./internal/booth/config ./internal/booth/workflow` PASS; `go test -count=1 ./...` PASS on ShinPc. Wails/frontend validation is being run separately for this change.


## 12. Runtime capability observation and customer preflight — 2026-12-10

Added `apps/desktop-player/profile_readiness.go` and its tests. The desktop player now builds observed capabilities from actual local runtime facts before starting a new customer/demo session:

- Camera: creates the configured recovery-wrapped provider, performs a bounded Open/Info/Close probe, and uses the provider's reported capabilities. It does not reuse the probe instance for capture; the workflow creates its own provider for the actual session.
- Demo mode: probes the synthetic fake camera against its 640x480 effective camera profile, independent of the real station camera selection.
- Legacy frame: validates the configured JSON through the production renderer and confirms the file is a regular file.
- Installed frame packages: calls `framepackage.Manager.List`, which re-verifies installed packages, then passes verified package ID/version/path/slot metadata to the pure resolver.
- Storage: checks both configured local roots against local-storage policy and verifies that each currently exists as a directory. This is an accessibility/readiness preflight, not a guarantee of future free space or write success; the output provider still performs its own checks at publication time.
- Trigger sources: current customer UI pointer interaction advertises touch and mouse.
- Filters, cloud, printer, trusted payment verifier and video: currently unavailable integrations are explicitly reported unavailable, not inferred from config.

New-session startup reserves the station settings/package mutation gate while observation runs, then refuses to create a session if the profile is not Ready. The observed profile is resolved before session ID/token allocation and before the workflow creates the session workspace or begins payment/capture. The workflow still performs its own authoritative checks and I/O.

Tests added in `apps/desktop-player/profile_readiness_test.go` for a ready synthetic provider + verified legacy frame + local roots, missing legacy frame, and demo camera capability selection. Existing demo end-to-end test now creates its injected storage roots before startup preflight.

Verification on ShinPc:
- `go test -count=1 ./internal/booth/config ./internal/booth/workflow` PASS.
- `go test -count=1 -tags webkit2_41 ./...` in `apps/desktop-player` PASS.
- Root `go test -count=1 ./...` PASS.
- `git diff --check` PASS (LF/CRLF working-copy warnings only).

Remaining limitations: the resolver is invoked on new-session startup, but its resolved values are not yet persisted as a complete immutable modular profile snapshot in the session manifest. The runner still consumes the existing workflow config. Resume/recovery sessions intentionally retain their historical manifest policy and do not run new-session preflight. Customer command-level module lock enforcement and timed-session engine remain pending.

## 13. Frame slot policy clarification — 2026-12-10

Owner decision: a secondary customer-selectable frame package may define a slot count different from the default frame.

- The default frame must continue to have exactly `Capture.Shots` slots, because it is the initial resolved frame for the session.
- Every allowlisted secondary frame must still be installed and verified by the package manager, but its slot count is not constrained to the default frame's slot count.
- Selecting a secondary frame is a presentation/layout choice; it does not change the still-photo capture quota. The selected package's own slot count governs its layout and how captured photos are placed. Any mismatch between available captured photos and frame slots must be handled explicitly by the editing/rendering contract; it must not silently alter the number of photos captured.
- Customer frame choice remains subject to the Output Editing module lock and allowlist policy.

Added regression test `TestResolveProfileAllowsSecondaryFrameWithDifferentSlotCount`. It verifies a 3-shot default frame and a verified 5-slot secondary frame resolve as Ready while customer frame choice remains enabled when editing is unlocked.

Verification: `go test -count=1 ./internal/booth/workflow` PASS; root `go test -count=1 ./...` PASS.

This is a policy clarification only. It does not yet implement the immutable session profile snapshot or change rendering behavior for a selected secondary frame.

## 14. Immutable modular session profile snapshot — 2026-12-10

Implemented a version-4 session manifest envelope for new desktop sessions that have a resolved modular profile. Existing version-1, version-2 and version-3 manifests remain readable; legacy workflows that do not provide a modular profile continue to create version-3 manifests. Existing printer attempt/resolution state remains supported by both version 3 and version 4.

The version-4 `profile_snapshot` captures:
- Four module enabled/locked policies.
- Photo Session duration, still-photo quota, countdown, interval, resolved trigger sources and video-enabled policy.
- Observed camera provider/capabilities plus configured device, resolution and FPS.
- Legacy frame definition digest, or the managed frame default ID plus allowlisted package IDs, exact versions, definition paths, SHA-256 digests and each package's own slot count.
- Editing default/allowlisted filter presets and currently supported filters.
- Payment enabled/required/mode and verifier provider/endpoint reference. QR payloads and credentials are deliberately not copied into the session manifest.
- Local/cloud/printer export policies, printer queue/media/orientation/transform settings, media-delivery mode, and local sessions/output roots.

Validation ties the default frame definition digest to the immutable `frame.json` snapshot digest and requires its slot count to equal `expected_shots`. Secondary allowlisted packages may have a different slot count; their own count is preserved in the profile and does not change still-photo quota.

The profile snapshot participates in the run-config fingerprint. On same-process continuation and after restart, version-4 recovery reconstructs the camera/module/export runtime settings from the saved profile snapshot rather than using subsequently edited station settings. Recovery fingerprint checks also use that saved profile. Version-1..3 recovery retains its prior compatibility path.

Printer durable-attempt operations and frame snapshot reading were extended to accept version-4 manifests without changing the version-3 contract.

Tests cover version-4 manifest round-trip/validation, missing or invalid snapshot rejection, secondary-frame slot policy, snapshot construction and digest capture, and creation of a version-4 manifest.

**Explicit limitations of this slice:**
- Secondary package definitions are currently recorded by immutable package ID/version/path/hash metadata, not copied into the session directory. The current workflow still renders the default frame snapshot; customer frame switching and recovery rendering of a selected secondary package are not implemented yet. Package content retention for those future selections needs a separate durable asset snapshot step before enabling that UI.
- The existing fixed-count runner does not yet enforce the captured session-duration timer or guest trigger lifecycle. Those policies are now durably recorded, not yet executed.
- QR payloads/secrets are not stored; payment remains unavailable until a trusted verifier and secure recovery strategy are implemented.
- Cloud/printer/video flags are preserved as policy metadata, but the readiness gate still blocks unsupported integrations when enabled.

Validation on ShinPc: root Go tests and desktop-player Wails-tagged tests pass; `git diff --check` passes (working-copy line-ending warnings only).

Snapshot duration/countdown/interval values are persisted as nanoseconds to avoid precision loss. Session duration validation requires a positive Go `time.Duration` only; no product maximum is introduced here because that policy remains open.

## 15. Immutable allowlisted frame package assets — 2026-12-11

For managed-frame modular sessions, the session workspace now contains one flat immutable file per allowlisted frame definition: `frame-package-000.json`, `frame-package-001.json`, and so on. The deterministic filename is stored as `asset_file` in each `FramePackageSnapshot`; original package ID, version and source definition path remain metadata only.

At session creation, each source definition must be a non-symlink regular file no larger than 1 MiB. Its bytes are copied with create-new/atomic publication semantics and mode 0600. The bytes must match the SHA-256 captured during readiness preflight. The total allowlisted definition payload is capped at 16 MiB. A changed/disappeared source fails session creation closed.

Recovery verifies every declared asset exists, is a bounded regular file within the session directory, matches its saved SHA-256, and that no undeclared `frame-package-*.json` file exists. Recovery no longer depends on the installed package path for asset integrity. Legacy-frame sessions do not create package assets and reject undeclared package asset files.

The assets are stored flat in the session root (rather than a nested directory) so existing bounded session-layout inspection and safe retention deletion can remain explicit and simple. Retention planning fingerprints the assets and refuses cleanup if the profile/asset set is inconsistent; deletion rechecks the planned file fingerprint and removes only recognized package asset filenames.

Secondary package slot counts remain independent of the still-photo quota. The default package must still match the session quota; the secondary package in regression coverage uses five slots while the default/quota uses three.

**Boundary:** These immutable assets are now retained and verified, but the current runner still renders the default `frame.json`. Customer selection and render-by-selected-package are a separate next slice. No UI selection is enabled by this change.


## 16. Selected edit recipe and render/recovery — 2026-12-11

The Go workflow now persists a frozen `EditRecipe` in the existing version-4 session manifest. The field is optional: existing v4 sessions without it remain valid, and manifest v1-v3 compatibility is unchanged.

The recipe stores:
- schema version and confirmation timestamp;
- ordered `selected_capture_ids` (one committed capture per frame slot, in slot order);
- the selected managed package ID/version, deterministic session asset filename, definition SHA-256 and slot count; or the legacy `frame.json` reference and digest;
- a SHA-256 digest over the recipe content.

The recipe never stores an arbitrary customer-supplied path. A managed selection must exactly match one entry in the immutable session profile allowlist, including package ID, version, asset filename, definition hash and slot count. Selected capture IDs must be unique, canonical `capture-NN.jpg` IDs within the durable completed-capture range. The number of selected captures must equal the selected frame's slot count. This preserves the accepted rule that a secondary frame may have a slot count different from the still-photo quota: for example, a two-slot secondary frame can be used by selecting two of three captured photos.

For managed frames, render resolution verifies the full session-owned frame asset set and the selected asset digest, then passes that local immutable file to the existing deterministic renderer. Legacy modular profiles resolve to the existing immutable `frame.json` snapshot. The runner freezes/persists the recipe before producing `rendered.jpg` and uses the same recipe after recovery; changing or uninstalling the original package does not change an in-flight session.

When no explicit recipe is supplied, the current MVP behavior is preserved: use the default frame and all successfully captured photos. The workflow configuration can accept a recipe for tests/future editor integration, but customer gallery/frame-selection UI and a preview API are not exposed yet. Explicit customer selection is rejected when the station locks Output Editing; the default station-owned recipe remains available. Manifest writes refuse to replace or remove a confirmed recipe while still allowing ordinary lifecycle updates that preserve it exactly. Non-empty filter selections fail closed because the renderer does not yet have a deterministic photo-effects pipeline.

Tests cover different secondary slot counts, ordered capture mapping, duplicate/uncommitted capture rejection, immutability after confirmation, session-owned frame resolution after original package removal, actual selected-frame rendering, and recovery rendering from the frozen recipe. Root and Wails test suites plus the frontend production build passed on ShinPc for this checkpoint.



## 17. Non-mutating Editing Preview API — 2026-12-11

Added `internal/booth/workflow/editing_preview.go` and Wails binding `App.PreviewPhotoSessionEdit` in `apps/desktop-player/editing_preview.go`.

The Wails request DTO is deliberately JSON-safe and excludes backend-owned confirmation timestamps/digests. The customer call is correlated through the in-memory customer session token; it is available only in Customer Mode, for the current non-running session after capture/finalization, and is serialized against station/session lifecycle operations.

The workflow preview path:
- validates the sessions root and session directory identity; rejects symlink session/capture directories and symlink/non-regular selected captures;
- reads and validates the durable manifest and requires a modular v4 session in rendered/output-finalized phase;
- re-verifies all immutable allowlisted frame assets and validates the candidate recipe against a private in-memory manifest copy;
- validates exact selected capture IDs, frame package identity/hash/slot count and requires Output Editing to be enabled and not locked;
- renders only the requested captures into a unique OS temporary directory with restrictive permissions and a 32 MiB JPEG response bound;
- returns JPEG bytes, dimensions and the sealed candidate recipe digest.

The preview never writes the session manifest, never creates an artifact under the session directory, never replaces `rendered.jpg`, and never invokes the output dispatcher/printer/cloud/local save. Unsupported filter presets remain rejected because no deterministic effects pipeline exists.

Tests `TestPreviewSessionEditMatchesFinalRenderWithoutMutatingSession` and `TestPreviewSessionEditRejectsInvalidCandidateWithoutMutation` verify exact JPEG byte parity for the same recipe, output dimensions, unchanged manifest/final render/session directory contents, temporary workspace cleanup and fail-closed invalid slot mapping. Wails tests `TestPreviewPhotoSessionEditRequiresCurrentCustomerToken` and `TestPreviewPhotoSessionEditRejectsActiveSession` cover customer authorization and lifecycle gating. `TestPreviewSessionEditRejectsDisabledOutputEditing` covers the module enablement gate.

**Historical integration boundary at the time the preview API was introduced (superseded by section 18):** the production Runner then froze its configured/default recipe and rendered/dispatched automatically immediately after capture. Therefore the Wails preview endpoint currently operates on an already finalized session and can preview a candidate alternative, but no customer confirmation/re-render path yet adopts that alternative as the final recipe. Before customer gallery/editor UI, the next workflow slice must introduce an explicit editing/confirmation boundary so previewed candidate selection can be confirmed and then rendered/published exactly once. Do not claim that customer editing is end-to-end enabled.

ShinPc validation for this slice: root `go test -count=1 ./...` PASS; Wails `go test -count=1 -tags webkit2_41 ./...` PASS; `wails build -s -nopackage -platform windows/amd64` PASS and generated bindings include `PreviewPhotoSessionEdit(sessionToken, PhotoEditRecipeRequest)`; frontend `npm run build` PASS; `git diff --check` PASS after removing generator whitespace-only lines. Only LF/CRLF working-copy warnings remain.


## 18. Editing state and confirmation boundary ? 2026-12-11

Eligible modular v4 sessions with Output Editing enabled and unlocked now persist a separate editing phase after all expected captures are committed. At this boundary:
- completed_shots equals expected_shots;
- the immutable modular profile and all declared frame package snapshots remain session-owned;
- no rendered.jpg, output path, or output-finalized timestamp exists;
- the edit recipe is not frozen until customer confirmation.

The Wails PreviewPhotoSessionEdit endpoint accepts the current customer session token while the session is editing. It validates a candidate against a private manifest copy and renders it in an isolated temporary workspace. It does not persist the candidate, alter captures/session artifacts, or invoke output dispatch. Preview remains non-mutating.

ConfirmPhotoSessionEdit accepts the primitive-only PhotoEditRecipeRequest. The workflow FinalizeSessionEdit:
1. accepts only a valid v4 editing manifest with Output Editing enabled and unlocked;
2. verifies immutable frame assets and every committed capture;
3. freezes the confirmed recipe in the manifest before rendering;
4. renders to a session-local temporary workspace and refuses to overwrite an existing rendered.jpg;
5. atomically publishes the rendered JPEG, removes the temporary workspace, and persists PhaseRendered;
6. only after the rendered phase is durable, dispatches configured output targets;
7. records local output finalization when the local target succeeds.

A second confirmation is rejected after the manifest leaves PhaseEditing. If rendering fails before the final JPEG is published, the manifest remains in PhaseEditing with the same immutable recipe; a retry must supply the same selection. If an unexpected rendered file exists while the manifest still says editing, recovery classifies the session as inspect-only rather than rendering again. A crash after PhaseRendered is handled by the existing rendered/output recovery path; edit confirmation is never replayed.

Recovery status editing_pending is used only when the full expected capture set is intact and no rendered artifact exists. ContinueRecoveredPhotoEditing is an explicit operator API that restores the current customer editing state without reopening the camera or dispatching outputs. The Wails frontend now wires the customer gallery, frame selection, non-mutating preview and confirmation flow, plus the Operator Mode recovery action. Filter controls are intentionally not offered because the deterministic effects pipeline is not implemented. Windows UI Automation customer-flow acceptance passed for demo capture, two-slot frame selection, preview and confirmation. The app-restart recovery API is covered by a Wails integration test; direct operator-mode recovery UI interaction, manual visual/touchscreen review, real-camera acceptance and physical printer acceptance remain pending.

Compatibility: manifest v1-v3 and older v4 sessions without edit recipes remain readable. Legacy sessions and profiles where Output Editing is disabled or locked continue through the existing automatic default-output path rather than waiting for customer confirmation. Secondary frame packages may still use a slot count different from the default; the confirmed selection must match the chosen package's exact slot count.


## 19. Customer Editing integration and Windows acceptance ? 2026-12-11

Added apps/desktop-player/editing_integration_test.go with TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery. The fixture creates and installs real immutable .pbframe packages through the Wails package API: a three-slot default frame and a two-slot secondary frame, while keeping the still-photo quota at three.

The integration test drives the Wails customer API through demo capture, editing catalog inspection, app restart, ContinueRecoveredPhotoEditing, secondary-frame preview and confirmation. It asserts:
- the catalog exposes both packages with their exact 3-slot and 2-slot metadata;
- no rendered.jpg or local output is published after capture, after recovery, or after preview;
- the customer may select exactly two committed captures for the two-slot secondary frame;
- the preview output dimensions match the selected frame;
- the final rendered.jpg byte-for-byte matches the preview JPEG for the same recipe;
- the final manifest stores the secondary package ID, two-slot count, exactly two selected capture IDs and PhaseOutputFinalized;
- the local output file exists and is non-empty.

Windows UI Automation against the built Wails executable passed the customer-facing demo flow: start demo capture, observe the gallery, switch to the two-slot secondary frame, verify the visible 2 / 2 selection, request preview, observe the ready 1200?1800 preview state, and invoke confirmation. The editor then closed and the session manifest/local output were independently inspected.

The UI Automation run used synthetic capture and an isolated temporary data directory. It is not a physical camera, touch-panel, printer, or screenshot-based visual acceptance. The Operator Mode recovery action is wired; its backend recovery path is covered by the app-restart integration test. Direct operator-mode UI interaction remains pending because the isolated station requires first-run PIN setup; no station credential was created or guessed for this acceptance run.


## 20. Timed Photo Session domain foundation — 2026-12-12

Added the first Phase C domain slice in `internal/booth/session/photo_session.go`:

- Explicit states: initializing, active, finalizing and finalized.
- The guest timer starts only when `CameraReady` is called; camera startup delay is excluded.
- Duration and successful still-photo quota are independent. Reaching quota rejects further still triggers but leaves the session active until expiry or customer early end.
- Touch/mouse/accessory adapters are expected to submit the same `PhotoTriggerEvent` contract (unique event ID, configured source and timestamp). The domain accepts only configured sources, deduplicates accepted event IDs and serializes capture reservation to one in-flight still capture.
- A shot is counted only when `CompleteStillCapture` reports that the caller has validated and durably published the original. Failed capture attempts release the shot slot; already accepted event IDs remain deduplicated.
- Timer expiry and customer early end stop new trigger admission. An already in-flight capture may finish before the session can finalize. There is deliberately no separate Operator early-end method.

Version-4 session manifests now have an optional `photo_session` runtime snapshot containing state, duration/quota, camera-ready/start/end timestamps, termination reason, successful still count and bounded trigger history. Validation binds duration/quota and allowed trigger sources to the immutable profile snapshot. The field is optional so pre-existing version-4 manifests remain readable; manifest versions 1-3 are unchanged.

**Scope boundary:** this is a tested domain/state-persistence foundation only. The production workflow Runner and Wails customer UI still execute the existing fixed-count automatic capture flow. The new timer/trigger engine is not connected to camera capture, live countdown, partial-shot editing/recovery, or video recording yet. The video setting remains fail-closed/unavailable because no supported recording provider exists. Real-camera acceptance is not claimed.

Validation on ShinPc: `go test -count=1 ./internal/booth/session`, root `go test -count=1 ./...`, and desktop `go test -count=1 -tags webkit2_41 ./...` passed. A race-enabled session test was attempted but the Windows Go environment has CGO disabled, so `go test -race` could not run. No production Wails build was necessary for this backend-only slice.

The audit records that full source wording for cancellation/error rules 62-68 is unavailable. No behavior for those numbered rules was inferred or implemented; only the separately approved customer early-end contract is represented in this state machine.


## 21. Timed Runner countdown and inter-capture interval — 2026-12-12

The immutable version-4 `PhotoSessionSnapshot` already carries `CountdownNanoseconds` and `IntervalNanoseconds`. The timed Runner now consumes those existing values; it does not add duplicate station settings.

- Countdown is applied once for every accepted manual trigger, after shot reservation and before camera capture. The customer receives a visible countdown and the trigger control is disabled while it runs.
- Interval is a minimum gap measured from successful durable capture publication/commit to the next eligible trigger. Early triggers are rejected, not buffered for later automatic capture. A stale event that occurred during a previous countdown/capture is rejected even if the event loop receives it after the previous capture finishes.
- Countdown/cooldown feedback is projected through the customer countdown field. Zero clears the feedback and re-enables the trigger when the quota and session timer also allow it.
- Both delays run within the absolute camera-ready session duration. They never extend the session. If countdown cannot finish before the deadline, the pending reservation is marked unsuccessful, no capture is published, and the session expires/finalizes.
- Customer early end remains available during countdown; the reserved slot is released and committed captures remain intact.
- A zero countdown or interval disables that delay. The existing fixed-count workflow retains its previous behavior.

Tests cover countdown for accepted triggers, early interval-trigger rejection, interval completion, and deadline expiry during a countdown longer than the remaining session time. Physical camera and manual kiosk acceptance remain separate gates.

## Phase D progress — 2026-12-13: frame-package overlay asset

- The .pbframe schema v1 remains backward-compatible and now permits one optional overlay.png payload. It is an optional asset, not executable content or a remote reference.
- Validation requires a fully decodable PNG with at least one non-opaque pixel, maximum 4 MiB, maximum 4000x4000 and 16 megapixels, and exact width/height equality with the associated frame canvas.
- The package manifest's declared file record binds the asset size, image/png media type and SHA-256. Archive import, validation, installation, listing and installed-package inspection verify the declared asset set and digest.
- Existing packages without overlay.png remain valid. No frame-package schema version bump is required because the new file is optional and unknown files remain rejected.
- This is package ingestion/storage only. Session-owned overlay snapshots, deterministic alpha compositing, preview/final parity, resource limits during render, and customer UI exposure remain pending.
- Filter application scope (per-photo versus one shared filter across selected photos or the full composition) is not specified by the approved product rules. Do not encode that behavior into the filter recipe until the product owner clarifies it.
## Phase C progress — 2026-12-13: accessory adapter seam and process-kill validation

- session.PhotoTriggerAdapter is the device boundary: each adapter declares a source, starts with a context, emits PhotoTriggerEvent values, and closes. The session layer overwrites the event source with the adapter's registered source before forwarding, validates duplicate source registration, and guarantees cancellation/close/join cleanup.
- The timed workflow Runner accepts registered trigger adapters and fans their events into the same channel as Wails touch/mouse triggers. Reservation, event deduplication, countdown, inter-shot interval, camera capture and quota remain one shared implementation path.
- StoreConfig accepts the accessory source as a future configured contract. Profile readiness fails closed if any configured source is unavailable; a configured source is no longer silently removed from the effective profile. No specific external accessory/protocol is selected or supported yet.
- A live camera capture failure now durably records the trigger as failed before returning, without incrementing completed shots. Ambiguous staging evidence remains inspect-only.
- Timed recovery subprocess tests now force-terminate the child from the parent after durable state is reached, using Windows process termination rather than a cooperative os.Exit. The tests cover three crash windows and passed five repeated runs. This does not simulate machine power loss or terminate/restart the actual Wails kiosk.
- Video recording remains unavailable/fail-closed because no production camera/OS recording provider has passed capability/resource validation. Do not enable video based on still-photo support.
- Remaining physical acceptance: choose and test an accessory/protocol if required, test real-camera live preview and capture inside kiosk, and perform actual power-loss/restart testing.
- Added camera.VideoRecordingProvider with bounded request metadata and finalized-result metadata. The fake camera implements a synthetic recorder for tests and advertises its synthetic capability, but its output is a deliberately non-playable test artifact. The real Windows MF/V4L2 providers do not implement recording; production readiness remains false. Runner lifecycle integration and a real media container/provider remain pending because the station config currently contains only Video.Enabled and does not define duration/format/bitrate/size policy.

- Opt-in hardware validation on ShinPc passed with the physical Logitech B525: the Windows MF provider returned five valid 1280x720 live frames and captured a still from the same open provider; the Wails sessionPreviewProvider wrapper returned four increasing-sequence frames, captured a still while preview remained active, and resumed preview. These tests are provider/wrapper-level only, not full customer-screen/touchscreen acceptance.
- Both hardware smoke runs logged native Media Foundation close-time HRESULT warnings (release media type 2, shutdown source 3222093445, release source 1) although Close returned nil. Track teardown diagnostics; do not describe shutdown as warning-free.


## 22. Phase C first-release scope and Windows camera teardown — 2026-12-13

The product owner approved touch/mouse as the only first-release photo trigger inputs. Physical shutter/accessory triggers and video recording are deferred and must not be exposed or advertised as supported. Defaults already select touch + mouse and keep video disabled; the Wails customer trigger API rejects all sources except touch/mouse; runtime capability observation advertises only touch/mouse; video-enabled configuration remains rejected because no production recorder is available. The generic adapter seam and synthetic video fake remain internal/test groundwork only.

A repeatable B525 close-time warning was traced to incorrect COM wrapper semantics in the vendored windows-camera-go module:

- IUnknown::Release returns a reference count (ULONG), not an HRESULT. IMFMediaType.Release and IMFMediaSource.Release incorrectly treated any non-zero reference count as an HRESULT failure, producing false warnings with values 2 and 1.
- The source Shutdown call returned MF_E_SHUTDOWN (0xC00D3E85), meaning the Media Foundation object was already shut down. This is now treated as an idempotent cleanup outcome; the COM source reference is still released. Other shutdown errors are preserved.
- Added regression coverage for already-shutdown cleanup and documented the compatibility patch in third_party/windows-camera-go/README.PHOTOBOOTH-PATCH.md.

Validation on ShinPc after the fix:
- go test -count=1 ./camera/v1 ./windows/mf from third_party/windows-camera-go: PASS.
- Physical B525 provider smoke repeated three times: PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST=1 go test -count=3 ./internal/booth/camera/windowsmf -run '^TestHardwareB525ActivePreviewAndStillCaptureSmoke$' -v: PASS (three complete open → five live preview frames → still capture → close cycles, no cleanup warnings).
- This establishes successful repeated provider teardown/reopen for the B525 on this machine. It is not full Wails customer-screen/touchscreen kiosk acceptance.

First-release Phase C gates still open: actual Wails customer Capture screen with physical B525 preview, touch/mouse capture and session journey; actual Wails process termination/relaunch recovery; and final regression/build validation. Physical accessory, video recording and machine power-loss tests are deferred beyond first release.


## 23. Phase C first-release acceptance — 2026-12-13

Approved first-release capability boundary:

| Capability | First-release status | Acceptance evidence |
|---|---|---|
| Mouse photo trigger | Supported | Physical B525 Wails customer UI smoke used native Win32 mouse input; the manifest verified source=mouse for all 3/3 timed captures, editing, local save and preview restart. |
| Touch photo trigger | Supported by contract/API | Wails TriggerPhotoCapture touch-source unit test passes; no physical touchscreen/digitizer was attached to ShinPc, so panel-specific validation remains a deployment-site check. |
| Physical shutter/accessory | Deferred | No model/protocol selected; do not advertise or expose as supported. |
| Video recording | Deferred | No production recording provider; remain disabled/fail-closed. |
| Kiosk mode | Accepted on ShinPc | Fullscreen default, Escape/F11 blocked in Customer Mode, process restart with --kiosk returns fullscreen. |
| Timed session and editing | Accepted on B525 | Live session preview, manual capture quota, early end, Output Editing preview/confirmation and local save passed. |
| Wails crash recovery | Accepted on B525 | Actual Wails process force-terminated after one committed photo; restart found interrupted session and recovered JPEG into editing. |
| Machine power loss | Deferred | Controlled actual process termination/relaunch is the first-release recovery gate; power-loss testing remains later operational hardening. |

The real process-kill test exposed and fixed a recovery edge case: if the process stops between triggers, the last trigger is already succeeded and there is no pending reservation. Recovery now permits this only when the durable successful-photo count equals the completed-shot count and all committed JPEGs validate. An in-flight reservation still follows the existing single-reservation reconciliation path and remains fail-closed on ambiguity.

Media Foundation cleanup diagnostics were corrected in the vendored windows-camera-go module: IUnknown::Release's ULONG reference count is no longer misinterpreted as HRESULT; MF_E_SHUTDOWN is treated as idempotent while still releasing the source reference. Three consecutive physical B525 provider open/preview/still/close/reopen smoke cycles pass without cleanup warnings.

Full acceptance evidence and exact commands are recorded in HANDOFF_LATEST.md section 41 and MODULAR_OPERATION_PLAN.md section 41.

## 24. Phase D session-owned frame overlays - 2026-12-13

- Installed package metadata exposes an optional verified overlay.png path. New modular profile snapshots retain its digest and a deterministic session asset filename, but never persist the installed mutable asset path.
- New managed sessions snapshot every allowlisted package definition and any optional overlay. Overlay assets use frame-package-NNN-overlay.png, must be bounded regular files, match the preflight SHA-256, and fit within a 16 MiB aggregate session-overlay budget. Publication is immutable/no-overwrite.
- Recovery verifies overlay asset presence, regular-file identity, size and SHA-256; undeclared or tampered overlay files make the session inspect-only. Legacy sessions reject managed overlay artifacts.
- The frozen frame selection resolves its matching session-owned overlay. Preview, final confirmation and fixed-count final rendering share the same overlay composition path.
- Renderer behavior: deterministic frame layout first, then PNG alpha compositing over the exact canvas, then atomic JPEG encoding. Overlay canvas must exactly match frame canvas and respect the existing 4000-pixel/16-megapixel canvas bounds and 4 MiB overlay file limit.
- No overlay means byte-compatible existing render path. A selected overlay with a renderer that lacks overlay support fails closed.
- Tests verify snapshot survives installed source removal, tamper detection, alpha composition, and byte-identical preview/final JPEG for a frame with overlay.
- Filter preset model/application remains unimplemented and unavailable. Product owner clarification is still required for whether a filter applies per photo, across the selected set, or to the full composition.

## 24. Shared filter contract - 2026-12-13

- Customer selection cardinality: zero or one filter preset for the entire selected capture set. No per-photo filter overrides.
- Empty filter_preset_ids means Original. A non-empty array must contain exactly one ID that exists in both the session snapshot's allowed_filter_presets and supported_filters.
- Operator frame.allowed_filter_presets is the exposure allowlist; frame.default_filter_preset must be in that allowlist. The snapshot freezes both allowlist and runtime-supported IDs at session start.
- Current built-in IDs: grayscale, mono (alias), sepia, brightness, contrast, saturation.
- Apply the filter uniformly to each selected source capture before frame crop/fit and layout composition. Composite the selected immutable frame overlay last. Never mutate source capture files.
- Preview and final rendering must use the same effects path and frozen recipe. Unknown, unsupported, non-allowlisted or multiple filter IDs fail closed.
- Manual appearance/quality review on representative camera captures remains a release-quality follow-up. No LUT/custom executable filter package support is implied.


## 25. Capture quota and frame slot relationship

- capture.shots is the maximum/original capture quota for one Photo Session.
- A selected frame has its own fixed slot_count. It may be less than or equal to the session capture quota; it must never require more captures than the quota.
- The frozen edit recipe maps exactly one selected capture ID to each frame slot. Unselected original captures remain untouched in the session.
- Timed modular capture may collect N originals and later compose M selected originals where 1 <= M <= N. Fixed-count non-editing flows retain their existing exact slot/capture requirement.
- Legacy immutable profile snapshots persist legacy_slot_count. A missing value in an older snapshot falls back to its previous quota-sized behavior.


## 26. Module enablement and auto-compose constraints

- Operator-configurable module semantics are ON/OFF only; arbitrary module order is not configurable.
- Photo Session ON uses the timed customer-triggered session. OFF uses the fixed-count automatic capture flow.
- Output Editing ON exposes customer photo/frame/filter selection. Both fixed-count and timed capture can collect N originals and let the editor select M frame slots where 1 <= M <= N. OFF skips the editing boundary and automatically composes the default frame.
- When Output Editing is OFF, the default frame slot count must equal `capture.shots`; otherwise profile readiness fails closed. Timed sessions cannot be ended early in this mode and require the full quota before auto-compose.
- Payment is locked OFF until a trusted payment verifier is implemented. Save / Export is locked ON while local output is the mandatory delivery baseline.
- Activating or rolling back a frame package must preserve `capture.shots`. Frame `slot_count` is not a capture quota.
