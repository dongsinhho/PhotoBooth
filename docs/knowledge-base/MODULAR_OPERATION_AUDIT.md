# Modular Operation Model — Phase A Capability Audit

**Status:** Draft audit artifact; operational rules approved on 2026-12-07.
**Audit date:** 2026-12-10
**Repository checkpoint:** feat/enhance-ui at 223f53a; audit inspected the current ShinPc worktree.
**Authority:** MODULAR_OPERATION_PLAN.md defines the approved product contract. This document maps that contract to the implementation that exists today.

## 1. Audit scope and status vocabulary

This is a capability and traceability audit, not a claim that the modular customer journey is implemented. The current Wails UI branch still presents the earlier fixed-count capture workflow. Its visual changes are not evidence of Payment, timed Photo Session, customer editing, or modular export behavior.

Use these statuses consistently:

- **Implemented — verified foundation:** code and tests exist for the stated, limited behavior.
- **Partial foundation:** reusable code exists, but it does not satisfy the complete approved module contract.
- **Accepted — not implemented:** product behavior is approved, but there is no supported end-to-end implementation.
- **Unavailable / not selected:** no provider, hardware, or technical choice has been selected; do not expose it as available.
- **Pending acceptance:** code or a test path exists, but the required target hardware/deployment acceptance has not passed.

Evidence references point to source and test files. Existing tests validate their current bounded scope; they do not count as acceptance of the new modular journey.

## 2. Current implementation inventory

| Module / capability | Current status | Evidence and boundary |
|---|---|---|
| Payment — not-required/free gate | **Implemented — verified foundation** | internal/booth/payment/gate.go and gate_test.go; workflow invokes the gate before session workspace/camera setup. Only disabled/free is accepted. |
| Payment — operator QR, trusted API/webhook authorization, retries, timeout, reconciliation | **Accepted — not implemented** | No QR presenter, paid provider, webhook receiver, trusted remote verifier, or paid-attempt reconciliation. Unsupported modes fail closed. |
| Photo Session — fixed-count still capture | **Implemented — verified foundation** | internal/booth/workflow/runner.go, camera providers, session state/manifest and workflow tests. Current flow automatically executes the configured shot sequence; it is not a timed customer-triggered window. |
| Photo Session — timer X after camera readiness, unified trigger adapter, quota separation, early end, optional video | **Accepted — not implemented** | Current StoreConfig has shot count/countdown/interval only. No session-duration field, unified touch/mouse/accessory trigger contract, or recording artifact lifecycle. |
| Camera recovery and session recovery | **Implemented — partial foundation** | provider recovery, atomic capture staging, immutable frame snapshot, manifest validation and recovery scan exist. Recovery is for the present fixed-count workflow, not the future timed-session engine. |
| Linux camera runtime in Wails | **Unavailable for guest capture / pending acceptance** | V4L2 provider code and tests exist, but Wails customer capture/preview entry points still reject non-Windows real-camera use. Native Ubuntu 24.04 direct-USB acceptance is pending. |
| Output Editing — frame package and deterministic layout renderer | **Implemented — partial foundation** | internal/booth/render and internal/booth/framepackage; declarative layouts, slot validation, package validation/install/activation/rollback and layout rendering exist. |
| Output Editing — customer gallery, multi-photo selection, one-frame selection, operator-enabled filters, overlay/effects, immutable edit recipe and preview parity | **Accepted — not implemented** | No customer editor/catalog flow or general photo-effects pipeline. Existing renderer is not a general filter/overlay engine. |
| Save / Export — local output | **Implemented — verified foundation** | internal/booth/output/local.go, coordinator.go, retry.go and session manifest. Local publication is durable/no-overwrite and has save-only recovery. |
| Save / Export — printer | **Partial foundation; physical acceptance pending** | Windows printer adapter and durable print intent/attempt/reconciliation exist. Queue acceptance is not proof of physical paper output. Virtual DS-RX1 is not physical acceptance. |
| Save / Export — cloud upload, short-lived scoped QR, revocation/deletion/consent | **Accepted — not implemented; provider not selected** | No cloud target, download-token service, QR delivery or retention/deletion workflow is implemented. Self-hosting is a preference, not a selected API contract. |
| Customer Mode | **Implemented — current MVP only** | Fullscreen customer flow, ready/preview, fixed-count capture, rendered result/retry and recovery states exist. It is not the four-module journey. |
| Operator Mode | **Implemented — security boundary only** | PIN setup/authentication, lock, protected settings/exit and hidden entry gesture exist. Module-specific station profile screens are not implemented. |
| Station configuration | **Partial foundation** | internal/booth/config/config.go is schema v2: camera, fixed capture settings, frame path, storage, local media delivery, disabled payment and optional printer. No module enable/lock, timed-session, trigger, video, editing-preset or cloud-target configuration. |

