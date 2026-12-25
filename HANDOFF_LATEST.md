# PhotoBooth â€” Latest Engineering Handoff

**Checkpoint date:** 2026-12-17 (F3 QR/download acceptance passed on iPhone; Android deferred)
**Repository:** https://github.com/dongsinhho/PhotoBooth
**Primary local worktree:** `C:\Users\sinhv\OneDrive\MÃ¡y tÃ­nh\Work\Go\PhotoBooth`
**Current branch:** `feat/enhance-ui`
**Current HEAD:** `befdfff` - `checkpoint: local output and cloud identity foundation`
**Remote branch:** `origin/feat/enhance-ui` at the same commit
**Base:** `main` at `b652384` â€” PR #6 merge
**Status:** The F1/F2 and cloud identity checkpoint is committed at `befdfff`. The layered F3 changes remain in the worktree, with no staged paths. See section 69 for the current continuation point.

This is the single current continuation handoff. Older root-level dated handoffs have been superseded and removed; durable engineering decisions/evidence remain in ADRs and knowledge-base documents. The SignPath response checkpoint from the separate `checkpoint/signpath-response-2026-12-06` branch has been consolidated here and in ADR 0038.

> **Latest continuation (2026-12-18):** See the section “79–80” near the end for the current MVP UI, early-end recovery fix, verification and Computer Use blocker. It supersedes older next-step instructions.

## 1. Immediate continuation brief

The product owner redirected product work from visual-only UI polishing to the modular customer operation model. Phase E implementation is now complete for the currently supported free/local-first scope; see sections 46-47 for customer-ready and mode-specific capture UX. PhotoBooth must be designed and implemented around four configurable modules:

1. Payment.
2. Photo Session.
3. Output Editing.
4. Save / Export.

The customer journey must be assembled from enabled station modules, not hard-coded as the previous fixed Start â†’ Capture â†’ Result experience.

**The modular customer-flow implementation is complete for the currently supported scope; do not mistake this for payment/cloud/physical-printer release acceptance.** It contains substantial uncommitted modular foundations: StoreConfig v3, readiness preflight, manifest v4 snapshots, immutable frame/overlay assets, persisted edit recipes, customer gallery/editor UI, the timed Photo Session state machine and Runner, plus Wails customer trigger/early-end controls. Phase C is now accepted for the approved first-release scope (touch/mouse only) with physical B525 Wails customer journey, kiosk behavior and actual process-kill recovery evidence; physical accessories, video and machine power-loss testing are deferred. Phase D snapshots verified frame overlays into sessions and now implements the operator-allowlisted shared-filter pipeline for preview/final render. Payment verification and cloud delivery remain unimplemented. See sections 41-47 for the latest acceptance and implementation evidence.

The detailed target contract, state machine, module requirements, security boundaries, implementation roadmap, acceptance matrix and remaining open product decisions are in `docs/knowledge-base/MODULAR_OPERATION_PLAN.md`. That file is authoritative for the new customer operation model. `PRODUCT_PLAN.md` and `ROADMAP.md` contain the 2026-12-07 addenda.

## 2. Product decisions and invariants

- PhotoBooth remains free/open-source and local-first; local capture, editing and saving must not require cloud connectivity.
- Product modules are station-configurable. Operators can enable, disable or lock supported modules/capabilities. Customers only see enabled, supported choices.
- **Payment option C accepted:** operator chooses whether payment is required or not required/free. Required payment must be authoritatively verified before camera initialization. A displayed QR, screenshot or customer claim is not payment proof.
- **Payment flow approved:** display an operator-configured QR independent of provider choice; every provider must be verified through a trusted API or webhook before camera start. API may be a local management HTTP service or cloud/third-party API; API calls retry with bounds and webhook waiting has a timeout. No specific provider/device selected yet.
- After payment, early customer cancellation requires a warning that the payment will be lost; no refund is implied.
- Photo Session target: open camera for a configured duration X; allow touch, mouse or supported external accessory triggers for a configured still-photo quota; optional video recording.
- **Photo Session rules approved 2026-12-07:** the timer starts after camera readiness; timer expiry ends the session while the still-photo quota only disables further still captures; optional video spans the active session and is finalized at session end; the camera remains active throughout even when video is disabled. Customer may end early; Operator has no separate early-end control. Warn before confirming cancellation that paid money will be lost. Trigger rules and all other reviewed proposals are approved.
- **Output Editing rules approved:** customer reviews captures and selects photo(s); one selected frame applies to the entire selected photo set; frames may define flexible slot counts and dimensions; customer chooses operator-enabled filters. Original captures remain immutable.
- **Save / Export rules approved:** local save baseline plus independently optional cloud upload/QR delivery and printer output. Cloud self-hosting is preferred using the product owner's existing domain/server. Cloud and print target availability are fixed by Operator station configuration, not customer-selected per session.
- Local, cloud and printer outcomes must be independent. Optional-target failure must not erase local output.
- Preserve fullscreen Customer Mode and PIN-protected Operator Mode. Normal runtime uses the configured administrator OS account; do not add an application Standard User/Administrator role hierarchy.
- Wails v2.17.1 remains the selected desktop UI for Windows 11 x64 and Ubuntu 24.04 LTS amd64. Go local-first modular monolith remains the architecture. Do not reopen these decisions without the product owner.
- Remote administration/SMB remains paused; happy-case use case only. Do not resume it as part of this work.
- Physical printer acceptance remains pending. A virtual DS-RX1 queue is not physical printer acceptance.

## 3. Current repository checkpoint

### Git state

- `feat/enhance-ui` is one commit ahead of `main`; `main` and `origin/main` point to PR #6 merge commit `b652384`.
- PR #5 Wails production deployment merged as `b2705fe`.
- PR #6 Debian checksum portability fix subsequently built and merged; the product owner confirmed successful build and merge.
- Current feature branch HEAD: `223f53a`; its commit subject is `enhance ui`.
- **Re-checked 2026-12-13 on ShinPc:** branch remains `feat/enhance-ui`; HEAD remains `223f53a3f1bc4912a9aa656275edf8ba02689f94`; `origin/feat/enhance-ui` points to the same commit. No staged changes.
- Latest worktree status after the 2026-12-13 feedback implementation: 27 deleted historical root-level handoffs, 57 modified tracked files, 53 untracked files, and 0 staged paths. This includes the pre-existing modular work, timed-session/Wails integration, and the current Phase D feedback changes; preserve all of it.
- Generated Wails binding/runtime files now contain actual API/model changes for timed trigger and end methods. `apps/desktop-player/go.mod` and other generated runtime files are still modified; do not overwrite based only on status markers.
- `git diff --check` was re-run on 2026-12-12 and passed after removing trailing whitespace emitted by Wails model generation. Only Git line-ending conversion warnings were printed.
- No changes are staged. No commit, push, merge, reset or checkout was performed. Preserve all existing user changes and deleted historical handoffs.

### Current uncommitted paths

The complete status is intentionally summarized by counts above because this worktree contains multiple earlier implementation slices. New paths from the timed customer integration include `apps/desktop-player/timed_customer.go`, `apps/desktop-player/timed_customer_test.go`, and `internal/booth/workflow/timed_runner.go`/`timed_runner_test.go`; related changes are in the Wails App/player/customer-session/recovery code, frontend customer capture UI and generated Wails bindings, `internal/booth/workflow/runner.go`, `internal/booth/session/manifest.go`, and `docs/knowledge-base/MODULAR_OPERATION_PLAN.md`. The handoff itself remains untracked until the owner chooses to stage it.

The 27 deleted historical root-level handoffs are also part of the current user worktree; preserve them as-is.

Preserve the user's local UI changes. Do not apply, drop or recreate any stash unless the user asks.

## 4. Checkpoint validation run on ShinPc (2026-12-07)

Environment: Windows development host ShinPc; root Go toolchain reports Go 1.24.8 windows/amd64; Node.js v22.12.0; npm 10.9.0.

| Check | Result | Scope |
|---|---|---|
| Root `go test -count=1 ./...` | PASS | All root Go packages, including config, payment, output, session and workflow |
| Frontend `npm run build` | PASS | Vite 7.3.7 production build |
| Wails module `go test -count=1 -tags webkit2_41 ./...` | PASS | `apps/desktop-player` and recovery fixture |
| Previous plan-edit `git diff --check` | PASS | No whitespace errors at the earlier plan checkpoint |

These results establish code/test/build health for the checked-out working tree. They do not establish that the modular operation flow, Linux camera runtime, physical printer, installer lifecycle or production signing has been accepted. Re-run `git diff --check` after subsequent documentation changes.

## 5. Product-plan comparison â€” implementation status

**Checkpoint note:** the phase status descriptions below were written at earlier checkpoints. Sections 39-42 at the end of this handoff supersede the historical Phase C/D status: Phase C first-release acceptance is complete; Phase D overlay snapshot/composition is now implemented. Other modules remain subject to the status recorded in the current plan and contracts.

### Phase A - Product contract: AUDIT ACCEPTED FOR PLANNING; NUMBERED-RULE SOURCE GAP REMAINS

- The product owner approved the reviewed operational rules on 2026-12-07, with refinements recorded in `docs/knowledge-base/MODULAR_OPERATION_PLAN.md` section 13.
- The Phase A capability audit in `docs/knowledge-base/MODULAR_OPERATION_AUDIT.md` was accepted to proceed on 2026-12-10.
- It contains the current implementation inventory/capability matrix, target Customer and Operator state diagrams, approved decision log, requirement-to-state/contract/persistence/acceptance traceability and Phase A exit assessment.
- The audit was cross-checked against current source boundaries in payment, config, session, workflow, render/framepackage, output/printer, Customer Mode and Operator authentication.
- Source gap: exact text of cancellation/error rules 62â€“68 was not found in the durable plan or searched repository Markdown. Only the summary that rule 62 is Operator-configurable and rules 63â€“68 were approved is recorded. Phase B design may proceed, but do not implement or infer behavior depending on these numbered rules until clarified.

### Phase B â€” Module/configuration contracts: DESIGN DRAFT CREATED; IMPLEMENTATION NOT STARTED

- `docs/knowledge-base/MODULAR_CONFIGURATION_CONTRACTS.md` defines a proposed StoreConfig v3 shape, four module contracts, module enable/lock semantics, strict validation/dependency resolution, v1/v2 migration rules, session snapshot/manifest evolution, Go package ownership and implementation sequence.
- Current application code remains StoreConfig schema v2 and session Manifest schema v3. No schema or runtime code has been changed in this step.
- Design preserves current strict JSON decoding, safe defaults, relative paths, atomic Save, legacy manifest recovery and the existing printer intent/reconciliation boundary.
- Provider selection remains intentionally open. Required payment without a verifier, unsupported video, cloud or accessory capability must fail closed; no provider or secret is invented.

### Phase C â€” Photo Session engine: EXISTING MVP FOUNDATION; TARGET CONTRACT NOT IMPLEMENTED

Implemented foundation:
- Real still-photo workflow with fixed configured shot count, countdown and interval.
- Camera preflight, capture, render, local output and session recovery.
- Idle-only live camera preview; preview is stopped before capture and resumed on return to idle.
- Camera provider/recovery boundaries and session-scoped capture persistence.

Not implemented:
- Customer session duration X minutes with timer starting only after camera readiness.
- Customer-triggered per-shot capture during a timed window; current workflow automatically captures the fixed configured shot sequence after session start.
- Shared event/command adapter for touch, mouse and external accessories.
- Accessory hardware protocol integration.
- Optional video recording/finalization/export.

Camera/platform note:
- Windows Media Foundation and Linux V4L2 provider factories and platform defaults exist in the Wails code.
- However, the current Wails customer entry points still guard real capture and live preview to Windows. `StartPhotoSession` rejects non-Windows real-camera sessions; `StartCameraPreview` also has a Windows-only guard. Linux provider wiring/tests therefore do **not** mean native Ubuntu Wails camera preview/capture is accepted or available to guests.
- Native Ubuntu 24.04 direct-USB camera acceptance remains pending.

### Phase D â€” Output Editing engine: PARTIAL FOUNDATION; CUSTOMER EDITOR NOT IMPLEMENTED

Implemented:
- Declarative JSON frame layouts and slot-count validation.
- `.pbframe` package validation/install/activation/rollback.
- Deterministic frame-layout rendering from captured photos.

Not implemented:
- Customer gallery for all captures in the active session.
- Customer photo selection and variable/fixed slot selection rules.
- Customer frame/filter selection UI and operator-managed preset allowlist.
- Transparent PNG/JPEG decorative overlay composition.
- Dynamic image filters/effects pipeline.
- Immutable edit recipe and preview/final-render parity for customer-confirmed edits.

The existing renderer is not a general photo-effects engine.

### Phase E ? Customer Mode: IMPLEMENTATION COMPLETE; SITE VISUAL ACCEPTANCE PENDING

Implemented:
- Fullscreen Customer Mode by default; hidden five-tap PB entry to Operator Mode; first-run operator PIN setup and protected settings/exit.
- Guest-ready state is driven by a safe public flow DTO and accurately describes photo quota, timed/manual vs automatic capture, editing vs auto-compose and local save.
- Photo Session ON provides timed customer-triggered capture, timer/quota feedback, trigger availability and finish behavior. OFF uses automatic fixed-count capture and does not expose timed controls.
- Output Editing ON opens the verified capture gallery and customer frame/filter editor; OFF skips the editor and auto-composes through the validated default frame.
- Capture UI guidance is mode-specific; early finish is disabled when Output Editing is OFF until the full quota is captured, matching the backend guard.
- Customer result/recovery states report local-save status and supported output-target outcomes; errors remain guest-safe.
- Payment-required remains false and Payment is capability-locked OFF until a trusted verifier is implemented. Save/Export remains ON because local save is mandatory.

Implementation validation is recorded in sections 46-47. Manual visual review of the running Wails kiosk and physical touchscreen acceptance at a deployment site remain pending; this is a site acceptance item, not a missing module implementation.

### Phase F â€” Save / Export: PARTIAL

Implemented:
- Durable session-scoped local output with no-overwrite and recovery.
- Output coordinator and per-target result model.
- Windows printer submission path with durable print intent/attempt state and conservative uncertain-outcome handling.
- UI distinguishes printer queue acceptance from verified physical paper output.

Not implemented:
- Cloud media upload.
- Scoped short-lived download token and QR generation.
- Cloud deletion/retention/revocation and consent flow.
- Video export.
- Physical printer/media acceptance.

### Phase G â€” Payment providers: NOT IMPLEMENTED

- Payment gate boundary exists and is invoked by the workflow before camera/session workspace initialization.
- Only disabled/free mode is implemented; it performs no network payment verification.
- No QR generation/provider, QR-link service, webhook verification, coin/bill hardware adapter or paid-session reconciliation exists.

### Phase H â€” Station/deployment acceptance: PARTIAL

- Wails v2.17.1 production deployment framework and Windows/Linux package pipelines exist.
- PR #5 and PR #6 are merged.
- Windows native build and Ubuntu 24.04 CI package build evidence exists in the deployment handoff/roadmap.
- CI success is not equivalent to installation or target-hardware acceptance.

Still open:
- Windows installer clean install/upgrade/rollback/uninstall and data preservation on a disposable target.
- Native Ubuntu 24.04 GUI, kiosk, touch, V4L2 camera preview/capture/hotplug.
- Windows 11 / 8 GiB and Ubuntu 24.04 / 4 GiB resource acceptance.
- Physical printer/media acceptance.
- Full-day/overnight kiosk soak and power-loss/restart acceptance.
- Trusted publisher signing and production release/update approval.

## 6. Current frontend branch assessment

Commit `223f53a enhance ui` contains a substantial visual overhaul of the Wails frontend. The current unstaged changes further simplify the customer-facing text and presentation and adjust camera-preview state handling.

The UI still contains the existing screens and commands:
- idle/ready with live preview and Start;
- fixed capture screen and Cancel;
- camera failure/recovery screen with Continue / Start over / Back;
- final rendered photo/result with local save retry and Done;
- operator settings/authentication.

The frontend does not yet present a module-driven station journey. The visual work may be retained as a base, but the next design/implementation brief must specify the four-module operation model and state transitions, not merely request a more polished version of the old screens.

## 7. Deployment, licensing and signing checkpoint

- Wails v2.17.1 is selected for Windows 11 x64 and Ubuntu 24.04 LTS amd64.
- Root Go core remains on Go 1.24.8; Wails desktop module uses its separate newer Go toolchain.
- PR #5 merged as `b2705fe`; PR #6 merged as `b652384`. The latter fixes portable Debian checksum sidecars; user confirmed the follow-up build and merge succeeded.
- Windows unsigned NSIS Preview and self-signed Preview pipelines are engineering artifacts only. Self-signed certificate has `production_trust=false`; do not call it trusted production signing.
- MIT open-source direction is current. SignPath Foundation is the intended free signing route, but project approval/signing activation has not occurred.
- SignPath's 2026-12-03 written response (Phillip Deng) is a positive eligibility signal, not approval: a source-only Go library statically compiled into PhotoBooth is not necessarily disqualified merely because upstream publishes no signed binaries. Publicly available/licensed modifications and a verifiable build process are required; final implementation eligibility is subject to review.
- Product owner chose to keep the current `windows-camera-go` backend for now, not to create a fork or rewrite Media Foundation solely for this concern. Audit exact vendored modifications/license/copyright and build provenance before applying.
- SignPath application, project setup, trusted signing configuration, independent reviewer/approver roles and production signing remain pending. See ADR 0037, ADR 0038 and `docs/CODE_SIGNING_POLICY.md`.

## 8. Immediate next work

1. Review `docs/knowledge-base/MODULAR_CONFIGURATION_CONTRACTS.md` and confirm the remaining v3 policy details: module locked enforcement, default-frame readiness, session-duration maximum and independent printer/export semantics.
2. Add a pure effective-capability/profile-readiness resolver with tests. Reject unsupported required capabilities before payment/camera initialization; never infer that an empty frame allowlist means all frames.
3. Extend session snapshot/manifest with backward-compatible recovery tests; legacy sessions retain their original fixed-count behavior.
4. Resolve the exact wording of cancellation/error rules 62â€“68 before implementing any affected cancellation/error behavior.
5. Run root Go tests, Wails Go tests and frontend build after each implementation slice. Do not add unsupported provider controls to the UI.
6. After Phase B exit gate, implement the timed Photo Session engine, then Editing, Customer Mode and Save / Export according to the modular roadmap.
7. Continue deployment acceptance separately; do not let packaging work replace modular product work.

Do not merge/release or commit on the user's behalf. Preserve the current `feat/enhance-ui` working tree until the product owner directs the next action.

## 9. Approved Phase A rules and remaining implementation choices

The product owner approved the Phase A operational rules on 2026-12-07, including the proposals in the reviewed inventory. See `docs/knowledge-base/MODULAR_OPERATION_PLAN.md` section 13 for the authoritative decision record.

Key refinements:
- Payment: operator-configured QR; trusted verification through API or webhook is mandatory. API can be local management HTTP or cloud/third-party; API retry is required and webhook waiting has a timeout. Early cancellation after payment warns that money will be lost.
- Photo Session: customer can end early; no separate Operator early-end control. Previously confirmed timer/camera/quota/video rules remain accepted.
- Output Editing: one frame applies to all selected photos; frame slot count and dimensions are flexible.
- Save / Export: prioritize self-hosted cloud using the existing domain/server; cloud/print targets are fixed by Operator station settings.
- Cancellation/error: rule 62 is Operator-configurable; rules 63â€“68 are recorded as approved. Their exact numbered wording is not present in this handoff/operation plan and remains a source-traceability gap; see `MODULAR_OPERATION_AUDIT.md`.

The Phase A audit was accepted to proceed on 2026-12-10. Exact wording for rules 62â€“68 remains a source-traceability gap and must be clarified before implementing affected cancellation/error behavior. Phase B contract design is now drafted in `MODULAR_CONFIGURATION_CONTRACTS.md`. Technical design choices remain: select the first payment API/service and integration mode; define retry/backoff and webhook timeout defaults; choose any future coin/bill device; specify the self-hosted cloud API/security/retention; and detail flexible frame-layout schema/renderer constraints. These technical choices are handled in the relevant Phase B or later work; they do not reopen the approved operational rules.

## 10. Historical handoff consolidation

The following decisions/evidence from prior handoffs are summarized above and remain documented in permanent project records:
- Camera reliability, Windows B525 hotplug recovery and Linux WSL V4L2 tests: `CAMERA_RELIABILITY_RESULTS.md`, `CAMERA_INTEGRATION.md`, ADR 0027/0030 and camera smoke runbooks.
- Crash/restart recovery and immutable frame/session snapshots: `SESSION_CRASH_RECOVERY.md` and ADR 0028.
- Payment/local-delivery policy boundary: `MEDIA_DELIVERY_AND_PAYMENT.md`, `STORE_CONFIG.md` and ADR 0029.
- SMB/remote administration safety and paused scope: `NETWORK_EXPOSURE_AUDIT.md`, its runbook and ADR 0031.
- Operator authentication/kiosk boundary: ADR 0034/0035 and operator-auth implementation/tests.
- Printer intent/recovery: `OUTPUT_TARGETS.md`, `PRINTER_SELECTION_AND_ACCEPTANCE.md` and ADR 0033.
- Open-source licensing and SignPath eligibility: `LICENSE_STRATEGY.md`, ADR 0037/0038, `CODE_SIGNING_POLICY.md` and `THIRD_PARTY_NOTICES.md`.
- Wails packaging/deployment: `QUICKSTART_WINDOWS.md`, `QUICKSTART_LINUX.md`, release tooling docs and the 2026-12-06 roadmap entries.

Older root-level dated handoff snapshots are not the source of truth after this consolidation. Use this file as the continuation entry point and follow links to the durable technical records above.

## 11. Continuation checkpoint â€” 2026-12-10

- Product owner said to continue after the Phase A audit draft. Treat the Phase A audit as accepted to proceed with planning; the exact wording gap for rules 62â€“68 remains unresolved and is not waived.
- Created `docs/knowledge-base/MODULAR_CONFIGURATION_CONTRACTS.md` (242 lines): proposed StoreConfig v3 shape, module enable/lock semantics, Payment/Photo Session/Editing/Save-Export contracts, fail-closed validation, v1/v2 migration, session snapshot/manifest evolution, package ownership, implementation order and exit gate.
- Updated `MODULAR_OPERATION_PLAN.md` to link Phase B contract design and clarify that schema/runtime implementation has not started.
- Updated `docs/knowledge-base/README.md` to index the new Phase B document.
- No application code or tests were changed/run in this continuation; previous code validation remains the 2026-12-07 result in section 4.
- `git diff --check` passed. Only existing LF/CRLF conversion warnings were emitted.
- Rechecked Git state: branch `feat/enhance-ui`, HEAD remains `223f53a3f1bc4912a9aa656275edf8ba02689f94`; 27 deleted historical handoffs, 19 modified paths and 4 untracked files; nothing staged. The new untracked file is `docs/knowledge-base/MODULAR_CONFIGURATION_CONTRACTS.md`.
- No commit, push, merge, reset, checkout or stash operation was performed. Preserve all user UI changes and historical handoff deletions.

**Next action:** product-owner review of `MODULAR_CONFIGURATION_CONTRACTS.md`. After agreement, implement schema-v3 config types and migration/validation tests as the first code change. Do not implement cancellation/error behavior that depends on rules 62â€“68 until the source wording is restored or explicitly clarified.

## 12. Continuation checkpoint â€” 2026-12-10 (StoreConfig v3 audit)

- Corrected the prior checkpoint: StoreConfig schema v3 was already present in the current working tree; the earlier statement that schema/runtime implementation had not started was inaccurate.
- Audited `internal/booth/config/config.go`, config tests, printer tests, `examples/store-config-v3.json`, `STORE_CONFIG.md`, Phase B contract and plan.
- Found a duplicate `TestCanonicalStoreConfigV3ExampleLoads` declaration in `config_test.go`; removed the later duplicate (which also had an incorrect relative path) and retained the correct canonical-example test. No production config code was changed in this cleanup.
- Config implementation already includes v3 types/defaults/validation, strict JSON handling, legacy v1/v2 in-memory migration, v2 printer preservation and v3 sample. Documented this in section 10 of `MODULAR_CONFIGURATION_CONTRACTS.md`; updated Phase B status in `MODULAR_OPERATION_PLAN.md`.
- Verification on ShinPc: `go test -count=1 ./internal/booth/config` PASS; `go test -count=1 ./...` PASS; Wails `go test -count=1 -tags webkit2_41 ./...` PASS; frontend `npm run build` PASS; `git diff --check` PASS. Git only emitted LF/CRLF conversion warnings.
- Remaining Phase B gaps: pure effective-capability/profile-readiness resolver; proof that module locked semantics are enforced at customer command boundaries; readiness requiring a resolvable installed default frame; product-defined upper bound for session duration; immutable modular session snapshot and backward-compatible manifest recovery. Cloud, paid verification and video remain unavailable; physical printer acceptance remains pending.
- Rules 62â€“68 exact source wording remains unresolved. Do not implement behavior depending on them.
- Current branch `feat/enhance-ui`; HEAD unchanged at `223f53a3f1bc4912a9aa656275edf8ba02689f94`. Latest status: 27 deleted historical handoffs, 30 modified paths, 5 untracked files, 0 staged. Additional modified paths reflect existing worktree/config code already present during this audit; do not revert them.
- No commit, push, merge, reset, checkout or stash operation was performed.

**Next step:** continue Phase B with a pure capability/profile-readiness resolver, but first confirm the policy for maximum session duration and for legacy profiles whose frame package cannot be resolved. Do not invent either policy.

## 13. Continuation checkpoint â€” 2026-12-10 (profile readiness resolver)

