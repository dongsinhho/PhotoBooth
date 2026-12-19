# SignPath Foundation application preparation

Status: draft; not submitted. Verify every field against the current application form and the release actually published before sending.

- Project: PhotoBooth
- Repository and source: https://github.com/dongsinhho/PhotoBooth
- License: MIT for PhotoBooth-owned code; third-party licenses and notices are maintained separately.
- Description: Open-source photobooth software for operators and DIY booth builders. The Windows desktop application supports camera capture, local photo editing with configurable frames and filters, and local JPEG saving. Optional LAN delivery is under acceptance; cloud delivery and payment are not yet available for customers. Support claims are limited to tested hardware and configurations.
- Build system: GitHub Actions using GitHub-hosted runners. Existing Windows artifacts are unsigned or self-signed previews, not SignPath-signed binaries.
- Homepage and download URL: not yet established as a published customer download at this checkpoint. Provide the actual release page after its contents and intended audience are approved and verified.
- Maintainer contact/name and any required personal details: to be supplied by the owner directly; do not invent them or commit credentials.
- Camera dependency: PhotoBooth includes a modified, MIT-licensed `windows-camera-go` source dependency in `third_party/windows-camera-go` and compiles it into its own executable. Modification notes and upstream attribution are in that directory. SignPath's written response says the lack of upstream signed binaries is not necessarily disqualifying for this source-only case, subject to public modifications, appropriate licensing, verifiable builds and their review. It is not approval of the application.

Before submitting: confirm the actual application requirements and acceptance of Foundation terms with the owner; check release and download-page prerequisites, roles/MFA, source and license notices, and inspect every submitted answer. Do not submit an application that suggests a signed release, established production acceptance, or existing SignPath organization when none has been verified.
