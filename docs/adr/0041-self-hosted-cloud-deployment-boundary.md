# ADR 0041: Self-hosted cloud deployment boundary

- Status: Proposed implementation baseline; product-owner decision is that PhotoBooth cloud is self-hosted 100% by the project owner.
- Date: 2026-12-13
- Related: [ADR 0039](0039-lan-session-media-delivery-contract.md), [ADR 0040](0040-photobooth-hosted-cloud-media-service.md)

## Context

The phrase "PhotoBooth cloud" describes the optional remote media-delivery service, not a third-party SaaS dependency. The project owner intends to operate the complete application and data plane. Shops use the service but do not need to operate its infrastructure. A VPS/dedicated server may be rented for compute and connectivity; that does not delegate application, database or media-storage operation to a managed cloud product.

## Accepted product constraints

- PhotoBooth-owned API, account/enrollment surface, relational data, media storage, background jobs, backups, monitoring and operational configuration are self-hosted and controlled by the project owner.
- Do not require managed object storage, managed database, managed queue, managed CDN, Firebase/Supabase, or another third-party SaaS to make the cloud feature work.
- Booths initiate outbound HTTPS only. No public listener, port forwarding or inbound connection to a shop booth.
- Guest downloads use the PhotoBooth-operated shared HTTPS domain by default. Shop custom domains are optional.
- Local save remains mandatory. LAN and self-hosted cloud remain independent optional delivery targets.
- Storage and service data must remain in infrastructure controlled by the project owner. Hosting-region and backup location must be documented before public beta.
- Domain registration, DNS delegation and publicly trusted certificate issuance may involve external Internet infrastructure; these do not transfer application/media hosting to a managed SaaS. The deployment must not assume that the PhotoBooth application itself is hosted by a registrar/DNS/CDN vendor.

## Proposed first deployment profile

A simple single-node deployment is preferred until usage demonstrates a need to split components:

1. One Go modular-monolith API process, with background maintenance workers in-process initially.
2. One self-hosted relational database service with durable volume and tested backup/restore.
3. Private media objects on a dedicated filesystem volume initially, behind an object-store interface so a self-hosted object-storage server can be adopted later without changing booth contracts.
4. A reverse proxy terminating public HTTPS and forwarding only to the private API network. The API and database must not be directly exposed to the public Internet.
5. Separate durable volumes for database, media and backups; backups must not be stored only on the same disk as the primary data.
6. Docker Compose may be evaluated as the first reproducible deployment packaging, but the service should remain runnable as a native Go process on Linux.

The first service bootstrap uses PostgreSQL through Go `database/sql` and the pgx driver. The tenant/store/station identity API is now implemented: one-time first-tenant bootstrap, private platform-operator tenant provisioning, tenant-scoped stores, account login/session, one-time station pairing and Ed25519 challenge authentication. This is an implementation baseline for the self-hosted service, not a managed database dependency. The media object-store implementation, reverse proxy, container runtime, VPS vendor, hosting region, domain registrar and certificate authority remain unselected. Booth OS credential-store integration, shop account UI, email verification/invitations, account recovery, station-key rotation, and real PostgreSQL-backed security/concurrency tests remain open.

## Security and operations requirements

- Bind the API to a private container/network interface behind the reverse proxy; never bind the database publicly.
- Enforce TLS for booth-to-service and guest-to-service traffic. Do not treat a reverse proxy as authorization; the Go API validates every station/account/grant scope.
- Use least-privilege service identities and filesystem permissions. Secrets must be injected at runtime or stored in a protected secret file; never commit them or place them in booth `store-config-v1.json`.
- Encrypt backups and restrict backup restore access. Test restore, not merely backup creation.
- Provide health/readiness checks, structured privacy-safe logs, bounded resource limits, graceful shutdown and migration rollback/recovery procedures.
- Keep database and object storage behind narrow interfaces. Do not introduce Redis, a message broker, microservices or a CDN in the first deployment without measured need.
- Document update, migration, backup, restore, incident, credential rotation and deletion procedures before public beta.

## Implementation sequence

1. **Implemented baseline:** self-hosted Go service process, environment configuration, loopback default, health/readiness, PostgreSQL connection and ordered migrations.
2. **Implemented API slice:** tenant bootstrap/private provisioning, account Argon2id login/session, tenant-scoped store management, one-time station pairing, Ed25519 proof-of-possession, short-lived station bearer tokens and immediate revocation checks. Unit tests cover cryptographic helpers, password policy, token properties, rate limiting and request parsing.
3. **Still required before enabling booths:** real PostgreSQL migration/transaction/concurrency/cross-tenant tests; Windows/Linux OS credential-store integration for booth private keys; shop account/pairing UI; station-key rotation/recovery and operational cleanup of expired sessions/challenges.
4. Add private filesystem/object storage adapter and upload integrity/idempotency.
5. Add guest download grants, shared-domain HTTPS routing, quotas, retention/deletion and operational tooling.
6. Add booth durable upload outbox and end-to-end outage/restart tests.

