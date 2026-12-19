# Modular Booth Operation Plan

**Status:** Phase A audit approved. Phase B foundations include StoreConfig v3, profile readiness resolution, runtime capability preflight, immutable modular profile/session assets, edit recipes, non-mutating preview/confirmation, and customer gallery/editor UI. **Phase C first-release scope is complete on ShinPc (2026-12-13): touch/mouse inputs only; physical trigger accessories and video recording are deferred and must remain unavailable/not advertised.** Physical Logitech B525 passed the Wails customer journey (live preview, timed mouse capture, early end, Output Editing preview/confirmation, local save and preview restart); kiosk smoke passed fullscreen startup, Escape/F11 blocking and process restart; actual Wails process termination/relaunch recovered a committed capture into Output Editing. Media Foundation teardown warnings were corrected; provider close/reopen smoke passed three cycles. Touch source is covered by Wails API tests, but no physical touchscreen/digitizer is attached to ShinPc, so panel-specific touch validation remains a deployment-site check. Machine power-loss testing is deferred beyond first release. Exact source wording for cancellation/error rules 62-68 is not present in the durable audit; no behavior is inferred from those rule numbers. See [MODULAR_CONFIGURATION_CONTRACTS.md](MODULAR_CONFIGURATION_CONTRACTS.md).
**Last updated:** 2026-12-13 (Phase D feedback slice: capture quota/frame slots decoupled, shared filters expanded, starter frames bundled, module dependency order surfaced)
**Applies to:** PhotoBooth Wails application and Go modular-monolith core.

## 1. Product direction

PhotoBooth is a configurable photobooth platform composed of independent modules. A booth installation can enable, disable, or lock each module according to its deployment profile. The customer journey is assembled from the enabled modules; it must not be hard-coded as one universal Preview → Capture → Result flow.

The four product modules are:

1. **Payment** — optionally gates a session based on the station's configured payment policy and supported payment provider.
2. **Photo Session** — owns the timed camera session, customer-triggered still capture, shot limits, and optional video recording.
3. **Output Editing** — lets the customer select captured photos and combine them with operator-approved frames and filters.
4. **Save / Export** — persists final outputs locally and independently dispatches optional cloud delivery and printer output.

The operator configures the station before guests use it. Guests interact only with enabled customer-facing capabilities. Core operation remains local-first: payment and cloud integrations may require connectivity, but camera capture, editing from local assets, and local saving must not depend on cloud availability.

### 1.1 Product principles

- **Module-driven, not screen-driven:** screens present module states; they do not own business rules.
- **Operator-configured:** customers may choose only from frames, filters, session options and delivery methods enabled by the operator.
- **Independent outputs:** local save, cloud publication and printer submission are separate targets with separate outcomes.
- **Preserve originals:** raw captured photos/video are not destructively edited. Editing produces derived output artifacts.
- **Fail closed for money and privacy:** a displayed QR or customer claim is not payment proof. Cloud links must be scoped, short-lived and revocable.
- **Hardware capability-aware:** do not expose video recording or accessory-trigger features unless the active provider supports them.
- **Offline-safe:** optional cloud/printer unavailability must not erase or invalidate local captures. Required payment may block a new session if its verifier cannot authorize payment.
- **No hidden feature claims:** do not present unimplemented providers, filters, overlays, recording, cloud delivery or printer capabilities as available.

## 2. Module model and configuration

Each module has station-level configuration and a runtime contract. The operator may enable/disable modules where appropriate; some deployment profiles may lock settings so customers cannot change them.

### 2.1 Target station configuration

The target configuration model should evolve from current StoreConfig without breaking schema-v1/v2 installations. Conceptual sections:

- **Payment:** enabled state, policy, provider type and provider-specific non-secret settings.
- **Photo Session:** enabled state, session duration, still-photo limit, trigger sources and optional video policy.
- **Output Editing:** enabled state, allowed frame packages/presets, allowed filter presets and selection rules.
- **Save / Export:** enabled state, local-save policy and independently configured cloud/printer targets.
- Existing camera, storage, frame-package, printer and media-delivery settings should be migrated or referenced rather than duplicated.

Configuration rules:

1. Validate the whole station profile before accepting a session.
2. Resolve enabled modules and provider capabilities at startup and before a session.
3. Reject profiles that require an unavailable provider/capability; never silently downgrade a paid session to free or a video session to photo-only.
4. Snapshot effective configuration when a session begins. Operator changes apply to the next session, not the active one.
5. Persist a versioned immutable per-session snapshot sufficient to explain how the session was captured, edited and exported.
6. Keep credentials, webhook secrets, payment tokens and cloud signing keys out of ordinary station JSON and customer-facing APIs.
7. Keep customer controls separate from operator configuration and machine-level security controls.

### 2.2 Module enablement and dependencies

| Module | Can be disabled? | Dependency / behavior |
|---|---|---|
| Payment | Yes | When payment is not required, session can start without payment. When required, trusted authorization is a hard gate before camera initialization. |
| Photo Session | No for a photobooth profile | Owns capture lifecycle; other modules consume its artifacts. |
| Output Editing | May be locked or simplified by station profile | A future fixed-output profile may use an operator-selected default composition; not the first implementation target. |
| Save / Export | Local persistence remains the safe baseline | Cloud and printer targets are independently optional. No session should finish without a durable output path unless explicitly approved later. |

Initial station profile: Payment not required/free by default; Photo Session and Output Editing enabled; local saving enabled; cloud and printer targets opt-in.

## 3. Customer operation flow

This is the target logical flow. Screens and themes may differ by station profile, but state transitions and guarantees remain consistent.

1. **Station ready:** Customer Mode shows the configured welcome/ready experience and does not expose operator settings.
2. **Session request:** customer starts a session using touch, mouse or an enabled physical trigger. If payment is required, create/retrieve a payment attempt. Otherwise proceed directly.
3. **Payment authorization (required only):** show configured QR/payment instruction or wait for a supported coin/bill signal. Do not open the camera until a trusted provider signal authorizes payment.
4. **Photo session starts:** allocate a stable session ID, snapshot station configuration, initialize the workspace, open the camera, and start the session timer only after the camera is ready.
5. **Capture window:** show camera feedback, remaining time and remaining still-photo allowance. Customer triggers still capture through any enabled input. Each accepted trigger is serialized and counted exactly once. Optional video recording runs only when enabled and supported.
6. **Photo session ends:** timer expires, customer/operator explicitly ends it, or a fatal/cancel condition occurs. Reaching the still-photo limit disables further still captures but does not discard existing media. Video stop/finalize behavior follows the configured recording policy.
7. **Output editing:** show all successfully captured photos. Customer selects photo(s), chooses operator-enabled frame/layout and filter presets, previews the composition, and confirms. Original captures remain unchanged.
8. **Output generation:** create deterministic derived image artifacts and, if enabled, video artifacts. Persist the edit recipe and preset IDs/versions.
9. **Save / export:** local save is the durable baseline. Cloud publication and printer submission run as independent targets. Whether each target is enabled is fixed by the Operator in the station profile; customers cannot opt in/out per session.
10. **Delivery:** show a download QR only after cloud upload and scoped-token creation succeed. Show printer status accurately; queued is not the same as physically printed.
11. **Session closure:** finalize the manifest, release camera/input resources, close provider handles, and return to Customer Mode. Retention remains governed by the existing explicit operator cleanup flow.

### 3.1 High-level customer state machine

- ready
- payment_pending (only when required)
- payment_authorized
- session_initializing
- session_active
- session_finalizing
- editing
- rendering_outputs
- saving_local
- exporting
- delivery_ready
- completed
- cancelled
- recoverable_failure
- terminal_failure

Transitions must be explicit and validated by the Go workflow. The frontend must not invent or advance business states locally. Provider events must be correlated to stable session/payment/attempt identifiers.

### 3.2 Cancellation and timeout principles

- Before payment authorization: cancellation expires/cancels the payment attempt where supported; no camera session starts.
- After authorization but before capture: preserve payment/session correlation and apply an explicit abandoned-paid-session policy. Refund handling is separate and must not be implied unless implemented.
- During capture: stop accepting triggers, stop/finalize recording, close camera safely, and preserve completed captures.
- During editing: return to the captured-media gallery or a defined abandon path; never delete originals.
- During output/export: do not cancel committed local output. Cloud/printer cancellation and retry are target-specific.
- Every timeout needs an owner, cleanup action, user message and recoverability classification.

## 4. Module 1 — Payment

### 4.1 Accepted policy: option C

The operator chooses whether payment is required for a session. The first policy contract supports:

- **Not required:** customer may start without payment; default/free mode.
- **Required:** a new session cannot enter camera initialization until the selected provider returns trusted authorization.

This is the accepted option C: mandatory and non-mandatory payment behavior are both configurable by the operator. Do not confuse the non-mandatory policy with a promise that every payment provider is implemented.

### 4.2 Provider families

1. **Operator-configured QR:** the first payment implementation only needs to display a QR code configured by the operator; QR display is independent from the payment provider.
2. **Trusted verification is mandatory:** regardless of provider, payment must be verified through an API or trusted webhook before the Photo Session starts. A QR scan, screenshot or customer-side claim is never proof of payment.
3. **API verification:** call the configured verification API and retry according to a bounded retry policy.
4. **Webhook verification:** wait for the trusted webhook response with a configured timeout; validate webhook authenticity, amount and payment reference.
5. **Verification endpoint location:** verification may use an HTTP API on a local management machine/service that accepts the request, or a cloud/third-party provider API.
6. **Coin/bill acceptor:** remains a possible future input family, behind a provider adapter and exact hardware protocol; no device is selected yet.

Keep QR presentation independent from the verification adapter. Displaying the QR is not payment authorization.

### 4.3 Payment contract and lifecycle

The module should expose a narrow provider-neutral contract:

- create or resume a payment attempt for a stable session ID;
- return display instructions (QR payload/link, amount, expiry, reference);
- report pending, authorized, declined, expired, cancelled or unknown;
- reconcile provider events and inspect an attempt;
- cancel/expire an attempt where supported.

Requirements:

- Idempotency by station/session/payment-attempt ID.
- Verify station identity, payment reference, amount, currency and provider transaction identity.
- Reject duplicate, stale, mismatched or replayed webhook/signal events.
- Handle pending confirmation, late success, API retry exhaustion, webhook timeout, customer cancellation and network loss.
- API polling/reconciliation uses bounded retries and backoff; webhook waiting has an explicit timeout.
- Operator-configured QR content and the trusted verification endpoint are separate configuration concerns.
- Persist payment-attempt metadata and verified authorization in the session manifest without storing unnecessary banking/customer secrets.
- Late authorization must not start a camera session after the customer abandoned that session.
- Payment failure must not corrupt an existing or previous photo session.
- A resumed capture session must not charge again; reuse the original authorization record.
- Distinguish authorization, settlement and refund. The first implementation needs only the explicitly selected authorization contract.

### 4.4 Payment UI

**Customer:** amount, method, QR/link and expiry; pending state; success only after trusted authorization; clear cancel/back behavior. Do not expose raw provider diagnostics.

**Operator:** required/not-required policy; provider selection; amount and public provider settings; readiness validation; protected secret storage or remote service; recent attempt status with privacy-conscious diagnostics.

### 4.5 Payment implementation phases

1. Retain and test the existing payment-gate boundary with not-required/required semantics.
2. Define provider-neutral payment attempt persistence and recovery.
3. Implement operator-configured QR presentation independently from payment verification.
4. Implement a verification adapter for either local management HTTP API or cloud/third-party API, with bounded retries.
5. Add trusted webhook reception/waiting with signature validation and timeout where supported; keep inbound webhook secrets and public listener logic out of the local Wails GUI.
6. Add coin/bill hardware only after exact model/protocol selection.

**Current status:** only the disabled/free gate is implemented. QR creation, QR-link payment, webhook verification and coin/bill hardware are not implemented.

## 5. Module 2 — Photo Session

### 5.1 Product requirement

A Photo Session is a bounded timed interaction with the camera. Station configuration determines:

- session duration X;
- maximum number of still photos N;
- countdown/feedback behavior for each accepted still trigger;
- enabled trigger sources;
- whether video recording is enabled and its duration/format/limits;
- whether customer can end the session early (accepted: yes).

The timer starts only after the camera is ready. Camera initialization time must not consume the guest's usable session time.

#### 5.1.1 Accepted operational rules

The product owner confirmed these rules on 2026-12-07:

1. **Timer start:** begin the configured session timer only after camera readiness is confirmed. Camera startup/recovery time is not charged against the guest's session.
2. **Session end vs. still-photo quota:** timer expiry ends the Photo Session. Reaching the configured successful still-photo quota disables additional still captures only; it does not end the session early.
3. **Video lifecycle:** when video is enabled, start one recording with the active Photo Session and stop/finalize it when that session ends, subject to validated camera capability and resource limits.
4. **Camera lifecycle when video is disabled:** keep the camera open/active for the entire Photo Session even when video recording is disabled. The camera remains available for live preview and still-photo capture; disabling video disables recording only, not the camera itself.

On session termination, stop accepting new triggers, stop/finalize video if active, then release the camera and other session resources through the normal finalization path.

### 5.2 Trigger sources

The capture engine accepts trigger events from replaceable input adapters:

- touchscreen UI button;
- mouse click;
- supported external accessory/button.

Each trigger carries source, timestamp and unique event/correlation ID. The engine debounces/deduplicates repeated hardware events, serializes simultaneous triggers, rejects triggers while a capture is in progress, and enforces the configured maximum count. UI and accessory inputs call the same capture command; they do not implement separate capture logic.

First implementation supports touch/mouse. External accessories require a provider interface and separately selected hardware protocol; do not hard-code a device model before one is selected.

### 5.3 Still-photo capture lifecycle

1. Validate station profile, camera capability and remaining quota.
2. Atomically accept one trigger and reserve one shot slot.
3. Show countdown/visual cue.
4. Capture one original photo.
5. Validate/decode and atomically publish the capture file.
6. Update manifest and remaining count.
7. Return to active session and accept another trigger if time and quota remain.

If capture fails, reconcile the reserved slot safely; a failed attempt must not create a phantom successful photo or exceed the configured count. Preserve previously committed captures.

### 5.4 Timed session and recording

- Session timer is the authoritative end-of-session boundary.
- Still-photo quota is separate: after N successful photos, disable further still captures but keep other session behavior deterministic.
- Video recording is optional and requires an explicit camera/provider capability.
- **Accepted:** if recording is enabled, one recording spans the active timed session and is stopped/finalized when the session ends, subject to camera capability and resource limits.
- **Accepted:** if recording is disabled, the camera still remains open/active throughout the session for preview and still-photo capture. Video-off must not be implemented by closing or idling the camera.
- Finalize and validate video before marking it complete. Interrupted/incomplete video is recoverable or invalid, not silently exportable as complete.
- Store photo/video originals separately from derived outputs.
- Bound resolution, frame rate, bitrate, duration, disk use and concurrent resources based on tested hardware. Existing B525 still-photo integration does not imply recording support.

### 5.5 Photo Session UI

Make these facts immediately clear:
- camera ready / initializing / reconnecting;
- remaining session time;
- remaining still-photo allowance;
- how to trigger a photo;
- visible countdown/capture feedback;
- whether video recording is active, if enabled;
- what happens when time or shot quota expires.

Do not show raw camera errors, provider names, file paths or technical diagnostics to customers. Recoverable faults show concise messaging and only the retry/continue action allowed by the Go workflow.

### 5.6 Photo Session implementation phases

1. Define timed-session state machine and manifest schema.
2. Separate session duration from existing shot-count/countdown/interval settings; preserve existing workflow for migration.
3. Add one unified trigger-event command and test concurrent/double-trigger behavior.
4. Implement timer expiry, explicit end/cancel and resource cleanup.
5. Add optional recording capability interface and fake/synthetic recording provider for tests.
6. Add a real video provider only after the chosen camera/OS combination proves support and resource limits.

**Current status:** the bounded timed customer session, unified Wails touch/mouse trigger path, camera-ready timer, independent still quota, per-trigger countdown, post-commit interval, local capture persistence, partial-gallery editing boundary and customer early end are implemented and covered by fake-camera tests. Timed interruption recovery, external accessory adapters and video recording remain outstanding. Manual kiosk and physical-camera acceptance remain pending.

### 5.6 Timed-session interruption recovery

- A timed PhaseCapturing manifest with an active runtime snapshot is never offered to the fixed-count resume path.
- Read-only discovery classifies it as timed_session_interrupted only when at least one committed JPEG exists, verified committed file count exactly matches CompletedShots, and SuccessfulStillPhotos matches. A stale manifest, extra published file, invalid capture, zero-photo session, or inconsistent runtime remains inspect-only.
- Recovery is an explicit Operator action. It closes the original timed runtime as finalized with TerminationReason=process_interrupted, records an end timestamp no earlier than the last durable manifest update, and moves the manifest to PhaseEditing.
- The original timer is never restarted or extended. The camera is never reopened, no new trigger is accepted, no photo is recaptured, and no render/output is dispatched by recovery.
- Only committed captures are exposed in Gallery & Editor. An interrupted .staging attempt is not promoted to a capture; recovery leaves staging evidence untouched. A partial capture set is editable only when an immutable allowed frame has an exact matching slot count.
- Zero committed captures, a manifest/file count mismatch, or an unsupported/corrupt staging layout remains inspect-only. The old session folder is preserved.
- Discovery is read-only. The explicit recovery action writes the terminal timed snapshot and rescans the session before presenting the partial editing set.

## 6. Module 3 — Output Editing

### 6.1 Product requirement

After capture ends, the customer sees photos from that session and selects which photo(s) to use. The customer selects one frame/layout for the entire selected photo set, then chooses from filters the operator configured and enabled for the station.

This is a controlled selection/composition experience, not a general-purpose image editor. Customers cannot upload arbitrary assets, execute scripts, install packages or modify operator configuration.

### 6.2 Operator-managed content

Operator configuration supports:
- installed/active frame packages and versions; each frame may define a flexible number of photo slots and per-slot dimensions;
- enabled/disabled frame presets and customer-visible ordering;
- enabled/disabled filter presets and ordering;
- per-preset preview/thumbnail and compatibility metadata;
- optional default selection and allowed photo/slot count;
- output dimensions/aspect ratio and print compatibility.

Frame/filter packages are declarative and validated. No arbitrary executable plugins or remote asset loading in the customer rendering path.

### 6.3 Customer editing flow

1. Load all successfully captured photos from the current session.
2. Show a gallery with thumbnails and full-size preview.
3. Let customer select photo(s) according to the active frame's slot/selection rules.
4. Show only operator-enabled frame presets compatible with the output.
5. Show only operator-enabled filter presets compatible with the selected media.
6. Preview composed output before confirmation.
7. Allow changing photo selection, frame and filter before final confirmation.
8. Confirm and create a frozen edit recipe referencing original capture IDs, frame package/version, filter preset/version and output geometry.
9. Render a new derived artifact without modifying original photos.

Do not force one fixed number of photos or one strip layout into the module contract. The active frame/preset declares slot/selection requirements; station policy may further constrain them.

### 6.4 Rendering and photo-effects engine

The current Go renderer supports declarative frame layout and deterministic local output, but is not yet a general filter/overlay engine. New work includes:
- compositing transparent PNG/JPEG decorative overlays where a frame requires them;
- image-filter pipeline (initial presets may include grayscale, sepia, brightness, contrast, saturation and LUT only after implementation/quality validation);
- consistent crop/fit/position behavior;
- deterministic color/alpha handling and output dimensions;
- preview rendering that matches final output;
- bounded decode/resize/render memory and time;
- reproducible rendering from saved edit recipe.

Keep filters as declarative parameters/presets, not arbitrary user code. Rendering must be deterministic and testable without a camera.

### 6.5 Output Editing implementation phases

1. Audit and extend frame package format for preview assets, overlay assets, slots, supported dimensions and compatibility.
2. Define versioned filter-preset format and safe allowlist of supported operations.
3. Implement Go composition/effects pipeline with golden-image tests and resource bounds.
4. **Implemented:** add editing-preview API rendering candidate recipes from verified session-owned originals/frame assets into an ephemeral workspace without committing a final output or dispatching targets.
5. **Workflow boundary implemented:** capture completion persists PhaseEditing for eligible modular profiles; preview is available while editing; confirmed recipe is frozen before final rendering; output dispatch starts only after the rendered phase is durable.
6. **Backend confirmation implemented:** FinalizeSessionEdit accepts only PhaseEditing, reuses the same confirmed recipe after a pre-render interruption, refuses duplicate finalization after the rendered boundary, and preserves independent output-target results. Recovery exposes editing_pending and an operator API to restore the editing session without camera/render/output side effects. The Operator Mode Continue editing action is wired; the recovery API path is covered by the app-restart integration test.
7. **UI wired:** customer gallery/selection, per-frame slot compatibility, non-mutating preview, explicit confirmation and the operator recovery action are connected to the Wails APIs. Same-recipe deterministic JPEG byte parity and zero-mutation preview tests are covered by backend tests. A Windows UI Automation walkthrough also passed through demo capture, secondary-frame switching (2/2 selection), preview and confirmation. Manual visual/touchscreen review and physical camera/printer acceptance remain pending.

**Current status:** frame JSON selection/package install/activation and deterministic frame-layout rendering exist. The Go workflow freezes a versioned edit recipe in manifest v4, validates selected capture IDs and exact frame package ID/version/asset/hash/slot count, and renders from the corresponding immutable session-owned frame definition. Different secondary-frame slot counts are supported by selecting exactly the matching number of committed captures. New eligible modular sessions now stop at durable PhaseEditing after all captures are committed: no final rendered.jpg or output target is created at this boundary. Wails preview accepts a candidate while the session is editing and renders into a separate ephemeral workspace. ConfirmPhotoSessionEdit freezes the customer recipe and calls FinalizeSessionEdit; that workflow persists the recipe, renders into a temporary workspace, publishes the final JPEG without overwriting, persists PhaseRendered, and only then dispatches configured outputs. A second confirmation is rejected after the rendered boundary. A render interruption before publication preserves the same frozen recipe in PhaseEditing and can resume only that same recipe. Recovery classifies an intact editing session as editing_pending; ContinueRecoveredPhotoEditing restores the customer editing state without camera initialization, render or output dispatch. An unexpected rendered artifact in the editing phase is inspect-only. Legacy manifest v1-v3, old v4 sessions without recipes, and locked/disabled editing profiles retain their compatibility/default-output paths. Tests cover secondary-frame slot counts, no output before confirmation, preview parity/no mutation, successful confirmation, duplicate-finalization rejection, same-recipe retry after render failure, and recovery classification. The Wails customer gallery/editor and operator recovery action are now wired: customers see original capture thumbnails, choose exactly the active frame slot count, switch among the session's immutable allowlisted frames, preview, and confirm; interrupted editing sessions can be restored from Operator Mode. Filters remain unavailable and are not offered as active controls; dynamic filter effects and transparent overlays remain unimplemented.

**Windows customer-flow acceptance ? 2026-12-11:** the built PhotoBooth.exe was launched with PHOTOBOOTH_SYNTHETIC_ONLY=1 and an isolated temporary data directory. Windows UI Automation observed the customer editing view, three original capture buttons and both allowlisted frame buttons (3-slot default and 2-slot secondary). The test selected the 2-slot frame, observed 2 / 2, requested a preview, observed the ready state at 1200?1800, then invoked Confirm & save and verified the editor closed. The resulting session manifest recorded phase=output_finalized, frame_package_id=two-photo-frame, frame_slot_count=2, two selected capture IDs, a rendered JPEG and a non-empty local photo.jpg output. This validates the Windows accessibility/UI interaction path, not a screenshot-based visual review or physical touch-panel behavior.