- Added `internal/booth/workflow/profile.go` and `profile_test.go`.
- Added typed `StoreConfig.SessionDuration()` accessor; it returns a positive `time.Duration` and does not invent a product maximum. A product-level maximum remains open before timed-session runtime rollout.
- Resolver is pure and side-effect-free. It accepts validated StoreConfig plus observed camera, trigger, verified legacy-frame/package, filter, storage, payment, cloud, printer and video capability facts. It returns readiness/problems and a resolved session policy.
- Resolver checks camera still-capture/provider/resolution, trigger-source intersection, local storage, enabled optional target readiness, required payment/video readiness, installed/verified frame allowlists/default, legacy frame explicit verification and locked Editing default/choice behavior.
- Empty package allowlist is not wildcard. Existing legacy frame path is accepted only when caller explicitly supplies `LegacyFrameReady=true` and positive verified slot count. If package allowlist is populated, every allowlisted package must be verified and the default must resolve; no silent fallback to legacy.
- Module lock flags are included in the resolved profile. OutputEditing lock currently controls customer frame/filter choices. Enforcement at actual customer command/API boundary is still pending.
- This resolver is NOT wired into Wails customer flow or runtime preflight yet. The next integration must construct capability facts from actual provider info, framepackage.Manager, renderer, storage and output services; do not set readiness booleans optimistically.
- Session duration maximum is intentionally not guessed. Config accepts any positive duration representable by Go `time.Duration`; product owner must select a product limit before the timed engine ships.
- Verification on ShinPc: `go test -count=1 ./internal/booth/config ./internal/booth/workflow` PASS; `go test -count=1 ./...` PASS; Wails `go test -count=1 -tags webkit2_41 ./...` PASS; frontend `npm run build` PASS. (The Wails/frontend checks completed after the resolver changes.)
- `MODULAR_CONFIGURATION_CONTRACTS.md` and `MODULAR_OPERATION_PLAN.md` updated to reflect resolver implementation and remaining gaps. Historical earlier checkpoint entries above are retained as chronological records; this section supersedes their next-step statements.
- No session-manifest schema or Wails customer flow was changed. No commit, push, merge, reset, checkout or stash operation was performed.
- Branch remains `feat/enhance-ui`; HEAD remains `223f53a3f1bc4912a9aa656275edf8ba02689f94`. Preserve all pre-existing UI and user worktree changes.

**Next step:** integrate runtime capability observation and call `ResolveProfile` before any guest-session side effects. Then persist an immutable resolved-profile snapshot in a backward-compatible manifest version. Do not begin timed-session engine changes until readiness is enforced and the session-duration product maximum is decided. Exact cancellation/error rules 62â€“68 remain unresolved and must not be inferred.

## 14. Continuation checkpoint â€” 2026-12-10 (desktop runtime preflight)

- Added `apps/desktop-player/profile_readiness.go` and `profile_readiness_test.go`.
- New customer/demo session startup now reserves the settings/package mutation gate, snapshots the current config + resolved paths, and runs `resolveStationProfile` before session ID/token allocation, session workspace creation, payment gate execution or capture.
- Camera observation uses the configured recovery-wrapped provider with bounded Open/Info/Close; the workflow creates a separate provider for the actual session. Demo mode probes the fake camera using an effective 640x480@30 profile.
- Legacy frame is validated with production renderer and regular-file check. Managed package mode calls `framepackage.Manager.List` for re-verification and passes package ID/version/path/slot metadata to the resolver.
- Local storage preflight checks local-path policy and existing directories. This does not guarantee future free space or write success; output publication retains its own checks.
- Current UI input reports touch/mouse; filters/cloud/printer/payment verifier/video are explicitly unavailable because those integrations are not implemented.
- Tightened resolver so default frame slot count must equal configured still-photo quota. Alternative allowlisted packages are required to be installed/verified, but their slot counts may differ (customer selection policy may need further product review).
- Updated demo end-to-end test to create injected storage roots before startup preflight.
- Verification on ShinPc: root `go test -count=1 ./...` PASS; desktop Wails `go test -count=1 -tags webkit2_41 ./...` PASS; config/workflow focused tests PASS; `git diff --check` PASS (line-ending conversion warnings only).
- Preflight is wired for new sessions only. Resume/recovery retains historical session behavior. The resolved profile is not yet persisted as a complete immutable modular session snapshot; workflow continues to use existing workflow config/manifest.
- No frontend build run (no frontend source changes in this slice). No commit/push/merge/reset/checkout/stash.
- Branch `feat/enhance-ui`, HEAD `223f53a3f1bc4912a9aa656275edf8ba02689f94`; 27 deleted historical handoffs, 31 modified paths, 9 untracked files, 0 staged. Preserve all existing changes and deletions.

**Next step:** design and implement the backward-compatible immutable modular profile/session snapshot in the durable session manifest, with migration/recovery tests. Before doing so, confirm the intended behavior when an allowlisted non-default frame has a slot count different from the default/quota. Session-duration maximum and rules 62â€“68 source wording also remain unresolved.

## 15. Owner decision â€” secondary frame slot count (2026-12-10)

- Owner confirmed: secondary frame packages may have a different slot count from the default frame.
- Default frame must still match configured still-photo quota.
- Secondary packages must be installed and verified, but their own slot count is permitted. Selecting one does not change the capture quota; its slot count is a layout property. The editing/rendering contract must explicitly define how a different slot count maps to the captured photos.
- Added resolver regression test `TestResolveProfileAllowsSecondaryFrameWithDifferentSlotCount`.
- Validation: workflow package tests PASS; root `go test -count=1 ./...` PASS.
- No session manifest schema or runtime rendering behavior changed in this policy clarification.

## 16. Immutable modular session profile snapshot â€” 2026-12-10

- Added `internal/booth/session/profile_snapshot.go`: typed, validated, non-secret modular profile snapshot.
- Session manifest version 4 is introduced for new desktop sessions carrying `profile_snapshot`. Version 1â€“3 remain readable; non-modular legacy workflows still create v3. Existing durable printer attempt/resolution operations accept v3 and v4.
- Snapshot records module enable/lock policies; photo session duration/quota/countdown/interval/triggers/video flag; camera configuration/capabilities; legacy frame digest or managed frame allowlist ID/version/path/hash/slot counts; editing filter policy; payment mode/verifier references; save/export policies, printer settings and local storage roots.
- New desktop start builds snapshot from the runtime-observed readiness result, attaches it to workflow config, and includes it in the run-config fingerprint and manifest.
- Resume uses the saved v4 profile snapshot to restore camera/module/export settings, and recovery fingerprint evaluation uses the saved snapshot instead of current mutable station settings. v1â€“v3 behavior remains backward compatible.
- Default frame digest is cross-checked against the immutable `frame.json` snapshot digest and its slot count must equal still-photo quota. Secondary allowlisted frames may have different slot counts; metadata preserves each count.
- Tests added for profile snapshot validation/round-trip, missing/invalid snapshot rejection, legacy/managed frame digest capture, secondary-frame differing slots and v4 manifest creation.
- Validation on ShinPc: root `go test -count=1 ./...` PASS; desktop-player `go test -count=1 -tags webkit2_41 ./...` PASS; focused session/workflow/output tests PASS; `git diff --check` PASS (line-ending warnings only).
- Important remaining boundary: secondary package definitions are referenced by ID/version/path/hash but not copied into session storage. Current workflow still renders the default frame snapshot; customer secondary-frame switching is not enabled. Timed-session execution/guest trigger lifecycle are recorded but not implemented. QR secrets are intentionally not stored. Cloud/printer/video/payment remain gated by actual readiness.
- No frontend build (no frontend source change in this slice). No commit/push/merge/reset/checkout/stash. Preserve all previous worktree changes and historical handoff deletions.
- Next step: durable per-session snapshots for allowlisted secondary frame definitions (so package uninstall/update cannot affect an in-flight/recovered session), then implement selection/render recipe persistence. After that proceed to timed Photo Session engine.

- Snapshot time values use nanoseconds (not milliseconds) so recovery preserves sub-millisecond precision. Session duration validation does not invent a five-minute/product maximum; the product maximum remains an open policy decision.

## 17. Verification refinement and final checkpoint â€” 2026-12-10

- Changed modular profile time fields from milliseconds to nanoseconds so the saved profile and recovery path preserve the exact Go `time.Duration`, including sub-millisecond values.
- Corrected profile validation to require a positive session duration without imposing a 5-minute maximum. The product maximum remains explicitly undecided, consistent with `StoreConfig.SessionDuration()`.
- Added regression coverage that a 30-minute session duration remains valid pending product-level maximum policy.
- Added version-4 durable printer-attempt coverage and desktop runtime-config restoration coverage.
- Rechecked production manifest version gates: v4 is accepted by frame snapshot reads, manifest validation, printer attempt/resolution state and orphaned printer-lock reconciliation; v1â€“v3 compatibility remains.
- Final ShinPc verification: root `go test -count=1 ./...` PASS; desktop-player `go test -count=1 -tags webkit2_41 ./...` PASS; `git diff --check` PASS. Only LF/CRLF working-copy warnings.
- Final Git state: branch `feat/enhance-ui`, HEAD `223f53a3f1bc4912a9aa656275edf8ba02689f94`; 27 deleted historical handoffs, 39 modified paths, 12 untracked files, 0 staged. All pre-existing UI/config edits and deleted historical handoffs remain untouched. No commit/push/merge/reset/checkout/stash.
- Next implementation slice: copy every allowlisted secondary frame definition into immutable per-session assets and verify those snapshots during recovery; then persist selected frame/edit recipe. Do not enable secondary-frame UI before this asset-retention step. Timed Photo Session engine remains after profile snapshot/recovery is complete and the product duration maximum is explicitly decided.

## 18. Immutable allowlisted frame package assets â€” 2026-12-11

- Added `internal/booth/session/frame_package_snapshot.go`: bounded (1 MiB per file, 16 MiB total), no-symlink source reads; source SHA-256 must match profile preflight; create-new atomic immutable copies; strict recovery verification of every declared file and rejection of undeclared package asset files.
- Managed profile metadata now includes deterministic `asset_file` values (`frame-package-000.json`, etc.) for each allowlisted package. Original package ID/version/source path remain informational metadata; recovery integrity uses the session-owned copy and digest.
- Workflow persists all allowlisted package definitions into the session workspace before publishing the v4 manifest. Capture resume verifies the entire asset set and includes each declared asset in the exact allowed workspace layout.
- Recovery discovery validates managed package assets and rejects package asset files not declared by the profile. Legacy sessions reject undeclared package assets.
- Retention planning fingerprints package asset files, validates them against the durable profile and refuses inconsistent layouts; safe deletion rechecks fingerprint and removes recognized flat package asset files. Flat layout avoids adding an unbounded nested directory to session cleanup.
- Tests cover immutable copies, source package uninstall/removal independence, SHA-256 tamper rejection, symlink source rejection, filename allowlist and different secondary slot count.
- Validation on ShinPc: root `go test -count=1 ./...` PASS. Desktop-player Wails-tagged test suite pending final poll. No frontend changes.
- Important boundary: customer frame selection/render-by-selected-package is NOT enabled yet; runner still renders default `frame.json`. Next slice should persist selected frame/edit recipe and route renderer to the corresponding immutable package asset before enabling selection UI.
- No commit/push/merge/reset/checkout/stash. Preserve all prior worktree changes and deleted historical handoffs.

## 19. Frame asset snapshot verification and checkpoint â€” 2026-12-11

- Finalized deterministic asset naming as `frame-package-000.json` through `frame-package-063.json`; profile validation requires the exact filename for each allowlisted package index.
- Session recovery directory entry bound increased from 5 to 69 to account for the manifest, captures directory, default frame snapshot, rendered image, print lock and up to 64 flat package definition assets. The bound remains explicit.
- Frame asset validation is also applied to legacy/no-managed-profile sessions, so stray `frame-package-*.json` files cannot be silently accepted.
- Final validation on ShinPc: root `go test -count=1 ./...` PASS; desktop-player `go test -count=1 -tags webkit2_41 ./...` PASS; `git diff --check` PASS. Git emitted only existing LF-to-CRLF working-copy warnings.
- Final working tree: branch `feat/enhance-ui`, HEAD `223f53a3f1bc4912a9aa656275edf8ba02689f94`; 27 deleted historical handoffs, 40 modified paths, 14 untracked files, 0 staged. The 14 untracked files include prior in-progress modular work plus the new frame package snapshot implementation and tests.
- No commit, push, merge, reset, checkout or stash. All pre-existing changes and historical handoff deletions remain preserved.
- Next step: persist the customer's selected frame and editing recipe against the session-owned `frame-package-*.json` assets, and update the renderer/recovery path to render from that selected immutable asset. Only after that should customer frame selection be exposed. Timed Photo Session engine remains subsequent.


## 20. Selected edit recipe and recovery rendering â€” 2026-12-11

- Added `internal/booth/session/edit_recipe.go` with version-1 `EditRecipe` persisted as an optional field in the existing manifest v4. Existing v4 manifests without `edit_recipe` and manifest v1-v3 compatibility remain valid.
- The frozen recipe records ordered canonical capture IDs, the exact selected frame identity (package ID/version/session-owned asset filename/SHA-256/slot count), confirmation time and recipe digest. Exactly one selected capture maps to each frame slot, and IDs must be unique and refer to committed captures.
- Managed frame selection must match the session's immutable allowlist exactly. Secondary frames may have a slot count different from still-photo quota; the customer must select exactly the number of photos required by that frame. Legacy modular profiles resolve to the immutable `frame.json` snapshot.
- `ReadFramePackageSnapshot` validates the full declared asset set and selected definition digest before returning the session-owned frame file. The workflow now validates its slot count, orders selected capture paths from the recipe, and calls the renderer with that selected frame and selected captures.
- A recipe is frozen and persisted before rendering. The runner can resume from the recipe after original installed frame package files are deleted; integration coverage verifies the selected secondary frame still renders after source removal.
- `WriteManifest` refuses to replace or remove an existing confirmed edit recipe, while allowing normal phase/printer lifecycle updates that retain the exact recipe. An explicit customer recipe is rejected when Output Editing is locked by the station profile.
- When no recipe is supplied, current MVP behavior is preserved: default frame plus all successful captures. Customer gallery, preview API and frame-selection UI are not exposed yet. Non-empty filter selection fails closed because the effects pipeline does not exist.
- Tests added: `TestFreezeEditRecipeAllowsSecondaryFrameWithDifferentSlotCount`; `TestFreezeEditRecipeRejectsMutationAfterConfirmation`; `TestFreezeEditRecipeRejectsDuplicateOrUncommittedCaptures`; `TestResolveEditRecipeFrameUsesSessionOwnedPackageAfterSourceRemoval`; `TestWriteManifestKeepsConfirmedEditRecipeImmutable`; `TestRunRendersSelectedSecondaryFrameAndCaptureMapping`; `TestResumeRendersFrozenFrameAfterOriginalPackageRemoval`; `TestPrepareSessionEditRejectsSelectionWhenOutputEditingIsLocked`.
- Updated `MODULAR_OPERATION_PLAN.md` and `MODULAR_CONFIGURATION_CONTRACTS.md` with the implementation boundary and remaining work.
- Final ShinPc validation: root `go test -count=1 ./...` PASS; desktop-player `go test -count=1 -tags webkit2_41 ./...` PASS; frontend `npm run build` PASS; `git diff --check` PASS. Only existing LF/CRLF working-copy warnings were emitted.
- Git remains on `feat/enhance-ui` at `223f53a3f1bc4912a9aa656275edf8ba02689f94`. The working tree retains 27 deleted historical handoffs, 33 other modified tracked files and 18 untracked files; nothing is staged. No commit, push, merge, reset, checkout or stash operation was performed. Preserve all existing user changes.
- Remaining Output Editing work: implement an editing-preview API that renders from the same immutable recipe without publishing the final artifact, then customer gallery/selection/editor UI and preview/final parity. Transparent overlays and the filter/effects pipeline remain unimplemented.
- Timed Photo Session engine remains later. Product maximum session duration is still undecided; exact source wording for cancellation/error rules 62-68 remains unresolved. Do not infer those policies.



## 21. Non-mutating Editing Preview API â€” 2026-12-11

- Added `internal/booth/workflow/editing_preview.go` with `workflow.PreviewSessionEdit`. It validates the v4 manifest/session directory, verifies all immutable managed frame assets, validates candidate recipe against a private in-memory manifest copy, validates selected committed JPEG captures and exact frame slot mapping, then renders to a unique restrictive-permission OS temp directory.
- Preview returns JPEG bytes, recipe digest and output dimensions. It does not persist/replace manifest or `rendered.jpg`, create session artifacts, invoke local/cloud/printer output, or modify original captures. Temporary preview workspace is removed on return; output is capped at 32 MiB.
- Added Wails `App.PreviewPhotoSessionEdit(sessionToken, PhotoEditRecipeRequest)` and customer-safe `PhotoEditPreview` response DTO. The request DTO avoids `time.Time` and backend-owned digest/timestamp fields so Wails bindings generate cleanly. The method requires Customer Mode, current customer token, current non-running finalized session, and serializes with station/session lifecycle operations.
- Candidate recipe validation reuses manifest/profile/asset validation; preview requires Output Editing to be enabled and not locked, and unsupported filters remain rejected. Secondary frame slot counts may differ from still-photo quota as long as selected capture count equals the chosen frame's slot count.
- Tests: `TestPreviewSessionEditMatchesFinalRenderWithoutMutatingSession` verifies exact JPEG byte parity with the final render for the same recipe, dimensions, unchanged manifest/final image/session artifact list and cleanup of the ephemeral preview workspace. `TestPreviewSessionEditRejectsInvalidCandidateWithoutMutation` verifies invalid slot mapping fails without manifest mutation. Wails tests `TestPreviewPhotoSessionEditRequiresCurrentCustomerToken` and `TestPreviewPhotoSessionEditRejectsActiveSession` cover customer-token and lifecycle gating. `TestPreviewSessionEditRejectsDisabledOutputEditing` covers the station module gate.
- **Integration limitation to preserve:** current Runner still freezes its configured/default recipe and automatically renders/dispatches immediately after capture. The new endpoint therefore runs only after current session finalization and can preview candidate alternatives, but customer confirmation/re-render/publish of an alternative is not yet connected. Before gallery/editor UI, implement an explicit editing/confirmation boundary in the workflow so a previewed candidate can be confirmed and then rendered/published exactly once. Do not claim end-to-end customer editing is enabled.
- Wails generated bindings now include `PreviewPhotoSessionEdit(arg1: string, arg2: PhotoEditRecipeRequest): Promise<PhotoEditPreview>`; request/response DTOs are in `frontend/wailsjs/go/models.ts`. The Wails build initially exposed `time.Time` as unsupported in binding generation; replaced the public method argument with the primitive-only DTO and re-ran binding generation successfully.
- Final ShinPc validation: root `go test -count=1 ./...` PASS; desktop `go test -count=1 -tags webkit2_41 ./...` PASS; `wails build -s -nopackage -platform windows/amd64` PASS; frontend `npm run build` PASS; `git diff --check` PASS after removing whitespace-only generated TypeScript lines. Only LF/CRLF working-copy warnings remain.
- Final Git state: branch `feat/enhance-ui`, HEAD `223f53a3f1bc4912a9aa656275edf8ba02689f94`; 27 deleted historical handoffs, 36 modified tracked paths, 21 untracked files and 0 staged. No commit, push, merge, reset, checkout or stash. Preserve all existing user worktree changes and deleted historical handoffs.
- Updated `MODULAR_OPERATION_PLAN.md` and `MODULAR_CONFIGURATION_CONTRACTS.md` with the API implementation boundary and next workflow requirement.

**Next step:** introduce an explicit post-capture Editing state/confirmation boundary in the Go workflow. Do not open gallery UI yet. The current Runner auto-freezes/renders/dispatches too early for customer preview/selection; decouple capture completion from recipe confirmation and final render/output, while preserving recovery, immutable recipe guarantees, old manifest compatibility, and independent output semantics. Session-duration maximum and exact cancellation/error rules 62â€“68 remain unresolved; do not infer them.


## 22. Editing state and confirmation boundary â€” 2026-12-11

### Implemented

- Added the session.Editing runtime state and session.PhaseEditing durable manifest phase.
- The Runner now has DeferEditing. The desktop customer path enables it for eligible modular v4 profiles where Output Editing is enabled and unlocked.
- After every expected capture is committed, the Runner closes the camera, persists PhaseEditing and returns without freezing a recipe, creating rendered.jpg, or dispatching output targets.
- Legacy manifest v1-v3 and modular profiles with Output Editing disabled/locked keep their automatic default-output path; existing v4 sessions without an edit recipe remain readable.
- workflow.PreviewSessionEdit now accepts a session in PhaseEditing. It still renders a candidate from immutable session-owned assets into a temporary workspace and does not mutate session files. Once a recipe has been frozen, preview refuses alternate selections.
- Added workflow.FinalizeSessionEdit: validates the v4 editing manifest, every committed capture and immutable frame asset; freezes the confirmed recipe; renders into a temporary session-local workspace; refuses to overwrite rendered.jpg; atomically publishes the final JPEG; persists PhaseRendered; and only then dispatches configured outputs. Local output finalization is persisted when local save succeeds.
- A second confirmation is rejected once the session leaves PhaseEditing. If rendering fails before publishing the final JPEG, the manifest retains the same frozen recipe in PhaseEditing and the workflow can retry only that same selection. If a rendered artifact exists while the manifest still says PhaseEditing, recovery is inspect-only instead of re-rendering.
- Added RecoveryEditingPending / editing_pending classification when all expected captures are intact and no rendered artifact exists.
- Added Wails App.ConfirmPhotoSessionEdit(sessionToken, PhotoEditRecipeRequest) and App.ContinueRecoveredPhotoEditing(sessionID). The latter is an explicit operator API that restores the customer editing state without reopening the camera, rendering, or dispatching output. The customer editor/gallery and operator recovery UI action are not wired yet.
- The customer path now blocks starting another session or returning to the start screen while an edit is pending. A pre-render confirmation failure leaves the app in Editing so the same frozen selection can be retried. Legacy/locked/disabled profiles remain compatible.
- Preserved the accepted secondary-frame rule: a selected frame may have a different slot count from the default frame; selected capture count must exactly match that frame's slot count.

### Tests and validation

- Added TestDeferredEditingWaitsForCustomerConfirmationBeforeRenderAndOutput: confirms no final render or local output exists before confirmation; preview works during editing; recovery scanner classifies editing_pending; finalization saves the confirmed secondary frame.
- Added TestFinalizeSessionEditCanResumeSameFrozenRecipeAfterRenderFailure: confirms pre-render failure preserves the recipe and retry uses the same selection.
- Updated Wails demo/recovery tests to exercise or expect the explicit Editing state while preserving legacy v3 automatic-finalization expectations.
- Added guard test preventing a new customer session while editing is pending.
- ShinPc validation:
  - root go test -count=1 ./... PASS
  - desktop go test -count=1 -tags webkit2_41 ./... PASS
  - wails build -s -nopackage -platform windows/amd64 PASS; generated bindings include ConfirmPhotoSessionEdit and ContinueRecoveredPhotoEditing
  - frontend npm run build PASS
  - git diff --check PASS after removing Wails-generated whitespace-only lines
- Only LF/CRLF working-copy warnings remain.

### Remaining work / next step

- Customer gallery/selection/editor UI is still pending. Wire the existing capture previews, PreviewPhotoSessionEdit, ConfirmPhotoSessionEdit and recovery action into a production customer/editor UX before calling end-to-end customer editing complete.
- The operator recovery API is generated in Wails but is not yet surfaced in the recovery UI.
- Dynamic filters and transparent decorative overlays remain unimplemented; non-empty filter selection continues to fail closed.
- Timed Photo Session execution and exact source wording for cancellation/error rules 62â€“68 remain pending. Do not infer the duration maximum or cancellation policy.

### Git state / preservation

- Branch: feat/enhance-ui
- HEAD: 223f53a3f1bc4912a9aa656275edf8ba02689f94
- Working tree: 27 deleted historical handoffs, 41 modified tracked paths, 22 untracked files, 0 staged.
- No commit, push, merge, reset, checkout or stash was performed. Preserve the existing worktree changes and historical handoff deletions.


## 23. Customer Gallery & Editor UI â€” 2026-12-11

### Implemented

- Added apps/desktop-player/editing_catalog.go and the Wails method GetPhotoSessionEditingOptions(sessionToken).
  - Requires Customer Mode, the current customer capability token, the current session in durable PhaseEditing, and a complete/recoverable capture set.
  - Uses the read-only recovery scanner to validate the exact committed capture set.
  - Returns canonical capture IDs (capture-01.jpg etc.) and the immutable frame allowlist from the session-owned snapshots, including each frame's display name, version, exact slot count, digest and output dimensions.
  - Legacy frame sessions expose only their immutable default frame.
  - Does not expose session IDs, local filesystem paths, mutable installed package paths or duplicate base64 photo payloads. The UI reuses the existing customer-safe capture preview URLs.
  - Returns filters as unavailable. The customer UI does not advertise filters because the effects engine remains unimplemented.
- Added the customer view-editing Wails screen:
  - Shows captured-photo thumbnails and supports selecting/deselecting photos.
  - Shows only the frame definitions snapshotted into the current session.
  - Displays slot count and canvas dimensions for every frame.
  - Enforces exact selected-photo count for the active frame. A frame requiring more photos than the session captured is disabled. Switching to a frame with a different slot count adjusts the selection to that exact count.
  - Uses PreviewPhotoSessionEdit to show a non-mutating composition preview.
  - Enables Confirm & save only when the current preview matches the exact current selection and frame recipe.
  - Calls ConfirmPhotoSessionEdit for the one final render/output pass. Original captures remain unchanged.
  - If a pre-render confirmation failure freezes the recipe, the UI reloads the catalog and locks the photo/frame selection to the frozen recipe before retry.
- Added the Operator Mode Continue editing recovery action for editing_pending. It restores the customer gallery without reopening the camera, rendering, or publishing output.
- Prevented the intermediate workflow Editing state event from reaching the frontend before runPhotoSession has assembled the complete customer-safe capture preview snapshot and released the running-session flag. The UI now enters the editor only after the final Editing snapshot is ready.
- Added responsive gallery/editor styling and explicit unavailable-filter messaging. No fake filter controls are displayed.
- Updated MODULAR_OPERATION_PLAN.md and MODULAR_CONFIGURATION_CONTRACTS.md to reflect the connected UI and remaining acceptance work.

### Tests and validation

- Extended TestDemoPhotoSessionRunsCaptureRenderAndLocalSave to verify the editing catalog returns all canonical capture IDs and the session's frame allowlist.
- Added tests that reject stale customer tokens and catalog access outside the Editing state.
- Existing workflow tests continue to cover different secondary-frame slot counts, immutable frame assets, preview/final byte parity, no mutation during preview, final confirmation and recovery behavior.
- ShinPc validation:
  - root go test -count=1 ./... PASS
  - desktop go test -count=1 -tags webkit2_41 ./... PASS
  - wails build -s -nopackage -platform windows/amd64 PASS; generated bindings include GetPhotoSessionEditingOptions, PreviewPhotoSessionEdit, ConfirmPhotoSessionEdit and ContinueRecoveredPhotoEditing
  - frontend npm run build PASS
  - git diff --check PASS after removing whitespace-only lines from generated models.ts
