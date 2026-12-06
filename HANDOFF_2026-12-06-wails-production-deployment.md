# HANDOFF 2026-12-06 — Wails production deployment

## Branch / worktree

- Local worktree: \`/home/hndsinh/PhotoBooth-production\` (WSL Ubuntu ext4).
- Current local branch: \`fix/linux-deb-portable-checksum\`, based on \`origin/main\` = \`b2705feabaf3f46fcc8759ce77159d97c40e8474\` (PR #5 merge).
- Local commit: \`666b06ca7a399bf16e9bfd0c5445abfb0eefc100\` (\`fix-linux-deb-checksum-relocatable\`).
- PR branch \`fix/linux-deb-portable-checksum\` was created on GitHub. Its files were updated through the repository API because WSL HTTPS Git push could not obtain credentials (\`fatal: unable to get password from user\`). The API-generated remote commits therefore do not have the same SHA as the local commit; do not assume a normal push/pull relationship until reconciled.
- The original \`feat/wails-production-deployment\` branch was merged by PR #5 on 2026-12-06. Do not continue development on that merged branch.
- The primary Windows worktree remains separate and contains unrelated uncommitted local work; do not reset, clean, or copy this branch over it. The temporary detached Windows validation worktree at C:\Users\sinhv\PhotoBooth-Wails-Deployment was removed after validation.

## Product decision

The product owner explicitly selected **Wails v2.17.1** as the production desktop UI for both initial platforms:

- Windows 11 x64
- Ubuntu 24.04 LTS amd64

Do not start another UI implementation unless the product owner explicitly reopens the decision. Keep one shared Wails frontend/application shell and platform-specific camera, startup, packaging and printer adapters.

The former \`tools/ui-spike/wails-v2\` module has been promoted to \`apps/desktop-player\`. The Wails module is pinned to Go 1.26.0 or newer; the root Go core remains on Go 1.24.8.

## Implemented in this branch

### Wails application promotion

- Moved the complete Wails module, frontend, generated bindings, build assets, tests and acceptance scripts to \`apps/desktop-player\`.
- Updated active launcher, release, workflow, camera-poc and knowledge-base references.
- Updated Wails dependency and CLI to v2.17.1.
- Updated app/output identity to PhotoBooth.
- Refreshed Wails upstream default app icon assets to the pinned dependency version.
- Updated Windows and Linux third-party license manifests/notices against their platform-specific dependency graphs.
- Kept the root Go core separate from the Wails Go 1.26 toolchain.

### Kiosk behavior and boundary

- Normal app launch defaults to fullscreen Customer Mode.
- Guest Escape/F11 actions cannot leave fullscreen; leaving fullscreen and exiting require authenticated Operator Mode.
- First Operator access creates the station PIN; subsequent access requires the PIN.
- \`-Windowed\` is only an explicit developer/diagnostic opt-out.
- This is **application-level kiosk behavior**, not OS shell lockdown. The initial deployment assumes an interactive OS login. Windows Assigned Access/Shell Launcher, forced OS auto-login and a root/system GUI service are not part of this implementation.

### Linux packaging

- Added \`tools/release/linux/build-photobooth-deb.sh\`.
- Derives runtime dependencies from the actual ELF using \`dpkg-shlibdeps\`; CI builds the package on \`ubuntu-24.04\` so package dependency names match the Ubuntu 24.04 target.
- Adds a desktop entry, icon, launcher, Linux third-party license bundle and quickstart.
- Added \`photobooth-autostart enable|disable\` for the current interactive user's XDG autostart entry.
- Package installation does not create a system service, enable startup for all accounts, run the GUI as root or remove user data.
- User settings, operator credentials, frames, sessions and photos remain under the user's PhotoBooth data directory.
- Added a Linux license-manifest verifier and Debian package smoke test.
- Follow-up fix: .deb checksum sidecars now record only the package basename, so the checksum is portable after downloading/extracting the artifact elsewhere. The package smoke test checks the sidecar content and verifies it after copying both files into a different directory.

### Windows package pipeline

- Updated Windows package paths, Wails version metadata and license notices.
- Updated ZIP validator for the current seven-entry release package with license notices, while retaining compatibility with older three/four-entry package shapes.
- Added NSIS 3.13.0 setup and an unsigned internal installer preview artifact to the Windows workflow.
- The 2026-12-06 Windows CI run successfully compiled the NSIS installer preview and uploaded it with the internal-alpha ZIP and checksums. The NSIS Setup.exe remains unsigned and is not a trusted production installer.
- A separate self-signed preview ZIP was also generated. CI verified Authenticode signatures, certificate thumbprint, ZIP/file checksums and tamper detection for the signed files. Its certificate is self-issued and explicitly records \`production_trust=false\`; it is for internal testing only.
- Publisher signing and clean-machine install/upgrade/rollback/uninstall acceptance remain separate gates.

### Documentation

- Updated ADR 0034, Roadmap, Product Plan, System Architecture, root README, Windows quickstart and Linux production quickstart.
- Added \`docs/QUICKSTART_LINUX.md\`.
- Updated this handoff after PR #5 merge, post-merge CI and artifact inspection.

## Validation completed locally

| Validation | Result | Environment / note |
|---|---|---|
| Root \`go test -count=1 ./...\` | PASS | WSL Ubuntu, Go 1.24.8 |
| Wails module \`go test -count=1 -tags webkit2_41 ./...\` | PASS | WSL Ubuntu, Go 1.26.10 |
| Wails module \`go vet -tags webkit2_41 ./...\` | PASS | WSL Ubuntu, Go 1.26.10 |
| Frontend \`npm ci && npm run build\` | PASS | WSL frontend build |
| Wails Linux amd64 build | PASS | CLI v2.17.1; ELF x86-64; \`ldd\` no missing libraries |
| Wails Windows amd64 cross-build | PASS | WSL Go cross-build; PE executable produced |
| Native Wails Windows amd64 build | PASS | Windows 11 development host; Go 1.26.0 auto-selected; Wails CLI v2.17.1 |
| Windows release ZIP/package smoke | PASS | Versioned internal-alpha ZIP created; third-party notices install/tamper smoke passed |
| NSIS bootstrapper compile | PASS | GitHub Actions Windows 2022 runner installed pinned NSIS 3.13.0 and compiled unsigned installer preview (run 47621952426) |
| Linux third-party manifest audit | PASS | 10 modules; exact versions and notices |
| Debian package content/checksum smoke | PASS | WSL Ubuntu 26.04; relative checksum sidecar verified after copying the .deb and sidecar to a different directory |
| Linux XDG autostart helper tests | PASS | install/update/remove/unowned-entry protection |
| Workflow YAML parse | PASS | PyYAML |
| Inline Windows PowerShell workflow syntax parse | PASS | PowerShell parser |
| Git diff whitespace check | PASS | No whitespace errors |

**Important Ubuntu version distinction:** WSL is Ubuntu 26.04. Its package smoke produces \`t64\` dependency names. Such a WSL-built .deb is smoke evidence only and is not a valid Ubuntu 24.04 package candidate. The Linux GitHub Actions workflow builds the actual candidate on \`ubuntu-24.04\`.

## Post-merge CI and artifact verification (2026-12-06)

- PR #5 merged as commit \`b2705feabaf3f46fcc8759ce77159d97c40e8474\`.
- Linux workflow [run 47621952436](https://github.com/dongsinhho/PhotoBooth/actions/runs/47621952436): PASS on \`ubuntu-24.04\`; root Go tests, frontend build, Wails tests, license-manifest audit, Linux amd64 build, ELF/runtime checks, .deb build/smoke and portable archive upload all succeeded.
- Windows workflow [run 47621952426](https://github.com/dongsinhho/PhotoBooth/actions/runs/47621952426): PASS on \`windows-2022\`; pinned NSIS 3.13.0 setup, Go/frontend/Wails tests, native Windows build, third-party-notice smoke, unsigned NSIS preview build, self-signed preview and signature/checksum/tamper verification all succeeded.
- Linux artifact: \`PhotoBooth-linux-amd64-ubuntu-24.04\`, artifact ID \`15976430437\`, includes \`photobooth_0.1.0-preview-11_amd64.deb\` and portable evaluation archive. Package metadata reports \`Architecture: amd64\` and dependencies derived by \`dpkg-shlibdeps\`.
- **Checksum defect:** the .deb checksum sidecar in artifact \`15976430437\` contains the GitHub runner's absolute path, so it cannot verify after download elsewhere. The package bytes and metadata are intact, but do not redistribute this artifact as a ready-to-verify package candidate. The follow-up branch fixes this and local WSL smoke now passes; regenerated CI artifact remains required.
- Windows installer artifact: \`PhotoBooth-windows-installer-preview\`, artifact ID \`15975753598\`; includes \`PhotoBooth-0.1.0-selfsigned.0-Setup.exe\` (unsigned) and internal-alpha ZIP, both with SHA-256 sidecars. Both checksums were verified locally.
- Windows signed-preview artifact: \`PhotoBooth-self-signed-preview-windows-amd64\`, artifact ID \`15975464669\`; outer ZIP checksum and all eight entries in \`SHA256SUMS.txt\` were verified. Certificate subject is \`CN=PhotoBooth Self-Signed Preview, O=PhotoBooth Project\`; \`production_trust=false\`, with no timestamp server. Not suitable as a trusted production release.
- All three artifacts expire at approximately 2026-12-20 07:17 UTC.

## Still pending

1. Complete the checksum portability follow-up PR and verify the newly generated Ubuntu 24.04 .deb checksum sidecar after artifact download.
2. Validate the Windows package ZIP and NSIS installer on a disposable Windows environment, including clean install, upgrade, rollback, uninstall and data preservation. CI compilation and checksum verification do not replace installer acceptance.
3. Native Ubuntu 24.04 GUI login, fullscreen/touchscreen, Logitech B525 V4L2 preview/capture and unplug/replug recovery.
4. Windows 11 / 8 GiB and native Ubuntu 24.04 / 4 GiB resource/performance acceptance.
5. Physical printer acceptance on the selected printer/media.
6. Full-day/overnight kiosk soak and power-loss/restart acceptance.
7. Genuine publisher signing and trusted production release/update pipeline. Self-signed/unsigned Preview is not production-trusted signing.

## Filter / frame capability audit

- Dynamic photo filters (grayscale, sepia, brightness, contrast, saturation, LUT) are **not implemented**.
- Frame JSON selection and .pbframe package activation are implemented for future capture sessions.
- Transparent PNG/JPEG decorative frame overlays are **not composited** onto final photos.
- The existing renderer is a frame-layout compositor, not a general photo-effects engine. Track a separate Photo Effects Engine scope.

## Next steps

1. Confirm the GitHub follow-up branch/PR CI result for the relative .deb checksum change; do not merge without explicit approval.
2. Validate Windows installer clean install/upgrade/rollback/uninstall on a disposable Windows environment.
3. Perform native Windows 11 and Ubuntu 24.04 target-hardware acceptance, including camera, printer, RAM and kiosk soak.
4. Complete genuine publisher signing and a trusted production release/update path before calling deployment production-ready.
