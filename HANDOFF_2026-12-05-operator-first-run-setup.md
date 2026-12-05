# HANDOFF 2026-12-05 - Operator first-run PIN setup

## User-facing behavior

- The guest screen remains in Customer Mode on every application start.
- The existing hidden five-tap gesture on the PB mark remains the only entry point.
- After the gesture, the UI asks the backend whether the station needs its first PIN.
- On a fresh station, show Create operator PIN; the operator enters an 8-digit PIN twice. The UI confirms the two entries match before submitting.
- Successful first-time setup stores the PIN verifier and immediately authenticates the operator, then opens Operator Settings.
- On configured stations, the existing Enter station PIN flow remains unchanged.
- Cancel clears both PIN entries and returns to Customer Mode.
- The existing Change PIN and OS-account recovery CLI remain available.

## Security and backend

- Added `OperatorSetupRequired` as a status-only Wails binding, called only after the hidden gesture. It grants no authorization.
- Added `SetupOperatorPIN`, serialized with camera/session lifecycle operations. It refuses active guest workflows, releases camera preview before setup, requires `setup_required`, and relies on the credential store's exclusive create to prevent overwriting an existing PIN.
- After creating the PIN, backend authenticates it immediately. The credential remains Argon2id salted verifier; PIN plaintext is not persisted.
- Existing Wails authorization guards remain authoritative; knowing or invoking the setup status binding does not unlock settings.

## Validation

- Root `go test -count=1 ./...`: PASS (WSL Ubuntu).
- Wails module `go test -count=1 -tags webkit2_41 ./...`: PASS (WSL Ubuntu).
- Wails Linux amd64 build: PASS; generated bindings and frontend compile succeeded.
- Frontend `npm ci` and `npm run build`: PASS.
- Manual touchscreen/UI acceptance on an actual booth has not yet been performed.

## Git

- Branch: `feat/operator-first-run-setup` from `origin/main` at `6292d1f74adb549859f986347c630adafcde623b`.
- Not merged. Review and CI required before merge.