- Automated builds/tests pass. A manual visual kiosk walkthrough and physical camera/printer acceptance have not been performed in this slice.

### Remaining work / next step

- Run a manual Windows kiosk walkthrough with a demo session: select photos, switch between frames with different slot counts, preview, confirm, verify final image and local output, then test interrupted editing recovery from Operator Mode.
- Add a dedicated test/profile fixture with a real secondary frame package of a different slot count through the full Wails customer UI path; workflow-level slot-count behavior is already covered.
- Dynamic filters and transparent overlays remain unimplemented. Continue to hide/disable filters rather than implying they work.
- Timed Photo Session execution and exact source wording for cancellation/error rules 62â€“68 remain pending. Do not infer the duration maximum or cancellation policy.
- Physical printer acceptance remains pending.

### Git state / preservation

- Branch: feat/enhance-ui
- HEAD: 223f53a3f1bc4912a9aa656275edf8ba02689f94
- Working tree: 27 deleted historical handoffs, 41 modified tracked paths, 23 untracked files, 0 staged.
- No commit, push, merge, reset, checkout or stash was performed. Preserve all pre-existing worktree changes and historical handoff deletions.


## 24. Editing acceptance: Wails integration + Windows UI Automation â€” 2026-12-11

### Wails integration test added

- Added apps/desktop-player/editing_integration_test.go with TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery.
- The test creates actual immutable .pbframe package archives and installs them through the Wails frame-package API:
  - three-photo-frame: 3 slots, configured as the session default;
  - two-photo-frame: 2 slots, allowlisted as a secondary frame.
- The still-photo quota remains 3. The test runs a synthetic demo capture, reads the customer editing catalog, simulates an app restart, calls ContinueRecoveredPhotoEditing, reads the restored catalog, previews a two-photo selection using the two-slot secondary frame, then confirms it.
- Assertions cover:
  - both immutable packages are returned with their correct slot counts;
  - no rendered.jpg and no local output exist after capture, after recovery, or after preview;
  - the two-slot recipe selects exactly two committed captures;
  - preview dimensions match the selected frame;
  - preview JPEG bytes exactly match the final rendered.jpg bytes for the same recipe;
  - the final manifest records two-photo-frame, slot_count=2, exactly two selected capture IDs and PhaseOutputFinalized;
  - the local photo output exists and is non-empty.
- The test supports PHOTOBOOTH_ACCEPTANCE_DATA_DIR for a caller-supplied isolated fixture directory; normal test runs use t.TempDir and clean up automatically. PHOTOBOOTH_LEAVE_EDITING_PENDING=1 is an opt-in test-only switch that returns after preview and leaves an editing_pending fixture for a separate recovery walkthrough.

### Windows UI Automation walkthrough

- Rebuilt apps/desktop-player/build/bin/PhotoBooth.exe successfully with wails build -s -nopackage -platform windows/amd64.
- Ran the built executable with PHOTOBOOTH_SYNTHETIC_ONLY=1 and PHOTOBOOTH_DATA_DIR pointing to an isolated temporary acceptance fixture. No real camera was opened and no user station data was used.
- Windows UI Automation observed the customer editor and the original capture gallery, plus both frame choices (3-slot default and 2-slot secondary).
- Invoked Demo, waited for the editor, selected the two-slot secondary frame, and verified the visible selection count changed to 2 / 2.
- Invoked Preview selection and observed the ready status at 1200x1800.
- Invoked Confirm & save and verified the editor left its active state.
- Independently inspected the resulting session manifest and files: phase=output_finalized, frame_package_id=two-photo-frame, frame_slot_count=2, two selected capture IDs, rendered.jpg exists, and local photo.jpg exists (non-empty; UIA acceptance output was 116666 bytes).
- The isolated temporary acceptance directory was removed after verification; no PhotoBooth.exe process was left running.
- Scope note: this was Windows accessibility/UI automation against the built app, not screenshot-based visual review, physical touchscreen interaction, real webcam acceptance, or printer acceptance. Direct Operator Mode recovery UI clicking was not completed: the isolated station is at first-run PIN setup, and no station credential was created or guessed for this test. The app-restart ContinueRecoveredPhotoEditing API path is covered by the new Wails integration test.

### Final validation on ShinPc

- root go test -count=1 ./... PASS
- desktop go test -count=1 -tags webkit2_41 ./... PASS (includes the new integration test)
- frontend npm run build PASS
- wails build -s -nopackage -platform windows/amd64 PASS
- git diff --check PASS after removing whitespace-only lines reintroduced by Wails-generated frontend/wailsjs/go/models.ts
- Wails build emits only the existing LF/CRLF working-copy warnings.

### Remaining acceptance / next work

- Manual visual review on the target kiosk display and physical touch-panel testing remain pending.
- Real-camera kiosk flow remains pending; this acceptance used synthetic demo capture only.
- Direct Operator Mode UI interaction for Continue editing remains pending; recovery API and app-restart behavior are integration-tested.
- Physical printer/media acceptance remains pending.
- Dynamic filters and transparent overlays remain unimplemented and hidden.
- Timed Photo Session execution and exact source wording for cancellation/error rules 62-68 remain pending. Do not infer duration maximum or cancellation policy.

### Git state / preservation

- Branch: feat/enhance-ui
- HEAD: 223f53a3f1bc4912a9aa656275edf8ba02689f94
- Working tree: 27 deleted historical handoffs, 41 modified tracked paths, 24 untracked files, 0 staged.
- No commit, push, merge, reset, checkout or stash was performed. Preserve all existing changes and deleted historical handoffs.


## 25. Timed Photo Session â€” Phase C first domain slice â€” 2026-12-12

### Implemented

- Added `internal/booth/session/photo_session.go`:
  - states: initializing, active, finalizing, finalized;
  - camera-ready event is the only timer-start boundary;
  - configured duration is independent of successful still-photo quota;
  - configured trigger-source allowlist and unique event/correlation ID validation;
  - one in-flight still-capture reservation at a time;
  - successful-shot count increments only after caller reports validated/durable publication;
  - failed capture releases the shot slot; same event ID remains deduplicated;
  - quota reached does not terminate the session;
  - timer expiry or customer early end closes trigger admission;
  - an in-flight capture may complete before finalization;
  - no separate Operator early-end method exists.
- Added `PhotoSessionRuntimeSnapshot` and optional `photo_session` manifest property for version-4 manifests. Validation checks duration/quota against the immutable profile, allowed trigger sources, timestamps, unique trigger IDs, and success count consistency. Existing v4 manifests without the property remain readable; v1-v3 compatibility is unchanged.
- Added `internal/booth/session/photo_session_test.go` and manifest persistence/validation coverage, including a timer-expiry boundary where an already accepted capture remains in-flight, commits after the cutoff, and then allows finalization.

### Explicit not-yet-integrated work

- Production workflow Runner still executes the existing fixed-count automatic sequence; the new state machine is not connected to real camera open/capture/close or the Wails customer UI.
- No live countdown/remaining-time projection or touch/mouse Wails trigger method yet.
- No partial-shot Editing boundary/recovery. Existing PhaseEditing currently expects all configured captures; that contract needs deliberate extension before timed sessions can end with fewer than quota and enter editing.
- No optional video recording interface/provider. Config validation still fails closed when video is enabled.
- Rule 62 is Operator-configurable according to the approval note, but its full source wording is absent. Rules 63-68 are recorded as approved but their exact source text is also absent. No numbered cancellation/error behavior was inferred.
- Operator recovery UI direct click acceptance remains pending due to first-run PIN setup on the isolated station.

### Validation

- `go test -count=1 ./internal/booth/session` PASS
- root `go test -count=1 ./...` PASS
- desktop `go test -count=1 -tags webkit2_41 ./...` PASS
- `go test -race` unavailable on this Windows host because CGO is disabled; no race-test result is claimed.
- No Wails frontend/build change was required for this backend-only slice.
- No commit, push, merge, reset, checkout or stash performed.

### Git state / preservation

- Branch: feat/enhance-ui
- HEAD: 223f53a3f1bc4912a9aa656275edf8ba02689f94
- Working tree: 27 deleted historical handoffs, 41 modified tracked paths, 27 untracked files, 0 staged.
- No commit, push, merge, reset, checkout or stash performed. All pre-existing changes and deleted historical handoffs were preserved.

## 26. Partial timed-session editing boundary ? 2026-12-12

### Implemented in this continuation

- Version-4 PhaseEditing manifests may now contain fewer than ExpectedShots only when an attached PhotoSessionRuntimeSnapshot is finalized, at least one still photo succeeded, and its successful-photo count exactly equals CompletedShots. Existing full-count editing sessions remain valid; legacy manifests and partial sessions without finalized timed metadata remain rejected.
- Desktop editing-catalog validation now accepts a partial capture set only under the same finalized timed-session condition and only when the number of verified capture paths equals CompletedShots.
- For a managed frame profile, defaultEditRecipe prefers the configured default only if its slot count exactly matches the committed captures; otherwise it selects an immutable allowlisted package with an exact slot count. If no exact package exists, it fails closed.
- For a partial timed gallery, the customer catalog chooses the largest snapshotted frame that fits the available committed captures as its initial frame. Customer preview/confirmation still requires selecting exactly the chosen frame's slot count. Legacy single-frame sessions remain unavailable for partial capture sets because their fixed slot count cannot match.
- Added focused tests for exact-slot default recipe selection and for allowing only finalized partial timed capture sets in the desktop editing catalog.

### Validation

- go test -count=1 ./internal/booth/session ./internal/booth/workflow PASS.
- Desktop Wails module go test -count=1 -tags webkit2_41 ./... PASS after the final catalog default-frame adjustment.
- Root go test -count=1 ./... PASS; desktop Wails module go test -count=1 -tags webkit2_41 ./... PASS; gofmt and git diff --check PASS.
- This is a persistence/editing boundary prerequisite, not timed Runner integration. The production Runner still performs fixed-count automatic capture. No trigger endpoint, live timer, timed camera lifecycle, or customer early-end UI is wired yet.
- No commit, push, merge, reset, checkout or stash performed. Preserve all earlier uncommitted work and deleted historical handoffs.


## 27. Timed capture workflow integration ? 2026-12-12

### Implemented

- Added an opt-in timed capture branch to workflow.Runner (Config.TimedPhotoSession). The existing fixed-count loop remains unchanged when the flag is false.
- The timed branch requires a fresh session, an active camera stream, an enabled immutable PhotoSession module, and a trigger event channel. Fixed-count recovery/resume is explicitly rejected for this first slice.
- The timer begins only after Camera.Open succeeds. Runtime state is persisted through the existing version-4 manifest.
- Unified trigger input is represented by session.PhotoTriggerEvent (ID, Source, OccurredAt), regardless of whether the upstream source is touch, mouse, or an accessory. The existing domain state machine enforces source allowlist, event-ID dedupe, one in-flight capture, quota, and deadline.
- Each accepted trigger uses isolated staging, regular-file and JPEG validation, file sync, atomic no-replace publication, staging cleanup, and manifest progress persistence. Quota increments only after publication succeeds.
- Reaching the still-photo quota does not end the timed session; the camera remains open until duration expiry or a customer-end timestamp arrives. Expiry/early end stop new triggers, finalize runtime metadata, then the Runner closes the camera and continues through the existing editing/output path.
- Added a timed Runner integration test that submits three triggers, verifies the full quota is captured, and verifies the session remains alive until the configured duration deadline before persisting a finalized runtime snapshot.

### Current limitations

- Timed workflow is now wired to Wails customer controls. No physical accessory adapter is connected yet.
- Per-trigger countdown and post-commit inter-capture interval are now applied from the immutable profile snapshot. Early/stale triggers are rejected until the interval expires; the customer trigger button reflects countdown/cooldown state. Neither delay extends the camera-ready session deadline.
- Timed sessions cannot resume after interruption; preflight/capture-phase timed manifests are classified inspect-only and fixed-count Continue actions reject them.
- A timed session ending with zero captures returns to the customer idle state as cancelled and does not enter an empty editor.
- Video recording remains unsupported and disabled.
- Integration tests use the fake camera; no physical camera or kiosk acceptance has been performed.

### Validation

- go test -count=1 ./... PASS.
- Desktop Wails module go test -count=1 -tags webkit2_41 ./... PASS.
- go vet ./internal/booth/workflow ./internal/booth/session PASS.
- git diff --check PASS.
- No commit, push, merge, reset, checkout or stash performed.


## 28. Wails timed-session customer integration â€” 2026-12-12

### Implemented in this continuation

- Connected fresh Wails photo sessions to the timed workflow when the immutable profile enables the PhotoSession module. Existing fixed-count workflow remains available when timed mode is not selected.
- Added App-owned buffered trigger/end channels. Channels are never closed while UI callers may still reference them; the active channels are detached under the App mutex after Runner completion.
- Added customer-only Wails methods:
  - `TriggerPhotoCapture(sessionToken, source)`: validates the current customer session token, requires the camera-ready boundary, checks the immutable trigger-source allowlist, and creates event ID/timestamp inside Go. The WebView cannot supply trusted timestamps or IDs.
  - `EndPhotoSession(sessionToken)`: queues one customer early-end request. Duplicate finish requests are rejected. This is distinct from CancelPhotoSession; committed captures are preserved and continue to the editing boundary.
- The customer capture UI now presents the timed-session remaining-time/committed-photo counter, Take photo button, and Finish session button. Timed sessions hide the fixed-count Cancel control. Trigger source maps pointer input to touch or mouse; physical accessory integration remains separate.
- Per-trigger countdown and inter-capture interval are now projected to the customer UI. The trigger button is disabled during countdown/cooldown, and the visible feedback clears when the interval expires.
- Workflow emits remaining-time tick events; Wails projects the timer and captured count into the customer-safe PlayerSession JSON. Generated Wails JS/TypeScript bindings and models were regenerated.
- Added desktop tests for trigger allowlisting, server-generated event metadata, stale-token rejection, camera-ready gating, duplicate finish rejection, and an end-to-end fake-camera timed session that captures the quota, remains active after quota, then ends early into Editing.
- Persisted the timed-session initializing snapshot in the initial v4 manifest before camera open. This lets recovery distinguish a timed session interrupted before camera-ready from a legacy fixed-count session. Preflight/capture-phase timed interruptions are classified as inspect-only.
- Current/recovered timed sessions are explicitly rejected by fixed-count Continue actions until timed recovery is implemented. Operator may inspect the interrupted session or start a new session; no timed timeline is silently resumed as fixed-count.
- If the timer expires or the customer finishes before any photo is captured, Runner closes the camera and returns a cancelled session rather than entering an empty editor. The finalized zero-shot runtime snapshot remains in the capture-phase manifest for inspection.

### Validation

- Desktop Wails module: `go test -count=1 -tags webkit2_41 ./...` PASS.
- Root module: `go test -count=1 ./...` PASS.
- Wails Windows build with binding generation and frontend compilation: `wails build -nopackage -m` PASS.
- Frontend: `npm run build` PASS.
- `go vet` for desktop module and root workflow/session packages PASS.
- `git diff --check` PASS after trimming generated model trailing whitespace.
- No physical camera or manual kiosk walkthrough performed. Physical accessory adapter, timed recovery, and video recording remain outstanding.
- No commit, push, merge, reset, checkout or stash performed. Existing uncommitted changes and deleted historical handoffs are preserved.


## 29. Timed capture countdown and interval â€” 2026-12-12

### Implemented

- Wired the already-snapshotted `PhotoSession.CountdownNanoseconds` and `IntervalNanoseconds` into the timed Runner; no parallel configuration fields were introduced.
- Each accepted trigger reserves one shot, then runs its configured countdown before camera capture. Countdown is visible in the customer UI and disables the Take photo button.
- The inter-capture interval begins only after a capture has been validated, durably published and committed. New triggers before the interval deadline are rejected rather than queued; stale triggers received after a countdown/capture are also rejected by their host-generated occurrence timestamp.
- The customer UI receives interval feedback using the existing countdown projection and keeps Take photo disabled until the interval expires.
- Countdown and interval both consume the original camera-ready session duration. They never move the absolute session deadline. If a countdown reaches the session deadline, the pending reservation is completed as unsuccessful, no image is captured, and the timed session finalizes normally.
- Customer early-end requests are still handled during countdown; the reserved slot is released and already committed captures are preserved.
- Added workflow integration tests for per-trigger countdown, early-trigger rejection, cooldown expiry, and session expiry while a longer countdown is in progress. Updated Wails integration helpers to respect the profile-snapshotted interval rather than bypassing the configured policy.

### Validation

- Root `go test -count=1 ./...` PASS (including timed Runner countdown/interval/deadline tests).
- Desktop Wails module `go test -count=1 -tags webkit2_41 ./...` PASS.
- Desktop `go vet -tags webkit2_41 ./...` PASS.
- Root `go vet ./internal/booth/workflow ./internal/booth/session` PASS.
- Frontend `npm run build` PASS.
- Wails Windows build and binding generation `wails build -nopackage -m` PASS.
- `git diff --check` to be re-run after documentation updates.
- No physical camera/manual kiosk acceptance. Physical accessory adapter, timed recovery and video recording remain outstanding.
- No commit, push, merge, reset, checkout or stash performed.


## 30. Timed Photo Session interruption recovery ? 2026-12-12

### Implemented

- Added process_interrupted as a terminal PhotoSession termination reason, distinct from timer expiry and customer early-end. Validation permits recovery after the original deadline while requiring ordered lifecycle timestamps.
- Read-only discovery classifies a timed PhaseCapturing manifest as timed_session_interrupted only when the runtime is active, at least one committed capture exists, verified committed JPEG count exactly equals CompletedShots, and runtime successful-photo count agrees. Zero-shot, stale-manifest/extra-file, inconsistent metadata and unsafe layouts remain inspect-only.
- Added an Operator action, Recover saved photos. It re-reads the manifest, closes the original timer permanently, records process_interrupted, moves the manifest to PhaseEditing, and rescans before exposing it to the customer.
- Recovery does not reopen the camera, restart/extend the timer, accept triggers, recapture photos, render, or publish output. Only committed captures enter the gallery.
- Interrupted staging data is not promoted and is left untouched as evidence. Exact frame-slot matching still applies; if no immutable allowed frame matches the committed capture count, editing fails closed.
- Fixed recovery scanning so valid partial timed PhaseEditing manifests are recognized as editing_pending only when finalized runtime success count matches committed captures.
- Added TestInspectRecoveryRootClassifiesCommittedTimedInterruption for read-only discovery, terminal conversion semantics and partial editing rediscovery.

### Validation

- Root go test -count=1 ./... PASS; root go vet ./internal/booth/session ./internal/booth/workflow PASS. The focused session/workflow tests include the new timed interruption scanner test.
- Desktop Wails module go test -count=1 -tags webkit2_41 ./... PASS; go vet -tags webkit2_41 ./... PASS; Wails Windows build and binding generation (wails build -nopackage -m) PASS.
- Frontend npm run build PASS.
- git diff --check PASS after trimming whitespace-only lines reintroduced in generated frontend/wailsjs/go/models.ts.
- No physical camera or manual Operator Mode kiosk recovery walkthrough performed. Physical accessory adapter, video recording, and full kiosk acceptance remain outstanding.
- No commit, push, merge, reset, checkout or stash performed. Preserve existing uncommitted work and deleted historical handoffs.


## 31. Timed Photo Session fault-injection ? 2026-12-12

### Fault scenarios exercised

- **Camera disconnect / stream unavailable:** the timed Runner returns the camera error, closes the camera through its deferred cleanup, leaves the timed manifest interrupted, and does not publish a capture. Recovery discovery remains inspect_only for the zero-photo session.
- **Countdown cancellation:** cancellation during the configured countdown stops the Runner before camera capture. No capture is published; the active timed manifest remains inspect-only and is never offered to fixed-count Continue.
- **Partial camera write:** a provider that writes invalid partial JPEG bytes and then returns an error leaves its staging attempt as evidence. No final capture-01.jpg is created; recovery scanner rejects the timed session for inspection rather than promoting the partial file.
- **Crash window after publication but before manifest progress:** injected manifest persistence failure after a complete JPEG has been atomically published leaves exactly one valid committed JPEG while the durable manifest still reports zero successful shots. The scanner deliberately returns inspect_only; repeated read-only scans do not create another capture or mutate the file set. This is a known recovery gap, not a data-loss/duplicate-free acceptance claim.

### Current boundary and next engineering task

- The tested behavior is fail-closed and prevents automatic duplicate capture. It does not yet automatically reconcile a valid JPEG published immediately before a crash prevented the manifest update.
- Before safely reconciling that window, persist the accepted trigger reservation durably before countdown/capture, then define a strict reconciliation proof tying exactly one next sequential JPEG to exactly one reserved trigger and validating the full JPEG plus staging state. Do not infer success from file count alone.
- A true OS process kill/power-loss test and physical camera unplug test have not been performed; the current tests use deterministic injected provider/manifest failures and context cancellation.

### Validation

- Root go test -count=1 ./... PASS, including four new timed fault-injection tests; the four fault tests also pass with -count=5 after replacing timing-based readiness polling with deterministic camera-ready event synchronization. Root go vet ./internal/booth/session ./internal/booth/workflow PASS.
- Desktop Wails module go test -count=1 -tags webkit2_41 ./... PASS; go vet -tags webkit2_41 ./... PASS.
- No UI/frontend source changed in this fault-injection slice. No physical camera, process-kill, or power-loss acceptance performed.
- No commit, push, merge, reset, checkout or stash performed. Existing worktree changes and deleted historical handoffs are preserved.


## 32. Durable timed capture reservation and crash reconciliation (2026-12-12)

- Timed Runner now persists the accepted trigger reservation before countdown/camera capture. The manifest stores the reserved trigger event ID/source/timestamp and next sequential shot number. Failure to persist this reservation stops before capture.
- Read-only recovery discovery now recognizes a single pending timed reservation when the file state proves either no JPEG was published, or exactly one additional next-sequence JPEG was atomically published. The latter requires full JPEG decode and a known empty staging layout (absent root, empty root during cleanup, or one empty attempt directory).
- Existing explicit Operator `Recover saved photos` action reconciles the reservation: published JPEG => mark succeeded and increment completed count; no JPEG => mark failed. It then closes the interrupted timer and transitions to editing. No camera reopen, timer resume, recapture, staging promotion, render or output occurs.
- Fixed-count capture with an extra JPEG but no timed reservation remains `inspect_only`. Multiple/ambiguous reservations, partial staging, corrupt JPEGs, and inconsistent counts remain fail-closed.
- Root `go test -count=1 ./...` PASS; focused session/workflow tests PASS after final tightening. Desktop Wails module tests and vet PASS, including `TestContinueRecoveredPhotoEditingReconcilesOneReservedPublishedCapture`. Root session/workflow vet PASS. Frontend build and Wails Windows build/binding generation PASS. `git diff --check` PASS after cleaning regenerated model whitespace.
- True process-kill/power-loss and physical camera unplug acceptance remain untested. No commit/push.


## 33. Timed reconciliation negative test matrix (2026-12-12)

- Added `TestInspectRecoveryRootRejectsAmbiguousTimedReservationEvidence` with repeated runs for: multiple in-flight reservations, two unexpected extra JPEGs beyond the single reserved next shot, a JPEG with valid header but truncated/corrupt scan payload, non-empty staging attempt after publication, and a reservation whose shot number does not equal the next sequential shot.
- Every ambiguous case remains `RecoveryInspectOnly`; recovery discovery leaves the manifest byte-for-byte unchanged.
- Existing fixed-count stale-manifest test continues to prove that an extra published capture without a durable timed reservation remains inspect-only. Existing timed partial-write test covers staged partial camera data.
- Focused negative matrix `go test -count=5 ./internal/booth/session -run TestInspectRecoveryRootRejectsAmbiguousTimedReservationEvidence` PASS. Root `go test -count=1 ./...` PASS. Root session/workflow vet PASS. Desktop Wails module tests and vet PASS. Frontend `npm run build` PASS.
- No production source changed in this step; no Wails build rerun was necessary. No physical camera/process-kill test performed. No commit/push.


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


## 36. Timed Photo Session live camera preview (2026-12-13)

### User-facing issue and confirmed cause

- User reported that the Capture Session screen showed no live video, although a photobooth guest needs to see their live appearance before taking a photo.
- Confirmed frontend root cause: `updateCameraPreviewFrame` accepted frames only while `currentView === 'idle'`; the existing idle preview was intentionally stopped before session camera startup. Capture view contained only the latest captured still image or a placeholder.
- The timed-session controls also needed to opt back into pointer input because their parent overlay uses `pointer-events: none`. The existing local CSS fix sets `.timed-controls { pointer-events: auto; }`; preserve it.

### Implementation

- Added `sessionPreviewProvider` in `apps/desktop-player/session_preview.go`. It wraps the same provider instance owned by the workflow and starts a bounded 5 FPS preview pump after the workflow opens the camera.
- Frames are read through the existing `camera.PreviewProvider` extension. Preview and capture are serialized by the provider/recovery wrapper; no second camera instance is opened.
- Preview frames are published on `photo-session-camera-preview-frame` as JPEG data URLs. The pump is cancelled and joined before the workflow closes the camera.
- Integrated the wrapper in `runPhotoSession` for physical camera sessions. Demo/fake provider behavior is unchanged.
- Added a live canvas to the Capture screen. The frontend decodes frames with `createImageBitmap`, draws into one persistent canvas, drops stale frames, and resets preview state between session tokens.
- Captured stills now briefly flash over the live canvas for 650 ms rather than permanently replacing the live feed.
- Added `session_preview_test.go` covering initial frame publication from the active provider, capture delegation, and orderly camera close.
- Existing timed-control pointer-event fix remains present.

### Validation

- Frontend `npm run build`: PASS.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Root `go test -count=1 ./...`: PASS.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Wails Windows production build `wails build -nopackage -o PhotoBooth.exe`: PASS; output at `apps/desktop-player/build/bin/PhotoBooth.exe`.
- Targeted `git diff --check` on the touched source files: PASS (only LF/CRLF normalization warning for player.go).
- Windows device manager currently reports Logitech B525 HD Webcam as Status OK.
- Not yet verified: opening the newly built Wails app, seeing moving live frames in the actual Capture screen, tapping Take photo, and confirming capture continues while preview is active. Automated provider test is not a substitute for this physical UI acceptance.
- No commit, push, merge, reset, checkout, stash or clean performed. Existing worktree modifications and deleted historical handoffs preserved.


