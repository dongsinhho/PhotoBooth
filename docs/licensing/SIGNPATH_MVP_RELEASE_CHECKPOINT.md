# SignPath MVP release checkpoint

Status: preparation; no SignPath-signed artifact or production release has been verified.

On 2026-12-20 the owner provided SignPath's written response: the modified source-only camera dependency is not necessarily disqualifying, subject to transparency, licensing, verifiable builds and review. SignPath invited an application; this is not project approval. The signed-in account has no SignPath organization or PhotoBooth project. Never place API tokens or private keys in this repository, issue text, logs or release artifacts.

## Integration facts and blockers

- The current Windows workflow produces an unsigned internal installer and a separate self-signed preview ZIP. Neither is a SignPath-signed production installer.
- `New-PhotoBoothWindowsPackage.ps1` signs the executable, SMB helper and manifest envelope with a locally accessible certificate. `Release.Common.ps1` rejects production signatures until the trusted publisher thumbprint is explicitly pinned. SignPath signs remotely; this path therefore needs an intentional signing and verification integration, not just an outer installer signature.
- GitHub Actions needs the SignPath GitHub trusted-build connection, an authorized submitter token in GitHub Secrets, project and policy identifiers, an artifact configuration matching the precise staged payload, and an approved signer certificate identity. Check the actual SignPath project rather than inventing these values.
- Build only reviewed source on GitHub-hosted runners. Upload the unsigned inputs as a GitHub Actions artifact and submit that artifact to SignPath with origin verification and the configured approval policy. Validate returned signatures, timestamps, contents and hashes; regenerate manifests/checksums in the correct order so signatures do not invalidate embedded hashes. Sign and validate the final installer after its signed payload is embedded. Verify the installer and its installed executable/helper/manifest on a clean test machine.
- Do not weaken the existing manifest, payload, signature, publisher, or no-overwrite checks to make a preview install. Define how certificate rotation is reviewed before changing trust pins.

## Pilot release boundary

- Confirm the exact Windows version, camera, lighting and booth hardware, installer lifecycle, data preservation, local save, recovery and operator workflow on the actual pilot configuration. LAN, printer, physical media and native Ubuntu acceptance retain their independent documented gates.
- Record known limitations and support/recovery instructions for pilot customers. Preserve local-only default and do not claim broad camera or printer support, production signing, or universal SmartScreen reputation without evidence.
- Inspect the exact release commit and successful CI runs, perform the configured reviewer/approver steps, and verify the signed artifact on a clean machine before publishing a customer-facing release.

References: [SignPath GitHub trusted builds](https://docs.signpath.io/trusted-build-systems/github), [SignPath Foundation terms](https://signpath.org/terms), [code signing policy](../CODE_SIGNING_POLICY.md), [latest handoff](../../HANDOFF_LATEST.md).
