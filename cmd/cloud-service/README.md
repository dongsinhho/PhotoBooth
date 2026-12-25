# PhotoBooth Cloud Service

This self-hosted PhotoBooth cloud API runs in the existing Go modular monolith. It is an implementation baseline and is not yet ready for public deployment.

## Requirements and local run

- Go 1.24.8+
- A PostgreSQL instance operated by the PhotoBooth project owner

```powershell
$env:PHOTOBOOTH_CLOUD_DATABASE_URL = 'postgres://photobooth:change-me@127.0.0.1:5432/photobooth?sslmode=disable'
# Keep the default loopback binding for local development.
go run ./cmd/cloud-service
```

Environment:

- `PHOTOBOOTH_CLOUD_DATABASE_URL` (required): PostgreSQL connection URL. Keep credentials out of source control and logs.
- `PHOTOBOOTH_CLOUD_LISTEN_ADDR` (optional): defaults to `127.0.0.1:8081`. Do not expose the process or database directly to the public Internet.
- `PHOTOBOOTH_CLOUD_SETUP_TOKEN` (optional): one-time initial account bootstrap secret, at least 32 characters. If unset, `/v1/setup` is disabled. Inject only for initial setup, then remove it from the service environment and restart.
- `PHOTOBOOTH_CLOUD_PROVISIONING_TOKEN` (optional): private platform-operator secret, at least 32 characters. If unset, `POST /v1/tenants` is disabled. Keep it only in trusted platform-admin tooling; never expose it in a shop/booth client or browser bundle.

## Health

- `GET /healthz`: process liveness only; does not imply database readiness.
- `GET /readyz`: readiness; returns `503` until PostgreSQL is reachable.

On startup the process connects to PostgreSQL and applies ordered embedded SQL migrations. The schema uses composite foreign keys to enforce account/tenant, station/store and station-session ownership relationships.

## Tenant and account lifecycle

1. **Initial bootstrap:** set `PHOTOBOOTH_CLOUD_SETUP_TOKEN`, then call `POST /v1/setup` with `setup_token`, `email`, `password` (12+ bytes), `tenant_name` and `store_name`. It creates the first tenant, owner account and initial store, then returns a 12-hour account bearer token. This operation can run only once globally. Remove the setup secret after success.
2. **Additional shops/tenants:** the project-owner's trusted provisioning tool calls `POST /v1/tenants` with header `X-PhotoBooth-Provisioning-Token` and body `tenant_name`, `store_name`, `owner_email`, `owner_password`. It creates a separate tenant, first store and owner account. This is deliberately a private platform operation, not public self-registration; do not put the provisioning token in a browser or booth.
3. `POST /v1/auth/login` accepts email/password and returns a 12-hour account bearer token. `GET /v1/auth/me`, `GET /v1/stores`, `POST /v1/stores`, `GET /v1/stores/{store_id}/stations` and `POST /v1/stations/{station_id}/revoke` require that token. `POST /v1/auth/logout` revokes the current account session.

## Station enrollment and authentication

1. The booth generates an Ed25519 keypair locally and calls `POST /v1/stations/enrollments` with `display_name` and base64 (raw standard) Ed25519 `public_key`. It receives an 8-digit single-use pairing code (10-minute expiry), enrollment ID and separate high-entropy polling secret. The private key never leaves the booth.
2. An authenticated shop owner/admin calls `POST /v1/stations/enrollments/{enrollment_id}/pair`, supplying the intended `store_id` and pairing code. Tenant ownership comes from the account session, and the store must belong to that tenant.
3. The booth polls `POST /v1/stations/enrollments/{enrollment_id}/poll` with its polling secret. Once paired, it receives the station ID. The polling secret is accepted for up to 24 hours after pairing so a lost response can be retried.
4. The booth requests a 2-minute challenge from `POST /v1/stations/auth/challenge`, signs the nonce with its Ed25519 private key, and calls `POST /v1/stations/auth/verify` with station ID, nonce and base64 (raw standard) signature. The returned opaque station bearer token lasts 15 minutes. Repeating challenge proof obtains a fresh token; there is no shared/global booth secret.
5. `GET /v1/stations/me` requires the station bearer token. Revocation immediately invalidates all station sessions because each authenticated request rechecks active station state.

Account passwords use Argon2id. Account/station bearer tokens, pairing codes, polling secrets and challenge nonces are stored only as SHA-256 digests. Pairing code is consumed on successful pairing. Requests have strict JSON decoding and bounded body size. Process-local rate limits are a first guard and must be supplemented by reverse-proxy rate limits before public deployment.

## Not yet production-ready

- The booth client does not yet generate/persist its Ed25519 private key in the Windows/Linux OS credential store or call this enrollment/auth flow.
- There is no shop web console, email verification/invitation delivery, account recovery, owner/admin user management or station-key rotation/recovery workflow.
- PostgreSQL-backed integration tests for migration, tenant isolation, pairing races/replay, token expiry/revocation and concurrent requests still need to run against a real self-hosted PostgreSQL instance.
- Upload/object storage, guest QR download, billing, retention workers, TLS reverse proxy, deployment packaging, backup/restore automation and public operational monitoring are not implemented.

Do not point real booths at this bootstrap until booth credential storage, database integration/security tests and the production HTTPS deployment are complete. See [ADR 0041](../../docs/adr/0041-self-hosted-cloud-deployment-boundary.md).