## 37. Phase D frame-package overlay asset contract (2026-12-13)

### Implemented

- Extended the existing backward-compatible frame package schema v1 with one optional declared payload: `overlay.png`.
- Added `CreateOptions.OverlayPath`; package creation reads the overlay as a bounded regular file and includes it in the archive manifest and ZIP.
- The package validator fully decodes overlay PNGs and rejects non-PNG, malformed/truncated, oversized, dimensionally excessive, and fully opaque images. At least one pixel must have non-opaque alpha.
- Overlay limit: 4 MiB, 4000 pixels per dimension and 16 megapixels. Overlay dimensions must exactly equal the frame canvas dimensions.
- Package file metadata binds size, `image/png` media type and SHA-256. Import, validation, installation, installed-package inspection and listing validate the asset set and digest.
- Added `PackageInfo.HasOverlay` and installed `OverlayPath`, plus `Manager.ReadInstalledOverlay` for retrieving a verified installed asset.
- Archive entry and uncompressed payload limits were raised by one bounded asset. Existing packages without overlays remain valid; unknown package files remain rejected.
- Added round-trip coverage for create/validate/install/read, plus rejection tests for wrong canvas dimensions and fully opaque PNGs.
- Updated `MODULAR_OPERATION_PLAN.md` and `MODULAR_CONFIGURATION_CONTRACTS.md` with the exact implementation boundary.

### Explicitly not implemented in this slice

- The overlay is not yet copied into the immutable per-session frame-package snapshot. It cannot yet be consumed by a session renderer.
- No alpha compositor, filter engine, editing recipe filter identity, preview/final parity for effects, or customer overlay/filter controls were added.
- Product rules specify customer selection of operator-enabled filters but do not define whether a filter applies per individual photo, uniformly to every selected photo, or to the whole composition. Keep that decision unresolved; do not invent behavior.
- Video, physical trigger accessories, cloud/payment providers and printer acceptance remain separate pending work.

### Validation on ShinPc

