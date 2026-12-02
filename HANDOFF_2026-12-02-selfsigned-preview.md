# PhotoBooth handoff - self-signed preview CI

## Current checkpoint (2026-12-02)

- Product owner sent the SignPath eligibility inquiry; response pending.
- Implemented \`.github/workflows/windows-selfsigned-preview.yml\`: GitHub Actions on Windows 2022, pinned action SHAs, root/Wails tests, npm ci, Wails CLI v2.17.0 install, source build, self-sign portable preview, signature/hash verification, 14-day artifact upload.
- Implemented \`tools/release/windows/New-PhotoBoothSelfSignedPreview.ps1\`.
- Added \`docs/licensing/SELF_SIGNED_PREVIEW_PIPELINE.md\`.
- Local smoke succeeded with \`-SkipBuild -TimestampServer ''\`: signed PhotoBooth.exe and SMB helper; generated public CER, build metadata, SHA sums and ZIP checksum. Authenticode and SHA sums verified after temporarily trusting the test certificate in CurrentUser stores.
- Self-signed certificate was removed from CurrentUser My, Root and TrustedPublisher after verification. Temporary staging/verification cleanup was checked. ZIP and checksum remain in \`%TEMP%\\PhotoBooth-selfsigned-local2\`.
- No private key/PFX is exported. Self-signed certificate is not pinned in Release.Common.ps1; production installer trust remains unchanged.
- GitHub Actions has not run yet; workflow is not pushed.

## Next actions

1. Validate workflow YAML/action syntax with GitHub's parser or a local workflow linter.
2. Fix runner-specific issues on the first workflow run.
3. After CI passes, run workflow_dispatch to produce the self-signed artifact.
4. When SignPath responds, replace this temporary workflow with the approved SignPath Trusted Build System/signing request; do not use self-sign as production trust.
