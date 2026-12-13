# ADR 0040: PhotoBooth hosted cloud media service boundary

- Status: Accepted product/architecture contract; self-hosted API bootstrap and tenant/store/station identity API are implemented, but booth integration and media delivery are not.
- Date: 2026-12-13
- Related: [ADR 0039](0039-lan-session-media-delivery-contract.md)
- Scope: Optional hosted storage and guest download of finalized still-photo artifacts from enrolled PhotoBooth stations.

## Context and product boundary

PhotoBooth remains local-first. Every successful session must retain its local finalized output regardless of cloud account state, Internet availability, quota, service outage or cloud deletion. Cloud is an optional additional delivery target, not a dependency of capture, rendering, local save, LAN delivery or printing. A shop may enable LAN and cloud together.

The cloud service is self-hosted and operated by the PhotoBooth project owner on infrastructure under their control. The API, relational database, private media storage, background worker, backups and operational configuration are deployed and administered by the project owner; this is not a dependency on a third-party managed cloud-storage/SaaS platform. A VPS or dedicated server may provide compute/network connectivity, but application services and stored media remain under project-owner control. The shared public domain is also operated for PhotoBooth; a shop-owned custom domain is optional and is not required for onboarding. The booth never exposes its local HTTP/LAN listener to the public Internet; cloud uploads are outbound HTTPS connections to the self-hosted service.

The first cloud release is still-photo only. It stores one finalized JPEG composition per session/artifact. It does not upload original captures, video, frame assets, edit recipes, arbitrary files, operator configuration or guest identity data.

## 1. Station enrollment and authentication

1. A shop creates/selects its store in the PhotoBooth cloud account console and starts station enrollment. The booth displays a short-lived, single-use pairing code (default 10 minutes) or a QR carrying that code. The operator completes pairing while authenticated to the intended store account. Pairing code is random, rate-limited, bound to one pending enrollment and invalidated after use/expiry.
2. The service creates immutable `tenant_id`, `store_id` and `station_id` identities. A station belongs to exactly one store at a time. Moving a station between stores requires explicit unenrollment/re-enrollment; it must not silently migrate prior media or credentials.
3. After pairing, the booth receives a station-scoped credential. Prefer asymmetric device identity (private key generated on the booth, public key registered by service); if the initial implementation uses a symmetric refresh credential, it must be unique per station, high entropy, stored in the OS credential store, and never in `store-config-v1.json`, logs or source files. Access tokens are short-lived and audience/scope restricted.
4. All enrollment, refresh, upload and management traffic uses TLS with publicly trusted HTTPS. Credentials are revocable per station and per tenant. Revocation blocks new uploads and management calls; already-issued guest links follow their own explicit revocation/retention policy.
5. Support credential rotation with overlap bounded to a short migration window, lost-device revocation, account recovery and audit events. Never provide a global shared booth secret.
6. A station cannot select or submit another tenant/store/station identifier to gain access. The server derives tenant/store/station scope from the authenticated credential and verifies it on every operation.

## 2. Upload protocol and artifact integrity

1. Upload only after the local finalized JPEG has been successfully published and validated. Cloud upload must not block or roll back local save, LAN delivery or printer submission.
2. Compute SHA-256 and byte size from the immutable finalized artifact. A stable idempotency key is derived from the authenticated station identity plus session ID, artifact ID and content digest; retries of the same artifact resolve to the same cloud asset. A changed digest is a conflict, not an overwrite.
3. Booth calls an authenticated `POST /v1/uploads` to request an upload intent with artifact metadata (opaque session/artifact IDs, media type, size, digest, creation time). Server enforces tenant quota and per-file limits before issuing a short-lived, single-object upload capability.
4. Booth uploads bytes directly to private object storage using that capability over TLS. The capability is scoped to one object/key, one method, exact size/checksum where supported, short expiry and no list/read/delete permissions. It is never written to logs or config.
5. Booth calls an authenticated completion endpoint. The service independently verifies object existence, byte size and SHA-256 before marking the asset `available`. Incomplete/mismatched uploads remain unavailable and are cleaned by server-side orphan lifecycle.
6. The service returns an opaque cloud asset ID and creates a guest download grant only after verification. Do not expose bucket names, object keys, storage-provider URLs or credentials to the booth UI or guest QR.
7. Initial upload format allowlist is JPEG only; enforce maximum dimensions, maximum byte size and decode/header validation server-side. Reject archives, arbitrary MIME types and path-like client filenames. Generate storage object keys server-side.