- `go test -count=1 ./internal/booth/framepackage`: PASS.
- Root `go test -count=1 ./...`: PASS.
- Desktop Wails `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Root `go vet ./internal/booth/framepackage`: PASS.
- Desktop Wails `go vet -tags webkit2_41 ./...`: PASS.
- Wails Windows production build `wails build -nopackage -o PhotoBooth.exe`: PASS; output `apps/desktop-player/build/bin/PhotoBooth.exe`.
- Targeted `git diff --check`: PASS; Git emitted only normal LF/CRLF working-copy warnings.
- No commit, push, merge, reset, checkout, stash or clean performed. Existing user worktree modifications and historical handoff deletions are preserved.


## 38. Phase C timed-session hardening (2026-12-13)

### Implemented in this checkpoint

- Added a reusable PhotoTriggerAdapter contract in internal/booth/session with Source, Start and Close. StartPhotoTriggerAdapters validates unique sources, binds each emitted event to the adapter's registered source, fans events into the same timed Runner channel used by touch/mouse, and performs cancellation/close/join cleanup.
- Workflow Runner now accepts TimedTriggerAdapters. Adapter sources must exist in the immutable PhotoSession trigger allowlist. Added integration coverage proving accessory events use the same durable reservation, countdown, camera capture, quota and customer-end path as ordinary triggers.
- StoreConfig now accepts the future accessory source. ResolveProfile fails closed if any configured trigger is unavailable rather than silently dropping that input. The workflow Runner can accept an injected adapter, but the current Wails station does not register or advertise one. No concrete physical accessory/protocol is selected or advertised.
- Camera disconnect and partial JPEG-write failures persist the accepted trigger as failed before returning; no completed-shot/quota increment occurs. Published-but-not-manifested JPEGs keep the durable reservation for explicit one-time recovery.
- Added camera.VideoRecordingProvider request/result interface and a fake synthetic implementation with lifecycle and bounds tests. The synthetic artifact is intentionally not playable. No production camera provider advertises video support; recording is not exposed as ready.
- Reworked timed recovery child-process tests so the parent waits for a durable marker and then forcibly terminates the still-running child with Process.Kill (Windows TerminateProcess). Three boundaries are covered: reservation before capture, partial staging write, and JPEG publication before manifest progress. Five consecutive repetitions passed.

### Validation on ShinPc

- Focused forced-process-termination test repeated 5 times: PASS.
- Root Go suite go test -count=1 ./...: PASS.
- Desktop Wails suite go test -count=1 -tags webkit2_41 ./...: PASS.
- Focused accessory adapter, profile/config, timed Runner, fake recording and session recovery tests: PASS.
- Root go vet ./...: PASS.
- Desktop go vet -tags webkit2_41 ./...: PASS.
- Wails Windows production build wails build -nopackage -o PhotoBooth.exe: PASS.
- git diff --check: PASS after removing generator-only whitespace lines from wailsjs/go/models.ts; remaining messages are LF/CRLF normalization warnings.
- Physical B525 provider smoke: PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST=1 go test -count=1 ./internal/booth/camera/windowsmf -run '^TestHardwareB525ActivePreviewAndStillCaptureSmoke$' -v: PASS.
- Physical B525 session-preview wrapper smoke: PHOTOBOOTH_RUN_CAMERA_HARDWARE_TEST=1 go test -count=1 -tags webkit2_41 . -run '^TestHardwareB525SessionPreviewAndStillCaptureSmoke$' -v from apps/desktop-player: PASS.

### Phase C still not release-complete

- No physical accessory model/protocol has been selected, so there is no concrete hardware adapter or physical accessory acceptance.
- VideoRecordingProvider is only an interface plus synthetic test provider. Real timed video start/stop/finalize, playable container validation, and operator duration/format/size configuration are not implemented. Video stays disabled/fail-closed.
- Forced child-process termination is not machine power-loss testing and does not kill/restart the actual Wails kiosk process.
- Opt-in physical B525 smoke tests now PASS at the Windows MF provider and Wails sessionPreviewProvider layers: live 1280x720 preview frames, still capture from the same provider, and preview continuation after capture. These tests do not exercise the full Wails customer screen or touchscreen. Native Media Foundation logs close-time HRESULT warnings (2 / 3222093445 / 1) while Close returns nil; follow up before claiming warning-free camera teardown.
- Do not mark Phase C fully done until these hardware/product gates are either tested or explicitly excluded/approved for the first release.

No commit, push, merge, reset, checkout, stash or clean performed. Existing worktree modifications and deleted historical handoffs remain preserved.


## 39. Phase C first-release scope decision (2026-12-13)

The product owner approved first-release support for **touch/mouse only**. Physical trigger accessories and video recording are explicitly deferred. They must not be selectable, advertised, or implied as supported in the first-release operator/customer experience. The generic accessory adapter seam remains internal groundwork only; the synthetic fake video provider is test-only. Production capability checks remain fail-closed.

### Revised Phase C first-release gates

1. Actual Wails Windows app build and launch on target hardware.
2. Physical Logitech B525 live preview visibly updates on the real customer Capture screen.
3. Touch/mouse still capture works while preview is active; validate countdown/interval, successful-shot quota, session timer, early end, captured-still feedback and transition into Output Editing.
4. Camera/preview resources close cleanly on session end and Customer Mode returns.
5. Terminate and relaunch the actual Wails app in a controlled test session; verify recovery behavior. Existing child-process Go test is not a substitute for this.
6. Investigate Media Foundation close-time HRESULT warnings from the B525 provider and session-preview hardware tests; resolve or provide evidence of benign cleanup plus successful camera reopen.
7. Confirm accessory/video options are not exposed as first-release features and unsupported required capabilities fail closed.

### Deferred beyond first release

- Choose and physically accept a concrete accessory model/protocol.
- Production video recorder lifecycle, playable media validation, and operator duration/format/size policy.
- Machine power-loss test; retain as later operational hardening. Controlled Wails process termination/recovery is the Phase C first-release gate.

### Worktree state and next action

- Scope decision and revised exit criteria recorded in `docs/knowledge-base/MODULAR_OPERATION_PLAN.md` section 39.
- Next implementation/acceptance action: inspect and run the actual Wails kiosk on ShinPc with the B525, then complete the customer-screen/touch/mouse acceptance checklist. This requires visual interaction with the running desktop app; provider-level smoke tests alone are insufficient.
- Preserve the existing worktree, including historical handoff deletions and untracked files. No stage/commit/push/reset/checkout/stash/clean was performed.


## 40. Phase C first-release teardown diagnostics fixed (2026-12-13)

### Scope decision

- Product owner approved touch/mouse only for the first release.
- Physical trigger accessories and video recording are deferred. Do not expose or advertise them as supported. Current Wails customer trigger API already accepts only touch/mouse; runtime readiness advertises only touch/mouse; video stays disabled/fail-closed.
- Machine power-loss testing is deferred beyond first release. Phase C still requires actual Wails process termination/relaunch recovery.

### Media Foundation cleanup fix

- Repeated B525 provider tests consistently logged cleanup warnings. The vendored COM wrappers treated IUnknown::Release's ULONG reference-count return as an HRESULT; values 2 and 1 were false errors.
- Corrected IMFMediaType.Release and IMFMediaSource.Release to ignore the returned reference count while retaining the Go error-returning signature for compatibility.
- The source Shutdown HRESULT 0xC00D3E85 is MF_E_SHUTDOWN (already shut down). This state is now treated as idempotent while still releasing the source reference; other errors are preserved.
- Added a regression test for already-shutdown cleanup and documented the vendored patch in third_party/windows-camera-go/README.PHOTOBOOTH-PATCH.md.

### Validation

- From third_party/windows-camera-go: go test -count=1 ./camera/v1 ./windows/mf: PASS.
- On ShinPc with physical Logitech B525, ran three consecutive cycles of TestHardwareB525ActivePreviewAndStillCaptureSmoke: PASS. Each cycle opened the camera, read five valid 1280x720 preview frames, captured a still, and closed. All three subsequent opens succeeded and no close-time warnings remained.
- This is provider-level teardown/reopen acceptance, not full Wails UI acceptance.

### Next action

- Complete actual Wails customer Capture screen acceptance with B525: moving live preview, touch/mouse still capture, countdown/interval, quota, timer, early end, transition to Output Editing, and camera close/return to Customer Mode.
- Then terminate and relaunch the actual Wails process during a controlled test session and validate recovery.
- Final root/desktop tests, vet, Wails build and diff checks after the acceptance work.
- No commit/push/reset/checkout/stash/clean performed. Preserve all existing worktree changes and deleted historical handoffs.


## 41. Phase C first-release acceptance complete â€” 2026-12-13

### Product-owner scope

Approved: first release supports touch/mouse only. Physical shutter/accessory triggers and video recording are deferred and must not be selectable or advertised. Machine power-loss testing is also deferred. Generic accessory adapter and synthetic video fake remain internal/test groundwork.

### Acceptance results

1. **Physical Logitech B525 + Wails customer journey: PASS.** Updated ui-camera-preview-smoke.ps1 to the current timed Photo Session flow. Verified idle live preview, session live-preview surface, three native Win32 mouse clicks triggering still captures (durable manifest records source=mouse for all three), 3/3 quota, early customer end, Output Editing gallery, non-mutating preview, confirmation, local save and preview restart after returning to Customer Mode. Temporary data cleaned.
2. **Kiosk behavior: PASS.** Updated ui-kiosk-mode-smoke.ps1 selector from stale Start with webcam to Take Photos. Verified default fullscreen, Escape/F11 blocked in Customer Mode, and restart with --kiosk returns to fullscreen. This smoke disables camera preview intentionally; the separate customer journey runs with B525 enabled.
3. **Actual Wails process-kill recovery: PASS.** Added ui-process-recovery-smoke.ps1. Captured one real B525 still, force-terminated the actual Wails process, relaunched against the same disposable data root, verified B525 preview reopened, authenticated through first-run operator PIN setup using disposable test PIN 13572468, found the interrupted timed session in Operator Mode, and recovered the committed photo into Output Editing. The original JPEG remained byte-identical; temporary data and test PIN were removed with the temp root. No real operator PIN was accessed or changed.
4. **Recovery defect found and fixed.** The first real process-kill run found that ContinueRecoveredPhotoEditing incorrectly required a pending reserved trigger. A crash between triggers leaves the last trigger already succeeded and no reservation pending. Recovery now accepts that case only when successful photo count, durable completed-shot count and verified JPEG set agree. Existing in-flight reservation reconciliation remains. Added TestContinueRecoveredPhotoEditingAfterCommittedTimedCaptureWithoutPendingReservation; both recovery boundary tests pass.
5. **Media Foundation teardown warnings resolved.** COM Release wrappers now treat IUnknown::Release return as ULONG reference count, not HRESULT. MF_E_SHUTDOWN is idempotent; other shutdown errors remain reportable. Vendor tests pass and B525 provider smoke passes three open/preview/still/close/reopen cycles with no warnings.

### Touch input qualification

Mouse was exercised end-to-end through native Win32 mouse input in Wails UI; the session manifest verified source=mouse for each committed trigger. The Wails TriggerPhotoCapture API test accepts the touch source and runtime capabilities advertise touch/mouse. ShinPc has no physical touchscreen/digitizer enumerated; actual touch-panel acceptance must be performed at a deployment site with a touch display. Do not claim a physical touch-panel test was completed here.

### Final validation

- go test -count=1 ./... â€” PASS
- go vet ./... â€” PASS
- apps/desktop-player: go test -count=1 -tags webkit2_41 ./... â€” PASS
- apps/desktop-player: go vet -tags webkit2_41 ./... â€” PASS
- wails build -nopackage -o PhotoBooth.exe â€” PASS
- git diff --check â€” PASS (only LF/CRLF normalization warnings)
- vendor module: go test -count=1 ./camera/v1 ./windows/mf â€” PASS
- B525 provider hardware smoke repeated three times â€” PASS

**Phase C is closed for the approved first-release scope.** Next plan area: Phase D frame-package overlay/session rendering integration. Filter semantics remain unspecified (per-photo vs shared/composition) and must not be guessed.

### Repository state

- Branch: feat/enhance-ui (tracking origin/feat/enhance-ui).
- No staged changes; no commit/push performed.
- Worktree still contains pre-existing changes and deleted historical handoffs; preserve them. No reset, checkout, stash or clean was performed.
- Latest HANDOFF_LATEST.md and plan/contracts docs updated.

## 42. Phase D session-owned overlay composition - 2026-12-13

The next Phase D slice has been implemented on ShinPc:

- FrameCapability now carries the Manager-verified optional overlay path; BuildModularProfileSnapshot stores overlay SHA-256 and deterministic frame-package-NNN-overlay.png asset metadata. The installed mutable path is excluded from serialized session profile JSON.
- WriteFramePackageSnapshots now also snapshots optional overlays into each new managed session. Bounded reads reject symlinks and oversized files, compare the source bytes to the preflight digest, publish immutably without overwrite, and cap aggregate overlays at 16 MiB.
- Session validation/recovery verifies declared overlay files and digests and rejects undeclared assets. Resume, manifest directory inspection and retention cleanup allow only the validated overlay naming pattern/size. Legacy sessions reject managed overlay artifacts.
- Added ResolveEditRecipeOverlay to resolve the selected frame's session-owned overlay from the frozen recipe; it never reads a mutable installed package path.
- Added render.Renderer.RenderWithOverlay, which composes the regular frame first and alpha-composites the validated transparent PNG over the exact canvas before atomic JPEG publication.
- Preview, confirmed finalization and fixed-count Runner rendering share renderSessionEdit. A selected overlay requires an overlay-capable renderer and fails closed otherwise. Frames without overlays preserve the existing path.
- Tests cover immutable overlay snapshot and tamper detection, alpha composition, and preview/final byte parity with an overlay on a secondary frame.

Focused session/render/workflow overlay tests passed. Final regression gates: root go test ./... PASS; root go vet ./... PASS; desktop go test -tags webkit2_41 ./... PASS; desktop go vet -tags webkit2_41 ./... PASS; Wails Windows/amd64 production build PASS; frontend npm run build PASS; git diff --check PASS (only existing LF/CRLF normalization warnings). Manual visual review of real package artwork in the Wails UI remains pending. Filters remain unavailable; per-photo vs shared/composition filter scope is still an open product decision.

No commit/push/stage/reset/checkout/stash/clean performed. Existing worktree state and deleted historical handoffs preserved.

## 43. Phase D deterministic shared-filter pipeline - 2026-12-13

### Product decision

- Product owner confirmed: one selected filter is applied consistently to every selected photo in the session. There is no per-photo filter selection.
- The selected filter is applied to each decoded source capture before slot crop/fit and frame composition. The frame overlay, when present, is composited after the photo layout. The original capture files remain unchanged.
- Empty filter selection means Original/no effect. A recipe may contain zero or one filter preset ID; multiple IDs are rejected.

### Implementation

- Added deterministic built-in presets: grayscale, mono (legacy alias), sepia, brightness, contrast and saturation. Filter transforms are local Go pixel operations; unknown IDs fail closed.
- Production profile readiness now advertises only these implemented filters. Operator frame.allowed_filter_presets controls the customer-visible allowlist; frame.default_filter_preset selects the initial/default preset. Profile snapshots validate unique allowlisted IDs, supported membership and default membership.
- Wails editing catalog returns only operator-enabled supported filters. Customer editor now presents Original plus those filters and records one selected ID in the immutable edit recipe.
- Recipe validation rejects more than one preset and rejects any preset not both supported and allowlisted in the session's immutable profile snapshot.
- Preview and final render share the same effects renderer path. Filter is applied uniformly to all selected source captures before frame layout; optional session-owned frame overlay is applied last. The recipe digest covers the filter ID.
- Added filter transform tests (all pixels, source immutability, unknown preset rejection) and extended the preview/final byte-parity workflow fixture to use sepia plus a secondary-frame overlay.

### Current status / remaining

- Filter implementation and UI wiring are complete. Validation: root go test -count=1 ./... PASS; root go vet ./... PASS; desktop go test -count=1 -tags webkit2_41 ./... PASS; desktop go vet -tags webkit2_41 ./... PASS; Wails Windows/amd64 production build PASS; frontend npm run build PASS. After adding the explicit multiple-filter rejection test and hardening supported-preset snapshot validation, root session/workflow tests PASS. git diff --check PASS after cleaning trailing whitespace generated by Wails model generation; only existing LF/CRLF conversion warnings remain.
- Manual visual review of real frame artwork and each filter's appearance on representative booth photos remains pending. Preset intensity/quality should be reviewed on actual camera captures before broad operator documentation.
- LUT/custom filter packages remain out of scope. Only the built-in allowlisted presets above are supported.
- Payment verification and cloud delivery remain unimplemented. Physical printer acceptance remains pending as previously recorded.

No stage/commit/push/reset/checkout/stash/clean performed. Preserve all existing worktree modifications, untracked files and deleted historical handoffs.


## 44. Operator feedback: capture/frame decoupling, preview copy and starter content - 2026-12-13

### Feedback addressed

1. Preview status no longer emits malformed separators. It now reads: Your preview is ready ? WIDTH ? HEIGHT px. Nothing has been saved yet.
2. Capture quota and frame slot count are now independent. A station can capture five photos and use a three-slot frame; the editor preselects three captures and lets the customer choose which three to compose. A frame requiring more photos than the configured capture quota is still rejected.
3. Operator Settings now includes a Customer Flow / Modules panel showing current module states and dependency order. Current runtime constraints are explicit: Payment remains off because no trusted verifier is implemented; Photo Session and Save/Export are required; Output Editing remains required by the current customer flow. The execution order is dependency-constrained (Payment -> Photo Session -> Output Editing -> Save/Export), not freely reorderable. Actual module enable/disable and custom order controls remain a follow-up; do not describe the static panel as editable switches.
4. Added four built-in filter presets: Warm, Cool, Vintage and Matte. They use deterministic local pixel transforms and are exposed only if operator allowlisted.
5. Added three declarative frame templates: Minimal Three (3 slots), Editorial Four (4 slots), and Classic Five (5 slots). Templates are embedded in the Wails binary, installed into the station data directory without overwriting operator copies, validated by the renderer, and selectable from Operator Settings. Custom JSON browsing remains supported.

### Capture/frame contract change

- capture.shots is the number of original photos collected in the Photo Session (1-12).
- Frame slot count is the number of selected captures required by one composition. It may be less than or equal to the capture quota; it may not exceed it.
- For legacy frames, the immutable session profile now records legacy_slot_count; old schema-v1 snapshots with no value remain readable and use the previous quota-sized interpretation.
- For managed packages, the default frame may have fewer slots than the capture quota. Session snapshots validate this upper-bound relationship.
- Timed capture preflight no longer rejects a frame solely because its slots are fewer than the photo quota. The customer editor maps exactly one selected capture to each slot and leaves unselected originals intact.
- Fixed-count, non-editing runner flows retain their previous exact-count constraint. Timed modular customer flow uses Output Editing to select the subset before composition.

### Validation

- Desktop go test -count=1 -tags webkit2_41 ./...: PASS after adding template installation/listing and the capture-quota/frame-slot regression.
- Frontend npm run build: PASS.
- New filter transform tests cover Warm, Cool, Vintage and Matte.
- Frame-template test checks installation and valid 3/4/5-slot metadata.
- Manual Wails visual review with real camera photos and custom frame artwork remains pending.
- Root go test -count=1 ./... PASS; root go vet ./... PASS; desktop go test -count=1 -tags webkit2_41 ./... PASS (including the exact 5-capture/3-slot settings regression); desktop go vet -tags webkit2_41 ./... PASS; Wails Windows/amd64 production build PASS; frontend npm run build PASS; git diff --check PASS after removing trailing whitespace emitted by Wails binding generation.

### Remaining module configurability

The settings panel currently explains actual states and dependency order, but does not yet expose active toggles or arbitrary reorder controls. Current config validation requires Photo Session, Output Editing and Save/Export; Payment cannot be enabled without a trusted verifier. Implementing a genuine disable-Output-Editing path requires an explicit auto-compose/default-frame route; arbitrary order changes must preserve the dependency graph. This remains the next module-configuration slice rather than presenting non-functional switches.

No stage/commit/push/reset/checkout/stash/clean performed. Preserve existing worktree modifications and deleted historical handoffs.


## 45. Operator module toggles and independent capture/frame settings - 2026-12-13

### Product-owner clarification

The operator only needs ON/OFF controls for modules; arbitrary module reordering is not required. The informational execution-order UI has been replaced with real persisted controls for modules that the current runtime can safely support.

### Implemented

- Operator Settings now persists Photo Session ON/OFF and Output Editing ON/OFF. Photo Session OFF selects the existing fixed-count automatic capture flow; ON selects timed customer-triggered capture. Output Editing OFF skips the customer editing boundary and auto-composes using the default frame.
- Auto-compose readiness requires the default frame slot count to equal the capture quota. Timed auto-compose also blocks early finish until the full quota is captured. This prevents a disabled editor from trying to compose a frame with the wrong number of captures.
- Payment remains visibly OFF and disabled until a trusted verifier exists. Save / Export remains visibly ON and disabled because local output is the required delivery baseline. These are capability/safety locks, not missing UI handlers.
- Module settings are returned by GetPlayerSettings and persisted by SavePlayerSettings. Existing callers that omit the optional module DTO preserve current settings.
- Preview status source now uses ASCII-safe copy: `Your preview is ready. Size: WIDTH x HEIGHT px. Nothing has been saved yet.` The previous literal question-mark separators were still present in the actual JS source and are now removed.
- Frame-package activation and rollback no longer overwrite `capture.shots` with the frame's slot count. Capture quota remains the number of original photos; frame slot count independently controls composition selection. Activation rejects a frame whose slot count exceeds the capture quota.

### Validation

- Root `go test -count=1 ./...`: PASS after allowing optional Photo Session/Output Editing to be disabled.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS, including persisted module toggles, five-capture quota with a two-slot package activation/rollback regression, and fixed-count five-capture/three-slot editing.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Root `go vet ./...`: PASS.
- Frontend `npm run build`: PASS.
- Wails Windows/amd64 production build (`wails build -nopackage -o PhotoBooth.exe`): PASS; bindings regenerated for the module settings DTO.
- `git diff --check`: PASS; line-ending conversion warnings are expected for this Windows worktree.
- Manual visual/customer-flow acceptance in the running Wails UI remains pending. No commit or push performed.

No stage/commit/push/reset/checkout/stash/clean performed. Preserve existing worktree modifications and deleted historical handoffs.


## 46. Phase E start: customer-ready state follows station modules - 2026-12-13

### Implemented

- Added `GetCustomerFlowConfig`, a Customer Mode-safe Wails API that exposes only photo count, timed-session mode, editing enabled state, payment-required state and local-save availability. It does not expose operator settings, credentials, paths or network administration data and does not require Operator Mode.
- Customer idle/ready screen now renders its guest-facing journey from that DTO: configured photo count, manual timed triggers vs automatic capture, customer editing vs automatic composition, and local-save expectation. It refreshes on app startup and after operator settings are saved.
- If the public flow config cannot be loaded, the ready screen fails closed by disabling Start and asking the guest to contact the operator; the raw error remains in local diagnostics only.
- Added a backend test that calls the public API without operator login and verifies that it reflects changed module flags and photo quota.

### Validation

- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Wails Windows/amd64 production build (`wails build -nopackage -o PhotoBooth.exe`): PASS; generated CustomerFlowConfig bindings and compiled frontend/application.
- `npm run build` was rerun as part of Wails production build: PASS.
- Root `go test -count=1 ./...`: PASS. Root `go vet ./...`: PASS. Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS. Desktop `go vet -tags webkit2_41 ./...`: PASS. Frontend `npm run build`: PASS. Wails Windows/amd64 production build: PASS. `git diff --check`: PASS after trimming whitespace emitted by Wails model generation (only LF/CRLF warnings remain). Manual visual kiosk review remains pending.
- No commit/push/stage/reset/checkout/stash/clean performed.


## 47. Phase E completion: module-specific customer capture experience - 2026-12-13

### Implemented

- Customer capture screen now renders a distinct guidance line for the active session mode. Timed Photo Session explains customer-triggered capture, remaining quota and early-finish behavior; automatic fixed-count mode explains that captures proceed automatically and shows progress.
- Timed controls are shown only for timed sessions. The Finish session control mirrors the backend constraint: when Output Editing is OFF it remains disabled until the complete configured photo quota is captured. The backend remains authoritative and rejects invalid early-finish calls.
- Automatic mode does not show trigger/timer/finish controls. The existing cancel action remains available for an explicit abort; it is not presented as a timed-session finish action.
- A successful customer-flow config refresh re-enables Start after a prior config-load failure, so correcting/saving settings does not leave the guest start action permanently disabled.
- The customer-ready and capture states cover the supported module combinations: timed vs automatic capture and editing vs auto-compose. Payment is not represented as required because its verifier capability is unavailable; local save remains mandatory.

### Validation

- Root `go test -count=1 ./...`: PASS.
- Root `go vet ./...`: PASS.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Frontend `npm run build`: PASS after the final capture guidance and start-button recovery changes.
- Wails Windows/amd64 production build (`wails build -nopackage -o PhotoBooth.exe`): PASS on the exact final source, including the Start-button recovery adjustment.
- `git diff --check`: PASS; only existing LF/CRLF conversion warnings.
- Existing automated timed-session, fixed-count, module persistence, auto-compose readiness, editing subset and recovery tests pass as part of desktop/root suites.
- Manual visual review of both capture modes in the running kiosk and physical touchscreen/digitizer acceptance remain pending. No touch-panel claim is made for this machine.

Phase E implementation is complete for the currently supported free/local-first customer journey. Phase F printer/cloud acceptance and Phase G payment-provider implementation remain separate planned phases. No stage/commit/push/reset/checkout/stash/clean performed; preserve all existing worktree changes and deleted historical handoffs.


## 48. Phase F start: customer-safe independent output status ? 2026-12-13

### Implemented

- Customer result screen now lists independent local-storage and printer outcomes instead of making guests infer all delivery details from one combined sentence.
- Local storage reports a successful local copy or explains that the operator can retry the local save without recapturing.
- Printer reports only that Windows accepted the queue job, explicitly stating that paper output is not confirmed; failed/cancelled/timed-out submissions direct the guest to the operator.
- Guest UI deliberately omits filesystem paths, printer queue names, spooler job IDs, raw driver errors and operator reconciliation controls. Detailed printer audit/recovery remains Operator Mode only.
- Corrected `OUTPUT_TARGETS.md`: Wails real-camera sessions already support operator-opt-in local + durable printer dispatch; demo/CLI remain local-only and default printer configuration remains disabled. The remaining hardware gate is physical printer/media acceptance, not basic guest integration.

### Validation

- Frontend `npm run build`: PASS.
- Root `go test -count=1 ./...`: PASS.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS (51.565s).
- Root `go vet ./...`: PASS.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Wails Windows/amd64 production build (`wails build -nopackage -o PhotoBooth.exe`): PASS on the updated result UI.
- `git diff --check`: PASS with expected LF/CRLF conversion warnings.
- No physical printer is connected; DS-RX1 virtual queue evidence is not physical acceptance.
- No commit/push/stage or destructive Git operation performed. Worktree currently has 139 changed/untracked entries, 0 staged; HEAD remains `223f53a` on `feat/enhance-ui`.

### Phase F remaining

- Design and implement LAN/self-hosted cloud delivery contract: API, station authentication, session-scoped short-lived tokens, revocation, TLS/trusted-network exposure, retention/deletion, quotas and consent.
- Add durable target-specific cloud retry/reconciliation without re-running capture/render or weakening local-save durability.
- Physical printer/media acceptance and native Ubuntu printer evaluation require real hardware/media and a native Ubuntu host.
- Photo/video artifact delivery remains constrained by the currently implemented still-photo capture capability; video remains unavailable until a supported recording provider exists.


## 49. Capture flash sizing correction ? 2026-12-13

Before continuing Phase F, reviewed the reported capture feedback where the captured still briefly appeared smaller than the live camera stage. Root cause: `.camera-shot-preview` was absolutely positioned with `inset: 0` but did not define explicit `width`/`height` or `display`; as a replaced `<img>` element it could use intrinsic/shrink-to-fit sizing instead of reliably filling the stage. The live canvas explicitly fills the stage, so this caused inconsistent visual bounds.

Fix: `.camera-shot-preview` now explicitly uses `display: block; width: 100%; height: 100%; object-fit: cover; object-position: center`, matching the live preview's stage bounds and crop behavior. Flash timing and opacity are unchanged (650ms fade), so this only corrects the size/alignment of the confirmation still.

Validation: frontend `npm run build` PASS. This is a CSS-only correction; visual confirmation on the actual booth display is still recommended. Phase F work is paused pending user review of this capture-feedback correction. No commit/push/stage performed.


## 50. Phase F LAN session-delivery security contract - 2026-12-13

### Completed

- User confirmed the capture-still flash sizing correction looks good; Phase F resumed.
- Reviewed the current implementation: `internal/booth/delivery.NewDispatcher` supports local only; `media_delivery.mode` rejects non-local modes; cloud export configuration remains disabled/rejected. No LAN listener, QR delivery or cloud uploader exists.
- Added ADR 0039 defining the first LAN/self-hosted guest delivery contract: local-save-first; exact finalized JPEG only; high-entropy session/station/artifact-scoped bearer token; digest-only persistence; bounded expiry/revocation; no directory listing or public grant-management API; opt-in selected-interface/trusted-client exposure; resource limits; explicit retention; still-photo-only.
- Updated `OUTPUT_TARGETS.md` and Phase F roadmap with the decision and its implementation gates.

### Security and product decisions

- LAN delivery is optional; local-only remains the default and must work offline.
- QR/link is emitted only after local publication, durable grant persistence and artifact readiness. A LAN failure never removes or invalidates local output.
- Guest download endpoint serves one exact immutable finalized JPEG; no original captures, frame assets, recipes, directory listing or arbitrary paths.
- Tokens contain at least 256 bits of cryptographic randomness; only a one-way digest is persisted; invalid/expired/revoked/cross-session tokens fail closed.
- No automatic deletion after download or token expiry. Existing explicit operator retention preview/confirmation remains authoritative.
- LAN service must be disabled by default and bind only an explicitly selected physical interface/trusted scope; it must not expose or reuse the paused SMB remote-administration path.
- Trusted HTTPS on guest devices without browser warnings is mandatory before production enablement. Certificate provisioning/renewal and guest-device trust remain unresolved.

### Not implemented / superseded decision

- No server, QR UI, StoreConfig mode, firewall rule or network listener was added. Runtime remains local-only.
- The initial assumption that LAN production requires trusted HTTPS was superseded by checkpoint 51: direct LAN HTTP is allowed only with explicit trusted/isolated-network acknowledgement; trusted HTTPS is required for hosted-cloud downloads. LAN hosting topology and trusted-client/firewall UX remain open.
- After those decisions, implement the isolated Go grant registry and HTTP handler with security/negative tests, then integrate QR only after local-save success.

### Validation / worktree

- Documentation-only change; no application tests were needed for this slice. `git diff --check` and final worktree review are run below in this checkpoint.
- No stage/commit/push/reset/checkout/stash/clean performed. Preserve all pre-existing changes and deleted historical handoffs.


## 51. LAN HTTP + optional PhotoBooth cloud direction confirmed - 2026-12-13

### Product-owner decision

- User accepts PhotoBooth operating a shared domain as part of the future hosted-cloud offering. This is aligned with the longer-term plan to provide cloud storage/download services for booths.
- Custom domain support may be offered, but is optional; shops must not need to own or configure a domain to use the service.
- A shop may choose direct LAN delivery over HTTP without HTTPS/domain/cloud. This mode is explicitly limited to a trusted/isolated local network and must clearly warn that another LAN participant could intercept the bearer token and image. It is not safe against a malicious/compromised LAN peer and must never bind/expose to WAN/public interfaces.
- A shop may additionally enable PhotoBooth cloud storage/download. Cloud guest links use publicly trusted HTTPS on the shared PhotoBooth domain; optional custom domains can be considered later. LAN and cloud can coexist as independent targets. Local save remains mandatory and independent.
- The shared cloud domain does not solve LAN private-address DNS/reachability. Cloud service availability must not be a prerequisite for LAN mode, and LAN failure must not affect local save or cloud upload.

### Documentation updated

- ADR 0039 now defines separate LAN HTTP and hosted-cloud HTTPS contracts, their QR origins, boundaries and unresolved gates.
- `OUTPUT_TARGETS.md` and `MODULAR_OPERATION_PLAN.md` record the approved direction.
- No application code, listener, QR endpoint, cloud uploader, StoreConfig enablement, firewall rule or public service was implemented. Runtime remains local-only.

### Next design slice

Define the cloud service boundary before implementation: booth/station enrollment and authentication, artifact upload protocol, tenant isolation, shared-domain download-token lifecycle, storage provider, quotas/billing, retention/deletion, abuse controls, and how cloud retries/reconciliation coexist with LAN delivery without re-rendering. In parallel, keep LAN implementation scoped to explicit HTTP risk acknowledgement, selected-interface binding and firewall/client-scope behavior.

No stage/commit/push/reset/checkout/stash/clean performed. Existing worktree changes and deleted historical handoffs remain preserved.


## 52. Hosted cloud media service architecture defined - 2026-12-13

User asked to process all six proposed cloud architecture steps through completion. Completed as a design/documentation slice; this does not claim the hosted service is implemented.

### Six design steps completed

1. **Booth enrollment/authentication:** single-use 10-minute pairing code, tenant/store/station hierarchy, station-scoped credentials, secure OS credential storage, short-lived access tokens, rotation/revocation and lost-device handling.
2. **Upload protocol:** local finalized JPEG first; SHA-256/size; stable idempotency key; authenticated upload intent; short-lived single-object upload capability; private object storage; server-side digest/size verification before availability.
3. **Tenant isolation:** account/tenant -> store -> station -> session/artifact -> guest grant; server-derived authorization scope, opaque IDs, composite uniqueness, private objects and cross-tenant denial tests.
4. **Shared-domain guest downloads:** PhotoBooth shared HTTPS domain by default, custom domain optional; 256-bit bearer tokens, digest-only persistence, 15-minute default/24-hour hard maximum, default maximum five successful downloads, immediate revocation and no public object URLs.
5. **Quota/billing/bandwidth:** per-tenant storage and traffic accounting, file/storage/rate/concurrency limits, hard-stop on quota, transparent plan/renewal/retention display, no surprise paid overage; storage and billing provider abstractions, no vendor/prices selected.
6. **Retention/deletion/privacy/abuse:** proposed 30-day cloud retention default, explicit operator consent, grant revocation before deletion, idempotent deletion/tombstones, distinct local/cloud retention, privacy minimization, throttling, pairing protection, audit and takedown process.

### Reliability and architecture decisions

- Stateless HTTPS control/API plane + private object storage + relational metadata database + background maintenance worker. Exact technology, vendor and hosting region remain unselected.
- Booth initiates outbound HTTPS only; no inbound port forwarding or public booth listener. Shared-domain guest downloads authorize bearer token and stream private objects; no permanent/public bucket URLs.
- Booth keeps a durable cloud delivery outbox/ledger. Retries use exponential backoff+jitter and idempotency; crash reconciliation reuses existing upload/asset/grant. Cloud retry never recaptures, re-edits, re-renders, re-saves local or reprints.
- LAN and cloud are independent; local save is mandatory. Cloud failure must not block LAN, local save, printing or capture.
- ADR 0040 is the complete architecture contract; ADR 0039 links to it. `OUTPUT_TARGETS.md` and `MODULAR_OPERATION_PLAN.md` updated.

### Explicitly not implemented

No cloud API/server, account console, storage bucket, credentials, upload worker, billing integration, public domain, guest QR endpoint, booth cloud uploader or StoreConfig cloud activation was created. `media_delivery` remains local-only and cloud export remains disabled. Physical service launch gates (vendor/region, exact schemas, privacy/legal review, security/load tests) remain.

### Validation and worktree

Documentation-only change. No application tests run. `git diff --check` run; existing line-ending conversion warnings may appear. No stage/commit/push/reset/checkout/stash/clean. Preserve all pre-existing worktree changes and deleted historical handoffs.


## 53. PhotoBooth cloud self-hosting boundary clarified - 2026-12-13

### Product-owner decision

- User clarified that PhotoBooth cloud must be self-hosted 100% by the project owner. This is not a third-party managed SaaS/cloud-storage dependency.
- Project owner controls the API, account/enrollment surface, relational data, private media storage, background jobs, backups and operations. A rented VPS/dedicated server may provide compute/connectivity, but application and media data remain self-hosted.
- Booths connect outbound HTTPS only. Guest downloads use the PhotoBooth shared HTTPS domain by default; custom shop domains remain optional. Local save remains mandatory; LAN and cloud remain independent.
- External domain registration/DNS/public certificate issuance may still be needed for public Internet reachability and trusted HTTPS; this does not mean application/media hosting is delegated to a SaaS provider.

### Documentation updated

- ADR 0040 now explicitly states the project-owner self-hosting boundary and requires self-hosted private media storage and relational database.
- Added ADR 0041 with the accepted self-hosting constraints, a proposed single-node Go modular-monolith deployment profile, security/operations requirements, implementation sequence and open technology decisions.
- Updated `OUTPUT_TARGETS.md` to distinguish self-hosting as the accepted product constraint from the still-unselected deployment technologies.

### Not implemented / not selected

- No API/server, database schema, storage adapter, account console, domain, certificate, deployment, booth uploader or cloud runtime was implemented in this documentation slice.
- PostgreSQL/SQLite, filesystem/object storage, reverse proxy, Docker Compose, VPS/vendor and hosting region are not selected. ADR 0041 proposes a single-node baseline but deliberately leaves technology choices open pending implementation evidence.

### Validation and worktree

- Documentation-only update; application tests were not run.
- Existing branch/HEAD before this slice: `feat/enhance-ui` / `223f53a`; worktree had 141 existing changed entries and 0 staged. Preserve all existing changes.
- No stage/commit/push/reset/checkout/stash/clean performed.


## 54. Self-hosted cloud API bootstrap - 2026-12-13

### Implemented

- Added `cmd/cloud-service` as a separate Go process in the existing root module (Go 1.24.8); this is a modular-monolith bootstrap, not a microservice split.
- Added `internal/cloudservice` configuration, HTTP health/readiness handlers, graceful shutdown, embedded SQL migrations and PostgreSQL connectivity via pgx v5.7.2.
- `PHOTOBOOTH_CLOUD_DATABASE_URL` is required and must be a PostgreSQL URL. `PHOTOBOOTH_CLOUD_LISTEN_ADDR` defaults to `127.0.0.1:8081` so the service is not publicly exposed by default.
- `/healthz` reports process health; `/readyz` checks database connectivity and fails closed. Startup pings the database and applies ordered migrations before listening.
- Initial migration establishes tenant, store and station ownership tables with a composite tenant/store foreign key and constrained station lifecycle values. It does not yet implement account login, enrollment/pairing, station credentials, uploads or guest downloads.
- The API emits JSON health responses with `Cache-Control: no-store`; no CORS/public guest route is configured.

### Validation

- `go test ./internal/cloudservice ./cmd/cloud-service` PASS on Windows Go 1.24.8.
- Database-backed migration/startup integration was not run because no local PostgreSQL instance was provisioned for this slice. No deployment/container/TLS setup was run.
- `git diff --check` reports only pre-existing LF-to-CRLF conversion warnings; no whitespace errors.

### Remaining

- Add real PostgreSQL integration tests for migration, concurrent startup, tenant isolation and migration recovery.
- Add self-host deployment packaging, private filesystem object storage adapter, account/store enrollment and station authentication.
- Secure production secrets, configure TLS reverse proxy, backups/restore, monitoring and firewall before any public deployment.
- No managed cloud service, public domain, credentials or user media were provisioned.

No stage/commit/push/reset/checkout/stash/clean performed. Existing worktree changes remain preserved.


## 55. Cloud bootstrap validation and toolchain preservation - 2026-12-13

- Added `cmd/cloud-service/README.md` with local run instructions, required PostgreSQL environment variable, loopback default and explicit not-production-ready scope.
- Kept the root Go directive at `1.24.8`; pinned `github.com/rogpeppe/go-internal` to `v1.12.0` after `go mod tidy` attempted to pull a newer test-only transitive version requiring Go 1.25. The root toolchain baseline was not upgraded.
- Full root `go test ./...`: PASS.
- Full root `go vet ./...`: PASS.
- Linux/amd64 cross-build of `./cmd/cloud-service`: PASS.
- `git diff --check`: no whitespace errors; only existing LF-to-CRLF conversion warnings from the worktree.
- Docker is not installed on ShinPc, so no Docker Compose or PostgreSQL-backed runtime/migration integration test was possible. No PostgreSQL service was provisioned.
- Worktree currently reports 146 status entries, 0 staged; branch `feat/enhance-ui`, HEAD `223f53a`. The increase includes this slice's new/modified files; existing unrelated changes remain untouched.
- No stage/commit/push/reset/checkout/stash/clean performed.


## 56. Tenant + Store + Station Enrollment & Authentication API - 2026-12-13

### Implemented

- Added PostgreSQL migration `0002_identity_enrollment.sql` with one-time bootstrap state, accounts, account sessions, station enrollments, single-use station challenges and station sessions. Added composite ownership constraints so account sessions must reference an account in the same tenant, and station enrollment/session rows must match the station's tenant/store hierarchy. Station public key is mandatory for the new identity schema.
- Added `POST /v1/setup`: one-time initial tenant + owner account + first store creation, gated by `PHOTOBOOTH_CLOUD_SETUP_TOKEN` (minimum 32 characters). Setup returns an opaque 12-hour account bearer token and is disabled when the secret is absent.
- Added private `POST /v1/tenants` platform-provisioning endpoint, gated by a separate `PHOTOBOOTH_CLOUD_PROVISIONING_TOKEN` (minimum 32 characters). It creates an isolated tenant, first store and owner account. It is not public self-registration and the token must never reach browser/booth clients.
- Added account login/logout/me, store create/list, station list/revoke. Passwords use Argon2id; bearer tokens are 256-bit random opaque tokens stored only as SHA-256 digests; account sessions expire after 12 hours.
- Added station enrollment start, authenticated store pairing, polling and authentication. Booth provides a base64 Ed25519 public key; service returns an 8-digit single-use pairing code (10-minute expiry) plus separate high-entropy polling secret. Authenticated account session determines tenant, and requested store must belong to that tenant. Poll secret remains valid up to 24 hours after successful pairing for retrying a lost response.
- Station authentication is challenge/response: 2-minute server nonce, signed by booth Ed25519 private key; challenge is single-use. Returned opaque station bearer token expires after 15 minutes and is stored as digest. Booth can repeat proof to obtain a new token; no shared/global station secret.
- Station-authenticated requests join session + station and verify active state, so station revocation immediately invalidates existing sessions.
- Request bodies limited to 16 KiB, strict JSON rejects unknown/trailing values, passwords have a 12-byte minimum, rate limits cover setup/provision/login/enrollment/pair/challenge/verify, and responses are generic on authentication failures.
- Added API workflow documentation in `cmd/cloud-service/README.md`; updated ADR 0040/0041, `OUTPUT_TARGETS.md` and `MODULAR_OPERATION_PLAN.md`.

### Validation

- `go test ./...`: PASS.
- `go vet ./...`: PASS.
- Linux/amd64 cross-build of cloud service: PASS.
- Unit tests cover Argon2id password round-trip/policy, token entropy/URL safety, Ed25519 proof, public-key decoding, rate limiter, setup disabled state, bearer parsing, strict JSON trailing-data rejection and config validation.
- `git diff --check`: no whitespace errors; only pre-existing LF-to-CRLF conversion warnings in the wider worktree.
- No PostgreSQL service or `psql` executable is available on ShinPc; therefore migration execution, transaction behavior, concurrent pairing, cross-tenant negative integration tests and end-to-end API flow against a real database have NOT been run. No DB service was installed/provisioned.

### Explicitly pending before production/booth enablement

- Booth-side Ed25519 key generation and private-key persistence using Windows Credential Manager / Linux Secret Service (or another verified OS credential facility); no private key may enter `store-config-v1.json`.
- Shop-facing account/pairing console, account invite/email verification/recovery, owner/admin user management, station key rotation/recovery. Additional tenant creation is currently private platform provisioning only.
- PostgreSQL-backed migration/rollback, transaction/concurrency, tenant-isolation, pairing replay, token expiry/revocation tests.
- Reverse proxy/TLS, secret deployment, backup/restore, monitoring, cleanup worker for expired sessions/challenges/enrollments and deployment packaging.
- Media upload/object storage, guest grants/QR download, quota/retention and booth durable outbox remain subsequent cloud milestones.

### Worktree safety

- Branch `feat/enhance-ui`, HEAD `223f53a`; existing broad worktree modifications preserved. No stage/commit/push/reset/checkout/stash/clean performed.


## 57. Identity API final verification notes - 2026-12-13

- Final post-documentation/code-change validation rerun: `gofmt -l` targeted files clean; `go test -cover ./internal/cloudservice` PASS (18.6% statement coverage); `go test ./...` PASS; `go vet ./...` PASS; Linux/amd64 cloud-service cross-build PASS; `git diff --check` no whitespace errors (only pre-existing LF-to-CRLF warnings).
- `go test -race ./internal/cloudservice` could not execute because the ShinPc Go environment has CGO disabled (`-race requires cgo; enable cgo by setting CGO_ENABLED=1`). This is an environment limitation, not a race-test pass.
- PostgreSQL/psql are not installed/available; migration and SQL-backed API behavior remain unverified against a real PostgreSQL server. Cloud package unit coverage is currently 18.6%; do not treat it as comprehensive integration/security coverage.
- The identity API implementation slice is complete enough for the next booth/client integration step, but **not production-ready and not enabled in the booth** until DB integration tests, OS-protected private-key persistence, pairing UI, HTTPS deployment and recovery/key-rotation controls are implemented and verified.


## 58. Output roadmap correction and Local Save / Export audit ? 2026-12-13

### Product-owner direction

Before Cloud Delivery, finish the local image workflow and implement direct LAN Delivery. Revised order:
1. F1 Local Save hardening and acceptance.
2. F2 standalone Export.
3. F3 LAN Delivery.
4. Resume Cloud Delivery only after F1?F3 acceptance.

Cloud identity API work from checkpoints 56?57 is retained but paused. No Cloud booth integration, upload/storage/download work or production deployment should be advanced in this phase. Cloud is not a dependency for LAN.

### Audit findings

- `internal/booth/output/local.go` already has a strong local JPEG publication foundation: validates session/source/root, creates a same-directory temporary file, copies with cancellation checks, syncs/closes before publish, and uses no-overwrite publication for the coordinator path.
- Workflow retains capture JPEGs and `rendered.jpg` in the session workspace. Failed local output preserves source material and successful sibling targets.
- `internal/booth/output/retry.go` provides save-only recovery after validating captures/rendered source, rejects symlinks/overlapping roots/overwrites, and does not recapture or rerender.
- Disk-full/quota classification and fault-injection tests exist. Prior Wails UI smoke covered controlled output obstruction and local-only retry; the actual B525 customer journey also passed capture/edit/local save.
- Retention planner in `internal/booth/retention` is conservative plan/apply, with explicit operator confirmation and candidate fingerprints. It is not automatic post-download cleanup.
- Current `OpenPhotoOutputFolder` and `OpenPhotoSessionFolder` are Operator-only reveal/inspection actions, not a standalone export feature.
- Current finalized composition is JPEG. No user-selected Save As/copy-to-destination flow, PNG conversion, bulk export or original-capture export policy is implemented/approved.
- LAN remains contract-only in ADR 0039: no listener, token grant, QR or download endpoint. Topology, trusted-client/firewall UX and operator defaults remain open.

### Acceptance gaps / next tasks

F1 Local Save:
- Verify latest Wails editing-enabled and editing-disabled paths.
- Verify local success/failure independence from optional printer and future LAN targets.
- Exercise restart recovery around local publication boundaries and validate manifest/artifact consistency.
- Validate retention preview/apply on disposable fixtures; document storage layout, low-disk operations and recovery.
- Do not claim actual disk exhaustion or hard power-loss acceptance based only on fault injection/process termination.

F2 Export proposal (pending product-owner confirmation):
- First version: Operator Mode only, export/copy the already finalized JPEG to a user-selected destination (including removable storage when available).
- Safe temp-write + no-overwrite by default; no rerender/source mutation; export outcome independent of Local Save.
- Keep customer-to-phone transfer in LAN Delivery. JPEG-only initially; PNG conversion, bulk and original export deferred until explicitly approved.

F3 LAN:
- Resolve station-hosted listener vs separate store LAN node, trusted-client/firewall UX, HTTP risk acknowledgement, expiry/download quota and defaults.
- Implement ADR 0039 selected-interface-only listener, scoped opaque token, digest-only persistence, expiry/revoke, exact finalized JPEG streaming, QR only after local save, resource limits and no automatic deletion.
- Test from representative Android/iOS devices and prove LAN outage/client disconnect cannot affect local save/printer.

### Documentation updated

- `docs/knowledge-base/OUTPUT_TARGETS.md`: readiness audit, export gap, retention boundary and pre-LAN gates.
- `docs/knowledge-base/MODULAR_OPERATION_PLAN.md`: section 48 revised roadmap and Cloud pause.

### Validation / safety

- Documentation-only change; no application code changed and no application tests were run for this checkpoint.
- Branch `feat/enhance-ui`, HEAD `223f53a`; worktree has extensive pre-existing modifications/deletions/untracked files. Preserve them.
- No stage/commit/push/reset/checkout/stash/clean performed.


## 59. F1 Local Save ? editing ON/OFF workflow verification ? 2026-12-13

### Code changes

Added two focused end-to-end workflow tests in `internal/booth/workflow/editing_test.go`:

1. `TestEditingEnabledFiveCapturesThreeSelectedFinalizeAndSaveLocally`
   - Configures a five-photo quota with Output Editing enabled and a three-slot default frame.
   - Captures five originals and defers finalization until an edit recipe selects captures 01, 03 and 05.
   - Finalizes the selected composition through the normal renderer and local output provider.
   - Verifies all five original JPEGs remain, `rendered.jpg` exists, the manifest records all five completed shots and the three-photo frozen recipe, output phase is finalized, and the published local JPEG is a non-empty regular file.

2. `TestEditingDisabledAutoComposesAndSavesLocally`
   - Disables Output Editing and configures a three-photo quota with a three-slot default frame.
   - Runs the complete capture ? automatic recipe ? render ? local publish path.
   - Verifies all original captures, `rendered.jpg`, finalized manifest/recipe and final local JPEG.
   - Verifies published `photo.jpg` byte-matches the finalized `rendered.jpg`.

### Validation

- `go test -count=1 ./internal/booth/workflow`: PASS after adding both tests.
- `go test -count=1 ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS (run before adding the two new workflow tests; workflow package rerun after additions).
- Desktop Wails targeted tests `TestCustomerEditingFlowWithSecondaryFrameAndCrashRecovery` and `TestCustomerFlowConfigReflectsEnabledModulesWithoutOperatorLogin` (`-tags webkit2_41`): PASS.
- `go vet ./internal/booth/workflow ./internal/booth/output ./internal/booth/retention`: PASS.
- Targeted `git diff --check`: PASS; only OUTPUT_TARGETS.md LF-to-CRLF warning.