**Wails integration coverage ? 2026-12-11:** TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery installs actual .pbframe fixtures through the Wails package API, keeps the default quota at three, and exposes a two-slot secondary package. It verifies no rendered/local output exists before confirmation (including after recovery and preview), restarts the app against the same session directory, restores editing_pending, previews the two-slot recipe, confirms it, and asserts the preview JPEG byte-matches the final rendered JPEG. The manifest and local output are checked after finalization.

Manual visual/touchscreen review, real-camera kiosk acceptance, and physical printer/media acceptance remain separate pending gates.

## 7. Module 4 — Save / Export

### 7.1 Product requirement

Save / Export consumes finalized artifacts and dispatches them to independently configured destinations. It does not own camera capture or photo editing.

Initial targets:
- **Local storage:** durable local copy of original captures and finalized output; first safe/default path.
- **Cloud publication:** optional upload of selected final photo/video artifacts; after successful publication, generate a QR containing a short-lived, scoped download URL/token.
- **Printer:** optional print submission to the operator-selected queue/media profile.

A station may enable multiple targets. One target's failure must not erase or invalidate another target's success.

### 7.2 Output-target contract

Each target reports its own state, attempt ID, timestamps and actionable error class. At minimum:
- pending;
- processing;
- succeeded;
- failed/retryable;
- failed/permanent;
- outcome_unknown where a remote/spooler operation may have completed despite a lost response.

Retries must be idempotent or require explicit operator/customer confirmation when duplicate output is possible. Retrying one target must not rerun capture, editing or already-successful targets.

### 7.3 Local storage

- Preserve current session isolation, atomic no-overwrite publication and crash recovery.
- Keep original captures and finalized outputs distinct.
- Persist edit recipe and target outcomes in the session manifest.
- Keep local output available if cloud upload or printing fails.
- Continue using explicit operator retention preview/confirmation; do not automatically delete guest media at session completion.

### 7.4 Cloud + QR delivery

Cloud delivery is optional and requires an explicit provider/service choice. The service must:
- accept only selected finalized artifacts;
- authenticate the booth and validate upload authorization;
- create an unpredictable, short-lived, session-scoped download token;
- avoid exposing the full local photo directory or permanent public URLs;
- report upload completion and token expiry;
- support revocation/deletion/retention policy;
- avoid logging guest photo contents or secrets.

Show the QR only after cloud confirms upload and token creation. If Internet/cloud is unavailable, local save remains valid and UI reports cloud delivery as unavailable/failed without losing local output.

### 7.5 Printer delivery

- Keep printer submission independent from local save.
- Reuse existing durable printer attempt/lock/recovery contract.
- Distinguish submitted/queued from printed/physical output verified; do not claim paper was produced merely because spooler accepted a job.
- No automatic retry when printer outcome is unknown; require inspection/reconciliation to avoid duplicate prints.
- Respect operator-selected queue, media form, orientation and transform.
- Physical printer/media acceptance remains a separate gate.

### 7.6 Video export

Video export is available only if Photo Session produced a validated video artifact and configured target supports that media type. Local video save is first; cloud video delivery is optional. Printer targets do not receive video.

### 7.7 Save / Export implementation phases

1. Preserve/formalize existing independent local/printer target dispatcher.
2. Define media artifact metadata for photo, rendered composition and video.
3. Add per-target status/retry UI in customer completion and operator recovery views.
4. Implement cloud provider only after storage provider, cost, region, retention, deletion, consent and access-control decisions.
5. Add short-lived QR delivery and negative security tests.
6. Validate print and cloud failure independently from local output success.

**Current status:** local photo saving and durable Windows printer submission/recovery contracts exist; physical printer acceptance is pending. Cloud upload, QR download delivery and video export are not implemented.

## 8. Operator configuration and station profiles

Operator Mode remains PIN-protected and separate from Customer Mode. Normal runtime remains the configured administrator account; do not introduce a Standard User/Administrator application role hierarchy.

Organize operator setup by module rather than a flat collection of unrelated controls:

1. **Station profile:** station identity, customer theme, locale, idle/welcome behavior and enabled modules.
2. **Payment:** required/not-required policy, provider selection, amount and provider readiness.
3. **Photo Session:** duration, shot allowance, countdown/feedback, enabled triggers and optional video.
4. **Output Editing:** installed/active frames, customer-visible presets, filter presets, defaults and selection rules.
5. **Save / Export:** local storage, cloud target and QR policy, printer target/media.
6. **Diagnostics:** camera/device readiness, input-provider readiness, payment-provider health, storage capacity, cloud reachability and printer state.
7. **Recovery / maintenance:** interrupted sessions, output retries, retention preview/cleanup and logs/support bundle.

Only implemented and validated controls may be enabled. Planned providers must be marked unavailable rather than presented as configurable.

## 9. Architecture boundaries

Retain the accepted architecture: Go local-first modular monolith, Wails v2.17.1 desktop shell, provider interfaces at hardware/network boundaries, and no microservices by default.

Responsibilities:
- **Wails frontend:** customer/operator presentation, input collection, preview and status display. It does not own payment authorization, session transitions, capture counting, file publication or output retry semantics.
- **Go application/workflow:** validates configuration, snapshots session policy, coordinates modules and owns state transitions.
- **Payment boundary:** provider-neutral intent/attempt/authorization contract. Remote webhook verification belongs in a trusted payment service/provider, not the GUI.
- **Photo Session boundary:** camera provider plus trigger-input provider plus optional recording capability. One capture engine handles all trigger sources.
- **Editing boundary:** local media catalog, frame/preset resolver and deterministic renderer/effects pipeline.
- **Save / Export boundary:** independent local/cloud/printer targets and per-target recovery.
- **Storage/manifest:** immutable session configuration, original artifact metadata, edit recipe, payment reference and output-target attempts.

Forbidden coupling:
- payment provider code must not open/close the camera;
- camera provider code must not decide payment state;
- frontend code must not increment shot counts or authorize payments;
- editing must not overwrite original captures;
- cloud failure must not delete local outputs;
- printer retry must not repeat capture or rendering;
- module settings must not mutate an active session's frozen configuration.

## 10. Implementation roadmap and gates

Work is sequenced so product model and core contracts are correct before more visual polish. Do not treat the existing branch's UI changes as proof that this operation model is implemented.

### Phase A — Product contract and capability audit

Deliverables:
- this operation plan reviewed and accepted;
- current implementation inventory mapped to four modules;
- customer and operator state diagrams;
- decision log for timer semantics, early end/cancel, frame/photo selection, video duration and payment confirmation;
- implemented/planned/unavailable capability matrix;
- requirement-to-state-transition, module-contract, persistence and acceptance-test traceability.

See [MODULAR_OPERATION_AUDIT.md](MODULAR_OPERATION_AUDIT.md) for the current implementation inventory, customer/Operator state diagrams, decision log, capability matrix and traceability table.

Exit gate: operational rules and the capability audit are accepted for planning. Exact wording for cancellation/error rules 62–68 remains unresolved; Phase B design may proceed, but implementation of any behavior depending on those rules is blocked until their wording is restored or explicitly clarified. No behavior is inferred.

### Phase B — Module/configuration contracts

**Status:** Phase B foundations include StoreConfig v3, profile readiness resolution, runtime capability preflight, immutable modular profile snapshots, immutable frame assets, persisted edit recipes and the customer gallery/editor. Phase C has progressed from the TimedPhotoSession state machine to an opt-in timed Runner and Wails customer integration. Per-trigger countdown and inter-capture interval now consume the immutable PhotoSession profile values; the absolute camera-ready deadline is not extended by either delay. Operator-confirmed timed interruption recovery is implemented for fully consistent committed-photo sets. Fault-injection confirms camera disconnect, countdown cancellation, partial camera writes and fail-closed handling when a published photo is ahead of the manifest. Reconciliation of that last crash window, physical accessory integration and recording remain outstanding. Video remains unavailable. Exact source wording for cancellation/error rules 62-68 is not present in the durable audit, so no behavior is inferred from those rule numbers. See [MODULAR_CONFIGURATION_CONTRACTS.md](MODULAR_CONFIGURATION_CONTRACTS.md).

Deliverables:
- versioned StoreConfig evolution and migration tests;
- module enablement/lock model;
- Payment not-required/required policy contract;
- Photo Session duration/quota/trigger/recording configuration;
- Editing preset/selection configuration;
- Save / Export independent target configuration;
- frozen per-session config and manifest schema.

Exit gate: old v1/v2 profiles migrate safely; invalid or unsupported required capabilities fail before payment/camera; no silent downgrade.

### Phase C — Photo Session engine

Deliverables:
- timed session lifecycle;
- one trigger command shared by touch, mouse and accessory adapters;
- atomic shot reservation/counting and duplicate-trigger protection;
- session expiry and early-end behavior;
- safe camera stop and session recovery;
- optional recording interface plus synthetic tests; real recording gated on supported hardware.

**Progress — 2026-12-12, first domain slice:** added `internal/booth/session/photo_session.go` with a mutex-protected TimedPhotoSession state machine and `PhotoSessionRuntimeSnapshot`. Added optional `photo_session` metadata to version-4 manifests with validation against the immutable profile duration/quota and trigger-source allowlist. Older version-4 manifests without this field remain valid. Unit tests cover delayed camera readiness, quota/timer independence, duplicate and concurrent triggers, failed-capture quota release, customer early end and manifest persistence/validation.

**Progress ? 2026-12-12, partial editing boundary:** version-4 Editing manifests and the desktop editing catalog now accept a partial capture set only when the timed runtime snapshot is finalized and its successful-photo count exactly matches the committed captures. Default frame selection prefers an immutable allowlisted frame with an exact slot count; the customer catalog chooses a frame that fits the partial gallery, and preview/confirmation still enforces exact slot-to-capture matching. Legacy fixed-slot frame sessions cannot enter partial editing. Focused tests cover the finalized-only catalog boundary and exact-slot recipe selection.

**Progress ? 2026-12-12, Runner timed-capture branch:** an opt-in workflow.Runner timed mode now keeps the camera open, starts the timer after Camera.Open, accepts normalized trigger events through one channel, persists validated/published captures, treats quota independently from duration, and finalizes on timer expiry or customer-end input. The existing fixed-count path remains unchanged. Fake-camera integration coverage verifies quota completion does not end the timed session before its deadline.

**Progress — 2026-12-12, Wails/customer integration:** fresh sessions enable the timed Runner path when the immutable PhotoSession module is enabled. Wails exposes token-validated `TriggerPhotoCapture` and `EndPhotoSession` methods; Go generates event IDs and timestamps, and enforces the snapshotted trigger-source allowlist. The customer capture screen now shows the remaining timer and committed-photo count, a touch/mouse Take photo control, and Finish session. Finish is distinct from Cancel: it preserves committed captures and proceeds through finalized timed metadata into the existing editing boundary. If the timer expires or the customer finishes before taking any photo, the session ends as cancelled and does not enter an empty editor. Timed sessions interrupted during preflight/capture are classified as inspect-only rather than offered to the fixed-count resume path. The generated Wails bindings and frontend bundle are updated. Desktop tests exercise the Wails-facing actions and an end-to-end fake-camera timed session.

**Progress — 2026-12-12, per-trigger countdown and interval:** the timed Runner now reads CountdownNanoseconds and IntervalNanoseconds from the immutable PhotoSession profile. Each accepted trigger receives its own visible countdown before capture. The interval begins after a successfully committed capture; early/stale triggers are rejected until the interval expires, and the customer trigger button follows the countdown/cooldown projection. Countdown and interval run inside the original camera-ready session deadline; if countdown reaches the deadline, the reserved shot is released without capture and the session finalizes on time. Tests cover accepted-trigger countdown, early-trigger rejection, interval expiry, and deadline expiry during a longer countdown.