## 3. Target customer state diagram

The diagram below is the approved logical journey. It is a target contract, not a diagram of the current Wails UI.

~~~mermaid
flowchart TD
    READY[Station ready] -->|Payment not required| INIT[Session initializing]
    READY -->|Payment required| PAY[Payment pending]
    PAY -->|Trusted API or webhook authorizes| AUTH[Payment authorized]
    PAY -->|Declined, expired, cancelled, or timeout| STOP[Cancelled or recoverable failure]
    AUTH --> INIT
    INIT -->|Camera ready; snapshot config; start timer| ACTIVE[Photo Session active]
    INIT -->|Initialization failure| REC[Recoverable failure]
    ACTIVE -->|Accepted still trigger| ACTIVE
    ACTIVE -->|Still-photo quota reached: disable still capture only| ACTIVE
    ACTIVE -->|Timer expires or customer ends early| FINAL[Session finalizing]
    FINAL -->|Editing enabled| EDIT[Output Editing]
    %% A locked fixed-output profile is a later option, not part of the first modular target.
    EDIT -->|Customer confirms immutable edit recipe| RENDER
    RENDER --> LOCAL[Durable local save]
    LOCAL --> EXPORT[Independent cloud and printer targets]
    EXPORT -->|All enabled targets succeed| DELIVERY[Delivery ready]
    EXPORT -->|One or more optional targets fail| PARTIAL[Partial success / target recovery]
    DELIVERY --> DONE[Completed]
    PARTIAL --> DONE
~~~

A fixed-output profile that bypasses customer editing is a possible later station profile, not part of the first modular implementation target.

### State ownership and transition invariants

- Go workflow owns authoritative state transitions. The frontend may submit commands and render returned state; it must not locally authorize payment, increment shot count, or advance the business state.
- Payment-required sessions cannot enter camera initialization until a trusted authorization is correlated to the active session/payment attempt. QR display or a customer claim is not authorization.
- Camera initialization is outside the paid session timer. The timer starts only after camera readiness.
- Reaching the still-photo quota disables further still captures but does not end the Photo Session. Timer expiry or customer-confirmed early end ends it.
- If video is enabled and supported, one recording spans the active Photo Session and is finalized at session end. If video is disabled, the camera remains active for preview/still capture.
- Customer cancellation after payment requires a clear payment-loss warning before confirmation. A late authorization must never start an abandoned session.
- Original captures remain immutable. Final render is derived from a frozen edit recipe.
- Local save is the durable baseline. Cloud and printer are independent targets; optional-target failure cannot invalidate local output.
- A cloud QR is displayed only after upload and short-lived scoped-token creation both succeed. Printer queue acceptance is not represented as verified physical printing.

## 4. Target Operator state diagram

This diagram combines the current security boundary with the planned module-oriented operator workflow. The authentication/lock path exists; the module pages and profile model are future work.

~~~mermaid
flowchart TD
    CUSTOMER[Customer Mode] --> GESTURE[Hidden Operator entry gesture]
    GESTURE --> SETUP{First PIN configured?}
    SETUP -->|No| PINSETUP[Create station PIN]
    SETUP -->|Yes| PIN[Enter station PIN]
    PINSETUP --> SAFE[Check idle / no conflicting operation]
    PIN -->|Valid PIN| SAFE
    PIN -->|Invalid PIN or busy| CUSTOMER
    SAFE -->|Safe transition and camera released| OP[Operator Mode]
    SAFE -->|Busy or unsafe| CUSTOMER
    OP --> PROFILE[Station profile and module settings]
    PROFILE --> VALIDATE[Validate complete profile]
    VALIDATE -->|Valid| SAVE[Persist versioned profile for next session]
    VALIDATE -->|Invalid| PROFILE
    SAVE --> OP
    OP --> DIAG[Diagnostics and maintenance]
    DIAG --> OP
    OP --> LOCK[Lock or inactivity timeout]
    LOCK --> CUSTOMER
    OP -->|Authorized exit while idle| EXIT[Close application]