## 3. Tenant isolation and data model

Logical ownership hierarchy: `tenant/account -> store -> station -> session/artifact -> guest grant`.

- Every cloud record and object is tenant-scoped. Every query, mutation, quota calculation, deletion and download authorization must include server-derived tenant scope; never trust a tenant ID supplied by a client.
- Use opaque random identifiers externally. Do not expose sequential database IDs. Enforce composite uniqueness for `(station_id, session_id, artifact_id)` and idempotency key.
- Keep operational metadata separate from image bytes. Minimum asset metadata: tenant/store/station IDs, opaque session/artifact IDs, object key, media type, byte size, SHA-256, created/uploaded timestamps, retention deadline, lifecycle state and deletion state.
- Do not collect guest name, phone, email, face identity, EXIF/GPS or other unnecessary personal data. Strip JPEG metadata not required for rendering before upload or reject/normalize it consistently; document the behavior.
- Enforce tenant isolation in application authorization and storage credentials/prefixes. Add automated cross-tenant read/write/delete/download denial tests. Database row-level security may be added as defense in depth, not as the only authorization check.
- Store objects privately with encryption at rest and managed key rotation. Database backups, logs and object storage must follow the same tenant access and retention requirements.

## 4. Shared domain, download tokens and custom domains

1. Default guest links use a PhotoBooth-operated shared HTTPS domain (exact hostname to be selected during deployment). A shop does not need to buy a domain, configure DNS or install a certificate. A custom shop domain is a later optional feature, never a prerequisite.
2. Public route shape: `GET https://<shared-domain>/d/{opaque-token}`. Do not expose tenant/store/station/session identifiers in the URL. No public listing, asset metadata, token creation or token revocation endpoints.
3. Generate at least 256 bits of cryptographically random token entropy. Persist only a one-way digest. Bind each token to one tenant, one asset and one download policy. The raw token is returned once to the booth and must not be logged or persisted in cleartext by the booth.
4. Default expiry is 15 minutes; operator may choose a bounded expiry up to 24 hours. Enforce expiry and revocation on every request. Tokens are not reusable after expiry/revocation; invalid/expired/revoked tokens return a generic response without revealing asset or tenant existence.
5. Initial default download allowance: up to 5 successful downloads per grant, with operator-configurable bounded policy if needed. Failed/aborted transfers do not consume a successful-download count; enforce concurrent transfer and per-token/IP rate limits. The service may use a short-lived internal object read authorization, but guest clients must never receive a permanent/public bucket URL.
6. Cloud QR is displayed only after the asset is verified available and the grant is durably stored. Repeated completion/retry returns the same valid grant rather than generating unlimited grants. Operator can revoke a grant; asset deletion revokes all grants first.
7. Shared-domain TLS certificate issuance/renewal is operated by the hosted service. Custom domains, if later implemented, require domain ownership verification and automated certificate lifecycle; they do not change tenant isolation or token policy.

## 5. Storage quotas, billing and bandwidth controls

1. Cloud is a separately selectable service with explicit plan limits. Local save and LAN delivery remain available when cloud is disabled, unpaid, over quota or unavailable.
2. Model usage per tenant/store: stored bytes, number of assets, upload bytes, download bytes/requests and retention class. Define a per-file limit, per-tenant storage quota, upload rate/concurrency and download bandwidth/rate limits before public beta.
3. Reject new uploads before accepting bytes when quota is exceeded; return a stable machine-readable quota error and a guest-safe/operator-readable explanation. Never delete existing local files or silently downgrade to another target. Already-uploaded media remains governed by the account's published grace/suspension policy.
4. Do not choose a storage vendor or publish prices in this ADR. Keep storage behind an object-store interface and billing behind a plan/entitlement interface so providers and pricing can change without changing booth workflow contracts.
5. Billing must be transparent: show plan, included storage/traffic, overage or hard-stop behavior, renewal date and retention consequence before activation. Initial launch should prefer hard quota caps over unbounded billable overage. No surprise automatic paid overage.
6. Download traffic is a first-class cost. Use per-token and per-tenant rate limits, concurrency caps, maximum object size, abuse detection and operational alerts. CDN use may be evaluated later, but a CDN must preserve token authorization and must not turn private objects into public permanent URLs.

