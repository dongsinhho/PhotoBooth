[CmdletBinding()]
param(
    [string]$Version = '0.1.0-selfsigned.0',
    [string]$OutputDirectory,
    [string]$TimestampServer = '',
    [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'Release.Common.ps1')
Assert-PhotoBoothVersion $Version

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
if ([string]::IsNullOrWhiteSpace($OutputDirectory)) {
    $OutputDirectory = Join-Path $repoRoot 'artifacts\selfsigned'
}
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null

$artifactName = "PhotoBooth-self-signed-preview-$Version-windows-amd64"
$zipPath = Join-Path $OutputDirectory ($artifactName + '.zip')
$checksumPath = $zipPath + '.sha256'
if ((Test-Path -LiteralPath $zipPath) -or (Test-Path -LiteralPath $checksumPath)) {
    throw "Refusing to overwrite an existing self-signed preview artifact: $zipPath"
}

$exeSource = Join-Path $repoRoot 'tools\ui-spike\wails-v2\build\bin\PhotoBooth.exe'
$helperSource = Join-Path $repoRoot 'tools\self-service\manage-smb-remote-admin.ps1'
$licenseCollector = Join-Path $PSScriptRoot 'Collect-PhotoBoothThirdPartyNotices.ps1'
$tempRoot = Join-Path ([IO.Path]::GetTempPath()) ('photobooth-selfsigned-' + [guid]::NewGuid().ToString('N'))
$certificate = $null
$rootAdded = $false
$publisherAdded = $false

try {
    $scriptTimer = [Diagnostics.Stopwatch]::StartNew()
    Write-Output "SELF_SIGN_PHASE=START UTC=$([DateTime]::UtcNow.ToString('o'))"
    if (!$SkipBuild) {
        Write-Output 'SELF_SIGN_PHASE=BUILD_BEGIN'
        Write-Host 'Building the Windows Wails application from source...'
        & (Join-Path $repoRoot 'run-photobooth.ps1') -NoLaunch
        if ($LASTEXITCODE -ne 0) {
            throw "PhotoBooth build failed with exit code $LASTEXITCODE."
        }
        Write-Output "SELF_SIGN_PHASE=BUILD_END ELAPSED=$($scriptTimer.Elapsed)"
    }
    Write-Output 'SELF_SIGN_PHASE=VALIDATE_INPUTS'
    foreach ($source in @($exeSource, $helperSource, $licenseCollector)) {
        if (!(Test-Path -LiteralPath $source -PathType Leaf)) {
            throw "Required self-sign preview input is missing: $source"
        }
    }

    Write-Output 'SELF_SIGN_PHASE=STAGE_BEGIN'
    New-Item -ItemType Directory -Path $tempRoot -Force | Out-Null
    $stage = Join-Path $tempRoot 'payload'
    New-Item -ItemType Directory -Path $stage -Force | Out-Null
    Copy-Item -LiteralPath $exeSource -Destination (Join-Path $stage 'PhotoBooth.exe')
    Copy-Item -LiteralPath $helperSource -Destination (Join-Path $stage 'manage-smb-remote-admin.ps1')
    Copy-Item -LiteralPath (Join-Path $repoRoot 'LICENSE') -Destination (Join-Path $stage 'LICENSE.txt')
    Copy-Item -LiteralPath (Join-Path $repoRoot 'THIRD_PARTY_NOTICES.md') -Destination (Join-Path $stage 'THIRD_PARTY_NOTICES.md')
    Write-Host 'SELF_SIGNED_STAGE=collect-third-party-notices:start'
    Write-Output 'SELF_SIGN_PHASE=LICENSE_COLLECTION_BEGIN'
    & $licenseCollector -OutputPath (Join-Path $stage 'THIRD_PARTY_LICENSES.txt')
    if ($LASTEXITCODE -ne 0) {
        throw 'Third-party license collection failed; refusing to sign/package an incomplete notice bundle.'
    }
    Write-Host 'SELF_SIGNED_STAGE=collect-third-party-notices:complete'
    Write-Output "SELF_SIGN_PHASE=LICENSE_COLLECTION_END ELAPSED=$($scriptTimer.Elapsed)"

    $subject = 'CN=PhotoBooth Self-Signed Preview, O=PhotoBooth Project'
    Write-Host 'SELF_SIGNED_STAGE=create-certificate:start'
    Write-Output "SELF_SIGN_PHASE=CERTIFICATE_CREATE_BEGIN ELAPSED=$($scriptTimer.Elapsed)"
    $certificate = New-SelfSignedCertificate -Subject $subject -CertStoreLocation 'Cert:\CurrentUser\My' -Type CodeSigningCert -KeyAlgorithm RSA -KeyLength 3072 -HashAlgorithm SHA256 -NotAfter (Get-Date).AddYears(2)
    Write-Host 'SELF_SIGNED_STAGE=create-certificate:complete'
    if (!$certificate -or !$certificate.HasPrivateKey) {
        throw 'Failed to create an ephemeral self-signed Code Signing certificate.'
    }
    $thumbprint = $certificate.Thumbprint.ToUpperInvariant()
    $publicCertificatePath = Join-Path $stage 'PhotoBooth-self-signed-preview.cer'
    Write-Host 'SELF_SIGNED_STAGE=export-certificate:start'
    Export-Certificate -Cert $certificate -FilePath $publicCertificatePath -Type CERT | Out-Null
    Write-Host 'SELF_SIGNED_STAGE=export-certificate:complete'

    # Trust is added only to this temporary build/test environment so Windows
    # can validate the signature mechanics. The public certificate is included
    # in the artifact; no private key/PFX is exported.
    Write-Host 'SELF_SIGNED_STAGE=trust-certificate:start'
    Import-Certificate -FilePath $publicCertificatePath -CertStoreLocation 'Cert:\CurrentUser\Root' | Out-Null
    $rootAdded = $true
    Import-Certificate -FilePath $publicCertificatePath -CertStoreLocation 'Cert:\CurrentUser\TrustedPublisher' | Out-Null
    $publisherAdded = $true
    Write-Host 'SELF_SIGNED_STAGE=trust-certificate:complete'

    foreach ($fileName in @('PhotoBooth.exe', 'manage-smb-remote-admin.ps1')) {
        $filePath = Join-Path $stage $fileName
        $signParams = @{
            FilePath = $filePath
            Certificate = $certificate
            HashAlgorithm = 'SHA256'
            ErrorAction = 'Stop'
        }
        if (![string]::IsNullOrWhiteSpace($TimestampServer)) {
            $signParams.TimestampServer = $TimestampServer
        }
        Write-Host "SELF_SIGNED_STAGE=sign-$fileName:start"
        $signResult = Set-AuthenticodeSignature @signParams
        if ($signResult.Status -ne [Management.Automation.SignatureStatus]::Valid) {
            throw "Authenticode signing failed for $fileName : $($signResult.Status) $($signResult.StatusMessage)"
        }
        $verified = Get-AuthenticodeSignature -FilePath $filePath -ErrorAction Stop
        if ($verified.Status -ne [Management.Automation.SignatureStatus]::Valid -or
            !$verified.SignerCertificate -or
            $verified.SignerCertificate.Thumbprint.ToUpperInvariant() -ne $thumbprint) {
            throw "Authenticode verification failed or signer thumbprint mismatched for $fileName."
        }
        Write-Host "SELF_SIGNED_STAGE=sign-$fileName:complete status=$($verified.Status)"
    }

    $revision = 'unknown'
    $revisionOutput = & git -C $repoRoot rev-parse HEAD 2>$null
    if ($LASTEXITCODE -eq 0 -and $revisionOutput) {
        $revision = ([string]$revisionOutput).Trim()
    }
    $metadata = [ordered]@{
        product = 'PhotoBooth Windows Preview'
        version = $Version
        channel = 'self-signed-preview'
        source_commit = $revision
        built_utc = [DateTime]::UtcNow.ToString('o')
        signer_subject = $certificate.Subject
        signer_thumbprint = $thumbprint
        signature_algorithm = 'Authenticode SHA-256'
        timestamp_server = $TimestampServer
        production_trust = $false
        intended_use = 'Internal development/testing only; not a production publisher identity or trusted installer.'
    }
    [IO.File]::WriteAllText((Join-Path $stage 'self-sign-build-info.json'), ($metadata | ConvertTo-Json -Depth 6), [Text.UTF8Encoding]::new($false))

    $readme = @"
PhotoBooth Windows self-signed Preview

Version: $Version
Source commit: $revision
Certificate subject: $($certificate.Subject)
Certificate thumbprint: $thumbprint

This artifact is signed with a temporary self-signed code-signing certificate.
It is for development and pipeline validation only. It is NOT a production
publisher identity, a SignPath-signed release, or a production installer.

To validate locally, verify the certificate thumbprint against the trusted
workflow run/build metadata before importing the included public .cer into
CurrentUser\Trusted Root Certification Authorities and CurrentUser\Trusted
Publishers. This grants trust to this certificate on that Windows profile.
Do not install it on customer/booth machines as a production trust anchor.
Windows SmartScreen reputation and installer trust are not guaranteed.

Run PhotoBooth.exe from the extracted folder. The package contains the SMB
administration helper and all required third-party license notices.
No private key or PFX is included.
"@
    [IO.File]::WriteAllText((Join-Path $stage 'README-self-signed.txt'), $readme, [Text.UTF8Encoding]::new($false))

    Write-Host 'SELF_SIGNED_STAGE=calculate-payload-checksums:start'
    $checksums = [System.Collections.Generic.List[string]]::new()
    foreach ($fileName in @('PhotoBooth.exe','manage-smb-remote-admin.ps1','PhotoBooth-self-signed-preview.cer','self-sign-build-info.json','LICENSE.txt','THIRD_PARTY_NOTICES.md','THIRD_PARTY_LICENSES.txt','README-self-signed.txt')) {
        $filePath = Join-Path $stage $fileName
        $hash = (Get-FileHash -LiteralPath $filePath -Algorithm SHA256).Hash.ToLowerInvariant()
        $checksums.Add("$hash  $fileName") | Out-Null
    }
    [IO.File]::WriteAllText((Join-Path $stage 'SHA256SUMS.txt'), (($checksums -join [Environment]::NewLine) + [Environment]::NewLine), [Text.UTF8Encoding]::new($false))
    Write-Host 'SELF_SIGNED_STAGE=calculate-payload-checksums:complete'

    Write-Host 'SELF_SIGNED_STAGE=compress-archive:start'
    Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $zipPath -CompressionLevel Optimal
    Write-Host "SELF_SIGNED_STAGE=compress-archive:complete size=$((Get-Item -LiteralPath $zipPath).Length)"
    Write-Host 'SELF_SIGNED_STAGE=archive-checksum:start'
    $zipHash = (Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()
    [IO.File]::WriteAllText($checksumPath, "$zipHash  $([IO.Path]::GetFileName($zipPath))" + [Environment]::NewLine, [Text.UTF8Encoding]::new($false))
    Write-Host 'SELF_SIGNED_STAGE=archive-checksum:complete'

    Write-Output 'PHOTOBOOTH_SELF_SIGNED_PREVIEW=PASS'
    Write-Output "SELF_SIGNED_CERT_THUMBPRINT=$thumbprint"
    Write-Output "SELF_SIGNED_EXE_SHA256=$((Get-FileHash (Join-Path $stage 'PhotoBooth.exe') -Algorithm SHA256).Hash.ToLowerInvariant())"
    Write-Output "SELF_SIGNED_ZIP_SHA256=$zipHash"
    Write-Output "SELF_SIGNED_PREVIEW_PATH=$zipPath"
    Write-Output "SELF_SIGNED_CHECKSUM_PATH=$checksumPath"
}
catch {
    Remove-Item -LiteralPath $zipPath,$checksumPath -Force -ErrorAction SilentlyContinue
    throw
}
finally {
    if ($certificate) {
        if ($publisherAdded) {
            Remove-Item -LiteralPath ('Cert:\CurrentUser\TrustedPublisher\' + $certificate.Thumbprint) -Force -ErrorAction SilentlyContinue
        }
        if ($rootAdded) {
            Remove-Item -LiteralPath ('Cert:\CurrentUser\Root\' + $certificate.Thumbprint) -Force -ErrorAction SilentlyContinue
        }
        Remove-Item -LiteralPath ('Cert:\CurrentUser\My\' + $certificate.Thumbprint) -Force -ErrorAction SilentlyContinue
        $certificate.Dispose()
    }
    if (Test-Path -LiteralPath $tempRoot) {
        Remove-Item -LiteralPath $tempRoot -Recurse -Force -ErrorAction SilentlyContinue
    }
}
