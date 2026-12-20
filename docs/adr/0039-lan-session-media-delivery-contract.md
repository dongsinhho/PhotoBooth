# ADR 0039: LAN session-scoped media delivery contract

- Status: Accepted; LAN HTTP and optional hosted-cloud HTTPS are separate delivery modes. Cloud service implementation remains future work.
- Date: 2026-12-13
- Scope: Optional guest download of finalized still-photo artifacts from a booth or store-controlled LAN node.

## Context

PhotoBooth must remain local-first. A successful local save is the durable baseline and must not depend on LAN availability. The current `internal/booth/delivery` dispatcher supports only local output; `media_delivery.mode` rejects every non-local value, and cloud export configuration is deliberately rejected. No LAN listener, download token, QR flow or cloud uploader currently exists.

The product owner wants two optional guest-delivery choices: direct LAN delivery for stores that want local-only operation without HTTPS, and an additional PhotoBooth-operated cloud storage/download service for stores that want hosted storage and Internet-accessible downloads. A PhotoBooth shared domain is acceptable for that future service; a store-owned custom domain may be supported but is not mandatory. The cloud service is a separate product/service boundary, not a prerequisite for LAN delivery. This ADR defines the first LAN boundary and the relationship to the future cloud target; it does not select a cloud vendor or authorize public exposure from the booth.

## Decisions

1. **Local save is mandatory and precedes guest delivery.** A delivery grant may be created only for a validated, finalized artifact after the local target has succeeded. Failure to create or serve a grant never rolls back or deletes the local copy.
2. **Share artifacts, never directories.** A grant resolves to exactly one immutable finalized artifact identified by session ID and artifact ID. No directory browsing, session listing, original-capture access, filesystem path input, arbitrary file path, or operator data endpoint is exposed.
3. **Use opaque, cryptographically random bearer tokens.** Generate at least 256 bits from the OS cryptographic random source. Persist only a one-way token digest; never persist or log the bearer token. The token is scoped to one station, one session and one artifact. It cannot authorize another artifact or session.
4. **Short, bounded lifetime and explicit revocation.** Each grant has an operator-configured bounded expiry, with a conservative default of 15 minutes and a hard maximum of 24 hours. A grant can be revoked immediately. Expiry is checked on every request; server restart must not extend it.
5. **No QR before availability.** The guest QR/link is emitted only after local publication, grant persistence and a successful artifact-readiness check. If the LAN service is unavailable, the guest sees that LAN delivery is unavailable; local save remains successful.
6. **No anonymous discovery.** The service exposes no browse, list, health details, station identity or token-creation endpoint to guest clients. Grant creation/revocation is an in-process trusted application operation, not a public HTTP API.
7. **Network exposure is opt-in and narrow.** LAN delivery is disabled by default. When enabled, the operator explicitly selects a physical network adapter/address and trusted client scope. Do not bind `0.0.0.0`, all interfaces, public/WAN interfaces or loopback as a substitute for the selected address. Firewall exposure must be limited to the selected trusted network/client scope. This is a guest-media service and must not reuse or expose the paused SMB remote-administration feature.
8. **LAN and cloud have different transport contracts.** LAN delivery may use plain HTTP only as an explicit operator opt-in for a trusted, isolated local network. The UI must explain that another device or observer on that network may intercept the QR bearer token and image; HTTP LAN mode is not secure against a malicious or compromised LAN participant and must never be exposed to WAN/public interfaces. Do not silently downgrade a cloud URL to HTTP. The optional hosted-cloud target must use publicly trusted HTTPS on the PhotoBooth-operated shared domain; store-owned custom domains are optional. Certificate issuance and renewal belong to the hosted service, not the booth. A self-signed certificate or browser-warning flow is not acceptable for cloud guest downloads.
9. **Bound resource use.** Enforce request timeouts, maximum concurrent downloads, per-token and per-client rate limits, bounded request/header sizes, and streaming from the exact artifact. Do not buffer entire image files in memory. Disable directory traversal, arbitrary range abuse and unbounded retries.
10. **Privacy and retention.** Do not log tokens, image bytes, guest names, full query strings or sensitive local paths. Operational logs may record opaque grant ID, state, byte count, timestamps and bounded error class. Delivery expiry/revocation does not imply deletion of the local artifact. Existing explicit operator retention preview/confirmation remains authoritative; no automatic post-download deletion.
11. **Idempotent lifecycle.** Grant creation for a session/artifact is idempotent within one explicit delivery attempt or returns the existing valid grant; it must not create unlimited grants on UI refresh. Revocation and expiry are terminal. A retry of LAN delivery must not recapture, re-edit, re-render or re-run successful local/printer targets.
12. **First release is still-photo only.** Only validated finalized JPEG composition artifacts are eligible. Original captures, frame assets, edit recipes, video and arbitrary uploads are not exposed.