~~~

### Operator invariants

- Customer Mode remains fullscreen by default. Operator entry is hidden and PIN-protected.
- PIN setup/authentication and lock must be serialized with camera/session lifecycle. A busy session or active output/recovery operation blocks an unsafe mode transition.
- Operator settings change the next session only. An active session uses its frozen configuration snapshot.
- The normal runtime uses the configured administrator OS account. Do not add an application Standard User/Administrator hierarchy.
- Operator pages should be organized by Station Profile, Payment, Photo Session, Output Editing, Save / Export, Diagnostics and Recovery/Maintenance. Only implemented and validated capabilities may be enabled.
- The current Operator experience remains the existing local settings/frame/authentication/recovery surface described in HANDOFF_LATEST.md; it does not yet expose the approved four-module configuration contract.

## 5. Rule-to-contract traceability

The IDs below are audit/acceptance identifiers for future implementation and test planning. They do not claim that those tests already exist.

| ID | Approved rule / behavior | State transition | Module contract and persistence requirement | Acceptance test to add |
|---|---|---|---|---|
| PAY-01 | Operator selects required or not-required/free. | ready → session initializing, or ready → payment pending. | Payment policy is versioned station config; each session snapshots the effective policy. | Free mode starts offline; required mode cannot initialize camera before authorization; unsupported mode fails closed. |
| PAY-02 | Show operator-configured QR independently of provider. QR is never proof of payment. | payment pending → payment authorized only on trusted verifier result. | Separate QR presentation settings from verifier settings. Persist stable session/payment-attempt IDs, amount, currency, reference, provider transaction ID, status and verified time; never persist secrets in ordinary StoreConfig. | QR shown without authorization; API/webhook success authorizes; forged, duplicate, stale, mismatched amount/reference or wrong-session events are rejected. |
| PAY-03 | API verification retries with bounds; webhook waiting has a timeout. | payment pending → authorized, declined, expired or recoverable failure. | Provider adapter owns retry/backoff and event authenticity; persist attempt state and reconciliation metadata. | API retry exhaustion; webhook timeout; retry idempotency; replay rejection; late success after abandonment does not start capture. |
| PAY-04 | After payment, customer is warned before cancelling that the money will be lost; no refund is implied. | payment pending/authorized → cancelled or abandoned according to the defined point of cancellation. | Persist cancellation/abandonment reason and payment correlation; refund is a separate capability, not inferred. | Warning precedes confirmation; cancellation never reports a refund; late authorization cannot revive the session. |
| PS-01 | Timer starts only after camera readiness. | session initializing → session active. | Persist effective duration, camera-ready/start/end timestamps and termination reason in the session record. | Inject camera startup delay; assert the guest receives the full configured active duration. |
| PS-02 | Timer expiry ends session; still-photo quota only disables further still captures. | session active → session finalizing on expiry; quota reached remains session active. | Persist successful-shot count/quota independently from active-session deadline. | Reach quota before expiry; assert preview/session remains active and still trigger is disabled; expiry ends session. |
| PS-03 | Touch, mouse and supported accessory use one trigger path; serialize and deduplicate. | session active → capture-in-progress → session active. | Trigger command carries source, timestamp and unique correlation ID. Persist accepted shot identity/count and enough source metadata for recovery/audit. | Double-click, duplicate hardware event and simultaneous trigger race produce at most one accepted capture per event/slot; failed capture does not consume a successful-shot quota. |
| PS-04 | Optional video spans the active session; finalize at session end. Camera remains active when video is off. | session active → finalizing → validated video artifact or explicit incomplete/invalid state. | Persist recording enabled/capability, start/end, artifact path/size/hash and finalization status in manifest; originals remain separate. | Video-off still keeps camera active; video-on records one session interval; disconnect/disk-full/crash prevents incomplete video being marked complete. |
| PS-05 | Customer may end early; no separate Operator early-end control. | session active → session finalizing on customer confirmation. | Persist customer termination reason/time; do not add a distinct Operator early-end command. | Customer can end early; Operator UI/API has no separate early-end action; paid-session warning is shown when applicable. |
| EDIT-01 | Customer reviews successful captures and selects photo(s). | session finalizing → editing. | Media catalog resolves only current-session original capture IDs; selected IDs are recorded in the edit recipe. | Empty, one-photo, partial and full selection; reject path traversal, cross-session IDs and missing/corrupt media. |
| EDIT-02 | One selected frame applies to the entire selected photo set; frame slot count and dimensions are flexible. | editing → rendering outputs. | Recipe pins one frame package/version and maps selected captures to declared slots/dimensions; no universal fixed slot count. | Validate multiple slot counts and different per-slot dimensions; one frame/version applies to all selected photos in that composition. |
| EDIT-03 | Customer chooses only operator-enabled filters; originals remain immutable. Preview and final output use the same recipe. | editing preview → confirmed recipe → rendering outputs. | Persist filter preset IDs/versions, geometry and recipe digest; originals are read-only. | Disabled filter is unavailable; preview/final parity within documented tolerance; original capture hashes remain unchanged. |
| EXP-01 | Local saving is the durable baseline. | rendering outputs → saving local → target dispatch. | Persist original and final artifact metadata, local publication state and recovery references. | Local save succeeds offline; crash/no-overwrite/disk-full/retry cases preserve originals and previously committed outputs. |
| EXP-02 | Cloud and printer are independent; target availability is Operator-fixed, not customer-selected. | local save → independent target states → completed or partial success. | Persist enabled target snapshot and per-target attempt ID/status/timestamps/error class; retry one target without re-running capture/render or successful targets. | Cloud failure does not affect local; printer failure does not affect local/cloud; customer cannot enable/disable targets per session. |
| EXP-03 | Self-hosted cloud is preferred; show QR only after upload and scoped token succeed. | cloud processing → delivery ready only after upload + token. | Future trusted service stores expiry/revocation/retention metadata; token is unpredictable, short-lived and session-scoped. | Offline/timeout; token expiry/revocation; cross-session access denied; deletion/retention; QR absent on partial upload. |
| EXP-04 | Printer queue accepted is not the same as physical paper verified. Avoid duplicate output on unknown result. | printer pending → queued/succeeded/failed/unknown resolution. | Keep durable print intent, queue job ID and append-only operator resolution. | Queue acceptance shown as queued only; unknown result is not auto-retried; physical result requires inspection/reconciliation. |
| OP-01 | Customer/Operator boundary remains PIN-protected and fullscreen by default. | Customer Mode → hidden gesture → PIN setup/auth → Operator Mode → lock → Customer Mode. | PIN material remains in the protected operator credential store, not ordinary station configuration. | First-run PIN setup; wrong PIN; lock/inactivity; busy-session transition denied; guest cannot call protected operator APIs. |
| OP-02 | Operator configures module settings; changes apply to the next session. | Operator edit → validate → persist → next session snapshot. | Versioned StoreConfig adds module/policy sections; immutable effective snapshot is stored per session. | Migration from schema v1/v2; active session unaffected by setting changes; invalid profile rejected before payment/camera. |
| OP-03 | Only supported, implemented capabilities are customer-visible/enabled. | profile validation → resolved enabled capabilities → ready/editor/export states. | StoreConfig references capability/provider IDs; secrets are stored separately; unavailable requirements fail closed. | Unsupported required capability blocks profile/session; no silent downgrade to free, photo-only or local-only. |