### F1 status

The targeted software workflow gap for editing ON and OFF is now covered. F1 is **not fully closed**: manual kiosk visual acceptance for both module states, actual process restart/power-loss recovery, real destination-volume exhaustion/low-disk behavior, and retention preview/apply operator acceptance remain open. No hard power-loss or actual disk-full acceptance is claimed.

### Documentation

- `docs/knowledge-base/OUTPUT_TARGETS.md`: added F1 test evidence and remaining acceptance gaps.
- `docs/knowledge-base/MODULAR_OPERATION_PLAN.md`: added section 49.

### Worktree safety

- Branch `feat/enhance-ui`, HEAD `223f53a`; preserve all pre-existing worktree changes.
- No stage/commit/push/reset/checkout/stash/clean performed.


## 60. F1 acceptance update; F2 ready to start ? 2026-12-13

### Product-owner acceptance

- User confirmed the manual Wails kiosk test works for both Output Editing ON and OFF.
- The F1 workflow tests from checkpoint 59 cover five captures/three selected with editing ON and fixed-count auto-compose with editing OFF.

### Additional validation

- `go test -count=1 ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS.
- `go vet ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS.
- In `apps/desktop-player`, `go test -count=1 -tags webkit2_41 -run 'Test.*(Retention|Recovery)' .`: PASS.
- Retention package tests cover dry-run non-mutation, digest-confirmed apply, candidate-set/freshness changes, symlink/unknown/incomplete/temp preservation and finalized-session snapshot verification. Wails app tests cover preview/apply guards with test fixtures.
- Recovery tests cover interrupted workflow discovery/resume and finalized output consistency. These are automated recovery simulations, not a hard power-loss test.

### F1 disposition

F1 software/functional scope is accepted and may proceed to F2. The manual kiosk test is PASS for Editing ON and OFF. Actual destination-volume exhaustion/quota behavior, hard power-loss durability and a human visual walkthrough of retention preview/confirmation remain pre-release operational checks and are not claimed as passed. Physical printer acceptance remains independent/pending.

### F2 starting contract

Proceed with the first standalone Export slice: Operator Mode only; export/copy the already finalized JPEG to a user-selected destination, including removable media; safe same-directory temporary write and no-overwrite by default; never recapture/rerender or mutate the session; report Export independently from Local Save. JPEG-only initially. PNG conversion, bulk export, original-capture export and customer-to-phone transfer remain out of scope (customer-to-phone belongs to LAN Delivery).

### Worktree safety

- Branch `feat/enhance-ui`, HEAD `223f53a`; extensive pre-existing modifications/deletions/untracked files remain preserved.
- No stage/commit/push/reset/checkout/stash/clean performed.


## 61. F2 Export backend foundation ? 2026-12-13

### Implemented

- Added `internal/booth/output.ExportJPEG(ctx, source, destination)`: validates a non-empty regular source and JPEG destination, rejects source aliases, copies only the finalized JPEG, supports cancellation, writes/syncs a temporary file in the destination directory, and atomically publishes without replacement using hard-link semantics.
- Added Operator-only Wails `ExportPhoto(sessionID)`: validates the session's finalized local `photo.jpg`, opens a native Save dialog, and delegates to the export helper. Added a path-injected helper for tests.
- Added tests for identical exported bytes/source preservation, no-overwrite, source alias rejection, invalid extension, cancellation, and invalid/missing session output.

### Validation

- `go test -count=1 ./internal/booth/output`: PASS.
- `go test -count=1 ./internal/booth/output ./internal/booth/retention ./internal/booth/workflow`: PASS.
- Desktop `go vet .`: PASS.
- Desktop targeted tests including `TestExportPhotoToPath`, customer editing/recovery and retention/recovery with `-tags webkit2_41`: PASS.
- `go vet` for output/retention/workflow: PASS.

### F2 status: OPEN

The current atomic no-replace publication uses hard links. Some removable filesystems (notably some FAT/exFAT setups) do not support hard links, so export fails safely rather than risking overwrite or a partially published file. Removable-media compatibility is not accepted. There is also no Operator Mode UI/session picker yet; only the backend Wails method and native Save dialog path exist. Do not claim USB compatibility or F2 completion.

Next: implement/test a filesystem-independent no-replace publish strategy for Windows and Ubuntu removable filesystems; add Operator Mode session selection/action; manually test native Save dialog, cancellation, collision, removable media and unplug/failure behavior.

### Worktree safety

- Branch `feat/enhance-ui`, HEAD `223f53a`; extensive existing worktree modifications/deletions/untracked files preserved.
- No stage/commit/push/reset/checkout/stash/clean performed.

## 62. F2 platform publication and Operator UI slice - 2026-12-13

### Current repository state
- Branch `feat/enhance-ui`, HEAD `223f53a`.
- ShinPc reconnected and inspected. The existing worktree contains extensive user changes, historical handoff deletions and untracked implementation files. Preserve all of them.
- No stage, commit, push, reset, checkout, stash, clean or merge was performed.

### Implemented in the current worktree
- `internal/booth/output.ExportJPEG` uses same-directory temporary write + sync and a platform publisher.
- Windows publisher uses `MoveFile` to publish without replacing an existing target.
- Linux publisher uses `renameat2(RENAME_NOREPLACE)`; Linux runtime behavior on FAT/exFAT has not been verified. Other platforms use a conservative hard-link fallback.
- Operator Settings includes an Export saved photos panel, refresh action and per-session Export JPEG action.
- `ListExportablePhotos` lists finalized local JPEG sessions without exposing paths. Both list and export Wails methods require Operator Mode.
- `ExportPhoto` opens the native Save dialog, treats cancellation as a no-op and exports the already-finalized JPEG without rerendering or changing Local Save.