## Minimal guest protocol

- `GET /d/{opaque-token}`: stream the one authorized finalized JPEG as an attachment. For LAN mode this route is served over the explicitly enabled local HTTP listener; for cloud mode the equivalent public download route is served by the hosted service over trusted HTTPS. The handler validates token digest, expiry, revocation, artifact identity and file integrity before serving. It returns a generic not-found/expired response for invalid, expired, revoked or cross-session tokens so the endpoint does not disclose grant state.
- No public token-creation, listing, revocation, metadata or administrative routes.
- Grant creation and revocation are internal Go service operations invoked only after application-level checks. LAN QR contains only the selected private-network HTTP origin and opaque token; cloud QR contains only the PhotoBooth shared/custom HTTPS origin and opaque token. Neither contains a local path, session ID, customer data or permanent object URL.

## Grant record (logical contract)

- grant_id: random opaque internal identifier;
- station_id, session_id, artifact_id: immutable scope;
- artifact_sha256 and byte_size: integrity/streaming metadata;
- token_digest: one-way digest of the high-entropy bearer token;
- created_at, expires_at, revoked_at;
- state: available, expired or revoked.

The record must be stored durably before the QR is displayed. A grant must not be reconstructed from a raw token after restart.

## Failure semantics

- Local save failed: do not create a LAN grant; report local failure and preserve the existing local recovery path.
- Local save succeeded, LAN unavailable: local result remains succeeded; LAN result is failed/retryable or unavailable; no QR is shown.
- Client disconnect/timeout: the artifact and local output remain untouched; a later download may be attempted while the grant is valid.
- Expired/revoked/unknown token or artifact mismatch: deny access without falling back to another session or path.
- Process restart: restore grant expiry/revocation state from durable records; never extend expiry or resurrect revoked grants.

## Acceptance/security tests

- local-save success is independent of LAN service startup, outage and client disconnect;
- no grant/QR before finalized local artifact exists;
- only the exact artifact is downloadable; cross-session, cross-station and altered-artifact access fail;
- tokens are unpredictable, digest-only at rest, absent from logs and expire/revoke across restart;
- invalid/expired/revoked tokens disclose no session metadata;
- listener binds only the selected interface and firewall scope; disabled mode opens no port;
- Cloud shared-domain TLS is trusted on representative Android/iOS guest devices without warnings; LAN HTTP mode displays the explicit trusted-network risk acknowledgement;
- concurrency, rate, timeout, header and streaming limits are enforced;
- retention remains explicit and independent of grant expiry;
- LAN retry never reruns capture, editing, rendering, local save or printer submission.

## Delivery mode boundaries

- **Local only:** mandatory baseline; no network listener or cloud dependency.
- **LAN:** optional direct download from the booth/store LAN node over HTTP, with explicit operator acknowledgement of the trusted-LAN security limitation. The guest device must be on a network that can reach the selected private address. LAN operation does not require a domain, public DNS, cloud account or Internet access.
- **Cloud:** optional additional target that uploads the finalized artifact to a PhotoBooth-operated storage service and provides a trusted HTTPS download URL under a shared PhotoBooth domain. A store may optionally configure a custom domain later. Cloud availability, account, storage quota, retention and bandwidth are service concerns; cloud failure never affects local save or LAN delivery. A booth may enable LAN and cloud together.

The shared domain solves public HTTPS identity for the hosted service; it does not by itself make a private LAN address reachable or resolvable from guest phones. Do not use the cloud domain as a cosmetic alias for a private address or imply that certificate issuance alone solves LAN reachability.

The hosted-cloud service boundary is defined separately in [ADR 0040](0040-photobooth-hosted-cloud-media-service.md).

## Remaining implementation and acceptance gates

- Validate enabled Wails delivery on native Ubuntu hardware and exercise authorized and unauthorized clients. Test privilege handling and residual-rule recovery before release.
- Decide whether expiry and download quota are operator configurable. Retention stays independent.
- Verify phone downloads and kiosk operation under concurrent transfers before release.

