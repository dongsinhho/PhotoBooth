# PhotoBooth compatibility patch

Upstream: https://github.com/Kirizu-Official/windows-camera-go
Pinned upstream module: v0.2.0
Upstream license: MIT; see LICENSE in this directory.

## Why this copy exists

The upstream v0.2.0 source contains `import "C"` in `windows/mf/IMFMediaBuffer.go` and `windows/mf/mf.go`. The first uses `C.GoBytes`; as a result, that source does not build with `CGO_ENABLED=0` and fails when its CGo-only file is excluded, despite the upstream README stating that CGO is not required.

## Local compatibility change

- Removed the unused `import "C"` in `windows/mf/mf.go`.
- Replaced `C.GoBytes` in `windows/mf/IMFMediaBuffer.go` with an immediate Go-owned copy from an `unsafe.Slice` while the native Media Foundation buffer remains locked.
- Fixed COM/native resource ownership discovered during repeated same-process webcam sessions:
  - Release all enumerated `IMFActivate` objects except the selected device, including when metadata enumeration fails and after later devices have been visited.
  - Release temporary `IMFAttributes` and `IMFMediaTypeHandler` objects on success and error paths.
  - Free the `CoTaskMemAlloc` pointer array returned by `MFEnumDeviceSources` with `CoTaskMemFree` after copying its interface pointers.
  - Call `MFShutdown` before `CoUninitialize`, then release the `Mf.dll`, `Mfplat.dll`, `Mfreadwrite.dll`, and `Ole32.dll` handles.
- Remove an unconditional debug `fmt.Println` from `IAMCameraControl.GetRange` so read-only control inspection can emit a clean JSON report.
- Treat non-`S_OK` results from `IAMCameraControl.Set` and `IAMVideoProcAmp.Set` as errors. The prior code swallowed `ERROR_NOT_FOUND` and could make a rejected camera-control write look successful; the patched result helper has regression tests for `S_OK`, `ERROR_NOT_FOUND`, `E_FAIL` and `S_FALSE`.
- Distinguish a genuinely empty `MFEnumDeviceSources` result from activation sources whose friendly-name/symbolic-link metadata cannot be read. If every enumerated source fails metadata extraction, `EnumDevice` now returns a contextual error (including source indexes and the native metadata errors) instead of silently returning an empty list. Regression tests cover this distinction.
- These changes preserve the camera/provider API but do change native resource lifecycle behavior; validate them on Windows hardware before updating this vendored copy.

This is a narrow compatibility patch, not a claim that the upstream library is production-grade. Upstream itself warns that it is under development and may be unstable. Keep the adapter isolated behind `camera.Provider`, preserve this license/notice, run the Windows hardware tests before updating the pinned copy, and do not rely on undocumented behavior without regression coverage.

- Corrected the local COM IUnknown::Release wrappers for IMFMediaType and IMFMediaSource: the native method returns a reference count (ULONG), not an HRESULT; non-zero counts must not be reported as cleanup errors. Kept the Go Release() error signature for compatibility and now return nil after invoking the native release.
- Treat MF_E_SHUTDOWN (0xC00D3E85) from IMFMediaSource::Shutdown as an idempotent already-shutdown state while still releasing the COM source reference. Other shutdown errors remain reportable.
- Added a regression test proving the source reference is released and MF_E_SHUTDOWN is treated as successful idempotent cleanup. Physical Logitech B525 open/preview/still/close/reopen smoke passed three consecutive cycles with no cleanup warnings after this fix.