### Validation on ShinPc
- Root `go test -count=1 ./...`: PASS.
- Desktop `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Root `go vet ./...`: PASS.
- Desktop `go vet -tags webkit2_41 ./...`: PASS.
- Frontend `npm run build`: PASS.
- Desktop Windows `go build -tags webkit2_41`: PASS.
- `GOOS=linux GOARCH=amd64 go test -c ./internal/booth/output`: PASS (compile only, not runtime acceptance).
- `git diff --check`: PASS after cleaning generated Wails `models.ts` trailing tabs; LF/CRLF conversion warnings are expected on this Windows worktree.

### F2 status: OPEN
The implementation and automated checks now cover the backend, platform publication implementations and Operator UI/session picker. Manual acceptance is still required for native dialog/cancel, existing destination collision, removable drive write, unplug/failure behavior and kiosk visibility. No removable drive was available during this check. In particular, Linux FAT/exFAT runtime support is not established by cross-compilation. Do not claim USB compatibility or F2 completion.

### Next step
Run the Wails kiosk manually in Operator Mode: refresh the finalized session list, export to a normal local folder, cancel a dialog, attempt an existing filename and test a removable drive. Then repeat removable-media publication on Ubuntu 24.04 with FAT/exFAT. Verify no partial output, no overwrite and no mutation of the source session. Keep F3 LAN and Cloud paused until F2 is accepted.

### Safety
No stage/commit/push/reset/checkout/stash/clean performed. Preserve the complete existing worktree and all deleted historical handoffs.
## 63. Verification and checkpoint before F3 - 2026-12-13

### Repository state
- Device: ShinPc, online.
- Branch: feat/enhance-ui.
- Base HEAD before checkpoint commit: 223f53a (origin/feat/enhance-ui).
- Working tree contained the active PhotoBooth implementation changes, new files, documentation/ADR updates, HANDOFF_LATEST.md, and deletions of older dated handoff files. These changes were preserved and are included in this checkpoint commit; no reset, checkout, stash or clean was used.
- No changes were staged before this checkpoint work began.

### Current product / implementation status
- F1 Local Save software/functional scope is accepted. The product owner manually verified the Wails kiosk journey with Output Editing ON and OFF. Hard power-loss durability, actual disk exhaustion/quota and physical printer acceptance remain separate pre-release operational checks.
- F2 Standalone Export is implemented in the worktree for Operator Mode: finalized-session listing without exposing paths, native Save dialog, JPEG-only copy, platform-specific no-replace publication, cancellation as a no-op, and no mutation/rerender of the source session.
- Customer Mode intentionally has no Export panel or arbitrary Save dialog. This is not a defect: F2 is operator maintenance/export; customer-to-phone download belongs to F3 LAN Delivery and should use a session-scoped QR/link after Local Save.
- F2 remains OPEN. Manual kiosk/native dialog acceptance, cancel, existing-target collision, Windows removable-media write, Ubuntu 24.04 FAT/exFAT runtime behavior, and unplug/failure behavior have not all been accepted. Linux cross-compilation is not runtime acceptance. Do not advance F3 until F2 is accepted.
- Tenant + Store + Station Enrollment & Authentication API (Cloud Identity foundation) is already present in the current codebase and covered by automated tests. Further Cloud work is paused; this foundation is dormant and is not a prerequisite for F3.
- Physical printer acceptance remains independent/pending.

### Verification on ShinPc
- Root go test -count=1 ./...: PASS, including internal/cloudservice.
- Root go vet ./...: PASS.
- Desktop Wails go test -count=1 -tags webkit2_41 ./...: PASS.
- Desktop Wails go vet -tags webkit2_41 ./...: PASS.
- Frontend npm run build: PASS.
- Windows desktop go build -tags webkit2_41: PASS.
- git diff --check: PASS after trimming trailing whitespace in generated apps/desktop-player/frontend/wailsjs/go/models.ts. Remaining Git LF/CRLF messages are line-ending normalization warnings, not whitespace errors.
- Linux/amd64 output test cross-compilation was previously verified at checkpoint 62; no Linux runtime/removable-media acceptance is claimed.

### Next step
Finish manual F2 acceptance on the running Wails kiosk and real removable media. Only after F2 is accepted should work proceed to F3 LAN guest delivery. Preserve local-only operation and keep Cloud paused.

### Commit boundary
This checkpoint records the current complete worktree, including application code, tests, docs/ADRs, Cloud Identity foundation, generated Wails bindings, and removal of superseded dated handoff files. It is committed on feat/enhance-ui; the commit has not been pushed.
## F2 manual happy-path acceptance and F3 LAN backend foundation - 2026-12-16

### F2 product-owner test update

The product owner manually tested Export from Operator Mode on the Windows kiosk and confirmed that the exported image file is produced normally and opens as an image. The primary Operator Export happy path is accepted on this environment. This does not claim removable-media or Ubuntu FAT/exFAT runtime acceptance; native-dialog cancellation, collision and unplug/failure cases remain separate pre-release edge checks.

Customer Mode continues to intentionally omit standalone Export and arbitrary filesystem destination selection. Guest phone delivery is the F3 LAN scope.

### F3 backend foundation present in the current worktree

The previously untracked `internal/booth/delivery` package now contains:
- `GrantStore`: random 256-bit bearer tokens, SHA-256 token digests at rest, one finalized JPEG per session/artifact grant, bounded expiry (15-minute default, 24-hour hard maximum), persistent revocation and a three-download limit.
- Artifact validation: non-empty regular JPEG, SHA-256 and byte-size snapshot; bearer token and artifact path are not written to the grant record.
- Guest HTTP handler: only `GET /d/{token}`, no query parameters or directory/session discovery, generic 404 for unknown/expired/revoked/mutated grants and clients outside the configured trusted subnet, no-store/security headers, exact JPEG attachment streaming, four concurrent-download slots and per-client request limiting.
- LAN listener/service: requires an explicit private unicast bind address, explicit private client subnet containing that address, and a non-privileged configured port. It does not fall back to wildcard/loopback/another interface.
- Delivery dispatcher still accepts only `local`. This LAN package is not wired into the Wails app, station settings, QR UI or OS firewall yet. No LAN listener is enabled and no customer QR is emitted. Local Save remains the only active delivery mode.

### F3 backend test/validation evidence on ShinPc

- `go test -count=1 ./internal/booth/delivery`: PASS after adding trusted-subnet, fail-closed, download-quota and restart-persistent-revocation tests.
- `go vet ./internal/booth/delivery`: PASS.
- Root `go test -count=1 ./...`: PASS.
- Root `go vet ./...`: PASS.
- Desktop Wails `go test -count=1 -tags webkit2_41 ./...`: PASS.
- Desktop Wails `go vet -tags webkit2_41 ./...`: PASS.
- Frontend `npm run build`: PASS.
- Windows desktop `go build -tags webkit2_41`: PASS.
- Linux/amd64 delivery-package test cross-compilation: PASS (compile only; not Linux runtime acceptance).
- `go test -race` was not available because CGO is disabled in the current Windows Go environment; no race-detector result is claimed.

A test exposed that an out-of-subnet guest initially received 429. The handler was corrected to return a generic 404 before applying rate limits; an unconfigured handler now fails closed. Tests explicitly configure the trusted test subnet.

### F3 next implementation gates

1. Resolve first-release hosting topology. Station-hosted LAN service is the current implementation candidate, but it must prove bounded resource use and no impact on capture/kiosk operation; otherwise use a separate store-controlled LAN node.
2. Implement operator-only physical-interface/address discovery and explicit trusted client subnet selection. Keep this separate from the paused SMB administration feature.
3. Add explicit HTTP trusted-LAN risk acknowledgement and platform firewall integration scoped only to the selected interface/subnet. No wildcard/public/WAN exposure.
4. Integrate listener lifecycle with Wails startup/shutdown and safe operator enable/disable; disabled by default. Keep `media_delivery.mode=local` until the complete gate is accepted.
5. Resolve operator controls for expiry/download quota; current 15-minute / three-download values are conservative implementation defaults, not yet configurable UI.
6. Resolve finalized-session artifact identity/path only through trusted app code; issue grants strictly after Local Save success. Add customer result QR/link UI only after listener, firewall and grant readiness are proven.
7. Test Android/iOS download, subnet denial, revoke/expiry/restart, client disconnect, concurrent transfers during capture, LAN outage and local-save independence on Windows and Ubuntu 24.04.

F3 is IN PROGRESS at backend-foundation level only. Do not claim guest LAN delivery is available. Cloud remains paused and is not a prerequisite. Physical printer and remaining F2 removable-media edge checks remain separate pre-release items.

### Worktree safety

- Existing `internal/booth/delivery/*.go` files were untracked at the start of this work and have been preserved; focused handler/test hardening was applied in place.
- No reset, checkout, stash, clean, stage, commit or push was performed.

## 64. F3 station topology and operator interface discovery — 2026-12-17

### F2 acceptance update
- Product owner manually tested Operator Mode Export on the Windows kiosk and confirmed the exported image file is produced and opens normally.
- This accepts the primary Operator Export happy path on this environment.
- Native-dialog cancellation, existing-target collision, Windows removable-media behavior, Ubuntu 24.04 FAT/exFAT runtime behavior and unplug/failure remain separate edge/release checks. Do not claim those have passed.

### F3 topology decision
- First release uses a station-hosted LAN listener on the booth computer; a separate store-controlled LAN node is deferred to keep the free/local-first deployment self-contained.
- This decision is conditional on bounded-resource and kiosk-soak evidence proving that guest downloads do not disrupt camera preview, capture, Local Save or printing.
- LAN remains disabled by default. `media_delivery.mode` remains `local`. No listener, firewall rule or Customer QR is active.
- Listener must bind only to one explicitly selected private IPv4 address. The operator must confirm the intended trusted guest subnet and acknowledge that HTTP bearer links/images can be intercepted by other participants on that LAN. Firewall exposure must be narrow and fail closed.

### Implemented in this worktree
- Added `internal/booth/delivery/interfaces.go`: read-only discovery of active, non-loopback private IPv4 interface candidates with derived CIDR.
- Added deterministic tests for private IPv4 filtering, subnet derivation, and exclusion of loopback/down/public/link-local addresses.
- Added Operator-only Wails `ListLANInterfaces`; a running host without authenticated Operator Mode is denied.
- Discovery does not bind a port, persist settings, change firewall policy or enable delivery.
- Limitation: generic Go interface enumeration may include virtual adapters. The upcoming Operator UI must make the interface choice explicit and must not label every candidate as guaranteed physical hardware.

### Validation on ShinPc
- `go test -count=1 ./internal/booth/delivery`: PASS.
- `go vet ./internal/booth/delivery`: PASS.
- Desktop targeted `TestListLANInterfacesRequiresOperator` with `-tags webkit2_41`: PASS.
- Desktop `go vet -tags webkit2_41 .`: PASS.
- Full root/desktop tests, frontend production build and Windows production build have not yet been rerun after this interface-discovery slice.

### Next implementation step
Build the Operator-only interface/subnet selection and explicit HTTP risk-acknowledgement UI, persist the chosen interface/address and trusted client CIDR, then implement narrowly scoped Windows/Linux firewall lifecycle and Wails listener start/stop. Keep the dispatcher local-only and do not create guest grants/QR until the service and firewall are proven ready.

### Repository safety
- Worktree contains earlier F3 backend foundation plus documentation changes and the new interface-discovery files.
- No stage, commit, push, reset, checkout, stash or clean performed.

## 65. F3 Operator LAN network configuration — 2026-12-17

### Implemented
- Added Operator Settings panel for LAN delivery network selection.
- Lists active private IPv4 candidates; operator chooses interface/address and explicitly acknowledges HTTP bearer-link exposure on the trusted LAN.
- Added Wails APIs `GetLANDeliverySelection` and `SaveLANDeliverySelection`; all three LAN configuration APIs require Operator Mode.
- Persists selected interface index/name, booth IPv4, derived trusted client subnet and HTTP risk acknowledgement in station config.
- Save re-discovers current interfaces and checks the complete selection against an active candidate; config validation independently checks private IPv4, CIDR containment and acknowledgement.
- Save is blocked while capture, output retry, retention cleanup or another settings save is active.
- The UI explicitly says this does not enable LAN delivery.

### Safety boundary
- `media_delivery.mode` remains `local`.
- No listener is started, no socket is bound, no firewall rule is changed, no grants are minted and no Customer QR/link is shown.
- Generic discovery can include virtual adapters; the operator must choose the actual customer-facing network.
- HTTP is trusted-LAN-only; other participants on the same LAN may observe bearer links and image traffic.
- Manual kiosk test of the new panel and persistence across restart are pending.

### Validation
- Root full test suite passed before the final extra targeted test additions.
- Full desktop Wails test suite passed.
- Targeted config/delivery tests passed after adding valid/invalid LAN selection validation.
- Targeted desktop authorization test passed for List/Get/Save LAN APIs.
- Desktop vet passed.
- Frontend `npm run build` passed.
- Windows desktop build passed.
- `git diff --check` passed during the full validation run before final test-only additions; rerun at handoff.

### Next
1. Manually test panel in Operator Mode: refresh candidates, choose the intended customer LAN interface, acknowledge HTTP risk, save, restart app, confirm selection persists.
2. Verify Customer Mode has no LAN controls or arbitrary session browsing.
3. Implement Windows/Linux firewall lifecycle scoped to the selected address/subnet, with rollback/disable behavior.
4. Implement station-hosted listener start/stop bound only to selected private IPv4 and only after firewall success.
5. Only then connect session-scoped grants and Customer QR.

### Repository
- Branch remains `feat/enhance-ui`.
- Changes are not committed or pushed.
- No reset, checkout, stash or clean performed.

### Final verification note for section 65
- Added config round-trip test proving the selected interface/address/subnet/risk acknowledgement persist locally while `media_delivery.mode` remains `local`; targeted `go test -count=1 ./internal/booth/config` passed after this addition.
- Full root and desktop suites, both vet passes, Vite production build, Windows Wails build and diff check all passed in the preceding full validation run. The only subsequent source change was this additional config test.

## 66. F3 network review and listener lifecycle foundation — 2026-12-17

- Rechecked branch `feat/enhance-ui` at `befdfff`, matching the local tracking ref `origin/feat/enhance-ui`. The pre-existing F3 implementation remains in the worktree. Consolidated its topology and settings addenda into the tracked [ADR 0039](docs/adr/0039-lan-session-media-delivery-contract.md).
- Operator Settings now require explicit network selection and reset HTTP acknowledgement when the operator switches networks or discovery no longer matches the saved interface identity, address and subnet. The Wails binding tests verify stale-selection rejection, role enforcement and reload of the local-only policy in a fresh app instance.
- The backend listener requires a scoped firewall adapter. Tests verify firewall-before-bind ordering, rollback on bind failure, retry after failed cleanup and socket closure before rule removal. Windows rule generation rejects wildcard aliases and blocks edge traversal. Discovery, station config, firewall and HTTP now all reject CIDRs that include public addresses, even when the booth address is private.
- Root and desktop test suites passed with normal Windows filesystem access after the sandbox denied hard-link creation. Root and desktop vet, Vite build, Windows desktop build and the Linux/amd64 core cross-build passed. The native Windows Customer Mode smoke passed fullscreen startup, Esc/F11 blocking, restart and LAN controls visibility checks. The smoke used a disposable profile with camera preview disabled.
- Native Windows UI Automation also passed the Operator LAN flow with a disposable profile: sign in, refresh discovered networks, select private IPv4, verify Save is disabled before acknowledgement, acknowledge and save, then sign in after a real process restart and verify the same address and acknowledgement reload. The persisted mode was `local`, and the profile was removed after the test.
- Release gates still open include effective Windows and Ubuntu firewall scope and rule ownership/cleanup, explicit Wails enable/disable and shutdown, finalized-session artifact resolution, Customer QR, Android/iOS downloads and kiosk soak under concurrent transfers. Delivery remains `local`. No host firewall rules were changed in this continuation.

## 67. F3 live firewall scope/cleanup and Wails listener controls — 2026-12-17

- Replaced fixed-name and scope-only cleanup with per-listener rule ownership. Windows verifies active inbound profile, interface alias, local address, remote subnet, TCP port and executable. Ubuntu verifies the active default-deny UFW chains and installs a transient exact-match IPv4 rule with a unique comment.
- The live two-rule scope/cleanup smoke passed on native Windows Defender Firewall via UAC and on Ubuntu 24.04 UFW 0.36.2/iptables 1.8.10 in an isolated WSL2 network namespace. Removing one rule twice preserved the other, and test cleanup removed both. The scope/cleanup smoke did not open a socket.
- After both smoke tests passed, Wails gained Operator-only start/stop on TCP 8765, fresh validation of the saved network, and cleanup on normal exit and shutdown. Activation is process-local and requires OS permission for firewall changes. New launches remain local-only. There is no guest grant or QR path in this slice.
- The live Windows Wails binding smoke passed with an elevated test process and a disposable profile. After Start, the selected IPv4 socket returned HTTP 404 for an unserved route. After Stop, the socket refused a connection and the set of PhotoBooth firewall rules matched baseline. A separate native Windows kiosk UI smoke confirmed the new controls were hidden from Customer Mode.
- Remaining F3 work includes a production privilege/cleanup path for an unelevated kiosk, forced-exit residual-rule recovery, native Ubuntu kiosk and separate-client acceptance, finalized-session resolution and Customer QR. See [ADR 0039](docs/adr/0039-lan-session-media-delivery-contract.md).

## 68. F3 customer QR for finalized Local Save — 2026-12-17

- Customer Result requests a QR using only the current session capability. Go checks that Local Save finished, resolves the exact `photo.jpg` confirmed by the session's finalized manifest, validates the JPEG before issuing a grant, and rechecks the artifact digest and scope on download. Existing F3 defaults are 15 minutes and up to three downloads.
- QR generation is local via the pinned MIT Go encoder. Windows and Linux license inventories include its original notice. QR rendering drops stale responses when the kiosk changes sessions or views and hides expired codes.
- Persisted policy and launch defaults remain local-only. The listener must be explicitly started in Operator Mode. A failed LAN grant leaves the Local Save result intact.
- Root and Wails test suites and vet passed, along with Vite, Windows desktop and Linux core builds. Delivery tests verified distinct JPEG bytes for two grants and denial at expiry. The Wails test verified current-session authorization, no QR in local-only mode or before Local Save, valid QR PNG and refusal when a manifest points to another session. The frontend state test verified stale-result suppression and QR dismissal/expiry. Windows and Linux dependency license closure checks passed.
- Android/iOS phone scans, native Ubuntu kiosk and separate-client network acceptance remain open, alongside production privilege/forced-exit cleanup and concurrent-download soak. See [ADR 0039](docs/adr/0039-lan-session-media-delivery-contract.md).

## 69. F3 QR, quota and expiry acceptance checks — 2026-12-17

- Decoded a QR PNG produced by the Wails guest binding with an independent offline scanner and matched the exact expected URL digest.
- Real HTTP over a loopback test socket returned the two distinct finalized JPEGs to their respective grants. The fourth download and an expired grant returned generic HTTP 404. The harness simulated the trusted client address and clock. The two-session opt-in Windows LAN smoke was expanded to test real socket downloads, a short-lived grant, attachment headers, and local-only after reloading the profile.
- The native Windows kiosk launch/restart smoke and focused Go/Wails tests passed. The initial elevated automated smoke was canceled at UAC before it touched the firewall. A subsequent iPhone acceptance smoke ran on the booth's private Wi-Fi with temporary synthetic JPEGs and a process-scoped listener.
- The user confirmed that iPhone Camera and Safari downloaded the correct red JPEG three times, refused the fourth attempt, downloaded the distinct blue JPEG, and refused a test grant whose 15-minute expiry was already past. The grant store recorded red=3, blue=1 and expired=0. The iPhone model and iOS version were not recorded. After the smoke, TCP 8765 was closed and Windows firewall rules matched the pre-test baseline.
- Android Camera/Chrome acceptance is deferred by the owner. No Android device was tested.
- Production behavior and the local-only default are unchanged in this slice. The phone acceptance procedure is in [ADR 0039](docs/adr/0039-lan-session-media-delivery-contract.md).

## 70. F3 concurrent downloads during demo Local Save — 2026-12-17

- Android is deferred by the owner. No Android result is inferred from iPhone.
- From apps/desktop-player run `go test . -run '^TestDemo(PhotoSessionRunsCaptureRenderAndLocalSave|LocalSaveDuringConcurrentDownloads)$|^TestGuestPhotoDownload' -count=2 -v`. Both rounds and go vet . passed on native Windows outside the sandbox. In the sandbox the baseline and loaded demo both failed at Local Save. The underlying sandbox-specific cause was not isolated.
- TestDemoLocalSaveDuringConcurrentDownloads uses loopback, a simulated allowed peer and four finalized fixtures. It pauses the first JPEG write on all four handlers, checks HTTP 503 for a fifth request, completes three synthetic captures, editing, render and Local Save, then verifies all four distinct JPEGs and a successful retry. Production settings remain local-only by default.
- Next verify sustained traffic on physical kiosk hardware with camera preview/capture, Local Save and printing. This regression covers occupied download slots, not sustained bandwidth, native Ubuntu or long-duration hardware soak.

## 71. F3 B525 capture under continuous HTTP traffic — 2026-12-17

- Three Windows baseline/loaded pairs passed with 18 physical captures, six decoded Local Saves and 84 byte-verified synthetic downloads. No observed degradation at the Go preview publisher or in total session duration. Default local-only unchanged.
- [Results and reproduction](docs/knowledge-base/CAMERA_RELIABILITY_RESULTS.md). Next verify visible kiosk preview with sustained external LAN clients over a longer run. Android remains deferred.

## 72. Interrupted external Wi-Fi kiosk soak — 2026-12-17

- A temporary instrumented Windows Wails kiosk ran with a physical B525 while iPhone Safari repeatedly downloaded a synthetic JPEG over Wi-Fi. The kiosk logged 17 completed sessions, each with a displayed decoded final Local Save; 51 capture JPEGs and 17 output JPEGs were found, and their decoding was checked. Preview metrics reported 25–26 idle frames and 67–68 session frames per completed cycle, with maximum reported frame gaps of 218 ms and 214 ms respectively and no hidden frames.
- The phone load log recorded 202 successful JPEG requests and zero failures before the temporary listener was removed. The kiosk log ended after starting cycle 18, about 7.5 minutes after startup, without its normal END record. The reason for the early exit is unknown; the wrapper's exit code alone does not establish success. The intended 10-minute concurrent soak remains incomplete. This instrumented run does not establish printing, native Ubuntu, or production release acceptance.
- The temporary capture/output data remain at `%LOCALAPPDATA%\Temp\PhotoBoothF3-b3abf8217655497f98efabebd4a567cb`; they can contain private camera imagery. No test listener on TCP 8765 was present on continuation. Repeat the full run with a cooperating external client, investigate any early kiosk exit, and verify cleanup before drawing an acceptance conclusion.

## 73. Five-minute external Wi-Fi kiosk soak — 2026-12-17

- At the owner's request the repeat was shortened to five minutes. An instrumented Windows Wails kiosk with the physical B525 completed 12 sessions and exited with `END ok`; 36 capture JPEGs and 12 saved outputs decoded successfully. The kiosk showed the final JPEG in each session and recorded idle and session preview frames throughout.
- On the same Wi-Fi, iPhone Safari decoded repeated 739,136-byte synthetic JPEG downloads: 138 successes and zero reported errors over the full phone run, including the kiosk interval. This is a five-minute concurrent test, not a ten-minute or full-day soak; the previous early exit remains unexplained. Printing and native Ubuntu were not tested.
- The test listener reported its firewall rule removed, no TCP 8765 listener remained, and the PhotoBooth firewall rule names matched the pre-run observation. Temporary camera images remain in `%LOCALAPPDATA%\Temp\PhotoBoothF3-5a0fff970cde4d3886f08ffd2043d512` and may contain private imagery.

## 74. Residual LAN firewall rule guard — 2026-12-17

- LAN activation now refuses to add another rule when an existing PhotoBooth LAN delivery rule is found in Windows PersistentStore or the active Ubuntu iptables ruleset. Existing rules are not deleted. This guards against accumulating rules after abnormal exit; it also blocks concurrent listeners, and the check is not atomic across processes.
- Automated delivery tests cover residual Ubuntu markers, and the Windows command test checks that the ownership-filtered preflight is generated. The opt-in live firewall test now exercises refusal and re-enablement after cleanup, but has not been rerun with OS privileges for this change. Automatic forced-exit cleanup, cross-process coordination, and the unelevated production privilege path remain open. See ADR 0039.

## 75. Live Windows residual-rule and forced-exit tests — 2026-12-17

- With a scoped temporary rule on Wi-Fi and an unused test port, the elevated `TestLiveLANFirewallScopeAndCleanup` passed on Windows: another rule was refused until the first was removed, after which activation succeeded. No socket was opened.
- Added and ran the opt-in `TestLiveLANFirewallForcedExit`: an elevated child created a rule, the parent killed it, confirmed the residual rule still existed and blocked another manager, then removed the exact test rule using the identity held by the parent. The test passed; no PhotoBooth LAN rule or test listener remained afterward. This tests the firewall component, not a crashed Wails process or automatic production recovery.
- Focused delivery tests and vet passed. The next implementation must design durable ownership, privileged cleanup and cross-process coordination before calling forced-exit recovery complete; do not infer them from this test.

## 76. Manual Windows LAN firewall remediation — 2026-12-17

- Added `tools/self-service/repair-lan-firewall-windows.ps1` and documented its inspect-then-remove workflow in `tools/self-service/README.md`. Removal requires an exact generated rule identity, matching ownership metadata and single TCP port, explicit confirmation that all PhotoBooth processes are stopped, and no listener on that port. It does not request elevation or automatically recover after a crash. The port check is not atomic with another process starting.
- Mock checks covered read-only inspection, confirmation, invalid/wildcard names, active listeners, listener-inspection failure, unexpected ports and ownership mismatch. A privileged Windows smoke created a temporary scoped rule, inspected it and removed it using the helper. No test rule or listener remained. `git diff --check` passed with line-ending warnings only.
- ADR 0039 records the proposed machine-wide lease, protected durable ownership and privileged recovery requirements. These are not implemented; automatic crash recovery, cross-process coordination, Linux remediation and the unelevated-kiosk privilege path remain open.

## 77. F3 policy, recovery and separate-client progress — 2026-12-17

- Operator link settings now support 1–1440 minutes and 1–20 downloads, with 15/3 defaults and per-grant persistence. Windows UAC listener smoke passed with two-minute/five-download settings; Raspberry Debian 12 ARM64 downloaded the correct synthetic JPEG three times and received 404 on the fourth. Temporary listener and firewall rule were removed.
- Windows and Linux now coordinate participating processes with OS leases and recover a single matching V2 firewall rule on explicit start. Windows forced-exit component and Wails-binding process tests passed at earlier checkpoints; changed identity handling has automated coverage but its final elevated repeat was canceled at UAC. Linux helper and actual iptables recovery passed in a disposable Raspberry network namespace with UFW-shaped chains; the host firewall was not modified. Headless polkit authentication failed before mutation, so native Ubuntu desktop authorization remains unverified.
- The Debian packager builds a separate root-owned Linux helper. A WSL packaging fixture using `/usr/bin/true` confirmed helper inclusion and package checksum; it was not a real Wails package acceptance. The helper additionally uses `golang.org/x/sys` v0.36.0; its notices are included. Native Ubuntu 24.04 kiosk, polkit/UFW, separate-client and printer interference acceptance remain open; Android was deferred. F3 is not yet release-accepted.

## 79–80. Latest continuation: MVP UI, early-end fix and Computer Use blocker (2026-12-18)

This update supersedes older next-step instructions. The owner paused F3 and prioritized the MVP guest UI; section 78's F3 gates remain open. Preserve the existing uncommitted worktree.

- Guest UI was refined using `ui-ux-pro-max`: warm cream/coral/lavender styling, large shutter near the bottom, separate finish action, shorter guidance, and serially generated frame thumbnails using session captures and the non-mutating preview path. Public photobooth examples informed the design; direct Figma Community access was blocked and no third-party design assets were bundled. The shutter shifting when disabled during countdown was corrected and observed centered on Windows.
- A real B525 Windows Wails session captured three photos, showed distinct two- and three-slot thumbnails, selected the two-slot frame, previewed and saved successfully. The camera scene was nearly black, so this does not assess representative portrait lighting or image quality. Physical touchscreen, printer and native Ubuntu remain untested.
- A later 2/3-photo early-end test entered editing but preview failed because manifest, finalization and recovery still required the full quota. The fix keeps `ExpectedShots` as the quota and permits a finalized version-4 timed session with nonzero matching committed captures and editing enabled to preview, freeze, render, save and recover. Fixed-count and inconsistent/unfinalized sessions remain guarded. Same-session and restart local-output retry use the actual count; the customer projection exposes retry with a preserved render. After a render failure freezes a recipe, preview permits only the same selection. See `internal/booth/session/{edit_recipe.go,manifest.go}`, `internal/booth/workflow/{editing_preview.go,editing_finalize.go}`, `apps/desktop-player/{player.go,customer_session.go}` and `docs/knowledge-base/SESSION_CRASH_RECOVERY.md`.
- Observed validation after the fix: root `go test ./...` passed; focused Wails tests passed for full and partial sessions, editing recovery, output retry in the same session and after restart, preserved render, and finalized recovery. Session/workflow/output tests passed, including invalid partial metadata and rejection of a changed frozen recipe. Windows Wails `run-photobooth.ps1 -NoLaunch` built successfully. An initial parallel frontend build / Go test raced generated `dist` files; later sequential tests passed. These tests do not establish actual physical crash, power-loss or printer acceptance.
- Final real B525 UI verification after the fix was interrupted after capturing two photos and ending the session; preview and save were **not** observed on the final build. The disposable fixture `%LOCALAPPDATA%\Temp\PhotoBoothMultiFrame-81326865e5fb4a18b27914eb76f49e6b` and other prior `PhotoBoothUIReview-*`, `PhotoBoothUIDesign-*`, `PhotoBoothFrameReview-*`, and F3 test roots may retain private camera imagery. Do not commit them. An earlier automatic approval review rejected stopping a test process and removing its temporary directory; cleanup was not verified.
- Latest `mcp__cua_repl` inventory attempts report `Computer Use native pipe is unavailable: failed to connect native pipe: The system cannot find the file specified. (os error 2)` and browser host unavailable. JS reset did not fix it. The user invoked `computer-use:computer-use`; `@oai/sky` initialized but `sky.list_apps()` returned the same error. Orca CLI had previously returned `runtime_access_denied (EPERM)`, including from the user's PowerShell; later `orca status --environment local` returned runtime `ready` and `orca computer capabilities` reported its Windows provider available. These are separate observations and do not establish that the Computer Use native host works. Windows previously reported B525 status OK.
- Next: restore the Computer Use native host/pipe using supported environment diagnostics; do not claim repair before app inventory/window observation succeeds. Then use a disposable local profile with compatible two- and three-slot frames, capture two photos, end early, verify the thumbnail, preview, confirm, local JPEG and return to idle. If feasible, separately verify operator recovery after an actual process interruption and output-only retry. Keep test imagery local and follow applicable cleanup authorization/policy. If the host remains unavailable, report the exact blocker.
- Current branch `feat/enhance-ui`, HEAD `befdfff`. F3, UI and early-end changes are uncommitted. Inspect `git status` and preserve user changes; no reset, clean, checkout, commit or push was performed in this continuation.

## 78. F3 paused by owner

The owner requested that F3 be noted and work proceed to other plan steps. F3 is paused, not accepted: preserve section 77's outstanding Windows final recovery repeat, native Ubuntu 24.04 desktop/polkit/UFW and separate-client acceptance, and printer interference checks; Android remains deferred. Existing F3 changes remain uncommitted. Proceed with independent work while retaining local-only defaults and the unfinished gates.

The next independent preparation is the Cloud identity foundation's real PostgreSQL integration/security testing described in ADR 0041. The existing `internal/cloudservice` unit suite and vet passed on this checkpoint. No local PostgreSQL executable or Docker command was found on Windows; the unit tests do not prove migrations, tenant isolation or pairing concurrency against a real database. F4 physical-printer acceptance also needs hardware. Cloud media implementation and deployment remain subject to the roadmap's acceptance boundary unless the owner explicitly changes that boundary.

## 81. Early-end real UI verification with Orca

- Windows Wails with B525 and isolated PhotoBoothOrcaUITest profile: captured 2/3 photos, ended early, selected the two-slot frame (three-slot disabled), generated 1200x1800 preview, confirmed Local Save, and returned to idle. The saved JPEG decoded at 1200x1800. Orca computer accessibility interaction was used; no physical touchscreen, printer, crash or power-loss test was performed.
- Test profile at %LOCALAPPDATA%\Temp\PhotoBoothOrcaUITest retains camera images. The test app was left open at idle. Orca computer worked; the separate Computer Use native pipe was not verified repaired in this run.


## 82. Guest frame guidance and three-photo UI check

- Guest frame cards now show photo count and selected/choose state instead of package version and pixel dimensions. Quota-complete guidance takes precedence over a stale countdown, with wording matched to editing enabled/disabled.
- Windows Wails build and Vite build passed. On B525 using Orca and an isolated profile, captured 3/3, verified shutter disabled, changed to a two-photo frame, removed and replaced a photo, verified preview disabled for incomplete selection, previewed and saved locally, then returned to idle. Frame card wording was observed on that build. The subsequent quota-guidance correction passed frontend build but has not been retested in the Wails UI. Desktop go test was interrupted after a sequential run did not finish promptly; a preceding parallel run failed because Vite replaced embedded files during compilation. No touchscreen, printer, filter, timeout, recovery or disabled-editing UI acceptance is claimed.


## 83. Wails remaining-flow checks and one-photo blocker

- Rebuilt latest Windows Wails candidate. With B525 and isolated profiles, observed corrected quota guidance both with editing ON and OFF. Editing OFF: Finish disabled below quota; 3 captures, automatic composition, local save; JPEG decoded 1200x1800. Editing ON: Sepia preview, change to grayscale invalidated preview and disabled confirmation, re-preview and save succeeded; manifest recorded grayscale and saved JPEG decoded 1200x1800. Zero-capture timeout returned to idle.
- One-capture timeout with only 2- and 3-slot enabled frames opened an editor with no compatible frame or completion route. The session and capture remain under %LOCALAPPDATA%\Temp\PhotoBoothFlows-19579b25578a44b3a236f815855c739b. Product decision requested; no automatic reuse, new frame or deletion was assumed. See MODULAR_OPERATION_PLAN.md open issue. The NoEdit test root %LOCALAPPDATA%\Temp\PhotoBoothNoEdit-8b47676fe88a4b76ae5ce4d3c41b61de also retains camera images.
- Updated three old local-output retry test fixtures to use valid rendered manifests/JPEGs and current mismatch guard. Targeted retry tests and full desktop go test -count=1 -timeout 4m ./... passed; root render/workflow/session tests passed. Latest Wails build and git diff --check passed. Actual process interruption/recovery, physical touchscreen, printer and native Ubuntu were not tested in this continuation. User decision is pending for the one-photo dead end.


## 84. Reuse captures when no frame fits

- Owner approved reusing captures to fill frame slots when every enabled frame requires more photos than the session captured. Guest UI identifies repetition, fills the selected frame from selected captures, and previews/records each slot in the immutable recipe. Backend accepts repeated IDs only for this no-compatible-frame case. Original captures, allowlist and quota are unchanged. See ADR 0042.
- B525 Wails early-end after one photo: selected two-slot frame, previewed, confirmed and saved; manifest recorded capture-01.jpg twice and saved JPEG decoded 1200x1800. Integration test covers one-capture editing after simulated app restart through preview/final save and rejects duplicate capture when a compatible frame exists. Actual Wails timeout after this change and touchscreen/printer acceptance were not run. Earlier one-photo timed-out session remains preserved in the existing PhotoBoothFlows temporary profile.

- Full root go test passed before the final legacy-snapshot fallback adjustment; session/workflow tests passed after it. Full desktop go test -count=1 -timeout 4m ./... and final Windows Wails build passed after that adjustment.


## 85. Real timed expiry with repeated capture

- On Windows Wails with B525 and the isolated PhotoBoothFlows profile, captured one photo and allowed the 60-second timer to expire without pressing early finish. The editor enabled the three-slot frame and reported repetition; preview and Local Save succeeded, followed by return to idle. The manifest records duration_expired, one committed capture and capture-01.jpg in all three recipe slots. The saved JPEG decoded at 1200x1800. The test profile retains camera imagery; no touchscreen, printer, or crash testing was performed in this run.


## 86. Operator UX and empty-session preview (2026-12-19)

- Added task navigation and recovery summary, moved capture controls ahead of maintenance sections, collapsed advanced network, clarified separate save scopes, unsaved station-form status and discard confirmation. Frame activation/rollback and PIN change refuse to discard unsaved station form. Existing security and network authorization remain in place. Added idle Ctrl+Alt+O entry and PIN keyboard handling; five-tap entry is unchanged. Timed-session duration is editable, validated through StoreConfig, and older callers omitting it preserve the existing value. See STORE_CONFIG.md.
- Windows Wails/Orca with isolated PhotoBoothOrcaUITest profile: owner created a disposable test PIN; shortcut and keyboard login worked; navigation opened network without enabling it; changing duration marked dirty, return showed discard confirmation, cancel preserved form, save persisted 90s, invalid negative duration showed an error without replacing stored config, restart reloaded 90s, and real B525 session showed 1:29. Dirty form blocked frame activation and confirmed discard retained 90s. The test profile retains a test PIN and private camera images.
- Found and corrected an existing guest preview bug when a zero-photo timed session is ended: dismiss the cancelled host session before starting idle preview. On physical B525, the new build returned to idle and preview reported ready. No new firewall changes, physical printer or touchscreen tests were performed. Inactivity auto-lock can discard unsaved form edits; this is documented and remains a UX limitation.

- Root and desktop Go test suites and vet passed; Vite and final Wails Windows build passed. Git diff --check passed after normalizing whitespace from generated Wails models. Final build includes a clarification that optional LAN delivery is controlled separately; that wording-only change was not separately rechecked in the UI.


## 87. Preserve Operator drafts across inactivity lock (2026-12-19)

- Operator auto-lock preserves non-secret station, LAN and Windows remote-administration form drafts in process memory only. Reauthentication is required before restoration; no values are saved or services enabled automatically. Station drafts use a per-field three-way merge; conflicting stored values require an explicit apply/discard choice. LAN and maintenance drafts require explicit review against current interfaces; HTTP risk acknowledgement is reset. PIN fields and cleanup approvals are cleared. Drafts do not survive app exit/crash; StoreConfig is not externally hot-reloaded. See STORE_CONFIG.md.
- Real five-minute inactivity test on Windows Wails using disposable PhotoBoothOrcaUITest: station duration changed from 90s to unsaved 120s and LAN link lifetime from 15 to unsaved 20. Auto-lock returned to Customer Mode. After PIN login, 120s reappeared as unsaved while config still held 90s; LAN review restored 20 and the HTTP risk checkbox remained off. Explicit station save changed config to 120s. Returning to booth warned before discarding LAN edits; delivery remained local. No firewall or listener was enabled. Test profile retains test PIN and camera images.
- Node draft merge tests, root Go suite, desktop Go suite and desktop vet passed; Windows Wails build and git diff --check passed. Conflict UI and remote-administration draft restore were not exercised on a real timed lock; merge conflict logic is unit-tested. No touchscreen or crash/restart draft persistence is claimed.


## 88. Conflict and remote administration draft verification (2026-12-19)

- Actual Windows Wails with the existing isolated PhotoBoothOrcaUITest profile: entered a synthetic remote maintenance IPv4, left the app inactive until automatic lock, authenticated again, and selected Review previous maintenance inputs. The address and review warning returned. LanmanServer remained Stopped/Disabled; no SMB enable or firewall mutation was requested. Returning to booth warned about discarding the unsaved network input.
- Conflict UI was exercised using an isolated copied Wails source/build and profile, with test-only 25-second inactivity timeout and a frontend fixture that substitutes 180s for the loaded duration on second operator entry. A 150s unsaved draft conflicted with that simulated value. Save was blocked while unresolved; Apply restored 150s, and a separate run tested Discard retaining the simulated 180s. The real fixture config remained 60s; this does not prove external config hot reload or a real concurrent writer. Test copy: %TEMP%\PhotoBoothConflictHarness and profile %TEMP%\PhotoBoothConflictData-5251e9d8120b402786b0a5e3a2147727; they contain an isolated test PIN.
- The first test exposed that the conflict form was inert while the prompt asked operators to inspect current values. The warning now lists each conflicting field's current and previous value. The updated temporary Wails test confirmed both 180s and 150s were visible before discard. Node draft tests, Windows Wails build and git diff --check passed. Real production timeout duration was not measured in this run; no touchscreen or production firewall change was tested.


## 89. Repeated-photo selection guidance

- Guest editor now says to select at least one photo when every available frame needs repeated captures, rather than incorrectly requiring as many distinct photos as slots. The selected frame is identified even when repetition applies; preview status no longer shows pixel dimensions to guests.
- Windows Wails/B525 test: captured one photo, ended early, deselected it and observed the corrected guidance and disabled preview; reselected it, previewed, saved and returned to idle. Windows Wails build and git diff --check passed. Test profile %TEMP%\PhotoBoothFlows-19579b25578a44b3a236f815855c739b retains camera imagery; no touchscreen or printer test was run.


## 90. Editor loading failure guidance

- The guest editor now shows an explicit loading failure rather than continuing to say it is preparing photos when options cannot load; a retry button reuses the existing non-mutating loading path. The error still directs the guest to the operator if retry fails.
- Vite frontend build, existing operator-draft Node tests, Windows Wails build and git diff --check passed. The new failure/retry UI has not been exercised on a running Wails instance with an injected failure; that is the next verification step. No camera, touchscreen or printer acceptance was run for this slice.


## 91. Editor retry Wails verification

- On Windows with B525 and isolated PhotoBoothEditorRetry-386f4575397c4b3385dda4dd7f53948a profile, a temporary Wails source copy injected one frontend editor-load failure before calling the actual binding. After one capture and early end, the failure message and Try loading photos again appeared with preview/confirm disabled. Retry loaded the gallery, then preview, local save and return to idle succeeded. Capture SHA-256 was identical before and after; finalized JPEG decoded 1200x1800. This tests one simulated frontend failure, not an actual camera/IO fault. Temporary source copy and profile remain under %TEMP% and the profile contains camera imagery.


## 92. Retry reloads customer session previews

- Editor retry now reloads the current customer-safe session projection before re-fetching editor options, verifies that its token/state still match, and focuses Preview after a successful retry. This allows a transiently missing in-memory capture preview to recover without touching original files.
- Wails/B525 test used a temporary source copy that returned an empty frontend preview list once. One capture reached editing, showed the retry action, then retry loaded the real session projection and gallery. Preview, local save and return to idle passed; the output-finalized JPEG decoded 1200x1800. Profile %TEMP%\PhotoBoothPreviewRetry-d4490e42978440f1a0a926a451296a8f retains camera imagery. This is simulated frontend projection failure, not a real camera or disk fault. Vite build, existing Node draft tests, Windows Wails build and git diff --check passed.


## 93. Editing photo identity and frame slots

- Keep each capture's original photo number stable when selection order changes, and show the frame slot or slots using that photo in the visible label and accessible button name.
- Built the Wails app with `./run-photobooth.ps1 -NoLaunch`. On an isolated Windows profile with the B525 webcam, captured three photos, deselected photo 1 (photos 2 and 3 moved to slots 1 and 2), selected it again (slot 3), previewed and saved successfully. In another session, captured one photo and ended early: its label reported slots 1, 2, 3. This latter check did not wait for the timer to expire.
- `node --test apps/desktop-player/frontend/src/operator-draft.test.mjs` passed (3 tests). Physical touchscreen and printer were not checked in this pass.

## 94. Actual timeout with one captured photo

- On the built Wails app using the isolated test profile and B525 webcam, started a timed session and captured exactly one photo. Observed 0:54 remaining and 1/3 photos, then waited without ending the session manually. After the real timer elapsed, the app automatically opened editing and showed photo 1 used in slots 1, 2, 3 of the selected three-photo frame.
- Preview reported ready, and Confirm & save reached the Photo saved screen with a finished photo strip and local save confirmation. This check did not include a physical printer.

## 95. Clarify frame examples

- The guest editor now explains that frame examples use the original photo order without filters and directs guests to preview their current selection. Frame thumbnails were already cached illustrative examples, so they could otherwise be mistaken for the final selected order or filter.
- Windows Wails build passed. On an isolated profile with the B525, captured two photos, ended early, observed the new guidance, reordered the selections, chose Sepia, previewed, and reached Photo saved. The accessibility tree confirmed the selected slot order and filter; this run did not independently inspect pixels or test a physical touchscreen or printer.

## 96. Accessible transient feedback

- Toast feedback now exposes a polite atomic status region, including the guidance shown when a guest tries to select more photos than the frame allows. Windows Wails build passed. Actual screen-reader announcement and the toast on the rebuilt running app have not been verified in this pass.

## 97. Checkpoint and continuation

- Sections 78 and 81�96 supersede older continuation notes and Git status. F3 remains paused with the acceptance gates in section 78 outstanding. The next independent preparation is real PostgreSQL integration testing for the existing cloud identity foundation (ADR 0041); unit tests alone do not establish database behavior.
- The current checkpoint includes the LAN, recovery and UI work listed by Git. See the actual branch and commit for Git status rather than the historical entries above. No physical touchscreen or printer acceptance or production signing is claimed.

## 98. PostgreSQL identity integration checkpoint

- Added opt-in `TestPostgresIdentityIsolation`, using a unique temporary schema in an explicitly supplied disposable PostgreSQL database. It verifies migrations twice, two-tenant store/station-list isolation, duplicate-provision rollback, and two concurrent pairing attempts yielding one station.
- Full `go test -count=1 -v ./internal/cloudservice` passed against PostgreSQL 16 in a temporary Docker container on the owner's Raspberry Pi via an SSH tunnel. The container and tunnel were stopped afterward. No existing service or database was modified. This covers selected integration scenarios, not the complete identity security and operations acceptance. No credentials were recorded in the repository.
- Next: extend real-database identity coverage, including other failure/revocation paths and deployment/backup acceptance. F3 remains paused per section 78.

## 99. PostgreSQL station authentication and revocation

- Extended the disposable PostgreSQL integration test to exercise station challenge/sign-in, rejection of a reused challenge, cross-tenant revocation rejection, immediate invalidation of an existing station session after owner revocation, refusal of new challenges for the revoked station, and account logout invalidating its session.
- Full `go test -count=1 -v ./internal/cloudservice` passed against a fresh PostgreSQL 16 container on the Raspberry Pi. The container and tunnel were stopped. This does not establish full security, operational or backup/restore acceptance.

## 100. PostgreSQL concurrency and expiry checkpoint

- F3 remains paused and cloud feature delivery remains gated by F1�F3 acceptance. Continued only independent verification of the existing dormant identity foundation.
- Extended the opt-in PostgreSQL integration test: concurrent bootstrap accepts exactly one request; cross-tenant pairing and station-list access return 404; a logged-in account with an expired database session is rejected. Existing migration, pairing concurrency, rollback and revocation checks remain included.
- On an isolated PostgreSQL 16 Docker instance on the owner's Raspberry Pi, `go test -count=3 -v ./internal/cloudservice -run '^TestPostgresIdentityIsolation$'` passed all three runs and `go test -count=1 ./internal/cloudservice` passed. The temporary container and SSH tunnel were stopped. This is not a complete security review, production deployment, recovery or backup/restore acceptance.

## 101. PostgreSQL enrollment lifecycle checkpoint

- The opt-in real-database identity integration test now also covers wrong poll secret and pairing code, pending and paired polling, expiry of the paired poll window, and an expired pending enrollment that cannot pair or create another station. Expiry is induced by updating timestamps in the disposable test schema; it is not a wall-clock timeout test.
- Three consecutive test runs and the full cloudservice suite passed against an isolated PostgreSQL 16 container on the Raspberry Pi. The container and SSH tunnel were stopped. F3 and cloud feature rollout retain the gates documented in section 78 and the modular plan; backup/restore and broader failure scenarios remain open.

## 102. PostgreSQL failure and synthetic backup/restore checkpoint

- PostgreSQL integration test additionally checks wrong account password, invalid station proof, expired station session, and readiness after closing the database handle (liveness remains healthy). Expiry is simulated via a timestamp update; a closed Go handle is not a network outage test.
- On the owner's Raspberry Pi, a disposable PostgreSQL 16 Docker container hosted separate source and restore databases. Applied the two repository migration SQL files to the source, manually populated migration records and synthetic tenant/store/station/account rows, used `pg_dump -Fc` followed by `pg_restore --exit-on-error` into the second database, and verified the migration records and all four related rows. An invalid restored store insert failed its tenant foreign key and left no row. The dump was in the container's temporary filesystem and was removed with the container; the tunnel was stopped.
- Full `go test -count=1 ./internal/cloudservice` passed with real PostgreSQL. This is a same-container synthetic logical dump/restore smoke, not a production backup procedure: encryption, separate durable storage, role/privilege restoration, actual service recovery, media and disaster recovery remain untested. Cloud deployment remains gated by the plan.

## 103. Actual PostgreSQL interruption and readiness recovery

- Built `cmd/cloud-service` on Windows and connected it through a loopback SSH tunnel to a disposable PostgreSQL 16 Docker container on the owner's Raspberry Pi. Initial GET `/readyz` returned 200. Pausing that container caused `/healthz` to return 200 and `/readyz` to return 503; after unpausing, `/readyz` returned 200 again without restarting the service. Both applied migration records remained present. No account/session transaction was exercised across the interruption.
- Stopped the temporary cloud process, database container and SSH tunnel and removed the temporary executable. This is one pause/unpause recovery check, not evidence for network-partition recovery, database crash/power loss, data durability, production deployment, or backup/restore acceptance. F3 and cloud feature work remain gated by the existing plan.

## 104. Database connection loss and volume recovery checkpoint

- Built the local cloud-service process and connected through an SSH tunnel to a disposable PostgreSQL 16 container on Raspberry Pi with its own named Docker volume. After migrations, inserted a synthetic tenant and store and confirmed readiness 200.
- Terminating the tunnel caused health 200/readiness 503; recreating it restored readiness 200 without restarting the cloud process. This tests tunnel loss, not every LAN partition or packet-loss mode.
- Sent SIGKILL to the database container; health remained 200 and readiness became 503. Removed that container, started a new PostgreSQL 16 container attached to the same named volume and host port, and observed readiness return to 200. PostgreSQL logs reported interrupted shutdown and automatic recovery; both migration records and the previously committed synthetic store remained present.
- Stopped the test process and removed the test container, its dedicated volume, tunnel and temporary executable. No in-flight transaction, host power failure, independent backup, damaged volume, or production data was tested. F3 and cloud rollout remain gated by the plan.

## 105. In-flight transaction and separate-volume backup recovery

- On the owner's Raspberry Pi, created dedicated disposable PostgreSQL 16 data and backup Docker volumes and applied the repository migration SQL. Inserted one committed synthetic tenant, then started a second transaction that inserted another tenant and waited in `pg_sleep`. `pg_stat_activity` confirmed one matching transaction in `PgSleep` before SIGKILL of the database container. After restarting PostgreSQL, the committed tenant remained and the uncommitted tenant was absent; the interrupted psql process exited 137.
- Created a custom-format logical `pg_dump` containing synthetic data and migration records on the separate backup volume. Stopped and removed the source container and source data volume. Restored the dump with `pg_restore --exit-on-error` into a fresh PostgreSQL 16 container mounting the backup volume read-only. Both migration records, the committed tenant and its synthetic store survived; the uncommitted tenant was absent, and an invalid foreign-key insert was rejected. Removed all dedicated test containers and volumes afterward.
- Backup and data volumes were logically separate but on the same Raspberry Pi; this is not off-host storage, encrypted backup, host power-loss testing, live application transaction retry, role/privilege restore, media restore, or production disaster-recovery acceptance. Cloud rollout and F3 remain gated by the plan.

## 106. Encrypted fixture backup, roles and login recovery

- On Raspberry Pi, streamed synthetic PostgreSQL 16 data and a `pg_dumpall --roles-only --no-role-passwords` export into separate GnuPG symmetric AES-256 encrypted files using a random test-only passphrase file. Decrypted streams into a fresh PostgreSQL container (roles first, then data). Restored migration records and a synthetic read-only login role; it could SELECT its granted stores table and was denied INSERT. Role passwords, complete production grants, external/off-host storage and key-management/recovery were not tested. The test key and encrypted files were removed. GnuPG initialized the Raspberry user�s default `~/.gnupg` directory during the test; it was left intact.
- Discovered login returned 401 when PostgreSQL was inaccessible. Login now returns generic 503 for database query errors while preserving 401 for missing account or wrong password. On the actual cloud-service process, severing the tunnel produced 503; after reconnection a manually retried login succeeded with 200. No automatic retry or retry safety for non-idempotent writes is claimed. PostgreSQL-backed cloudservice tests passed including a closed-handle regression, and the temporary containers, tunnel and executable were removed. Cloud rollout remains gated by the plan.

## 107. F2 export concurrency checkpoint

- Plan review: F3 remains paused at the owner's direction; cloud feature rollout remains gated by local/export/LAN acceptance. F2 operator-export cancellation, collision UI and removable-media checks remain open, even though its Windows happy path was owner-confirmed.
- Added a Windows-exercised backend regression for two concurrent exports to the same destination: exactly one succeeds and one reports an existing destination, output is one complete source, both sources remain unchanged, and no partial export remains. The regression passed 20 consecutive runs; the full output package and desktop export/list tests passed once on Windows.
- This does not establish Wails native-dialog cancellation/collision behavior, FAT/exFAT removable-media behavior, physical unplug/failure, native Ubuntu acceptance or printer acceptance. No Wails dialog was exercised in this checkpoint. Cloud and LAN were not enabled.

## 108. F1�F3 review and Windows revalidation

- At the owner's request, reviewed F1�F3 and resumed the feasible Windows F3 checks. Root `go test -count=1 -timeout 5m ./...`, desktop `go test -count=1 -timeout 5m ./...`, both modules' `go vet ./...`, and three frontend operator-draft tests passed. Opt-in hardware/firewall tests are not covered by default suites.
- On Windows Wi-Fi 192.168.1.11, `TestLiveWailsLANCrashRecovery` passed with a forced child exit and exact-scope firewall/listener recovery. `TestLiveWailsLANListener` passed two synthetic sessions, per-session five-download limits, a short simulated test grant expiry and local-only restart. Separate Raspberry LAN client downloaded the correct synthetic JPEG three times with matching SHA-256; the fourth request returned 404. These tests exercise Wails App bindings, not a visible Wails window. No matching PhotoBooth firewall rule or TCP 8765 listener remained afterward.
- Windows inventory showed no removable logical drive; only WSL Ubuntu was available, not a native Ubuntu desktop. Consequently removable FAT/exFAT, unplug, native Ubuntu polkit/UFW and physical printer acceptance remain open. F1 actual disk exhaustion and host power loss remain open.
- F2 Wails native-dialog cancellation/collision review is in progress using a disposable source snapshot and copied test profile at `%TEMP%\PhotoBoothF2Harness-b20bfb7f3d264cc990375785e67514b3`; it contains a disposable PIN and camera imagery. Windows refused Orca's foreground request, and the owner was asked to bring its window forward. Do not treat the dialog checks as passed until observed.

## 109. F2 native dialog and F3 Windows revalidation

- On an isolated Wails source snapshot/profile copied from the disposable operator test, the real Windows Save dialog was cancelled with Escape and returned to Operator Mode. In a collision test the native dialog offered Replace; after accepting that native prompt, PhotoBooth refused to overwrite. The source JPEG and pre-existing destination SHA-256 values were unchanged and no export partial remained in the destination directory.
- Added Operator Export guidance that a new filename is required even when the system dialog offers replacement. Rebuilt the isolated Wails harness and observed that guidance in Operator Mode, then repeated cancel and collision checks. The normal Windows Wails build also passed. The harness runs windowed with a hardcoded disposable profile; it is not fullscreen kiosk or removable-media acceptance.
- Re-ran the full root and desktop Go suites and vet; all passed. Live Windows Wails-binding firewall crash recovery and LAN listener tests passed. A separate Raspberry client downloaded the expected synthetic JPEG three times with matching digest, and the fourth request returned 404. No matching test firewall rule or port 8765 listener remained.
- No removable logical drive or native Ubuntu desktop was available. Actual disk exhaustion, power loss, removable FAT/exFAT, unplug/failure, physical printer and native Ubuntu desktop/polkit/UFW remain unverified. Windows live LAN testing here used isolated profiles and did not run a visible Wails window. Android remains deferred.
- The Wails harness process was closed. Automatic policy rejected recursive removal of `%TEMP%\PhotoBoothF2Harness-b20bfb7f3d264cc990375785e67514b3` even after the exact path was checked; it remains and includes a copied disposable test profile with camera imagery and a test PIN. Do not commit it. The rejection did not provide further details.

## 110. Real ENOSPC and retry on an isolated Linux filesystem

- After checkpoint b123424 was pushed, added opt-in Linux `TestLocalSaveRealDiskFullAndRetry`. It requires an empty dedicated 2 MiB tmpfs and checks filesystem type/size before filling it. With a synthetic filler and source outside the mount, Local Save received real ENOSPC, published no partial result and preserved the source. After freeing the filler, retrying the same source succeeded and its bytes matched.
- Ran the test twice inside a private mount namespace on WSL Ubuntu 26.04; the first test passed but its shell wrapper returned an extra CRLF error, and the corrected run passed with exit 0. The complete Linux output test binary and Windows `go test -count=1 ./internal/booth/output` also passed. Temporary mount namespaces and test binary were removed.
- This does not close Windows actual disk-full, native Ubuntu 24.04, quota, removable media, unplug or power-loss acceptance. Wails harness cleanup remains blocked as described in section 109. Cloud rollout remains gated by the plan.

## 111. F2 actual ENOSPC and export retry

- Added `TestExportJPEGRealDiskFullAndRetry` to the opt-in Linux tmpfs regression, sharing the empty 2 MiB tmpfs guard with the F1 test. It forces a real ENOSPC while writing the temporary export, verifies the final destination and partial file are absent and the local source remains unchanged, frees the synthetic filler, then retries and compares the complete output with the same source.
- The F2 test and the refactored F1 test both passed in separate private mount namespaces on WSL Ubuntu 26.04. The normal Linux output test binary, Windows output package tests, and Linux-targeted vet passed. Temporary mounts and the test binary were removed. This is not Windows full-disk, native Ubuntu 24.04, physical removable media, unplug, or UI failure-recovery acceptance.

## 112. F2 unavailable destination retry

- Added a Windows-run backend regression for an export destination directory unavailable before export starts. Export fails without changing the source or creating the destination; after the directory is created, retry produces the exact source bytes. `go test -count=1 ./internal/booth/output`, `go vet ./internal/booth/output` and `git diff --check` passed.
- This is a missing-directory simulation, not a physical device removal during a write or Wails UI acceptance. The F1/F2 real ENOSPC tests and their documentation from sections 110�111 remain uncommitted, as does this regression. Physical removable media, Windows actual disk full, native Ubuntu and power-loss gates remain open.

## 113. F1�F3 regression review

- Re-ran `go test -count=3 -timeout 3m ./internal/booth/output ./internal/booth/retention ./internal/booth/delivery` and desktop `go test -count=3 -timeout 3m -run 'TestRetention|TestExport|TestListExportable|TestGuestPhotoDownload' .` on Windows; both passed. Built Windows Wails with `run-photobooth.ps1 -NoLaunch` successfully. Opt-in physical and live firewall tests were not part of these runs.
- Existing ENOSPC test code and the unavailable-destination regression remain uncommitted. Hardware-removal during transfer, Windows real disk exhaustion, host power loss, native Ubuntu desktop/polkit/UFW and physical printer acceptance remain open; do not infer them from these repeated software tests.

## 114. F4 and cloud feasibility review

- Windows lists DS-RX1 with `Photobooth-port` identified as a Multi file port; this is a virtual queue, not proof of a physical printer. No print job was sent. Five runs of the durable-printer, local-save independence on printer failure, and local retry test group passed on Windows. These use controlled test doubles/fixtures and do not establish physical printer/media acceptance.
- The cloudservice unit suite passed with no PostgreSQL URL set; the opt-in PostgreSQL integration test was skipped in this run. Earlier real PostgreSQL/backup results remain scoped as in sections 98�106. Cloud deployment and media feature work remain subject to the Local Save/Export/LAN gates in the modular plan. Remaining F1�F3 ENOSPC/export test changes are uncommitted.

## 115. F4 uncertain print across adapter restart

- Added a fixture-based test for an uncertain print submission: a new durable printer adapter instance refuses to resubmit the persisted uncertain attempt; independent local save still writes bytes matching the rendered source and leaves the uncertain attempt intact. This simulates adapter re-creation, not an actual application restart or physical printer.
- `go test -count=3 ./internal/booth/output`, `go vet ./internal/booth/output` and `git diff --check` passed on Windows. No print job was sent. F4 physical printer/media and cloud deployment gates remain open. The new test is uncommitted.

## 116. SignPath approval reported and MVP release preparation

- On 2026-12-20 the owner reported SignPath approval and requested a customer MVP. Project/approval scope and SignPath signing configuration have not yet been independently verified; no SignPath-signed artifact or production release is claimed.
- GitHub PR #7 points to `3e04625`; Ubuntu candidate CI passed and Windows preview CI was in progress when checked. The repository currently exposes no Actions secrets or variables at repository scope. The Windows pipeline produces self-signed/unsigned preview artifacts, not a SignPath release.
- Production package scripts currently require a local private-key certificate and a pinned signer; the trusted publisher list is empty. Remote signing requires an explicit staged artifact/manifest/installer signing and verification flow without weakening trust checks. See `docs/licensing/SIGNPATH_MVP_RELEASE_CHECKPOINT.md`. Asked the owner for non-secret project/organization/policy/artifact configuration and to configure the API token directly in GitHub Secrets, not chat. Windows target pilot and installer acceptance remain open.

## 117. SignPath onboarding inspection

- With the owner's authenticated SignPath session, read-only inspection showed no organization or PhotoBooth project associated with the signed-in account. The available create-organization path is a free trial with mandatory terms acceptance; no Foundation approval-link option was visible in that form. No organization, signing policy, API token or signing request was created, and no terms were accepted.
- The owner reported approval but its scope and account association have not been independently verified. Before creating a trial or changing signing trust, clarify the Foundation onboarding invitation/approval and link it to the intended account. The lack of an option in the trial form does not prove that SignPath cannot link an approval by another route.

## 118. SignPath clarification, not project approval

- The owner supplied SignPath's response: source-only `windows-camera-go` compiled into PhotoBooth is not necessarily disqualified by absence of upstream signed binaries; modifications must be public, properly licensed and in a verifiable build, and the specific implementation remains subject to review. SignPath invited an application. Earlier references to reported project approval are superseded: this response does not approve the project or issue a certificate.
- Read-only SignPath dashboard inspection found no organization/project for the signed-in account. The free-trial form offered no visible Foundation-link option. No trial, organization, signing policy or signing request was created. GitHub repository is public/MIT and `gh release list` returned no releases at inspection. SignPath Foundation terms require the project to be released in the form to be signed and its download page to describe functionality. Further preparation and the application remain necessary before any signing or production claim.

## 119. Unsigned preview provenance correction

- The owner requested an unsigned Windows preview download page and SignPath application, supplied the maintainer name and consented to the two required Foundation form consents. No application has yet been submitted. A GitHub draft prerelease `v0.1.0-preview.1` was created with unsigned/SMB warnings; it is not public. The generated preview installer was verified `NotSigned` and the CI artifact checksums matched.
- Workflow run 50518771390 built commit b4c5f68835af6328b609fedf75c3ad5c5abb2399, but its release manifest reported `working_tree_dirty: true`. In a separate clean Windows checkout, Wails regenerated whitespace in models.ts; after normalization, Git content diff was empty while status still listed line-ending/stat differences. This local reproduction does not alone prove the exact CI cause.
- The Windows preview workflow now normalizes whitespace-only generated model lines, fails on remaining tracked/staged/untracked source differences, and requires the unsigned manifest to report a clean source matching `GITHUB_SHA`. The package builder determines dirtiness by actual unstaged/staged content diffs and untracked files, rather than status stat-cache output. PowerShell syntax, YAML parsing and third-party-notices package smoke passed locally; fresh GitHub CI and artifact provenance validation are still required before publishing.

## 120. Unsigned preview draft and SignPath application preparation

- GitHub Actions manual run 50519600912 passed for commit a11e22f9554f626b6f6146ab33f93c21f69b4a62, version 0.1.0-preview.1. The downloaded installer and ZIP checksums matched; the ZIP manifest reports this revision with `working_tree_dirty: false`. The installer Authenticode status is `NotSigned`.
- GitHub Release `v0.1.0-preview.1` exists only as a prerelease draft targeting that commit, with unsigned Setup and checksum uploaded. GitHub-reported Setup digest matched the local artifact. The draft explains that the installer is unsigned and the first install can change system-wide SMB. The owner was asked whether to publish this internal-alpha artifact as a public prerelease; no answer had arrived at this checkpoint. Do not publish or submit the SignPath application until the requested choice arrives and the actual download page is available.
- The owner provided the maintainer name and explicitly consented to the Foundation code-of-conduct and personal-data processing checkboxes. No SignPath application has been submitted. The form requires an honest reputation statement; repository inspection showed zero stars and forks, and no broad adoption should be claimed. User email/name must not be added to public repository history without need. Physical-device and production-signing acceptance remain open.

## 121. Public unsigned preview and Foundation application

- The owner explicitly approved publication of the unsigned preview after reviewing its warnings. GitHub prerelease https://github.com/dongsinhho/PhotoBooth/releases/tag/v0.1.0-preview.1 is public and targets a11e22f9554f626b6f6146ab33f93c21f69b4a62. Its installer is unsigned, intended for preview testing and may change system-wide SMB on first installation after confirmation. Setup SHA-256: 6602081239216b8468b2aff5ee83cafe6a0f73606778a459bc23bceee2760261. CI provenance and verification are recorded in section 120.
- On 2026-12-20, the SignPath Foundation application was submitted once with the owner's expressly authorized required consents. The form confirmed: "Form submitted — Thank you, we'll be in touch soon." This confirms submission only; Foundation approval, signing configuration, a signed build and production readiness remain outstanding. The application disclosed the modified source-only camera dependency and linked the public preview.
- The application supplied CODE_SIGNING_POLICY.md as its optional privacy-policy URL; that document is a signing policy, so it may not satisfy a request for a project privacy policy. Correct or clarify this with SignPath if requested; do not misrepresent it as a privacy policy. Sections 119–120 are historical and their draft/pending statements are superseded by this section.

## 122. Preview documentation consistency review

- Updated Windows self-build quickstart to link the published unsigned preview and its machine-wide SMB warning, describe implemented operator-started LAN delivery with its acceptance limits, and avoid claiming that MIT or a public installer are still pending. Clarified the licensing strategy and draft signing policy to distinguish the submitted Foundation application, unsigned preview and future signed production releases.
- The code signing policy linked in the application does contain a Privacy section, although it is a draft signing policy rather than a standalone privacy policy. The linked URL in the submitted form is pinned to the release commit. Clarification with SignPath remains appropriate if requested; do not claim a dedicated privacy policy was submitted.
- Verified local documentation targets and the policy Privacy heading exist; `git diff --check` passed. Documentation only; no hardware, installer, network or production acceptance tests were run in this slice. Physical printer/media, removable media, native Ubuntu, production signing and target-pilot gates remain open.

## 123. Foundation application declined and main CI

- The owner shared SignPath Foundation's response: the application was declined because the project currently lacks sufficient external public trust and visibility. SignPath invited reapplication after broader recognition and mentioned a regular paid subscription as an alternative. This is not approval, a signing certificate, or an assessment of product quality. Do not imply the current application is pending.
- GitHub Actions on main merge e2a4ce82f17fcddb9a408d10a3a5627cd74b5b63 completed successfully: Windows self-signed preview run 50578915606 and Linux amd64 production package candidate run 50578915605. These CI results do not constitute signed production or physical hardware acceptance.

## 124. Starter editing catalog work in progress

- On the preview landing page branch, work in progress adds five installed frame packages and ten filter presets for newly initialized profiles only. Existing profile allowlists remain unchanged. Selecting a standalone frame or activating a package switches to single-frame mode. Four/five-slot frames need a higher capture quota. This has not been released.
- The fresh-profile and existing-profile preservation tests pass; a synthetic timed Wails API session reached editing with five frames and ten filters. Related core config/workflow/render/session/framepackage tests passed. A local Windows Wails executable was built. The settings UI smoke failed because it could not find the Operator settings button on the unauthenticated screen; visual acceptance and a new distributable installer remain outstanding. A full desktop regression run is in progress; do not infer its result.

- Follow-up: full desktop `go test -count=1 -timeout 4m ./...` passed, as did the focused config/workflow/render/session/framepackage suites. The synthetic timed Wails API test verifies five frame options and ten filter options. The settings smoke remained blocked before Operator authentication; it is not visual acceptance. NSIS was not found on this machine; use the Windows CI pipeline for an unsigned installer artifact after committing the source.

## 125. Four/five-slot repeat fix and Wails verification

- Fixed recipe validation so the approved repeat-photo fallback can fill up to 12 slots even when the selected managed frame exceeds the capture quota, only when no enabled frame fits. The normal prohibition on duplicates remains when any enabled frame fits.
- Windows Wails direct test on a separate temporary profile: with quota three and one real camera capture, previewed and saved both four- and five-slot frames in separate sessions. Both manifests reached output_finalized with one committed capture and four/five selected entries respectively; both local JPEG files existed. With three captures, the four-slot frame was disabled and explained that four photos were needed. Physical scene was dark; this does not validate image quality.
- Focused session/workflow tests and vet passed; Wails Windows build passed. The CI installer for commit 644fcb3 was requested; verify its run and checksum before use. Test data with real camera imagery remains under TEMP PhotoBooth-frame45-check-20261220.
- Windows CI run 50652545791 passed for 644fcb3. Its unsigned installer checksum matched SHA-256 7b95f0c569a1ffa795cec372b21683a6866feccd7eca1a4c86496788571a25c3; Authenticode status was NotSigned. The installer was downloaded for internal review, not published as a GitHub Release.

## 126. Preview 0.1.0-preview.2 public release

- Re-ran focused root session/workflow/output/delivery tests and desktop editing, recovery, timed-session, catalog migration and package tests on Windows; all passed. Windows CI run 50653768733 passed for b6cfbec6a9fc398ca1b6091dfa9332ab5e0406d4; the unsigned package manifest reports clean source at that commit.
- Published prerelease https://github.com/dongsinhho/PhotoBooth/releases/tag/v0.1.0-preview.2 after the owner explicitly requested updating the public download. Installer SHA-256 95f591b000f7026126b2e24a7e7fa93353da9ad4bcc6fae7d01627423d16e3fe matched both CI and GitHub asset digest; Authenticode is NotSigned. Release notes disclose first-install system-wide SMB changes, preview status, hardware limits and the declined Foundation application. No physical printer, native Ubuntu desktop, removable media or power-loss test was performed in this slice.

## 127. Mobile website and operator guide

- Expanded the public website guide with Windows installation, checksum instructions, guest capture/edit/save flow, Operator entry/PIN, session settings, frames, export, retention and network limitations. Preserves unsigned-installer and machine-wide SMB warnings; no device changes were made.
- Used local Edge with Playwright viewport emulation at 320, 375, 390, 768 and 1440 CSS px: no document-level horizontal overflow, both real Wails screenshot assets decoded, navigation link targets measured 44 px high, and the checksum details element opened. The 375 px Operator section was visually inspected. This is browser emulation, not physical-phone acceptance.

## 128. Public site UI review

- Replaced decorative hero art with a real Wails screenshot explicitly captioned as synthetic sample data, improved Vietnamese text contrast and heading/figure hierarchy, added keyboard skip link and focus states, improved navigation and responsive layouts at tablet/mobile breakpoints. Existing download, unsigned and SMB warnings are retained.
- Local Edge/Playwright tests passed at 320, 375, 390, 700, 701, 768, 800, 801, 1024 and 1440 CSS px: no page-level horizontal overflow, anchor targets and image alt text present, images decoded, keyboard skip link and checksum disclosure work. Axe WCAG 2 A/AA and 2.1 A/AA checks at 320, 375, 768 and 1440 returned no automated violations. Visual desktop and mobile screenshots were inspected. Emulation is not a physical-device test, and automated accessibility checks do not cover every issue.
