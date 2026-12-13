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

## Explicitly unresolved before implementation

- Whether the selected station itself serves LAN downloads or a separate store-controlled LAN node serves them. Prefer the station only if it can remain safely available without affecting kiosk capture.
- Exact trusted-client selection UX, explicit HTTP risk acknowledgement and Windows/Linux firewall integration.
- Operator-configurable expiry, download quota and retention defaults.
- LAN-specific hosting topology, trusted-client selection and firewall integration. Hosted cloud service decisions are tracked in ADR 0040; provider/region selection and implementation remain open there.

Until LAN implementation gates are resolved, `media_delivery.mode` remains `local` and no LAN listener or QR is enabled. Cloud export remains disabled until the hosted service is designed and implemented.