## Open decisions before deployment

- PostgreSQL supported version and production connection/backup tuning.
- Initial private object storage implementation and capacity/backup strategy.
- Reverse proxy and certificate automation.
- Linux deployment target, hosting region, domain and DNS control.
- Whether the first operator/account console is part of the Go service or a separate frontend served by it.

These choices may be made incrementally; none should introduce a managed cloud data dependency contrary to the accepted self-hosting boundary.

## PostgreSQL integration checkpoint (2026-12-19)

An opt-in integration test in `internal/cloudservice/postgres_integration_test.go` creates and removes its own schema in the disposable database supplied by `PHOTOBOOTH_TEST_POSTGRES_URL`. It verifies repeated migration, store-list and station-list tenant isolation, rollback of duplicate tenant provisioning, and concurrent one-time station pairing. It passed against PostgreSQL 16 in a temporary loopback-only Docker container on the owner's Raspberry Pi through an SSH tunnel. This is not complete security, deployment, backup/restore or production-version acceptance; other identity and failure scenarios remain to be tested. Never point the test at a production database.

A subsequent PostgreSQL 16 run also verified station sign-in, refusal to reuse a challenge, tenant-scoped revocation, immediate denial of an existing station session after revocation, and account logout. These checks do not replace broader operational and security acceptance.

The next integration checkpoint additionally verified concurrent one-time bootstrap, cross-tenant pairing rejection and account-session expiry, with three consecutive passes against PostgreSQL 16. Cloud feature work remains subject to the LAN acceptance boundary in the modular operation plan.

Enrollment lifecycle integration coverage also includes wrong poll secret or pairing code, pending/paired polling, expired paired polling, and expired pending enrollment rejection. Tests set expiry timestamps in the isolated test schema; they do not measure real elapsed-time expiry. Three consecutive PostgreSQL 16 runs passed.

### Synthetic logical backup/restore smoke

On PostgreSQL 16 in a disposable Raspberry Pi Docker container, repository migration SQL and synthetic tenant/store/station/account data were loaded into a source database. A custom-format `pg_dump -Fc` was restored with `pg_restore --exit-on-error` into a separate database in the same container. Migration records and each related row survived, and a foreign-key violation was rejected after restore. The temporary dump disappeared with the container. This does not validate encrypted backups, separate storage, database roles, service recovery, media, or a production disaster-recovery procedure; those remain open before public beta.

### Database interruption smoke

A local `cmd/cloud-service` process connected by SSH tunnel to a disposable PostgreSQL 16 container returned readiness 200 before a container pause, readiness 503 and liveness 200 during the pause, and readiness 200 after unpause without service restart. The two migration records remained present. No in-flight transaction, network partition, database crash, durable-volume recovery or production deployment was tested.

### Connection loss and volume recovery smoke

With a local cloud-service and a disposable PostgreSQL 16 container on Raspberry Pi, terminating its SSH tunnel changed readiness from 200 to 503 while health remained 200; recreating the tunnel recovered readiness without restarting the service. A subsequent SIGKILL of PostgreSQL caused readiness 503. A new container attached to the same dedicated Docker volume reported automatic database recovery, readiness returned to 200, and the migration records and a committed synthetic tenant/store remained. The test did not cover in-flight transactions, host power loss, damaged volumes or restore from an independent production backup. All test resources were removed.

### Interrupted transaction and separate-volume restore smoke

A disposable PostgreSQL 16 container was SIGKILLed while a synthetic insert was in an open transaction, confirmed waiting in `pg_sleep`. After restart, the committed fixture remained and the uncommitted fixture was absent. A subsequent custom-format logical dump was written to a distinct Docker volume. The source container and data volume were removed, and the dump was restored into a fresh container with the backup volume mounted read-only. Migration records and committed tenant/store data survived and a foreign-key violation was rejected. Both volumes were on the same Raspberry Pi, so this is not independent-host or disk failure, encrypted backup, role/privilege restoration, application retry or production disaster-recovery acceptance.

### Encrypted synthetic backup and role restore

A PostgreSQL 16 fixture was exported using a custom database dump and `pg_dumpall --roles-only --no-role-passwords`, each streamed into GnuPG symmetric AES-256 encryption using a temporary random test passphrase. Decrypting into a fresh PostgreSQL container restored the database and a test login role: SELECT on its granted table succeeded and INSERT was denied. This is a synthetic same-host smoke; role passwords, complete privileges, production encryption key management, independent backup storage and disaster recovery remain open. The cloud login handler now reports generic 503 for database query failure instead of treating it as invalid credentials; a manually repeated login succeeded after the database connection returned. Automatic retries and idempotency are not implemented by this check.