`media_delivery.mode` remains `local`. Operator Mode can start the LAN listener for the current app process after the network is saved and the firewall scope is verified. Customer results can then show a QR code after Local Save succeeds. Cloud export remains disabled.


## Topology resolution addendum — 2026-12-17

The first LAN release will use a **station-hosted listener**: the booth process serves guest downloads directly from the same computer that runs the kiosk. A separate store-controlled LAN node is deferred. This avoids introducing additional hardware, deployment and synchronization requirements for the initial free/local-first product.

This is a topology decision, not permission to expose the listener automatically:

- LAN remains disabled by default and `media_delivery.mode` remains `local` until the complete integration and acceptance gates pass.
- The listener may bind only to one explicitly selected private IPv4 address on the booth. No wildcard, loopback, public or fallback bind is allowed.
- The operator must explicitly confirm the intended guest subnet and acknowledge that HTTP exposes the bearer link and image to other participants on that trusted LAN.
- Firewall rules must be narrow to the selected interface/address and trusted subnet. Failure to create the scoped firewall rule must keep LAN delivery disabled.
- The station-hosted choice is conditional on bounded-resource and kiosk-soak evidence showing that downloads do not disrupt camera preview, capture, local save or printing. If this cannot be demonstrated on the target Windows 11 / Ubuntu 24.04 hardware, revisit the separate-node option before release.

The first interface-discovery slice exposes active non-loopback interfaces that have private unicast IPv4 addresses. It is read-only and does not distinguish every virtual adapter from physical hardware; the eventual Operator UI must clearly identify the selected adapter and require explicit confirmation. Discovery alone does not enable a listener or modify firewall state.

## Operator network selection contract — 2026-12-17

Operator Settings may persist one selected active private IPv4 interface identity, booth address, derived trusted client subnet and an explicit HTTP risk acknowledgement. The backend must re-enumerate current interfaces and match all selected identity/address/subnet fields immediately before persisting. Config validation independently rejects incomplete or invalid network selections.

This configuration is not an enable switch. The only supported delivery mode remains `local`. Saving the selection must not bind a socket, add/remove firewall rules, mint grants or expose Customer Mode links/QRs. Those actions require a later explicit opt-in and a fully implemented platform firewall/listener lifecycle. The Operator UI must communicate that HTTP bearer links are visible to participants able to observe the trusted LAN.

### Listener lifecycle foundation — 2026-12-17