**Current implementation boundary:** timed interruption/recovery is implemented for a single durable reservation, including explicit reconciliation of one fully decoded next-sequence JPEG and fail-closed inspection for ambiguous/staged evidence. A generic PhotoTriggerAdapter interface and Runner fan-in now route external inputs through the same trigger channel as touch/mouse; config accepts the accessory source but the current Wails station still rejects it because no production adapter is registered or advertised in runtime capabilities. No concrete physical accessory/protocol has been selected or accepted. The physical B525 provider and Wails session-preview wrapper have now passed opt-in hardware smoke tests: five live 1280x720 frames followed by a still capture from the same provider, and four session-preview frames plus still capture while the wrapper remained active. This is provider/session-preview acceptance, not a full Wails customer-screen/touchscreen kiosk walkthrough. Native Media Foundation emits close-time HRESULT warnings although Close returns nil; track this for cleanup follow-up. Video remains unavailable and fail-closed because no real recorder is implemented for the selected camera/OS. Windows subprocess tests now use parent-side Process.Kill to force-terminate a child at three durable boundaries; this is not machine power-loss testing or a kill/restart of the actual Wails kiosk.

**Software exit gate:** repeated timed sessions enforce duration and still quota independently, preserve committed captures, reject duplicate/concurrent triggers, route registered adapters through the shared capture path, and recover from the tested process-termination windows without silently promoting ambiguous files. Root and Wails test suites plus Windows production build must pass. **Phase C release gate remains open** until a concrete accessory is selected/tested (if required), supported video is implemented or explicitly excluded from the first release, and physical-camera kiosk acceptance plus machine power-loss testing are completed.

**Progress — 2026-12-13, frame-package overlay asset contract:** the immutable .pbframe package format now accepts one optional overlay.png payload alongside its existing definition, preview and license files. The asset is fully decoded and validated as a bounded transparent PNG, limited to 4 MiB / 16 megapixels / 4000 pixels per dimension, and must exactly match the frame canvas dimensions. The archive manifest records its size, media type and SHA-256; install/list/validate verify it as part of the immutable package. Existing packages without overlays remain compatible. This slice only packages and verifies the asset: it does not yet snapshot overlays into active sessions, composite them during rendering, or expose overlay choices in the customer UI.
### Phase D — Output Editing engine

Deliverables:
- extended declarative frame package metadata;
- versioned filter-preset model;
- safe overlay/filter composition pipeline;
- photo gallery/catalog API;
- preview and final render from one immutable edit recipe;
- golden-image, determinism, memory and time-bound tests.

Exit gate: customer can select captured photos and enabled frame/filter presets; final output matches preview and original media remains unchanged.

### Phase E ? Customer Mode experience ? IMPLEMENTATION COMPLETE; SITE VISUAL ACCEPTANCE PENDING

Implemented deliverables:
- ready/welcome state driven by the safe public projection of enabled modules;
- payment-required remains unavailable/false while the trusted verifier is absent (Payment locked OFF);
- timed capture screen with trigger feedback, timer/quota status and guarded finish behavior;
- automatic fixed-count capture screen when Photo Session is OFF, with no timed-only controls;
- captured-photo gallery and customer frame/shared-filter editor when Output Editing is ON;
- validated default-frame auto-compose when Output Editing is OFF;
- local-save result, retry and recovery feedback; supported output-target outcomes remain truthful;
- touch-sized controls, mouse support, guest-safe timeout/error/recovery copy;
- fullscreen kiosk and PIN-protected Operator Mode preserved.

Implementation exit gate: satisfied by the customer-flow DTO and module-state tests, timed/fixed-count workflow suites, editing/auto-compose tests, frontend production build and Wails production build. Manual visual review of both capture modes and physical touchscreen/digitizer acceptance at a deployment site remain a site-acceptance item. Payment verification, cloud delivery and physical printer acceptance are outside Phase E and remain in Phases G/F respectively.

### Phase F — Save / Export hardening

Deliverables:
- local output as durable baseline;
- independent printer-target UX and physical acceptance;
- cloud upload contract, secure short-lived QR and deletion/retention policy;
- target-specific retry/reconciliation;
- photo/video artifact support.

Exit gate: local output survives every optional-target failure; cloud QR cannot access another session or remain valid beyond policy; printer status is truthful and duplicate-safe.


**Progress - 2026-12-13, LAN/cloud delivery direction confirmed:** Product owner approved direct LAN delivery over HTTP as an optional, explicitly acknowledged trusted-LAN mode; no domain or Internet connection is required for that path. Product owner also confirmed a future optional PhotoBooth-hosted cloud storage/download service using a shared PhotoBooth domain and publicly trusted HTTPS; a store-owned custom domain may be supported but is not mandatory. LAN and cloud may be enabled together, while local save remains mandatory and independent. The shared cloud domain does not solve private LAN DNS/reachability. ADR 0039 now separates the two transport/security contracts and records their distinct gates. The hosted-cloud boundary is now specified separately in [ADR 0040](../adr/0040-photobooth-hosted-cloud-media-service.md), covering all six design slices: enrollment/authentication, upload protocol, tenant isolation, shared-domain downloads, quotas/billing/bandwidth, and retention/deletion/abuse. No listener, QR route, cloud uploader, StoreConfig enablement or runtime behavior is implemented yet. See [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md) and [ADR 0040](../adr/0040-photobooth-hosted-cloud-media-service.md).

### Phase G — Payment providers

Deliverables:
- one selected QR payment provider and trusted confirmation mechanism;
- QR-link/webhook service only if required by selected provider;
- coin/bill adapter only after exact device/protocol selection;
- payment attempt reconciliation and session recovery;
- security tests for duplicate, forged, late and mismatched events.

Exit gate: required payment blocks camera until verified authorization; not-required mode remains offline/free; no duplicate charge on resume; late events cannot start abandoned sessions.

### Phase H — Station acceptance and release

Deliverables:
- Windows 11 x64 and Ubuntu 24.04 LTS amd64 validation;
- touch/mouse and selected accessory tests;
- camera still capture and optional video resource validation;
- low-RAM, long-run, crash/power-loss and recovery tests;
- selected physical printer/media acceptance;
- installer/update/signing gates from deployment roadmap.

Exit gate: publish only exact OS/hardware/provider combinations actually tested. Production deployment acceptance remains separate from module feature completion.

## 11. Acceptance test matrix

| Area | Required cases |
|---|---|
| Configuration | defaults; module on/off/locked; invalid combinations; schema migration; config snapshot isolation |
| Payment | free/not-required offline; required pending/success/fail/expiry/cancel; duplicate/forged/late event; provider outage; resume without duplicate charge |
| Photo Session | timer starts after camera ready; expiry; early end; shot limit; simultaneous touch/mouse/accessory triggers; duplicate trigger; capture failure; camera disconnect; app crash/restart |
| Video | disabled path; unsupported camera; start/stop/finalize; max duration/size; disk full; interrupted recording; export only validated video |
| Editing | empty/partial/full gallery; different shot counts; frame-slot compatibility; filter selection; preview/final consistency; original immutability; corrupt/oversized asset |
| Local output | atomic save; no overwrite; disk full; retry; crash between render and save; preserve originals |
| Cloud | offline; timeout; duplicate upload; token expiry/revocation; cross-session access denied; deletion/retention; cloud failure leaves local output |
| Printer | disabled; queue unavailable; media mismatch; queued vs physically printed distinction; unknown outcome; no duplicate retry |
| Kiosk/security | guest cannot open operator settings/exit; PIN gate; no secrets or filesystem paths in guest API; QR token scope |
| Cross-platform | Windows 11 x64; Ubuntu 24.04 amd64; exact camera/input/printer provider combination and resource profile |

## 12. Explicitly out of scope for the first modular release

- Public marketplace commerce, creator payouts and arbitrary third-party executable plugins.
- General-purpose image editor with arbitrary customer uploads.
- Universal camera, accessory, payment-provider or printer compatibility.
- Cloud requirement for a normal free/local session.
- Microservices unless a selected provider genuinely requires a separate trusted service (for example inbound payment webhooks).
- Automatic deletion of customer media immediately after delivery.
- Claims of physical print completion based only on spooler submission.
- Video recording on hardware that has not passed capability and resource validation.

## 13. Product-owner approval record ? 2026-12-07

The product owner reviewed and approved the Phase A operational rules. All proposed rules in the reviewed inventory are accepted except where the explicit decisions below refine or override generic proposal wording.

### 13.1 General principles

- All rules and proposals under **General principles** are approved.
- The modular, operator-configured, local-first product direction and four-module model are accepted.

### 13.2 Payment

- The operator chooses whether payment is required or not required/free.
- The first payment experience displays a QR code configured by the operator; QR display is not tied to a specific provider.
- Every payment method/provider must have a trusted verification path through an API call or webhook before the camera session may start.
- Payment verification may call an HTTP API on a local management machine/service, or a cloud/third-party provider API.
- API verification uses bounded retries. Webhook waiting has a timeout. Both paths validate transaction identity, amount/reference and authenticity before authorization.
- If a customer cancels after paying, show a clear warning before confirmation that the payment will be lost; no refund is implied by cancellation.
- All other reviewed Payment proposals are approved, subject to these refinements.

### 13.3 Photo Session

- The customer may end the session early.
- Operator does not get a separate early-end control under the approved customer-flow rule.
- Before confirming early cancellation of a paid session, warn the customer that the payment will be lost.
- The four previously recorded camera/timer/quota/video rules remain approved.
- Trigger behavior and all other reviewed Photo Session proposals are approved.

### 13.4 Output Editing

- The customer selects one frame for the entire selected photo set; the same frame applies to all selected photos.
- A frame may define a flexible number of photo slots and flexible dimensions for those slots; do not assume a fixed universal slot count or size.
- The proposed Output Editing flow and all other reviewed rules are approved.

### 13.5 Save / Export

- Cloud delivery should prioritize a self-hosted deployment using the product owner's existing domain and server.
- Cloud and printer availability/selection are fixed by the Operator in the station profile; customers do not choose these targets per session.
- All other reviewed Save / Export proposals are approved.

### 13.6 Cancellation and errors

- The cancellation behavior identified as rule 62 is configurable by the Operator.
- Rules 63?68 and the remaining reviewed cancellation/error proposals are approved.

## 14. Remaining implementation decisions (not blockers to the approved product rules)

The operational rules are approved. The following technical choices remain for the relevant implementation work and must not be guessed prematurely:

1. Select the first payment verification API/service and its request/response contract; support either local management HTTP or cloud/third-party API.
2. Select whether the first integration uses API polling, webhook delivery, or both; define retry/backoff and webhook timeout defaults.
3. Decide whether and when to add a coin/bill acceptor, after selecting an exact device and protocol.
4. Define the self-hosted cloud service API, deployment topology, authentication, retention/deletion, public QR/download token scope and operational cost limits.
5. Define concrete frame package schema details for flexible slot counts/dimensions and validate renderer/print constraints.

These are implementation design choices. They do not reopen the product rules approved above.


## 32. Durable timed capture reservation and crash reconciliation ? 2026-12-12

### Implemented

- On accepting a timed trigger, persist the runtime snapshot containing exactly one `reserved` trigger record and its next sequential shot number before countdown begins or camera capture is invoked. If this manifest write fails, the Runner returns without starting the capture.
- Recovery discovery remains read-only. It can classify a timed interruption with one pending reservation when the manifest and capture directory prove either (a) no JPEG was published for that reservation, or (b) exactly one additional sequential JPEG was atomically published.
- For the published-image case, discovery requires a complete JPEG decode and a narrowly empty staging layout (no staging directory, an empty staging root in the narrow cleanup window, or exactly one empty attempt directory left by atomic publication). It does not mutate the manifest or files.
- The existing explicit Operator action `Recover saved photos` re-reads the manifest and verifies the single pending reservation. If the JPEG exists, it marks that reservation succeeded and increments durable progress exactly once. If no JPEG exists, it marks the reservation failed. It then closes the old timed session with `process_interrupted`, changes to `PhaseEditing`, persists, and rescans before opening the customer gallery.
- Fixed-count sessions without a durable timed reservation do not inherit this reconciliation rule; a file-count mismatch remains `inspect_only`.
- Partial staging content, unexpected/multiple staged attempts, extra captures, missing/multiple reservations, invalid JPEGs, and inconsistent runtime counters remain fail-closed. No staging artifact is promoted and no camera/timer is resumed.