## 6. Approved decision log

| Decision | Status | Accepted rule |
|---|---|---|
| Four-module model | **Approved 2026-12-07** | Payment, Photo Session, Output Editing, Save / Export. Customer journey is assembled from supported/enabled modules, not hard-coded to the old MVP screen sequence. |
| Payment policy | **Approved 2026-12-07** | Operator chooses required or not-required/free. Required payment is a hard authorization gate before camera initialization. |
| QR and verification boundary | **Approved 2026-12-07** | Display operator-configured QR independently of provider. Every paid method requires trusted API or webhook verification; QR scan/screenshot/customer claim is not proof. |
| Payment cancellation | **Approved 2026-12-07** | Warn before confirming post-payment cancellation that payment will be lost. Do not imply refund. |
| Photo Session timer | **Approved 2026-12-07** | Start only after camera readiness. Timer expiry ends the session; successful-shot quota disables further still captures only. |
| Video and camera lifecycle | **Approved 2026-12-07** | When enabled/supported, one recording spans the active session and finalizes at its end. Camera remains active for preview/still capture when video is disabled. |
| Early end | **Approved 2026-12-07** | Customer may end early. Do not add a separate Operator early-end control. Apply the payment-loss warning when relevant. |
| Output Editing | **Approved 2026-12-07** | Customer selects photos; one selected frame applies to the entire selected set; frame slots/count/dimensions are flexible; filters are Operator-enabled; originals remain immutable. |
| Save / Export | **Approved 2026-12-07** | Local output is baseline; cloud/printer are optional independent targets fixed by Operator station settings. Prefer self-hosted cloud on the existing domain/server. |
| Operator boundary | **Approved** | Preserve fullscreen Customer Mode and PIN-protected Operator Mode. Runtime uses configured administrator OS account; no application Standard User/Administrator roles. |
| Architecture/platform | **Accepted** | Go local-first modular monolith, Wails v2.17.1, Windows 11 x64 and Ubuntu 24.04 LTS amd64. Do not reopen without product-owner direction. |
| Remote administration | **Paused** | SMB/remote administration remains paused and is not part of this modular work. |
| Printer acceptance | **Pending** | A virtual DS-RX1 queue does not constitute physical printer/media acceptance. |