## 6. Retention, deletion, privacy and abuse controls

1. Proposed initial cloud retention default: 30 days from successful upload. The plan may offer longer retention; the operator must see the selected period and the exact expiry behavior. Retention is separate from the 15-minute guest link expiry.
2. Before enabling cloud, the operator must explicitly accept the cloud storage/retention terms and choose/confirm the retention period. Do not infer consent from enabling local save or LAN delivery.
3. At retention deadline, revoke all guest grants, mark the asset pending deletion, delete the object and associated derivatives, and record a minimal deletion tombstone. Deletion must be retryable and idempotent. Backups expire according to a separately disclosed bounded backup lifecycle.
4. Provide operator-initiated delete for one asset and bulk store deletion. Deletion revokes links immediately, even if physical object deletion is pending. Account/store closure must provide export/deletion path and a disclosed completion window.
5. Booth-local retention remains governed by the existing explicit local retention preview/confirmation. Cloud retention does not authorize local deletion; local deletion does not automatically imply cloud deletion unless the operator explicitly chooses a linked policy. Keep these policies visibly distinct.
6. Minimize logs and metadata. Never log bearer tokens, signed upload capabilities, image bytes, guest IP beyond bounded security telemetry, raw filenames, local paths or customer identity. Apply short retention to security telemetry and document any IP processing.
7. Abuse controls: upload validation, malware-safe file handling (JPEG-only), token/IP throttles, tenant quotas, pairing brute-force protection, credential revocation, suspicious traffic alerts, administrative audit trail and a documented abuse/takedown process. Do not provide public search/discovery of assets.
8. Publish a privacy notice covering hosting region, subprocessors, storage, retention, backups, access controls, incident handling and deletion. Select data region and legal/compliance requirements before public launch; this ADR does not claim a compliance certification.

## Upload/retry lifecycle and independence

The booth maintains a durable per-target delivery ledger/outbox separate from capture/render state. Each cloud job records station/session/artifact identity, content digest, idempotency key, state, attempt count, next retry time, last bounded error class and cloud asset/grant references. It must not store raw station credentials, signed upload capabilities or guest bearer tokens in logs.

Suggested states: `pending -> uploading -> verifying -> available`; retryable failures return to `pending` with exponential backoff and jitter; terminal policy failures become `blocked` (for example quota, revoked station or unsupported artifact); explicit operator cancellation becomes `cancelled`. A crash during upload is reconciled through the idempotency key and server upload-intent status. A crash after cloud asset completion but before QR display fetches the existing asset/grant rather than uploading or creating a duplicate.

- Retry transient network, timeout, 5xx and service-unavailable failures with exponential backoff + jitter and a bounded per-attempt timeout. Persist next retry across restart.
- Do not endlessly retry permanent 4xx validation, quota, entitlement or revoked-credential failures. Surface an actionable operator status.
- When cloud is disabled, stop creating new jobs. Existing pending jobs are paused, not silently discarded; operator can resume or explicitly cancel. Re-enabling resumes eligible jobs after re-authentication.
- A retry never recaptures, re-edits, re-renders, repeats local save or re-submits a printer job. Cloud retries only the immutable finalized artifact.
- Cloud outage or deletion must not change LAN grant state. LAN outage must not change cloud upload state. Local save remains the mandatory baseline.

## Service topology and implementation boundary

Use a stateless HTTPS API/control plane plus private object storage, all self-hosted by the project owner. The API owns tenant authorization, enrollment, upload intents/completion, quota accounting, asset/grant metadata, download authorization, deletion orchestration and audit events. Object storage holds private JPEG objects only and must use storage physically/logically controlled by the project owner, not a managed public bucket. A background worker handles orphan cleanup, retention deletion, usage reconciliation and retryable maintenance tasks. A self-hosted relational database is the source of truth for tenants, stations, assets, grants, quotas and lifecycle state. The exact database, filesystem/object-store implementation, deployment packaging, hosting provider and region remain deployment decisions; provider-neutral interfaces must not obscure the requirement that the data plane is self-hosted.

Guest downloads pass through the shared-domain authorization endpoint, which validates the grant and streams the private object (or uses an equivalently short-lived, non-cacheable internal read authorization). Do not redirect guests to a permanent/public object URL. Apply `Cache-Control: no-store` or an equivalent private policy for tokenized responses unless a later security review approves a safer cache design.

