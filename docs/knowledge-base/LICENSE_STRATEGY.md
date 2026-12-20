# Licensing Strategy

**Status:** MIT selected for PhotoBooth-owned code; third-party obligations and SignPath eligibility remain subject to review
**Supersedes:** Controlled-core licensing direction recorded 2026-10-25
**Last updated:** 2026-12-20
**Decision record:** [ADR 0037](../adr/0037-transition-to-open-source-and-signpath-foundation.md)

## Product and business model

PhotoBooth is software-only. The project does not sell cameras, computers, printers, cabinets, or bundled booth hardware.

The accepted direction is to release PhotoBooth as genuine Open Source under an OSI-approved license, and to apply for free code signing through SignPath Foundation.

The intended offer remains:
- The official application is free to use for commercial photobooth operations.
- Operators may self-install and self-operate without purchasing support.
- Optional paid services include setup, troubleshooting, training, camera/printer integration, migration, consulting, and custom engineering.
- Paid services must not restrict rights already granted by the project's open-source license.
- Optional paid frame/theme content or a future community store may have separate creator/content terms, provided they do not re-license or restrict the open-source core.

This file records current product intent and transition status; it is not final legal advice.

## Open-source license

The owner selected MIT for PhotoBooth-owned code, and the root [LICENSE](../../LICENSE) records that choice. Commercial use, modification and redistribution are allowed under its terms. MIT does not replace licenses or notices for third-party components and assets; see [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md). The SignPath Foundation application was declined due to insufficient public visibility; the project may reapply when broader recognition is established.

## Rights and consequences of the open-source transition

Under the selected OSI license, users will receive the rights specified by that license, including the ability to inspect, modify, and redistribute the covered source and derivative works. Commercial use is allowed by OSI-compliant open-source licenses.

The previous controlled-core restriction—requiring separate permission to modify core, distribute modified builds, or create derivative works—is superseded and must be removed from current product documentation and terms.

The project may continue to:
- Provide official supported builds and installation documentation.
- Sell optional support, training, setup, integration, and consulting.
- Maintain official branding/trademarks separately from the copyright license, subject to a clearly documented trademark policy.
- Offer separately licensed content only where the content is not part of the open-source codebase and rights are clearly described.

## Third-party code and asset audit

Before publishing the license:
- Audit every tracked source file, build script, workflow, vendored dependency, submodule, generated source and packaged binary.
- Verify all dependencies and included components are compatible with the selected OSI license and SignPath Foundation's no-proprietary-component condition.
- Preserve third-party license and copyright notices.
- Audit fonts, icons, images, screenshots, sample frame/theme assets, documentation illustrations and release payloads.
- Remove or replace non-compatible assets and binaries; do not assume a local development virtual environment or untracked node_modules is part of the project release.
- Generate a third-party notices/license inventory and ensure release packaging includes required notices.

## SignPath Foundation conditions

SignPath Foundation's current public terms require:
- An OSI-approved license for all components without commercial dual licensing.
- No proprietary/non-open-source code (except permitted system libraries).
- An actively maintained project, already released in the form to be signed, with functionality described on a download page.
- The signing team to own/develop/maintain the repository and sign its own source-built binaries.
- MFA, defined author/reviewer/approver roles, a public Code signing policy and privacy statement.
- Verifiable GitHub-hosted build provenance, trusted build configuration and manual approval for every release.

The SignPath Foundation certificate is issued to SignPath Foundation; the Windows publisher identity will be SignPath Foundation, not the maintainer's personal name. SignPath holds the private key in its HSM. Project acceptance is not guaranteed.

## Migration gates

1. Owner selects the exact OSI license: MIT selected and root LICENSE published.
2. Complete source/dependency/asset license audit and resolve incompatible items.
3. Add the root license and required third-party notices.
4. Update README, PRD, product brief, ADRs and public project pages to remove controlled-core restrictions.
5. Publish a real release/download page and public Code signing policy.
6. Establish MFA and author/reviewer/approver roles; configure GitHub rules/review.
7. Apply to SignPath Foundation and wait for acceptance: application declined for insufficient public visibility; reapplication is possible after broader recognition.
8. Implement the GitHub Trusted Build System workflow using the supported SignPath action, with manual release approval.
9. Verify signature, origin metadata, installer behavior and Windows warnings before public release.

## References

- Open Source Definition: https://opensource.org/osd
- SignPath Foundation terms: https://signpath.org/terms
- SignPath GitHub trusted build: https://docs.signpath.io/trusted-build-systems/github
