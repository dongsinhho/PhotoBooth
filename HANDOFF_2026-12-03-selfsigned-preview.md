# PhotoBooth handoff - self-signed preview trust-store hang fix

## Current checkpoint (2026-12-03)

- Branch: `fix/windows-8dot3-storage-paths`; base checkpoint before this work was `9fb043f`.
- GitHub Actions run `47048382717`, job `144053766578`, previously hung at `Import-Certificate` into `Cert:\CurrentUser\Root` after certificate creation/export had passed.
- Reproduced the hang locally on ShinPc with both `Import-Certificate` and `certutil -user -addstore Root`; do not use either command in the CI path.
- Updated `tools/release/windows/New-PhotoBoothSelfSignedPreview.ps1` to skip trust-store installation. The temporary certificate remains only in `CurrentUser\My` for signing and is removed in `finally`.
- Authenticode signing/verifying on the untrusted self-signed root reports `UnknownError` with the explicit message that the chain terminates at an untrusted root. The script accepts only `Valid` or this exact untrusted-root condition, and still requires the signer certificate thumbprint to match the generated certificate.
- Updated `.github/workflows/windows-selfsigned-preview.yml` to verify both signed files without installing trust, verify the signer thumbprint and all payload SHA-256 sums, and run a tamper regression that must return `HashMismatch`.
- Updated `docs/licensing/SELF_SIGNED_PREVIEW_PIPELINE.md` with the trust-free verification behavior and current validation record.

## Local validation (ShinPc, 2026-12-03)

- PowerShell parser for preview script: PASS.
- `git diff --check`: PASS.
- Self-signed package run with `-SkipBuild -TimestampServer ''`: PASS; both files signed, ZIP and sidecar checksum produced.
- Extracted artifact verification: PASS; both signatures returned expected untrusted-root `UnknownError`, signer thumbprints matched, payload SHA-256 sums matched.
- Tamper regression: PASS; modified signed helper content returned `HashMismatch`.
- Extracted workflow verification PowerShell block: PASS, including ZIP checksum, certificate thumbprint, Authenticode checks, tamper check and payload checksums.
- No Root/TrustedPublisher certificate-store import is used. No signing private key/PFX is exported.
- Hosted GitHub Actions rerun has not yet been performed. Do not merge PR #1 until the hosted workflow passes.

## Next actions

1. Review the final diff and commit/push the two release pipeline files plus this handoff and documentation update.
2. Inspect the new GitHub Actions run; confirm the package step passes the 10-minute timeout, verification passes, and artifact upload succeeds.
3. If hosted CI fails, use the new step logs to address the actual failure. Do not weaken signature/hash checks to force a green result.
4. When SignPath Foundation responds, move production signing to its approved Trusted Build System; self-signed preview remains internal/testing only.