The LAN service requires a firewall adapter for the exact listener scope. It applies the rule before binding a private IPv4 TCP socket, rolls the rule back if binding fails, and closes the socket before removing the rule on stop. A failed rollback requires cleanup before another start. Tests exercise ordering and failure handling with an injected adapter. Windows rule generation rejects aliases with wildcard characters and explicitly blocks edge traversal. [Microsoft NetSecurity rule parameters](https://learn.microsoft.com/en-us/powershell/module/netsecurity/new-netfirewallrule)

The trusted subnet must be contained entirely in a private IPv4 range. A private booth address alone can belong to a prefix that also includes public addresses. The same subnet check is used by discovery, station configuration, the firewall and the download handler.

### Firewall rule ownership and acceptance

Windows uses a unique rule name and matching description for each listener lifecycle. The adapter checks the selected connection profile and its effective default-block policy, reads the installed rule and all scope filters from `ActiveStore`, and deletes only its owned rule from `PersistentStore`. [Microsoft NetSecurity rule stores and filters](https://learn.microsoft.com/en-us/powershell/module/netsecurity/get-netfirewallrule)

Ubuntu requires active UFW IPv4 input chains and a default-drop INPUT policy. The adapter appends a transient rule to `ufw-user-input`, verifies the complete rule with `iptables -C`, and deletes it by exact match including its unique comment. It leaves UFW configuration files and other rules alone. UFW reload or reboot can remove the transient rule, so a listener must not assume access after a policy reload. [Ubuntu UFW documentation](https://ubuntu.com/server/docs/firewalls/) and [iptables check and delete semantics](https://man7.org/linux/man-pages/man8/iptables.8.html)

The live test `TestLiveLANFirewallScopeAndCleanup` requires `PHOTOBOOTH_FIREWALL_SMOKE=1`, `PHOTOBOOTH_FIREWALL_TEST_INTERFACE`, `PHOTOBOOTH_FIREWALL_TEST_ADDRESS`, and `PHOTOBOOTH_FIREWALL_TEST_PORT`. Run `go test -count=1 -v ./internal/booth/delivery -run '^TestLiveLANFirewallScopeAndCleanup$'` with those environment variables from an elevated shell on an authorized test host. Use an unused port between 49152 and 65535. The current test checks that a second rule is refused while the first remains, then removes the first twice and verifies another rule can be applied. It opens no socket and exercises rule scope and cleanup rather than client connectivity.

The smoke passed with the native Windows Defender Firewall on ShinPc and with Ubuntu 24.04 UFW/netfilter inside an isolated WSL2 network namespace. Native Ubuntu kiosk and a separate client on each side of the intended network boundary remain deployment checks.

### Wails session-only listener controls

**Recovery guard (2026-12-17):** Windows inspects persistent rules with the PhotoBooth LAN name prefix; Ubuntu inspects active iptables comments. Direct, uncoordinated firewall calls refuse an existing rule. A coordinated listener can recover one V2 rule only under its OS lease and only when the complete selected rule scope matches. On Windows it also checks ownership metadata and executable; on Linux it uses `iptables -C` on the complete rule including its unique comment. Legacy, multiple, changed or ambiguous rules are not recovered automatically. Local-only capture is unaffected.

On Windows on 2026-12-17, the scope/cleanup test passed. The updated opt-in `TestLiveLANFirewallForcedExit` killed a child after it created a V2 rule, verified refusal for a mismatched scope, then recovered the exact matching rule under the lease. A separate `TestLiveWailsLANCrashRecovery` killed a process running the real Wails App binding and listener, then started and stopped a new listener from the same disposable profile. Both passed with Windows firewall and no rule or listener left afterward. The latter did not open a Wails window or test power loss. These live tests require the explicit opt-in environment and an elevated test shell.

**Windows manual remediation:** `tools/self-service/repair-lan-firewall-windows.ps1` offers a read-only inspection followed by an explicit exact-name removal for a rule whose generated identity, ownership metadata, inbound/allow action and single TCP port match. Removal additionally requires the operator to confirm all PhotoBooth processes are stopped and checks that no process is listening on that port. The check and deletion are not atomic with another process starting; keep every booth process stopped until completion. The tool does not discover an identity from a crashed app, coordinate processes, request elevation, or restore unattended operation. Linux remediation, durable ownership, automated recovery and the production privilege path remain open.

The tool passed mocked denial and exact-removal checks, and an elevated Windows smoke that created, inspected and removed one synthetic scoped rule without opening a listener. The rule was absent afterward. This does not test a crashed Wails process or prove that the command is safe while another process starts concurrently.

**Automatic recovery:** The V2 rule itself is the privileged record of its generated identity and exact scope. During a later explicit Operator Start, the application holds its process lease, checks that any prior V2 rule matches, deletes it and verifies absence before creating the new rule. Windows uses persistent firewall policy; Ubuntu uses transient iptables rules, which may disappear on reboot or UFW reload. Each platform uses a helper gate and process-start identity check to prevent a late privileged command from racing the next participating process. Windows also requires the same executable path; both require the same selected network. Anything ambiguous fails closed for manual inspection. Recovery does not run or enable LAN at startup. Power-loss durability, upgrades that change Windows executable paths, and native Ubuntu desktop integration remain open. A per-user writable file, PID alone, port check alone or a prefix scan is insufficient proof of ownership.

Starting the listener is an explicit Operator action on TCP 8765. Wails re-enumerates the saved interface/address/subnet and the service applies and verifies its rule before binding. Saving the selection, starting the app, or returning to Customer Mode never starts it. The active listener lasts until Operator Stop or application exit. Changes to the saved network are blocked while it is running or firewall cleanup is pending.

On Windows, an unelevated kiosk requests UAC approval for a short-lived system PowerShell process to apply or remove the rule; the kiosk itself remains unelevated. On Ubuntu, an unelevated kiosk invokes the packaged, root-owned `lan-firewall-helper` through `pkexec`; a working polkit installation, authentication agent and administrator credentials are required. The helper validates the parent process identity and the narrowly structured iptables arguments, holds an abstract-socket gate and arranges parent-death signals for its iptables child. The path fails closed when the helper, authorization or required default-deny UFW policy is unavailable. Either platform may ask for approval more than once, including on Stop and rollback. An elevated/root kiosk uses its existing authority. A timed-out helper is tracked and further operations are blocked until it exits. Stop closes the socket before cleanup, and normal Operator exit stays open if cleanup fails so the operator can retry. The station configuration remains local-only at startup.

On 2026-12-17, an unelevated Windows process passed a live UAC firewall apply/remove smoke, and the Wails binding smoke passed using UAC with two synthetic images, a configured two-minute lifetime and five-download quota, plus expiry and local-only restart checks. A Debian 12 ARM64 Raspberry in the same Wi-Fi downloaded a synthetic JPEG from the Windows listener three times with matching digests and received 404 on the fourth. No Windows test rule or listener remained. The Linux helper passed scope, mismatched-scope and process-kill recovery tests against actual iptables in an isolated Raspberry network namespace with UFW-shaped test chains. Headless `pkexec` authorization was denied by polkit before a rule was added. Real native Ubuntu desktop polkit/UFW and separate-client acceptance remain required.

### Guest QR after Local Save

The Result view requests one QR with the active customer's in-memory session capability. The server verifies a saved terminal result and an `output-finalized` manifest for the same session. Grant creation and each download resolve the fixed `photo.jpg` under the configured output root. The manifest path must match that exact direct session child. Grant creation validates the complete JPEG and persists its digest and size alongside the token digest. The HTTP handler rechecks artifact identity and integrity before streaming it.

The booth encodes the QR locally as a PNG. The Operator can configure the link lifetime from 1 to 1440 minutes and the quota from 1 to 20 downloads; defaults remain 15 minutes and three downloads. Each grant persists its own expiry and quota; older grant records without a quota retain the three-download default. Changing settings is blocked while the listener runs and does not change already-issued grants. Leaving the results screen clears the QR. An already scanned link remains usable while the listener is reachable, the grant is valid and the artifact is available. A failure to create or serve a link leaves the Local Save result intact.

**Cross-process lease:** participating Windows processes hold a named global kernel mutex on a dedicated OS thread; participating Linux processes hold an abstract Unix socket in the network namespace. The lease is acquired before firewall changes and retained until successful firewall cleanup; the kernel releases it on process death. The scope is the Windows global namespace or the Linux network namespace, respectively. An inaccessible or busy lease fails closed. It coordinates participating versions only; it does not identify or remove residual firewall rules, authenticate a persisted recovery record, or coordinate programs that do not acquire this lease.

### Phone acceptance on the booth LAN

Use a disposable station profile, the synthetic camera, and the same trusted Wi-Fi as the booth. Start with a fresh process and check that the mode is local-only and the result screen omits the QR. Then start the listener explicitly in Operator Mode.

1. Save a distinguishable synthetic result for each phone. Scan each fresh QR using the Android or iOS camera on the phone itself, open the link with its browser, and compare the downloaded JPEG with the corresponding local result. Record the OS, browser, and whether the photo opened.
2. On each phone, open that same link three times from a fresh browser navigation to avoid reopening an existing download. The next request should show a generic not-found result.
3. Scan a separate fresh QR without exhausting its quota. After 15 minutes, open the original link again and verify it is refused. Record any extra browser requests if the phone reaches the quota early.
4. Stop the listener and restart the booth. Confirm the saved photo still exists, the port is closed, and a new local result omits the QR.

The opt-in `TestLiveWailsLANListener` checks the corresponding HTTP behavior over a real TCP listener with synthetic data. From a shell authorized to change the test host firewall, set `PHOTOBOOTH_LAN_LISTENER_SMOKE=1`, `PHOTOBOOTH_FIREWALL_TEST_INTERFACE`, and `PHOTOBOOTH_FIREWALL_TEST_ADDRESS`, then run `go test -count=1 -v -tags webkit2_41 -run '^TestLiveWailsLANListener$' .` from `apps/desktop-player`. Reserve TCP 8765 for the test. Set `PHOTOBOOTH_LAN_QR_REPORT_DIR` to an existing disposable directory to collect QR PNGs and their expected URL digests for independent decoding. The test uses a separate one-second grant for expiry and verifies regular grants have a 15-minute lifetime. Record its results separately from results on phones.

On 2026-12-17, iPhone Camera and Safari passed the same-Wi-Fi smoke against a Windows booth with a disposable profile. Red and blue QR codes downloaded their own distinct finalized synthetic JPEGs. Safari refused the fourth red download and a separate grant whose 15-minute expiry was already past. The server recorded three red downloads, one blue download and zero for the expired grant. The listener closed and firewall rules returned to baseline. Android acceptance was deferred by the owner and is unverified.