Booth-to-cloud traffic is outbound HTTPS only. No inbound port forwarding, public booth listener, router configuration or WAN exposure is required. Cloud service failure must degrade to local/LAN/printer success, never block capture completion.

## API outline (logical, not final wire schema)

- `POST /v1/enrollments` and authenticated pairing completion: single-use pairing flow.
- `POST /v1/stations/credentials/refresh`: rotate short-lived access token using station credential.
- `POST /v1/uploads`: create or retrieve idempotent upload intent.
- `PUT <short-lived-capability>`: upload one JPEG to private object storage.
- `POST /v1/uploads/{upload_id}/complete`: verify digest/size and finalize asset.
- `POST /v1/assets/{asset_id}/grants`: create or retrieve guest grant (authenticated booth operation).
- `DELETE /v1/grants/{grant_id}`: revoke grant (authenticated operator/service operation).
- `GET /d/{opaque-token}`: guest download only; no authentication beyond the bearer token, but token is high entropy, scoped, short-lived and rate-limited.
- Authenticated operator endpoints for asset listing, usage, deletion, retention and station revocation are separate from the guest surface and require account authorization/audit.

Exact paths, payloads and API versioning are implementation details; no endpoint is available until service implementation and security review.

## Acceptance gates before public beta

- Enrollment codes are single-use/short-lived/rate-limited; station credentials are scoped, stored securely, rotatable and revocable.
- Cross-tenant upload/read/delete/grant attempts are denied in API and storage layers.
- Same idempotency key + same digest returns same asset; same key + different digest conflicts; crash recovery does not duplicate assets or grants.
- Server verifies uploaded byte count and SHA-256; private bucket/object listing is impossible to guests.
- Guest tokens are digest-only at rest, expire/revoke, obey successful-download limits and do not reveal tenant/asset existence.
- Shared domain has publicly trusted HTTPS; custom domain remains optional and separately verified if offered.
- Quota, hard-stop, billing display, bandwidth limits and abuse alerts are exercised under load.
- Retention, manual delete, tenant closure and backup expiry are idempotent and auditable; deletion revokes guest links immediately.
- Booth retry survives process restart and does not recapture/re-render/reprint; cloud outage never blocks local save/LAN/printer.
- Privacy notice, hosting region, subprocessors, incident response and data deletion commitments are reviewed before public launch.

## Identity implementation status (2026-12-13)

The first identity vertical slice is implemented in `cmd/cloud-service` and `internal/cloudservice`:

- Initial one-time setup creates a tenant, owner account and first store. Additional tenants are provisioned only through a private platform-operator API; public self-registration is intentionally not enabled yet.
- Account passwords use Argon2id. Account sessions are opaque random bearer tokens stored as SHA-256 digests and expire after 12 hours.
- Stores are created/listed within the authenticated tenant scope.
- Booth enrollment binds a locally generated Ed25519 public key to an 8-digit single-use pairing code (10-minute pairing expiry). An authenticated account pairs it to a store in its own tenant.
- The booth polls with a separate high-entropy secret (bounded 24-hour post-pairing poll window), then proves possession of its Ed25519 private key against a single-use 2-minute challenge. Station bearer tokens are digest-only at rest and expire after 15 minutes.
- Station sessions are tenant/store-bound through composite database foreign keys and authorization queries. Revocation changes station status; every station-authenticated request rechecks active status, invalidating existing tokens immediately.
- Setup/provisioning secrets are optional environment configuration and require at least 32 characters. Setup is disabled when its secret is absent; private tenant provisioning is disabled when its own secret is absent.
- Request bodies are size-limited and strict JSON; setup/login/enrollment/pairing/challenge endpoints have process-local rate limits.

The booth has not yet integrated OS-protected private-key persistence or this API flow. No real PostgreSQL-backed migration/concurrency/cross-tenant test has run on the development machine (no PostgreSQL service or `psql` was available). Treat this as implemented API code with unit validation, not a production-ready identity service.

## Explicitly out of scope

- Account web console, email verification/invitation delivery, account recovery, shop self-registration, owner/admin user management and station-key rotation/recovery.
- Media upload, private object storage, guest QR download, payment/billing provider, deployment packaging, CDN or custom-domain onboarding.
- Video, original captures, frame/theme marketplace assets, arbitrary file uploads, public galleries and permanent public links.
- Requiring cloud for booth operation or disabling local save when cloud is unavailable.
