# PhotoBooth

PhotoBooth is free, open-source software for DIY photobooths and booth operators. Capture photos, choose a frame and filter, preview the result, and save it locally. Commercial use is free, and paid support is optional.

[Website and user guide](https://dongsinhho.github.io/PhotoBooth/) ? [Download Windows preview](https://github.com/dongsinhho/PhotoBooth/releases/tag/v0.1.0-preview.2) ? [H??ng d?n ti?ng Vi?t](docs/HUONG_DAN_DUNG_THU.md) ? [Report an issue](https://github.com/dongsinhho/PhotoBooth/issues/new/choose)

## Try the Windows preview

The current release is an **early, unsigned preview** for Windows 11 x64. Windows may show a security warning. Use a test computer and test photos; do not rely on this version for an important event. A Logitech B525 has been tested on one Windows 11 setup; other cameras and drivers need separate testing.

**Before installing:** the installer requests administrator approval for a first-install SMB change that can disable Windows file sharing and other SMB-dependent services across the computer. Read the prompt and do not proceed if that change is unsuitable. Uninstalling does not necessarily restore the previous SMB settings.

Download the installer and its SHA-256 file from the [release page](https://github.com/dongsinhho/PhotoBooth/releases/tag/v0.1.0-preview.2). The [Vietnamese preview guide](docs/HUONG_DAN_DUNG_THU.md) explains installation, checksum verification, testing and feedback. The [website](https://dongsinhho.github.io/PhotoBooth/) includes guest and operator instructions.

New profiles include five frame layouts and ten filter presets plus Original. Photos stay on the computer by default. Physical printer compatibility, broad hardware support and the cloud and payment guest flows are not yet verified for this preview.

## Build from source

On Windows, install Go, Node.js/npm, WebView2 Runtime and Wails CLI v2.17.1, then run from the repository root:

```powershell
.\run-photobooth.ps1
```

The desktop module requires Go 1.26.0 or newer; the root Go module uses Go 1.24.8. See the [Windows development quickstart](docs/QUICKSTART_WINDOWS.md) and [desktop player README](apps/desktop-player/README.md) for build options and tests. The [Ubuntu guide](docs/QUICKSTART_LINUX.md) covers the target package; native hardware acceptance remains pending.

## Documentation

- [Troubleshooting on Windows](docs/troubleshooting/WINDOWS_TROUBLESHOOTING.md) and [compatibility report template](docs/COMPATIBILITY_REPORT_TEMPLATE.md).
- [Frame packages](docs/knowledge-base/FRAME_PACKAGE_FORMAT.md), [local data retention](docs/knowledge-base/LOCAL_DATA_RETENTION.md) and [session recovery](docs/knowledge-base/SESSION_CRASH_RECOVERY.md).
- [Camera compatibility and test evidence](docs/knowledge-base/CAMERA_COMPATIBILITY_MATRIX.md).
- [Knowledge base](docs/knowledge-base/README.md) and [current engineering handoff](HANDOFF_LATEST.md).

## License and signing

PhotoBooth-owned code is licensed under [MIT](LICENSE). Third-party components retain their own licenses; see [third-party notices](THIRD_PARTY_NOTICES.md).

The SignPath Foundation application was declined for insufficient public visibility. The Windows preview is not signed by SignPath. See the [code signing policy](docs/CODE_SIGNING_POLICY.md).