### Validation

- Root `go test -count=1 ./...` PASS; focused session/workflow tests PASS after the final staging/reservation validation tightening.
- Desktop Wails module `go test -count=1 -tags webkit2_41 ./...` PASS, including `TestContinueRecoveredPhotoEditingReconcilesOneReservedPublishedCapture`.
- Root session/workflow vet and desktop `go vet -tags webkit2_41 ./...` PASS.
- Frontend `npm run build` PASS; Wails Windows build and binding generation `wails build -nopackage -m` PASS.
- `git diff --check` PASS after removing trailing whitespace from regenerated `wailsjs/go/models.ts`.
- No true OS process-kill/power-loss test or physical camera acceptance performed.
- No commit, push, merge, reset, checkout or stash performed.


## 33. Timed reconciliation negative test matrix ? 2026-12-12

### Added coverage

- Multiple in-flight reservations for one interrupted timed session.
- Two unexpected extra JPEGs beyond the one next-sequence JPEG allowed by a single reservation.
- A JPEG with a valid header but truncated/corrupt scan payload.
- Non-empty staging attempt remaining after a JPEG appears published.
- Reservation sequence not matching `CompletedShots + 1`.
- Each case must remain `RecoveryInspectOnly`; the test compares manifest bytes before/after discovery to prove read-only behavior.
- Existing fixed-count stale-manifest test confirms an extra JPEG without a timed reservation remains inspect-only; existing partial camera write test covers staged partial data.

### Validation

- Focused negative matrix repeated five times: PASS.
- Root `go test -count=1 ./...`: PASS.
- Root `go vet ./internal/booth/session ./internal/booth/workflow`: PASS.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Frontend `npm run build`: PASS.
- Production code unchanged; Wails binary build not rerun. No physical camera or OS process-kill acceptance.


## 34. Timed-session abrupt process-exit recovery tests (2026-12-12)

### Implemented

- Added a subprocess-based recovery test harness. A child Go test process writes a durable interrupted-session filesystem state, then exits via `os.Exit(86)` (bypassing deferred cleanup); the parent inspects the persisted session after the child process is gone.
- Exercised three interruption boundaries:
  1. **After durable reservation, before capture:** one prior committed photo remains; the reserved next shot has no published JPEG. Recovery classifies the session as `timed_session_interrupted` and retains only the committed photo.
  2. **During staging write:** a partial staging artifact remains. Recovery now classifies the session as `inspect_only`; it does not offer normal timed recovery based solely on the committed capture count.
  3. **After atomic JPEG publication, before manifest progress update:** the next sequential JPEG exists while the manifest still has one prior committed photo and one durable reservation. Recovery recognizes the one-time reconciliation case and exposes both validated captures.
- The new test exposed a scanner gap: non-empty staging previously disabled reservation reconciliation but could still fall through to normal timed interruption recovery when committed counts matched. `InspectRecoveryRoot` now marks that reservation evidence invalid so the session remains inspect-only.
- No production runner hooks or public APIs were added for testing. The subprocess fixtures model the durable filesystem states at each boundary; they do not claim to execute the actual Wails process or force an OS-level `TerminateProcess`/power loss.

### Validation

