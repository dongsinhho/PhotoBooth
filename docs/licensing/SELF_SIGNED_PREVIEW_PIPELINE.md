# PhotoBooth self-signed preview pipeline (temporary)

**Purpose:** validate the Windows build, Authenticode signing, signature verification and artifact transfer while SignPath Foundation eligibility is pending.

## Workflow

GitHub Actions workflow: \`.github/workflows/windows-selfsigned-preview.yml\`

Triggers: push to main, pull request, and manual workflow dispatch.

The workflow runs on a GitHub-hosted Windows 2022 runner. It runs root and Wails Go tests, installs frontend dependencies with npm ci, installs Wails CLI v2.17.0, builds PhotoBooth from source, creates a self-signed portable Preview ZIP, verifies Authenticode and SHA-256, and uploads the ZIP/checksum as a 14-day Actions artifact.

Third-party actions are pinned to full commit SHAs for checkout, setup-go, setup-node and upload-artifact.

## Self-sign script

\`tools/release/windows/New-PhotoBoothSelfSignedPreview.ps1\`

The script:
1. Builds from source unless \`-SkipBuild\` is explicitly supplied.
2. Stages the executable, SMB helper and license notices.
3. Creates a temporary RSA-3072 Code Signing certificate in CurrentUser\\My.
4. Exports only the public .cer file; never exports a PFX/private key.
5. Does not modify Windows trust stores; the self-signed chain remains untrusted by design.
6. Signs \`PhotoBooth.exe\` and \`manage-smb-remote-admin.ps1\` with Authenticode SHA-256.
7. Verifies both Authenticode signatures, accepts only `Valid` or the exact untrusted-root `UnknownError`, and checks the signer thumbprint. Tampered content must report `HashMismatch`.
8. Writes build metadata, per-file SHA-256 sums and ZIP checksum.
9. Removes the certificate from CurrentUser stores and deletes staging files in \`finally\`.

The self-signed certificate is not added to the production publisher allowlist in \`Release.Common.ps1\`. The existing installer trust policy remains unchanged and does not trust this temporary certificate.

## Artifact

\`PhotoBooth-self-signed-preview-<version>-windows-amd64.zip\`

Contains the signed executable and helper, public CER, source/build metadata, SHA256SUMS.txt, README, and MIT/third-party license notices. The adjacent .sha256 checksums the ZIP. No private key/PFX is included.

## Local usage

\`\`\`powershell
.\\tools\\release\\windows\\New-PhotoBoothSelfSignedPreview.ps1 -Version 0.1.0-selfsigned.1 -OutputDirectory "$env:TEMP\\PhotoBooth-selfsigned-local"
\`\`\`

For an isolated signing smoke test without contacting a timestamp server:

\`\`\`powershell
.\\tools\\release\\windows\\New-PhotoBoothSelfSignedPreview.ps1 -Version 0.1.0-selfsigned.2 -OutputDirectory "$env:TEMP\\PhotoBooth-selfsigned-local2" -SkipBuild -TimestampServer ''
\`\`\`

Verify the ZIP checksum against the adjacent .sha256. Before trusting the public certificate, compare its thumbprint against the workflow run's \`SELF_SIGNED_CERT_THUMBPRINT\` and build metadata. If importing it locally for validation, import only into the current user's Root and TrustedPublisher stores, then remove it after testing.

## Trust limitations

- Self-signing is not a trusted commercial publisher identity.
- The public CER can verify the signing key identity but does not independently prove repository/workflow provenance; check the GitHub run, source commit and artifact provenance.
- SmartScreen may still warn.
- Do not install this certificate on customer/booth machines as a production trust anchor.
- This artifact is not a production installer or public release.
- The production package/installer pipeline was not changed to accept this certificate.
- When SignPath responds and accepts the project, replace this temporary workflow with the SignPath Trusted Build System/signing-request pipeline.

## Validation record

Local smoke on ShinPc (2026-12-03):
- Self-signed preview script with \`-SkipBuild -TimestampServer ''\`: PASS.
- Authenticode for PhotoBooth.exe and SMB helper: PASS with trust-store installation skipped; status `UnknownError` was limited to the untrusted-root message and signer thumbprints matched.
- Tamper regression: PASS; modifying signed helper content produced `HashMismatch`.
- Workflow artifact-verification PowerShell block: PASS locally, including certificate thumbprint, both signatures, SHA-256 sums and tamper test.
- Internal SHA256SUMS and ZIP sidecar: PASS.
- Temporary verification directory and CurrentUser\\My certificate cleanup: checked; Root/TrustedPublisher were not modified.
- GitHub Actions hosted runner execution is still pending push; local Windows validation does not replace hosted CI.
