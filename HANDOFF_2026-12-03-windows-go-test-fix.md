
## 2026-12-03 - GitHub Actions root Go test failure: Windows 8.3 path normalization

- Failing job: GitHub Actions run `46932266736`, job `143643921961`, workflow `Windows self-signed preview`, step `Run root Go tests`.
- Root cause: `InspectRecoveryRoot` compared `filepath.Abs(sessionsRoot)` directly with `CanonicalLocalStoragePath(sessionsRoot)`. On hosted Windows, the temp path from `os.TempDir()` used DOS 8.3 `RUNNER~1`, while `GetFinalPathNameByHandleW` returned the long `runneradmin` profile path. The mismatch was incorrectly treated as a symlink/junction redirect. This caused config recovery validation tests and downstream output/session/workflow tests to fail.
- Added cross-platform `NormalizeStoragePathNames` API. Windows uses `GetLongPathNameW` on the nearest existing ancestor, preserving missing child components and not following junctions; Linux/other platforms return cleaned absolute names without resolving links.
- `InspectRecoveryRoot` now normalizes both requested absolute root and canonical resolved root before equality comparison; junction resolution remains separately checked and rejected.
- `ValidateDistinctStorageRoots` also normalizes long/short names before comparing aliases.
- Added Windows regression test for an actual 8.3 alias path (uses a temporary `.cmd` fixture to avoid cmd quoting issues) and a test that a sessions-root junction remains rejected. Updated expected junction target comparison to use name normalization.
- Validation on ShinPc (Windows): `go test -count=1 ./...` PASS; Wails module `go test -count=1 ./...` PASS; targeted recovery 8.3 and junction tests PASS; existing config junction tests PASS; Linux amd64 cross-compile of config/session/output/workflow test binaries PASS; `git diff --check` PASS (line-ending conversion warnings only).
- Current branch `fix/windows-8dot3-storage-paths`, base commit `9a2af06`. Changes committed/pushed in the next checkpoint; wait for GitHub Actions PR run to confirm hosted runner.
