# HANDOFF 2026-12-06 — Wails production deployment

## Branch / worktree

- Branch: `feat/wails-production-deployment`
- Base at implementation start: `origin/main` = `116f37664538167bb839585cbfb511bfea3f370e` (PR #4 merge)
- Worktree: `/home/hndsinh/PhotoBooth-production` (WSL Ubuntu ext4)
- Implementation is committed locally on this feature branch; push/PR state must be confirmed from GitHub before continuing. It has not been merged.
- The primary Windows worktree remains separate and contains unrelated uncommitted local work; do not reset, clean, or copy this branch over it. A temporary detached Windows validation worktree was created at C:\Users\sinhv\PhotoBooth-Wails-Deployment and removed after validation.

## Product decision

The product owner explicitly selected **Wails v2.17.1** as the production desktop UI for both initial platforms:

- Windows 11 x64
- Ubuntu 24.04 LTS amd64

Do not start another UI implementation unless the product owner explicitly reopens the decision. Keep one shared Wails frontend/application shell and platform-specific camera, startup, packaging and printer adapters.

The former `tools/ui-spike/wails-v2` module has been promoted to `apps/desktop-player`. The Wails module is pinned to Go 1.26.0 or newer; the root Go core remains on Go 1.24.8.

## Implemented in this branch

### Wails application promotion

- Moved the complete Wails module, frontend, generated bindings, build assets, tests and acceptance scripts to `apps/desktop-player`.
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
- `-Windowed` is only an explicit developer/diagnostic opt-out.
- This is **application-level kiosk behavior**, not OS shell lockdown. The initial deployment assumes an interactive OS login. Windows Assigned Access/Shell Launcher, forced OS auto-login and a root/system GUI service are not part of this implementation.

### Linux packaging

- Added `tools/release/linux/build-photobooth-deb.sh`.
- Derives runtime dependencies from the actual ELF using `dpkg-shlibdeps`; CI builds the package on `ubuntu-24.04` so package dependency names match the Ubuntu 24.04 target.
- Adds a desktop entry, icon, launcher, Linux third-party license bundle and quickstart.
- Added `photobooth-autostart enable|disable` for the current interactive user's XDG autostart entry.
- Package installation does not create a system service, enable startup for all accounts, run the GUI as root or remove user data.
- User settings, operator credentials, frames, sessions and photos remain under the user's PhotoBooth data directory.
- Added a Linux license-manifest verifier and Debian package smoke test.

### Windows package pipeline

- Updated Windows package paths, Wails version metadata and license notices.
- Updated ZIP validator for the current seven-entry release package with license notices, while retaining compatibility with older three/four-entry package shapes.
- Added NSIS 3.13.0 setup and an unsigned internal installer preview artifact to the Windows workflow.
- The NSIS artifact is an unsigned internal Preview, not a trusted production release. The Windows native Wails build, versioned release ZIP and third-party-notice install/tamper smoke pass locally. The temporary WSL-created Windows worktree emitted a non-fatal Git source-metadata warning because its .git pointer used a WSL path; the package and notice validation passed. NSIS compile remains for CI. Publisher signing and clean-machine install acceptance remain separate gates.

### Documentation

- Updated ADR 0034, Roadmap, Product Plan, System Architecture, root README, Windows quickstart and Linux production quickstart.
- Added `docs/QUICKSTART_LINUX.md`.
- Added this handoff as the current checkpoint.

## Validation completed locally

| Validation | Result | Environment / note |
|---|---|---|
| Root `go test -count=1 ./...` | PASS | WSL Ubuntu, Go 1.24.8 |
| Wails module `go test -count=1 -tags webkit2_41 ./...` | PASS | WSL Ubuntu, Go 1.26.10 |
| Wails module `go vet -tags webkit2_41 ./...` | PASS | WSL Ubuntu, Go 1.26.10 |
| Frontend `npm ci && npm run build` | PASS | WSL frontend build |
| Wails Linux amd64 build | PASS | CLI v2.17.1; ELF x86-64; `ldd` no missing libraries |
| Wails Windows amd64 cross-build | PASS | WSL Go cross-build; PE executable produced |
| Native Wails Windows amd64 build | PASS | Windows 11 development host; Go 1.26.0 auto-selected; Wails CLI v2.17.1 |
| Windows release ZIP/package smoke | PASS | Versioned internal-alpha ZIP created; third-party notices install/tamper smoke passed |
| NSIS bootstrapper compile | PENDING | NSIS is not installed on the local host; Windows CI installs pinned NSIS 3.13.0 and compiles the unsigned preview |
| Linux third-party manifest audit | PASS | 10 modules; exact versions and notices |
| Debian package content/checksum smoke | PASS | WSL Ubuntu 26.04 |
| Linux XDG autostart helper tests | PASS | install/update/remove/unowned-entry protection |
| Workflow YAML parse | PASS | PyYAML |
| Inline Windows PowerShell workflow syntax parse | PASS | PowerShell parser |
| Git diff whitespace check | PASS | No whitespace errors |

**Important Ubuntu version distinction:** WSL is Ubuntu 26.04. Its package smoke produced `t64` dependency names. That artifact is not a valid Ubuntu 24.04 package candidate and must not be installed on the target. The Linux GitHub Actions workflow builds the actual candidate on `ubuntu-24.04`.

## Still pending

1. Run GitHub Actions after pushing this branch. Linux workflow should produce a .deb and portable evaluation archive; Windows workflow should compile the unsigned NSIS installer preview.
2. Validate the Windows package ZIP and NSIS installer from a Windows worktree/runner, including clean install, upgrade, rollback, uninstall and data preservation.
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

1. Finish Windows installer/package validation from a Windows worktree.
2. Review the branch diff for accidental line-ending or historical-handoff edits.
3. Commit, push and open a PR against `main`; do not merge without explicit approval.
4. Wait for Linux Ubuntu 24.04 package CI and Windows NSIS preview CI.
5. After CI passes, perform native target-hardware acceptance before calling deployment production-ready.