- `go test -count=1 ./internal/booth/session -run 'TestTimedRecovery(SurvivesAbruptChildProcessTermination|CrashChild)$' -v`: PASS for all three subprocess-exit scenarios.
- Root `go test -count=1 ./...`: PASS.
- Root `go vet ./internal/booth/session ./internal/booth/workflow`: PASS.
- Desktop Wails `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Desktop Wails `go vet -tags webkit2_41 ./...`: PASS.
- Frontend `npm run build`: PASS.
- Wails Windows build/binding generation `wails build -nopackage -m`: PASS.
- `git diff --check`: PASS (only existing LF/CRLF normalization warnings).
- Still outstanding: true external OS process kill, machine power-loss, actual Wails kiosk termination/restart, and physical camera unplug acceptance.
- No commit, push, merge, reset, checkout, stash or clean performed. Existing worktree changes and deleted historical handoffs are preserved.


## 35. Windows Media Foundation still-capture readiness declaration fix (2026-12-12)

### Root cause

- Running `run-photobooth.ps1` and starting a session failed at profile readiness with: `camera provider "windowsmf" does not currently advertise still capture`.
- The active local station config was valid for this provider: `windowsmf`, 1280x720, 30 FPS.
- `observeProfileCapabilities` opens the configured provider and passes `provider.Info().Capabilities` into `workflow.ResolveProfile`.
- The Windows MF worker successfully opened the MJPEG stream and advertised `Preview=true` and `FrameCaptureFromStream=true`, but omitted `StillCapture=true` from `camera.Info`. `ResolveProfile` correctly requires `StillCapture` before allowing a session.
- This was a capability declaration omission, not evidence of a camera hardware or station-config failure. The provider's still-photo implementation reads a frame from the already-open MJPEG stream and persists it as JPEG; it does not require a separate still-image mode.

### Fix

- Added `streamCapabilities` in `internal/booth/camera/windowsmf/provider_windows.go`; it advertises preview, frame capture from stream, and still capture, and defensively copies supported resolutions.
- Windows MF startup now uses this shared capability declaration.
- Added `TestStreamCapabilitiesAdvertiseStillCaptureFromMJPEGStream` to prevent regression.
- No readiness checks were bypassed and no config was modified.

### Validation

- `go test -count=1 ./internal/booth/camera/windowsmf`: PASS.
- Root `go test -count=1 ./...`: PASS.
- Root `go vet ./internal/booth/camera/windowsmf ./internal/booth/workflow`: PASS.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Wails Windows build `wails build -nopackage -o PhotoBooth.exe`: PASS.
- `git diff --check`: PASS after removing whitespace-only lines regenerated in `apps/desktop-player/frontend/wailsjs/go/models.ts`.
- Not yet verified in this step: opening the actual Wails UI and completing a physical-camera session after the rebuilt binary. User should rerun `.
un-photobooth.ps1` and retry Start Session.
- No commit/push. Existing worktree changes preserved.

## 38. Phase C timed-session hardening and accessory adapter seam (2026-12-13)

- Added session.PhotoTriggerAdapter with Source, Start and Close lifecycle methods. StartPhotoTriggerAdapters validates unique sources, starts adapters, binds the adapter's registered source onto every emitted event (so the event cannot spoof its source), forwards into the same bounded channel used by the timed Runner, and cancels/closes/joins all adapter workers during session cleanup.
- Added Config.TimedTriggerAdapters to the workflow Runner. A session may now use a trigger channel, registered adapters, or both. Adapter source must be present in the immutable session trigger allowlist. The actual camera capture, reservation, deduplication, quota, countdown and interval logic remains one shared path.
- StoreConfig accepts the future accessory trigger source, but ResolveProfile now fails closed for every configured trigger that is not currently available instead of silently dropping it. No physical accessory is claimed as supported; there is no selected device/protocol or production adapter yet.
- Added camera.VideoRecordingProvider with bounded request/result metadata and a synthetic fake-camera implementation plus lifecycle/bounds tests. The synthetic output is deliberately non-playable. Real camera providers, timed Runner start/stop/finalize integration, playable-container validation, and operator duration/format/size policy remain pending; production readiness remains fail-closed.
- Live camera disconnect and partial JPEG-write failures now persist the accepted trigger as failed before the Runner returns. The shot quota and completed-photo count remain unchanged. A crash after atomic JPEG publication but before progress-manifest persistence still retains the durable reserved state for the existing explicit one-time reconciliation path.
- Reworked TestTimedRecoverySurvivesAbruptChildProcessTermination: the child writes one of three durable filesystem states and remains alive; the parent forcibly terminates it using os.Process.Kill (Windows TerminateProcess) before recovery inspection. The three cases cover reserved-before-capture, non-empty partial staging, and published JPEG-before-manifest. The test passed five consecutive repetitions.
- Physical Logitech B525 hardware smoke on ShinPc: PASS. The Windows MF provider returned five valid 1280x720 live JPEG frames and then captured a valid 1280x720 still from the same open provider. The Wails sessionPreviewProvider wrapper also returned four increasing-sequence live frames, captured a still while preview remained active, and resumed preview afterward. These opt-in tests are in windowsmf/hardware_smoke_test.go and session_preview_hardware_windows_test.go. Both runs logged native Media Foundation close-time HRESULT warnings (release media type HRESULT 2; shutdown source HRESULT 3222093445; release source HRESULT 1) while Close returned nil; investigate whether this is benign library cleanup noise or a resource-release defect.\n- Remaining Phase C hardware/release gates: select and implement a concrete physical accessory/protocol; implement a real video recorder only after the camera/OS combination proves support (currently fail-closed); test actual machine power loss; and perform the full Wails customer-screen/touchscreen kiosk acceptance. The forced subprocess termination test is not a power-loss or actual Wails-process acceptance test.

## 39. Phase C first-release scope decision (2026-12-13)

### Product-owner decision

The product owner approved a deliberately narrower first release:

- **Supported customer trigger inputs:** touch and mouse only.
- **Deferred:** physical shutter/accessory triggers. No device model or protocol is selected; do not advertise, expose, or imply physical accessory support in the first release.
- **Deferred:** video recording. Do not expose recording controls or advertise recording support. Keep production capability checks fail-closed.
- Existing generic adapter/interface experiments may remain internal groundwork, but they are not first-release features and must not make accessory input appear selectable or supported.
- Existing synthetic fake video provider is test-only and does not count as recording support.

### Revised Phase C exit criteria

Phase C can close for the first release when all of the following pass:

1. Build and test the actual Wails desktop application on the target Windows environment.
2. With the physical Logitech B525 active, launch the built app and verify the customer Capture screen displays a continuously updating live preview.
3. Verify touch/mouse can trigger still capture while preview is active; confirm captured still feedback, countdown/interval, shot quota, session timer, early customer end, and transition to Output Editing.
4. Verify camera preview and camera resources stop cleanly when the session ends and the app returns to Customer Mode.
5. Exercise an actual Wails app process termination/relaunch against a controlled test session and verify recovery UI/state. Do not confuse the existing Go child-process kill test with this application-level acceptance.
6. Investigate the Media Foundation close-time HRESULT warnings observed during B525 hardware smoke. Either resolve them or document evidence that they are benign and that camera resources are released/reopen successfully.
7. Confirm deferred accessory/video options are absent or unavailable in the first-release customer/operator experience and that configurations requiring unsupported capabilities fail closed.

### Explicitly deferred beyond first release

- Selecting, implementing and physically accepting a concrete accessory model/protocol.
- Production video recording lifecycle, playable output validation, and operator recording limits.
- Machine power-loss testing. Keep it as later operational hardening; controlled app-process termination/recovery is the Phase C first-release gate.

No commit, push, merge, reset, checkout, stash or clean was performed for this scope decision.


## 40. Phase C first-release teardown diagnostics fixed (2026-12-13)

- Repeated B525 provider smoke runs reproduced cleanup warnings on every close. Inspection of the vendored windows-camera-go COM wrappers found that IMFMediaType.Release and IMFMediaSource.Release compared IUnknown::Release's ULONG reference-count return value to S_OK as though it were an HRESULT. Non-zero reference counts 2 and 1 were therefore false cleanup errors.
- Corrected those Release wrappers to invoke the native release and ignore its reference-count return while retaining their Go error-returning API for compatibility.
- The remaining Shutdown result 0xC00D3E85 is MF_E_SHUTDOWN: the Media Foundation source was already shut down. Treat this specific state as idempotent while still releasing the source COM reference; all other shutdown errors remain surfaced.
- Added regression coverage for MF_E_SHUTDOWN idempotency and recorded the vendored compatibility patch.
- Vendor module tests: go test -count=1 ./camera/v1 ./windows/mf from third_party/windows-camera-go: PASS.
- Physical B525 provider smoke repeated three times: PASS. Each cycle opened the camera, read five valid 1280x720 preview frames, captured a still from the same provider, and closed it. No close-time warnings appeared after the fix, and the next cycle reopened successfully.
- First-release Phase C now has only two in-scope acceptance gates: actual Wails customer-screen/touch/mouse journey with the physical B525, and actual Wails app process termination/relaunch recovery. Physical accessories, video recording and machine power-loss tests are explicitly deferred.
- No commit/push/reset/checkout/stash/clean performed.


## 41. Phase C first-release acceptance complete (2026-12-13)

### First-release scope

The approved first release supports touch and mouse only. Physical shutter/accessory triggers and video recording remain deferred, unavailable and not advertised. The generic accessory adapter seam and synthetic video fake are internal/test groundwork only. Machine power-loss testing is deferred beyond the first release.

### Physical B525 customer journey — PASS

Updated and ran apps/desktop-player/ui-camera-preview-smoke.ps1 against the built Wails app and physical Logitech B525. The UI Automation smoke verified:
- Customer Mode starts with a live camera preview.
- Starting Photo Session opens the session live-preview surface.
- Three native Win32 mouse clicks trigger still captures; the durable manifest records source=mouse for all three successful triggers, and the 3/3 quota is reached.
- Customer can end the session early after the quota is reached.
- Output Editing gallery opens; selection preview is non-mutating; confirmation renders and saves the local photo.
- Returning to Customer Mode restarts the live camera preview.
- All temporary session/output data is cleaned after the run.

Command from apps/desktop-player: powershell -NoProfile -ExecutionPolicy Bypass -File .\\ui-camera-preview-smoke.ps1.

### Kiosk behavior — PASS

Updated the kiosk smoke's stale start-button selector to the current Take Photos label and ran ui-kiosk-mode-smoke.ps1. It verified fullscreen Customer Mode on startup, Escape and F11 cannot exit fullscreen in Customer Mode, and a new process started with --kiosk returns to fullscreen Customer Mode. Camera preview was intentionally disabled for this window-mode-only test; the separate B525 customer journey above ran with the camera enabled.

### Actual Wails process termination and recovery — PASS

Added apps/desktop-player/ui-process-recovery-smoke.ps1. It:
- Starts the built Wails app against an isolated temporary data root and physical B525.
- Captures and commits one real still photo during a timed session.
- Uses Stop-Process -Force on the actual Wails process (not os.Exit and not a cooperative shutdown).
- Relaunches the same executable against the same data root; verifies B525 preview reopens and the interrupted timed session appears in the operator recovery panel.
- Performs first-run operator PIN setup with a disposable test PIN in the temporary data root only; no real station credential is read or changed.
- Recovers the saved photo into Output Editing and verifies the original JPEG remains unchanged.
- Cleans the temporary data root after success.

The first real process-kill run exposed a recovery defect: a session stopped between triggers has no pending reservation because its last trigger is already durably marked succeeded. ContinueRecoveredPhotoEditing incorrectly required a reserved event. The recovery logic now accepts the no-pending-reservation case only when successful photo count, manifest completed-shot count and verified committed JPEG set agree exactly. The existing in-flight reservation reconciliation path remains fail-closed. Added TestContinueRecoveredPhotoEditingAfterCommittedTimedCaptureWithoutPendingReservation. Both the existing published-but-not-manifested reservation test and the new committed-between-triggers test pass.

Command from apps/desktop-player: powershell -NoProfile -ExecutionPolicy Bypass -File .\\ui-process-recovery-smoke.ps1 -KeepDataOnFailure.

### Camera teardown diagnostics — resolved

The vendored windows-camera-go COM Release wrappers were corrected because IUnknown::Release returns a reference count, not an HRESULT. MF_E_SHUTDOWN is treated as an idempotent already-shutdown state while the COM reference is still released. Vendor tests pass, and the physical B525 provider smoke passed three consecutive open/preview/still/close/reopen cycles without cleanup warnings.

### Touch and mouse evidence

- Mouse: exercised end-to-end in the physical Wails customer UI smoke above.
- Touch: the Wails TriggerPhotoCapture API accepts and tests the touch source; profile readiness advertises both touch and mouse. ShinPc has no physical touchscreen/digitizer enumerated, so panel-specific touch interaction is a deployment-site hardware check rather than an acceptance claim for this machine.

### Final validation on ShinPc — PASS

- Root: go test -count=1 ./...
- Root: go vet ./...
- Desktop: go test -count=1 -tags webkit2_41 ./...
- Desktop: go vet -tags webkit2_41 ./...
- Wails: wails build -nopackage -o PhotoBooth.exe
- git diff --check (exit 0; only repository LF/CRLF normalization warnings)
- Physical B525 provider smoke: three repeated cycles.
- Vendor windows-camera-go tests: go test -count=1 ./camera/v1 ./windows/mf.

**Phase C is closed for the approved first-release scope.** Remaining items are explicitly deferred: physical touchscreen panel validation at a booth that has a digitizer, physical accessory model/protocol selection, production video recording, and machine power-loss testing. The next planned work is Phase D frame-package overlay/session rendering integration; do not infer filter application scope until the product owner clarifies per-photo vs shared/composition behavior.

No commit, push, stage, reset, checkout, stash or clean was performed. Existing worktree modifications and deleted historical handoffs were preserved.

## 42. Phase D progress - session-owned overlay composition (2026-12-13)

### Implemented

- Extended verified installed-frame capability metadata to carry the Manager-verified optional overlay path. Profile snapshot creation records the overlay SHA-256 and deterministic session filename while excluding the mutable installed path from persisted JSON.
- Added immutable per-session overlay snapshots (frame-package-NNN-overlay.png) next to the matching immutable frame definition. Snapshot creation uses bounded regular-file reads, verifies the preflight digest, publishes without overwrite, and enforces a 16 MiB aggregate overlay budget.
- Recovery/session validation verifies overlay filename, bounded regular-file identity, SHA-256, and rejects undeclared overlay artifacts. Legacy sessions reject managed overlay artifacts. Resume and retention/cleanup allowlists recognize only the validated overlay naming pattern and bounded size.
- Added ReadFramePackageOverlaySnapshot and ResolveEditRecipeOverlay; the frozen selected frame determines the overlay. No mutable installed package path is consulted at render time.
- Added deterministic render.Renderer.RenderWithOverlay: render the existing frame layout, decode a bounded transparent PNG matching the exact canvas, alpha-composite it over the layout, then atomically encode the final JPEG. No arbitrary asset path, script, network fetch or executable package content is accepted.
- Wired the same workflow helper into preview, final confirmation and the fixed-count Runner final render. Frames without overlays preserve existing rendering. A frame that declares an overlay fails closed if the renderer does not implement overlay composition.
- Added session snapshot immutability/tamper tests, renderer alpha-composition test and extended preview/final parity integration test using a real session-owned secondary-frame overlay.

### Validation completed

- Focused session, render and workflow overlay tests: PASS.
- Existing immutable frame snapshot test: PASS.
- Extended TestPreviewSessionEditMatchesFinalRenderWithoutMutatingSession with a secondary-frame overlay: PASS; preview JPEG byte-matches the final render.
- Root go test -count=1 ./...: PASS.
- Root go vet ./...: PASS.
- Desktop go test -count=1 -tags webkit2_41 ./...: PASS.
- Desktop go vet -tags webkit2_41 ./...: PASS.
- Wails build -nopackage -o PhotoBooth.exe: PASS (Windows/amd64 production build).
- Frontend npm run build from apps/desktop-player/frontend: PASS.
- git diff --check: PASS; only existing LF/CRLF normalization warnings.

### Still pending in Phase D

- Manual visual review of real customer-selected overlay packages in the Wails customer UI; current integration coverage proves pixel composition and preview/final byte parity, not operator-facing visual quality.
- Versioned filter-preset model and deterministic filter pipeline remain separate work. Filter scope (per-photo vs shared/composition) remains unspecified and is not guessed or exposed.
- Overlay package ingestion exists; no new UI for installing/editing packages is added in this slice.

No commit, push, stage, reset, checkout, stash or clean performed.

## 43. Shared filter semantics and implementation - 2026-12-13

Product-owner decision: a customer chooses at most one filter for the entire selected photo set. The same filter is applied to every selected source photo; per-photo filter choices are not supported. Empty selection means Original.

Implementation now includes deterministic local Go presets grayscale, mono (compatibility alias), sepia, brightness, contrast and saturation. Operator frame.allowed_filter_presets controls which filters are exposed; frame.default_filter_preset supplies the initial choice. Runtime readiness advertises only implemented presets. Immutable profile validation checks unique allowlist entries, supported membership and default membership. Edit recipe validation permits zero or one preset and rejects unallowlisted/unsupported IDs or multiple selections.

The filter runs on every selected source capture before slot crop/fit and frame composition; optional immutable session-owned overlay is composited last. Original capture files are never modified. Preview and final render share this path, and the filter ID is covered by the frozen recipe digest. The Wails editor now shows Original plus the operator-enabled filter choices.

Tests added for filter transforms, source immutability, unknown preset rejection, and preview/final byte parity using sepia with a secondary-frame overlay. Manual visual review on representative real booth photos remains pending; do not claim final color-quality acceptance until completed. LUT/custom filter packages remain out of scope. Payment verification and cloud delivery remain unimplemented.


## 44. Capture quota vs frame slots, operator module visibility and starter content - 2026-12-13

Capture quota and composition slot count are now separate. capture.shots counts originals captured during the Photo Session; a frame may consume any positive number of photos up to that quota. For five captures and a three-slot frame, the editing recipe maps three selected capture IDs to the three slots; two original captures remain preserved and unselected. Frames requiring more slots than the capture quota are rejected. Legacy session snapshots now carry legacy_slot_count; old snapshots remain readable through compatibility fallback. Timed modular sessions no longer fail preflight solely because a frame has fewer slots than the capture quota; fixed-count non-editing runner flows retain exact-count validation.

The customer preview status now uses a clear dimension string and explicitly says nothing has been saved. Four deterministic filter presets were added: Warm, Cool, Vintage and Matte. Three built-in declarative frame templates were added and embedded in the desktop binary: Minimal Three (3 slots), Editorial Four (4 slots), Classic Five (5 slots). They install into station-local frame templates without overwriting operator files and are available from the Settings template picker.

Settings now explains module state and the dependency order Payment -> Photo Session -> Output Editing -> Save/Export. This is an informational panel, not yet active on/off or arbitrary reorder controls. Payment remains unavailable until a trusted verifier exists; Photo Session and Save/Export are mandatory; Output Editing disablement requires a default auto-compose path. Preserve dependency order when implementing future workflow configuration.

Manual visual review of the new filters/templates with real booth photos remains pending.


## 45. Module ON/OFF controls and frame/capture decoupling follow-up - 2026-12-13

Operator requirement: module configurability means ON/OFF only; arbitrary execution-order editing is not required. The Wails Settings screen now has persisted switches for Photo Session and Output Editing. Photo Session OFF uses fixed-count automatic capture; ON uses timed customer-triggered capture. Output Editing OFF skips the customer edit boundary and auto-composes from the default frame. Auto-compose is only ready when default frame slot count equals the configured capture quota; timed sessions cannot be ended early in this mode. When editing is ON, fixed-count as well as timed capture can collect more originals than frame slots and let the editor select the subset.

Payment remains locked OFF until trusted verification is implemented. Save / Export remains locked ON while local output is the required delivery baseline. These locked states are explicit capability constraints.

Capture quota remains independent from frame slots. Activating or rolling back a frame package must never silently change the number of original photos captured. A frame may consume fewer photos when Output Editing is enabled; without editing, the default frame must consume the complete fixed-count capture set.

Validation on 2026-12-13: root tests/vet, desktop tests/vet, frontend production build and Wails Windows/amd64 production build passed. Manual customer UI acceptance remains pending. No commit/push.


## 46. Phase E start: module-driven customer-ready screen - 2026-12-13

Added a small public CustomerFlowConfig API with no Operator Mode requirement and no sensitive machine/operator fields. Customer idle/ready now shows the configured photo count, timed vs automatic capture, editing vs auto-compose, and local-save expectation. It refreshes at startup and after settings saves. Failure to load config disables session start and shows guest-safe guidance. Backend test verifies unauthenticated Customer Mode access and module/config reflection. Root tests/vet, desktop tests/vet, frontend production build, Wails Windows/amd64 production build and git diff check all passed. Manual visual acceptance remains pending.


## 47. Phase E implementation completion ? 2026-12-13

Customer Mode now reflects the configured module combination from ready state through capture and output. The public customer-flow DTO exposes only photo count, timed/manual mode, editing availability, payment-required state and local-save availability; it does not require Operator Mode and does not expose machine/operator secrets. A failed DTO load blocks session start with guest-safe guidance; a later successful refresh re-enables it.

Capture UI is mode-specific. Photo Session ON shows timed trigger/timer/quota/finish controls and guidance. Photo Session OFF runs fixed-count automatic capture and shows only progress/guidance, not timed-only actions. Finish is visibly unavailable before full quota when Output Editing is OFF, consistent with backend enforcement. Output Editing ON continues to the capture gallery/editor; OFF uses the validated default-frame auto-compose route. Save/Export remains mandatory local save; Payment remains locked OFF until trusted verification exists.

Validation on ShinPc: root go test/vet, desktop go test/vet, frontend production build and Wails Windows/amd64 production build passed. `git diff --check` passed with expected line-ending warnings. Existing automated workflow tests cover timed capture, fixed-count capture, module toggles, editing/auto-compose and recovery. Manual kiosk visual review and physical touchscreen acceptance remain pending because no touchscreen/digitizer is available on this machine.

**Phase E implementation is closed for the currently supported free/local-first scope.** Phase F/G/H release gates remain separate; no commit or push is implied by this checkpoint.


## Self-hosted cloud identity service implementation (2026-12-13)

The optional PhotoBooth cloud control-plane identity slice has been started as a separate process in the existing Go modular monolith. It is self-hosted by the project owner and uses PostgreSQL/pgx; no managed database or SaaS dependency is introduced.

- First tenant bootstrap is one-time and creates its owner account and first store. Additional tenant provisioning is a private platform-operator API, not public self-registration.
- Account passwords use Argon2id; account bearer sessions are random opaque tokens stored as SHA-256 digests with 12-hour expiry.
- Store list/create and station list/revoke operations derive tenant scope from the authenticated account session.
- Station enrollment binds a booth-generated Ed25519 public key to a single-use 8-digit pairing code. Pairing expires after 10 minutes; the booth polls with a separate high-entropy secret for a bounded 24-hour completion window.
- Station authentication uses single-use 2-minute server challenges signed by the booth Ed25519 private key. Opaque station bearer tokens are stored as digests, expire after 15 minutes and are invalidated immediately by station revocation checks.
- Composite foreign keys constrain account sessions to their tenant and station sessions/enrollments to the matching tenant/store/station hierarchy. Request parsing is bounded/strict; process-local rate limits are present as a first guard.
- **Not yet enabled for booths:** private-key generation/persistence through Windows/Linux OS credential stores, pairing UI, shop account console, account recovery/key rotation and real PostgreSQL-backed migration/concurrency/cross-tenant tests. No media upload/download API exists yet. Keep cloud delivery disabled in booth profiles until these gates are closed.

See [ADR 0040](../adr/0040-photobooth-hosted-cloud-media-service.md) and [ADR 0041](../adr/0041-self-hosted-cloud-deployment-boundary.md).


## 48. Revised output roadmap: Local Save ? Export ? LAN ? Cloud (2026-12-13)

The product owner corrected the implementation order: Cloud must not be advanced before the booth's local output and direct LAN delivery are complete. The Cloud identity API already implemented is retained as dormant foundation, but further Cloud feature work is paused. Cloud is not a prerequisite for LAN.

### F1 ? Local Save hardening (first priority)

Audit result: `internal/booth/output/local.go` already provides validated session-scoped JPEG publication via same-directory temporary file, sync/close and atomic no-overwrite publication. Captures and `rendered.jpg` are retained; disk-full errors are typed; local-only retry validates sources and does not recapture/rerender. Existing physical B525 customer journey and output-retry UI smoke provide useful acceptance evidence.

Remaining acceptance: run the latest Wails flow through editing ON and OFF; verify local-save success and target independence; exercise restart recovery around publication; verify session manifest/artifact consistency; test retention preview/apply on disposable fixtures; document storage layout, low-disk behavior and recovery. Physical power-loss and actual disk exhaustion are not claimed by existing fault-injection tests.

### F2 ? Standalone Export

Current UI has Operator-only Explorer reveal actions (`OpenPhotoOutputFolder`, `OpenPhotoSessionFolder`); these are inspection shortcuts, not an export operation. The finalized output is JPEG. There is no Save As/copy-to-selected-destination flow or approved PNG/bulk/original export policy.

Proposed first slice, pending product-owner confirmation: Operator Mode only; export the already finalized JPEG to a user-selected destination (including removable storage where available); use safe temp-write + no-overwrite publication; never rerender or mutate the session; report export independently from Local Save. Keep customer-to-phone transfer in LAN Delivery. JPEG-only initially; PNG conversion, bulk export and exporting originals are deferred unless approved.

### F3 ? LAN Delivery

After F1 and F2 acceptance, implement ADR 0039: local save first; one finalized JPEG per opaque scoped token; digest-only token persistence; bounded expiry/revocation; selected physical interface only; explicit HTTP trusted-LAN acknowledgement; no directory listing or public grant-management endpoint; streaming/rate/concurrency/timeouts; no automatic deletion. Validate QR download from representative Android/iOS devices and confirm LAN outage/client disconnect never affects local save or printer.

Resolve the remaining ADR 0039 choices before exposing the listener: station-hosted listener versus separate store LAN node (prefer station only if it cannot affect kiosk capture), trusted-client/firewall UX, expiry/download quota and operator defaults. Do not reuse SMB administration.

### F4 ? Printer acceptance (independent)

Physical printer/media acceptance remains pending. It may proceed independently when hardware is available and must not block local/export/LAN work.

### G ? Cloud Delivery (paused)

Retain ADR 0040/0041 and the identity API slice, but do not add booth cloud client, object storage, uploads, guest cloud grants, pairing UI or production deployment while F1?F3 remain open. Resume only after Local Save, Export and LAN acceptance. Cloud failure must remain independent from local save, LAN and printer.

### Work sequence

1. Close F1 audit/acceptance gaps.
2. Confirm and implement the F2 JPEG export contract.
3. Resolve ADR 0039 topology/trusted-client/firewall/default-policy gates and implement F3.
4. Resume Cloud only after LAN acceptance.


## 49. F1 targeted local-save workflow tests ? 2026-12-13

Added explicit workflow-level acceptance tests for both Output Editing module states:
- Editing ON: five originals captured, three selected into a three-slot frame, all five originals preserved, immutable edit recipe and quota retained in manifest, rendered JPEG and final local JPEG verified.
- Editing OFF: full three-photo quota auto-composed with the three-slot default frame; all originals, generated recipe, rendered JPEG, finalized manifest and published local JPEG verified; published bytes equal the finalized render.

Validation: root workflow package tests pass; output and retention package tests pass; desktop Wails customer-editing/crash-recovery and public customer-flow config tests pass; `go vet` on workflow/output/retention passes; targeted `git diff --check` passes. This is software-test evidence only. Manual kiosk review, actual restart/power-loss behavior, physical disk-full and retention operator acceptance remain pending. F1 is therefore not declared fully closed.

## 50. F1 acceptance update and F2 start gate ? 2026-12-13

The product owner confirmed that the manual Wails kiosk journey works with Output Editing ON and OFF. Automated output/retention/workflow suites and `go vet` pass. Desktop Wails retention/recovery tests also pass. Retention coverage includes dry-run safety, exact confirmation digest, changed/recent candidate rejection, unknown/symlink/incomplete/temp preservation and finalized-session validation. Recovery tests cover interrupted session discovery/resume and output consistency.

F1 software/functional acceptance is now accepted; proceed to F2. Do not overstate this as hard power-loss or physical disk-exhaustion acceptance: real destination-volume exhaustion/quota, hard power-loss durability, and a human visual walkthrough of the retention confirmation UI remain pre-release operational checks. Physical printer acceptance remains independent.

F2 first-slice baseline for implementation planning: Operator Mode only; copy the already finalized JPEG to a user-selected destination (including removable media); use a same-directory temporary file and no-overwrite publication; preserve the local source/session; no rerender, recapture, PNG conversion, bulk export or original-capture export. Export failure must not change Local Save status.

## 51. F2 Export backend foundation ? 2026-12-13

Added `output.ExportJPEG` and Operator-only Wails `ExportPhoto`. The operation copies the already-finalized local JPEG to a Save-dialog destination, preserves the source, validates paths/extension, supports cancellation and publishes through a same-directory temporary file followed by atomic no-replace hard-link publication. Tests cover byte equality, source preservation, collisions, source alias, invalid extension, cancellation and invalid/missing sessions. Desktop and output/retention/workflow targeted tests and vet pass.

This is only a backend foundation. Hard-link publication is not supported by every removable filesystem, including some FAT/exFAT configurations, so the current implementation safely errors there. There is not yet an Operator Mode UI action/session picker or physical removable-drive acceptance. F2 remains open; do not claim USB compatibility or completion. Next: design filesystem-independent no-replace publication for Windows/Ubuntu common removable filesystems, add the operator UI flow, and manually test dialog/cancel/collision/unplug scenarios.

## 52. F2 implementation update - 2026-12-13

This section supersedes the earlier F2 backend-only status in sections 48 and 51. The current worktree includes:
- Platform-specific no-replace publication: Windows `MoveFile`, Linux `renameat2(RENAME_NOREPLACE)`, and a conservative hard-link fallback on other platforms.
- Operator Settings Export panel with refreshable list of finalized local JPEG sessions and an Export action per session.
- Operator authentication is enforced by both list and export Wails methods. Customer Mode does not expose this panel or API capability.
- Native Save dialog, JPEG-only copy, cancellation handling and source/session preservation.

ShinPc validation: root full tests and vet PASS; desktop Wails full tests and vet PASS; frontend production build PASS; Windows desktop compile PASS; Linux/amd64 output-test cross-compile PASS. The cross-compile is not a Linux runtime test.

F2 remains OPEN pending manual native-dialog and kiosk acceptance, real removable-media testing (including Windows and Ubuntu FAT/exFAT), collision, cancellation and unplug/failure scenarios. Do not advance to F3 LAN until those gates are accepted. Cloud remains paused.
## 53. F2 checkpoint and Customer Delivery boundary — 2026-12-13

- F1 Local Save: software/functional scope accepted; user manually confirmed Wails kiosk flow with Output Editing ON and OFF. Hard power-loss, actual disk exhaustion/quota and physical printer acceptance remain separate operational checks.
- F2 Standalone Export: Operator Mode only. The current worktree has platform-specific no-replace publication, an Operator Settings session picker, and a native Save dialog that copies the already-finalized JPEG. Export is independent from Local Save and does not rerender or mutate session data.
- Customer Mode does not show Export and must not gain arbitrary filesystem destination selection. This is intentional. Customer-to-phone delivery is F3 LAN: a session-scoped QR/link to download the guest's finalized JPEG after local publication.
- F2 is still OPEN until manual kiosk/native-dialog, cancellation, collision, Windows removable-media, Ubuntu FAT/exFAT and unplug/failure scenarios pass. Linux cross-compilation alone is not runtime acceptance.
- F3 LAN and further Cloud work remain paused until F2 is accepted. Previously implemented Tenant + Store + Station Enrollment & Authentication API remains a dormant Cloud foundation; it is not a dependency for F3.
- Verification on ShinPc: root full Go tests/vet PASS; desktop Wails full tests/vet PASS; frontend production build PASS; Windows desktop build PASS; git diff --check PASS after generated binding whitespace cleanup.
## 54. F2 Operator Export acceptance update and F3 LAN backend start - 2026-12-16

The product owner manually tested Operator Mode Export on the Windows kiosk and confirmed that the exported JPEG file is created normally and opens as an image. The main Operator Export happy path is accepted on this environment. This is not evidence of removable-media compatibility or Ubuntu FAT/exFAT runtime behavior; cancellation, collision and unplug/failure remain separate edge checks.

F3 backend foundations now exist in the previously untracked `internal/booth/delivery` package: opaque 256-bit guest tokens with digest-only persistence, one-artifact scope, expiry/revocation, a three-download limit, JPEG integrity verification, exact attachment streaming, trusted-subnet checks, bounded concurrency/rate limits and a listener that binds only an explicit private unicast address. The handler returns generic 404 for clients outside the trusted subnet or invalid grants. Tests and vet pass.

This is not yet customer-facing LAN delivery. The package is not wired into Wails, station configuration, interface selection, firewall management or QR UI. `media_delivery.mode` remains `local`; no listener is enabled and no QR is emitted. F3 is IN PROGRESS at backend-foundation level only.

Validation on ShinPc: delivery package tests/vet PASS; root full tests/vet PASS; desktop Wails full tests/vet PASS; frontend production build PASS; Windows desktop build PASS; Linux/amd64 delivery test cross-compile PASS (compile only). Race detector unavailable because CGO is disabled in the current Windows Go environment.

Next: resolve station-hosted vs separate LAN-node topology; implement operator-only selected physical interface and trusted subnet selection; explicit HTTP risk acknowledgement and narrow Windows/Linux firewall integration; safe listener lifecycle; post-Local-Save grant creation and customer QR/link; Android/iOS and Windows/Ubuntu runtime acceptance. Prove LAN traffic cannot interfere with camera capture or local save. Cloud remains paused and is not a prerequisite.

No stage, commit, push, reset, checkout, stash or clean performed.

## 55. F3 station topology and operator interface discovery — 2026-12-17

F2 Operator Export happy-path acceptance is confirmed by the product owner on the Windows kiosk: the exported image is created and opens normally. Cancellation, destination collision and removable-media/Ubuntu FAT-exFAT runtime behavior remain separate residual acceptance checks; do not overstate full F2 removable-media acceptance.

F3 topology is resolved for the first release: use a **station-hosted LAN listener** on the booth computer, rather than requiring a separate store LAN node. This keeps the first release low-cost and self-contained. It remains conditional on bounded-resource/kiosk-soak evidence. LAN must remain disabled by default, local save must complete first, and listener/firewall exposure must be scoped to one explicitly selected private IPv4 interface and an explicitly acknowledged trusted subnet. HTTP's trusted-LAN interception risk must be shown to the operator.

Implemented in this slice:
- `delivery.DiscoverLANInterfaces` enumerates active, non-loopback interface addresses that are private unicast IPv4 and derives the corresponding subnet.
- The discovery result is read-only metadata (interface index/name, IPv4 address and CIDR); it does not bind a socket, enable LAN mode or modify firewall rules.
- Wails `ListLANInterfaces` is Operator-only and fails closed when called by a running host without authenticated Operator Mode.
- Tests cover private IPv4 eligibility, subnet derivation, loopback/down/public/link-local exclusion and Operator authorization.

Important limitation: generic Go interface enumeration cannot reliably classify every virtual adapter as physical. The next Operator UI must make adapter selection explicit and avoid implying that every candidate is a physical NIC. No settings persistence, firewall integration, listener lifecycle, grant-to-session wiring or customer QR is implemented in this slice. `media_delivery.mode` remains `local`.

Validation on ShinPc:
- `go test -count=1 ./internal/booth/delivery`: PASS.
- `go vet ./internal/booth/delivery`: PASS.
- Desktop targeted `TestListLANInterfacesRequiresOperator` with `-tags webkit2_41`: PASS.
- Desktop `go vet -tags webkit2_41 .`: PASS.

Next: build the Operator-only interface/subnet selection and explicit HTTP risk-acknowledgement UI; persist only the selected interface identity/address and confirmed client CIDR. Then implement platform-scoped firewall lifecycle and safe Wails listener start/stop. Do not enable LAN or emit customer QR until all fail-closed checks are in place.

## 56. F3 Operator LAN network configuration — 2026-12-17

Implemented the first Operator configuration slice:
- Settings now include a dedicated LAN delivery network panel with active private IPv4 interface candidates, address and derived subnet.
- The operator explicitly selects the booth interface and checks an HTTP trusted-LAN risk acknowledgement before saving.
- Saved policy stores interface index/name, booth IPv4, trusted client CIDR and acknowledgement in the local station config.
- Backend re-discovers interfaces and verifies that the selected index/name/address/CIDR still match an active private IPv4 candidate at save time.
- Config validation rejects partial selections, public addresses, mismatched subnets and missing risk acknowledgement.
- Save is guarded against active capture, output retry, retention work and concurrent settings save.
- Operator-only Wails methods: `ListLANInterfaces`, `GetLANDeliverySelection`, `SaveLANDeliverySelection`.

Safety boundary: saving network selection does not change `media_delivery.mode` from `local`; it does not open sockets, alter firewall rules, create grants or show customer QR. No LAN listener is active. HTTP is explicitly documented as trusted-LAN-only and bearer-link traffic can be observed by other participants on that network. Virtual adapters can appear in discovery; operator must select the actual customer network.

Validation:
- Root full suite and desktop full suite passed before the final extra authorization/config-validation tests.
- Targeted config and delivery tests passed after adding invalid-selection cases.
- Targeted Wails authorization tests passed for list/get/save methods.
- Frontend Vite production build passed.
- Windows Wails desktop build and desktop vet passed.
- Manual kiosk visual/interaction test of the new panel has not yet been performed.

Next: manual Operator Mode test of interface refresh, selection, HTTP acknowledgement and persistence across app restart; then implement narrowly scoped firewall lifecycle and listener start/stop. Keep delivery local-only until both are accepted.

## 57. F3 network review and listener lifecycle foundation — 2026-12-17

Operator acknowledgement applies to one exact interface/address/subnet selection. The UI requires a fresh acknowledgement on selection changes and if the saved network no longer matches discovery. Wails binding tests cover rejected stale settings and reload of the previously saved local-only policy in a fresh app instance.

Windows kiosk UI Automation passed Operator network discovery, selection, acknowledgement, save and reload after a process restart with an isolated profile. The complementary Customer Mode smoke confirmed the network configuration controls were absent.

The backend lifecycle applies the scoped firewall before binding, rolls back on bind failure and closes the socket before removing the rule on stop. Tests with an injected firewall verify failure ordering and cleanup retry. Continue with real Windows and Ubuntu firewall verification, then Wails enable/disable and shutdown, then the finalized-session resolver and Customer QR. [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md)

## 58. F3 firewall acceptance and session-only Operator listener controls

The live scope and cleanup gate passed on Windows Defender Firewall and Ubuntu 24.04 UFW/netfilter in a WSL2 network namespace. Wails now supports explicit Operator start/stop against the saved private address on TCP 8765 and stops on normal exit. Launch and saved station policy remain local-only. Activation requires firewall privileges already available to the process. Guest artifact resolution and QR, elevated-helper packaging, forced-exit recovery and native Ubuntu end-to-end acceptance remain open. [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md)

## 59. F3 customer download QR

The customer result screen obtains a QR for the current saved session when the Operator has started the listener. The grant binds one verified finalized JPEG for 15 minutes with a three-download limit. The normal startup policy and persisted delivery mode remain local-only. iPhone Camera/Safari passed the Windows LAN smoke. Android is deferred. Continue with separate-client subnet testing, native Ubuntu kiosk and kiosk soak during concurrent transfers. [ADR 0039](../adr/0039-lan-session-media-delivery-contract.md)

## 60. F3 configurable grants and Windows recovery — 2026-12-17

The owner selected Operator-configurable link limits. Settings accept 1–1440 minutes and 1–20 downloads; missing values retain the 15-minute/three-download defaults. Each persisted grant retains its own limits. An unelevated Windows Wails binding smoke passed through UAC with two synthetic JPEGs and a configured two-minute/five-download policy. A five-minute B525 kiosk/real iPhone Wi-Fi run completed 12 sessions and 138 phone downloads without a reported error; it does not establish a full-day soak or physical printing.

Participating processes hold OS coordination leases. Both Windows and Linux use a helper gate and parent-start identity check; a later explicit start can recover one exact matching V2 firewall rule. A Windows Wails-binding process-kill/restart smoke passed. The Linux helper and orphan recovery passed actual iptables tests inside an isolated Debian ARM64 network namespace with UFW-shaped chains; headless `pkexec` authentication was denied. Real Ubuntu desktop polkit/UFW, native Ubuntu kiosk, physical printer interference, and Ubuntu separate-client acceptance remain open. Android remains deferred by the owner. Local-only remains the startup default. See ADR 0039 and the latest handoff for evidence and limitations.

### Resolved: timed session with too few photos for every enabled frame

On Windows Wails with a B525, a timed session expired with one committed capture while the station offered only two- and three-slot frames. The editor opened without a way to finish. The owner subsequently approved repeating captures when no enabled frame fits. The editor identifies this behavior, and the immutable recipe records the repeated capture per slot; see [ADR 0042](../adr/0042-repeat-captures-for-unfillable-frames.md).

## 61. Dormant cloud identity integration-test checkpoint

Cloud feature delivery remains paused under the Local Save/Export/LAN sequence above. The existing dormant identity foundation now has opt-in PostgreSQL 16 integration coverage for repeated migrations, tenant isolation, provisioning rollback, concurrent one-time bootstrap and station pairing, account expiration/logout and station revocation. Three consecutive runs of the integration test and the complete cloudservice test suite passed against an isolated Raspberry Pi Docker container. This is partial evidence, not approval to deploy cloud or close remaining identity, operations and backup/restore gates. See ADR 0041 and handoff sections 98�100.

## 62. F2 export collision concurrency checkpoint

On Windows, a backend regression exercised two exports racing for the same destination: one complete export was published, the other received an existing-destination error, both sources remained unchanged, and no partial file remained. The regression passed 20 iterations; the output package and desktop export/list tests passed. This does not close native Wails dialog/cancellation, removable-media, unplug/failure or Ubuntu FAT/exFAT acceptance. F3 remains paused and cloud feature rollout remains gated as recorded above and in the latest handoff.

## 63. F1�F3 review and Windows revalidation

At the owner's request, F1�F3 were reviewed and feasible Windows checks rerun. Root/desktop test suites and vet passed. The live Wails-binding LAN crash-recovery and listener tests passed, including synthetic-session grant isolation, configured download quota, short test expiry and return to local-only. A separate Raspberry client downloaded the expected JPEG three times and received 404 on the fourth; the test listener and firewall rule were removed. These checks did not exercise a Wails window. No removable Windows drive or native Ubuntu desktop was available, and F2 native-dialog cancellation/collision remains in progress. F1 physical disk exhaustion/power loss, removable media/unplug, native Ubuntu/polkit, physical printer and broader acceptance remain open. See handoff section 108.

## 64. F2 Windows dialog and F3 revalidation

An isolated windowed Wails harness exercised native Save dialog cancellation and a name collision on Windows. The system offered to replace the existing test file; after confirmation, the application refused overwrite, preserved both source and destination hashes and left no partial export. Operator guidance now explains that a new filename is required even if the system offers replacement. The updated guidance was observed in the harness, and the regular Windows Wails build passed. This is not removable-media or fullscreen kiosk acceptance.

Root and desktop tests/vet passed. Windows Wails-binding LAN listener and forced-exit recovery tests passed, and a separate Raspberry client received the correct synthetic JPEG three times followed by 404. Test firewall and listener cleanup was verified. Removable FAT/exFAT and unplug, native Ubuntu desktop/polkit/UFW, printer interaction, disk exhaustion and power-loss acceptance remain open. See handoff section 109.