### Numbered cancellation/error rules — traceability caveat

The current durable operation plan records that rule 62 is Operator-configurable and rules 63–68 were approved, but it does not reproduce the full text of those numbered rules. This audit therefore maps the general cancellation/error principles that are present in sections 3.2, 4.3, 5, 7 and 13; it does **not** invent the missing wording or assign unverified semantics to rule 62–68. Before implementing a specific rule-62 setting or claiming row-by-row traceability for 63–68, restore the original rule wording into the decision record.

## 7. Technical choices deliberately left open

These are implementation choices, not permission to relax the approved product rules:

1. Select the first trusted payment API/service and its request/response contract. The verification endpoint may be a local management HTTP service or a cloud/third-party API.
2. Decide API polling, webhook delivery, or both for the first provider. Define bounded retry/backoff values, idempotency behavior and webhook wait timeout.
3. Select an exact coin/bill acceptor and protocol only if hardware payment is later required.
4. Define the self-hosted cloud API/topology, booth authentication, storage region/cost limits, consent, retention/deletion, revocation, token scope and expiry.
5. Define the flexible frame package schema and renderer/print compatibility rules for slot count and per-slot dimensions.
6. Select supported video capabilities only after camera/OS hardware validation and resource limits are measured.
7. Select external trigger accessory protocols only after an exact device is selected.

Do not represent any of these as available customer or Operator controls until a provider contract, implementation and acceptance test exist.

## 8. Persistence contract summary for Phase B design

The following is the minimum information the Phase B design must account for. It is not a proposed wire schema and should not be copied into StoreConfig without schema design.

| Record | Required information | Security / lifecycle boundary |
|---|---|---|
| Station profile | schema version; enabled/locked modules; payment policy/provider reference; session duration/quota/trigger/video policy; editing presets; local/cloud/printer target configuration. | Validate as a whole; secrets are external; changes apply to the next session. |
| Session snapshot | immutable effective station profile/version; session ID; timestamps; termination reason; camera/provider capability snapshot. | Freeze at session start; never mutate active policy after operator saves new settings. |
| Payment attempt | stable session and attempt IDs; amount/currency/reference; provider transaction identity; status and verified timestamp. | Idempotent and replay-resistant; no secrets or raw credentials in customer API/ordinary StoreConfig; late success cannot revive abandoned work. |
| Capture/recording | committed original capture IDs, successful count, trigger correlation/source as needed; optional video artifact metadata and finalization state. | Originals immutable; failed capture does not count as a successful shot; incomplete video is not exportable as complete. |
| Edit recipe | selected original IDs; one frame package/version; slot map and dimensions; filter preset IDs/versions; output geometry and recipe digest. | Deterministic; recipe references originals, never edits them in place. |
| Output attempts | target type; attempt ID; state; timestamps; output/job/token references; typed error/reconciliation metadata. | Targets independent; duplicate-safe retry; cloud tokens short-lived/revocable; printer unknown outcome requires reconciliation. |

## 9. Phase A exit assessment

- **Product rules:** approved on 2026-12-07, with the refinements recorded in MODULAR_OPERATION_PLAN.md section 13.
- **Implementation inventory:** recorded in section 2 above and mapped to current source/test locations.
- **Customer and Operator state diagrams:** recorded in sections 3 and 4; both distinguish target behavior from what currently exists.
- **Decision log:** recorded in section 6; provider/service choices remain explicit technical decisions.
- **Capability matrix:** recorded in section 2.
- **Requirement-to-contract/persistence/acceptance mapping:** recorded in section 5.
- **Remaining source gap:** full verbatim text for numbered cancellation/error rules 62–68 is not present in the current durable plan. The approved summary is preserved; missing wording is not inferred.

**Assessment:** the Phase A audit artifacts are now drafted and the approved product behavior is traceable at the requirement-group level. Do not start Phase B implementation from this draft as though every numbered cancellation/error row were independently captured. Phase B planning can proceed after the product owner accepts this audit and the missing rule wording is restored or explicitly declared unnecessary for the next design. Phase B StoreConfig contracts and code are still **not started**.

## 10. Evidence index

- Payment gate and current tests: internal/booth/payment/gate.go, gate_test.go; integration in internal/booth/workflow/runner.go and runner_test.go.
- Station config and tests: internal/booth/config/config.go, config_test.go; current schema is v2.
- Session state and persistence: internal/booth/session/state.go, state_test.go, manifest.go, manifest_test.go.
- Capture workflow and tests: internal/booth/workflow/runner.go, runner_test.go; current workflow remains fixed-count.
- Camera/provider boundaries: internal/booth/camera/provider.go, camera/windowsmf, camera/v4l2 and provider tests; native Ubuntu Wails acceptance remains pending.
- Frame package and rendering: internal/booth/framepackage/manager.go, manager_test.go, internal/booth/render/renderer.go, renderer_test.go.
- Output dispatch/recovery: internal/booth/output/coordinator.go, coordinator_test.go, local.go, retry.go, retry_test.go.
- Printer lifecycle: internal/booth/output/durable_printer.go, durable_printer_test.go, session print-attempt tests.
- Customer/operator bridge and auth: apps/desktop-player/customer_session.go, customer_session_test.go, operator_auth.go, operator_auth_test.go and frontend/src/main.js.
- Product and deployment checkpoint: HANDOFF_LATEST.md, PRODUCT_PLAN.md and ROADMAP.md.

The last recorded full code validation in the current handoff is 2026-12-07 (root Go tests, Wails Go tests and Vite build passed). This audit changed documentation only; it does not extend that code-validation date or claim new runtime acceptance.


## 10. Phase C implementation update — 2026-12-12

The Photo Session status in the inventory above is refined by the first Phase C domain slice. The configuration and immutable profile snapshot already contained the active session duration, quota and trigger allowlist; new code now adds a standalone, concurrency-safe timed-session domain state machine and an optional version-4 manifest runtime snapshot.

Verified domain behavior: timer begins at camera-ready; successful-photo quota does not end the timed session; one trigger event reserves at most one in-flight capture; duplicate event IDs are rejected; failed capture does not increment successful quota; timer expiry/customer early end stop new triggers; finalization waits for an in-flight capture to complete.

This does **not** yet change the production Runner's fixed-count automatic capture loop or expose the unified trigger command through Wails. No customer countdown or timer-driven session UI, real camera lifecycle integration, partial-shot editing/recovery, or video recording is implemented. The Photo Session inventory row should therefore be read as **partial domain foundation; end-to-end timed capture remains accepted but not implemented**.

The audit's numbered cancellation/error rule caveat remains unchanged: exact source wording for rules 62-68 is absent. Only the separately recorded customer early-end decision is implemented in the domain state machine; no additional numbered cancellation/error behavior is inferred.
