[CmdletBinding()]
param(
    [string]$Device = 'B525 HD Webcam',
    [ValidateRange(15,60)][int]$StartupTimeoutSeconds = 30,
    [ValidateRange(30,120)][int]$SessionTimeoutSeconds = 75,
    [ValidateRange(10,45)][int]$PreviewTimeoutSeconds = 25,
    [string]$ExecutablePath = ''
)

$ErrorActionPreference = 'Stop'
$moduleRoot = $PSScriptRoot
$repoRoot = (Resolve-Path (Join-Path $moduleRoot '..\..\..')).Path
if ([string]::IsNullOrWhiteSpace($ExecutablePath)) {
    $candidate = Join-Path $moduleRoot 'build\bin\PhotoBooth.exe'
    if (!(Test-Path $candidate)) { $candidate = Join-Path $moduleRoot 'build\bin\wails-v2.exe' }
    $exe = $candidate
} else {
    $exe = (Resolve-Path $ExecutablePath).Path
}
if (!(Test-Path $exe)) { throw "Wails executable is missing; build the UI candidate first: $exe" }
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
if (-not ('PhotoBoothMouseNative' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class PhotoBoothMouseNative {
    [DllImport("user32.dll", SetLastError=true)]
    public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")]
    public static extern bool SetForegroundWindow(IntPtr hWnd);
    [DllImport("user32.dll", SetLastError=true)]
    public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extraInfo);
}
'@
}
$runId = [guid]::NewGuid().ToString('N')
$dataRoot = Join-Path $env:TEMP "photobooth-wails-preview-$runId"
$sessionsRoot = Join-Path $dataRoot 'sessions'
$outputRoot = Join-Path $dataRoot 'photos'
$configPath = Join-Path $dataRoot 'store-config-v1.json'
$reportPath = Join-Path $env:TEMP "photobooth-wails-preview-$runId.json"
$stdoutPath = Join-Path $env:TEMP "photobooth-wails-preview-$runId.stdout.log"
$previousDataRoot = [Environment]::GetEnvironmentVariable('PHOTOBOOTH_DATA_DIR', 'Process')
$app = $null
$status = 'FAIL'
$failure = $null
$previewBefore = $false
$previewAfter = $false
$completedSession = $null
$cameraInstanceId = $null
$captureCount = 0
$triggerSources = @()
$rendered = $false
$localOutput = $false
$dataCleaned = $false

function Get-B525 {
    try { return @(Get-PnpDevice -PresentOnly -Class Camera -ErrorAction Stop | Where-Object { $_.FriendlyName -like '*B525*' }) }
    catch { return @() }
}

function Get-Window {
    if (!$app) { return $null }
    $root = [System.Windows.Automation.AutomationElement]::RootElement
    $condition = New-Object System.Windows.Automation.PropertyCondition(
        [System.Windows.Automation.AutomationElement]::ProcessIdProperty, $app.Id
    )
    $windows = $root.FindAll([System.Windows.Automation.TreeScope]::Children, $condition)
    if ($windows.Count -gt 0) { return $windows.Item(0) }
    return $null
}

function Find-Button([string]$Pattern) {
    $window = Get-Window
    if (!$window) { return $null }
    $condition = New-Object System.Windows.Automation.PropertyCondition(
        [System.Windows.Automation.AutomationElement]::ControlTypeProperty,
        [System.Windows.Automation.ControlType]::Button
    )
    foreach ($button in $window.FindAll([System.Windows.Automation.TreeScope]::Descendants, $condition)) {
        if ($button.Current.Name -like $Pattern -and $button.Current.IsEnabled) { return $button }
    }
    return $null
}

function Get-WindowText {
    $window = Get-Window
    if (!$window) { return @() }
    $values = [System.Collections.Generic.List[string]]::new()
    foreach ($element in $window.FindAll([System.Windows.Automation.TreeScope]::Descendants, [System.Windows.Automation.Condition]::TrueCondition)) {
        if ($element.Current.Name) { $values.Add($element.Current.Name) | Out-Null }
    }
    return $values.ToArray()
}

function Wait-Text([string]$Pattern, [string]$Label, [int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        $values = @(Get-WindowText)
        foreach ($value in $values) { if ($value -like $Pattern) { return $value } }
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw "Wails app exited while waiting for '$Label'" }
        Start-Sleep -Milliseconds 200
    }
    throw "Timed out waiting for '$Label'. UI text: $((Get-WindowText) -join ' | ')"
}

function Wait-Button([string]$Pattern, [string]$Label, [int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        $button = Find-Button $Pattern
        if ($button) { return $button }
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw "Wails app exited while waiting for '$Label'" }
        Start-Sleep -Milliseconds 200
    }
    throw "Timed out waiting for '$Label'. UI text: $((Get-WindowText) -join ' | ')"
}

function Invoke-Button([string]$Pattern, [string]$Label, [int]$TimeoutSeconds = 15) {
    $button = Wait-Button $Pattern $Label $TimeoutSeconds
    $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
    Write-Host "UI_ACTION=$Label"
}

function Invoke-MouseButton([string]$Pattern, [string]$Label, [int]$TimeoutSeconds = 15) {
    $button = Wait-Button $Pattern $Label $TimeoutSeconds
    $bounds = $button.Current.BoundingRectangle
    if ($bounds.Width -le 0 -or $bounds.Height -le 0) { throw "Mouse target '$Label' has no visible screen bounds." }
    $x = [int][Math]::Round($bounds.Left + ($bounds.Width / 2))
    $y = [int][Math]::Round($bounds.Top + ($bounds.Height / 2))
    $window = Get-Window
    $handle = [IntPtr]$window.Current.NativeWindowHandle
    if ($handle -eq [IntPtr]::Zero) { throw 'PhotoBooth window has no native handle for mouse input.' }
    [void][PhotoBoothMouseNative]::SetForegroundWindow($handle)
    if (![PhotoBoothMouseNative]::SetCursorPos($x, $y)) {
        throw "SetCursorPos failed at ($x,$y): $([Runtime.InteropServices.Marshal]::GetLastWin32Error())"
    }
    Start-Sleep -Milliseconds 60
    [PhotoBoothMouseNative]::mouse_event([uint32]0x0002, [uint32]0, [uint32]0, [uint32]0, [UIntPtr]::Zero)
    Start-Sleep -Milliseconds 60
    [PhotoBoothMouseNative]::mouse_event([uint32]0x0004, [uint32]0, [uint32]0, [uint32]0, [UIntPtr]::Zero)
    Write-Host "UI_MOUSE_ACTION=$Label"
}

function Get-SessionIds {
    if (!(Test-Path $sessionsRoot)) { return @() }
    return @((Get-ChildItem $sessionsRoot -Directory | ForEach-Object { $_.Name } | Sort-Object))
}

function Wait-NewSession([string[]]$Before, [int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        $newIds = @(Get-SessionIds | Where-Object { $Before -notcontains $_ })
        if ($newIds.Count -eq 1) { return $newIds[0] }
        if ($newIds.Count -gt 1) { throw "More than one new session appeared: $($newIds -join ', ')" }
        Start-Sleep -Milliseconds 150
    }
    throw 'No new session directory appeared after starting the Wails UI session.'
}

function Wait-CompletedResult([int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        if (Find-Button 'Done*') {
            $text = Get-WindowText
            if (($text -join ' ') -match 'Photo saved' -and ($text -join ' ') -match 'COMPLETE') { return $text }
        }
        if (Find-Button 'Reconnect and continue*') { throw "Capture entered camera-recovery UI instead of completing. $((Get-WindowText) -join ' | ')" }
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw 'Wails app exited during capture.' }
        Start-Sleep -Milliseconds 200
    }
    throw "Session did not reach the completed result view. UI text: $((Get-WindowText) -join ' | ')"
}

try {
    $camera = @(Get-B525)
    if ($camera.Count -ne 1) { throw "Expected exactly one present B525 camera, found $($camera.Count)." }
    if ($camera[0].Status -ne 'OK') { throw "B525 is not healthy: $($camera[0].Status)" }
    $cameraInstanceId = $camera[0].InstanceId
    New-Item -ItemType Directory -Path $dataRoot -Force | Out-Null
    $cfg = [ordered]@{
        schema_version = 1
        camera = [ordered]@{ provider = 'windowsmf'; device = $Device; width = 1280; height = 720; fps = 30 }
        capture = [ordered]@{ shots = 3; countdown = '3s'; interval = '1s' }
        frame = [ordered]@{ config_path = 'frames/photo-strip-v1.json' }
        storage = [ordered]@{ sessions_dir = 'sessions'; output_dir = 'photos' }
        media_delivery = [ordered]@{ mode = 'local' }
        payment = [ordered]@{ mode = 'disabled' }
    }
    [IO.File]::WriteAllText($configPath, ($cfg | ConvertTo-Json -Depth 8), [Text.UTF8Encoding]::new($false))
    [Environment]::SetEnvironmentVariable('PHOTOBOOTH_DATA_DIR', $dataRoot, 'Process')
    Write-Host "WAILS_CAMERA_PREVIEW_SMOKE=START device=$Device"
    Write-Host 'The smoke verifies idle preview, timed mouse-triggered capture with the session preview active, customer editing/confirmation, local save, and preview restart.'

    $app = Start-Process -FilePath $exe -WorkingDirectory $moduleRoot -PassThru
    $deadline = (Get-Date).AddSeconds($StartupTimeoutSeconds)
    $window = $null
    while ((Get-Date) -lt $deadline -and !$window) {
        Start-Sleep -Milliseconds 200
        $window = Get-Window
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw 'Wails app exited before opening its main window.' }
    }
    if (!$window) { throw 'Wails main window did not appear.' }
    Write-Host 'WAILS_WINDOW=READY'

    [void](Wait-Text '*LIVE CAMERA PREVIEW*' 'first live preview frame' $PreviewTimeoutSeconds)
    $previewBefore = $true
    Write-Host 'PREVIEW_BEFORE_CAPTURE=PASS'

    $before = Get-SessionIds
    Invoke-Button 'Take Photos*' 'start real timed camera session while idle preview is active'
    $completedSession = Wait-NewSession $before 20
    [void](Wait-Text '*Time remaining:*' 'timed session status' 20)
    [void](Wait-Button 'Take photo*' 'timed still-photo trigger' 20)
    [void](Wait-Button 'Finish session*' 'customer early-end control' 20)
    [void](Wait-Text '*Live camera preview*' 'session live preview surface' 15)
    Write-Host 'SESSION_PREVIEW_SURFACE=PASS'

    for ($shot = 1; $shot -le 3; $shot++) {
        Invoke-MouseButton 'Take photo*' "capture timed physical mouse still photo $shot of 3" 20
        [void](Wait-Text "*$shot/3 photos*" "successful shot quota progress $shot of 3" 20)
        Write-Host "TIMED_CAPTURE_PROGRESS=$shot/3"
    }
    $captureDir = Join-Path (Join-Path $sessionsRoot $completedSession) 'captures'
    $captures = @(Get-ChildItem $captureDir -File -Filter 'capture-*.jpg')
    $captureCount = $captures.Count
    if ($captureCount -ne 3) { throw "Expected 3 durable capture JPEGs before ending the session, found $captureCount." }
    foreach ($file in $captures) { if ($file.Length -le 0) { throw "Empty capture file: $($file.Name)" } }
    Write-Host 'TIMED_MOUSE_CAPTURE=PASS 3/3'

    Invoke-Button 'Finish session*' 'customer ends timed photo session early'
    [void](Wait-Text '*Choose your photos*' 'customer Output Editing gallery' 30)
    [void](Wait-Text '*3 / 3*' 'default frame photo selection' 20)
    Invoke-Button 'Preview selection*' 'preview customer photo selection' 30
    [void](Wait-Text '*Preview ready*' 'non-mutating editing preview' 30)
    Invoke-Button 'Confirm & save*' 'confirm customer editing selection' 30
    [void](Wait-CompletedResult 45)
    Write-Host "CAPTURE_SESSION=$completedSession"

    $sessionDir = Join-Path $sessionsRoot $completedSession
    $manifestPath = Join-Path $sessionDir 'manifest.json'
    $manifest = Get-Content -LiteralPath $manifestPath -Raw | ConvertFrom-Json
    $triggerSources = @($manifest.photo_session.trigger_events | Where-Object { $_.status -eq 'succeeded' } | ForEach-Object { $_.source })
    if (@($triggerSources | Where-Object { $_ -eq 'mouse' }).Count -ne 3) {
        throw "Expected all three committed trigger events to record source=mouse; found: $($triggerSources -join ', ')"
    }
    Write-Host "MOUSE_SOURCE_VALIDATION=PASS sources=$($triggerSources -join ',')"
    $renderedPath = Join-Path $sessionDir 'rendered.jpg'
    $outputPath = Join-Path (Join-Path $outputRoot $completedSession) 'photo.jpg'
    if (!(Test-Path $renderedPath -PathType Leaf)) { throw 'The session did not render rendered.jpg.' }
    if (!(Test-Path $outputPath -PathType Leaf)) { throw 'The session did not save photo.jpg locally.' }
    $rendered = $true
    $localOutput = $true
    Write-Host 'CUSTOMER_EDIT_PREVIEW_CONFIRM=PASS'
    Write-Host 'CAPTURE_RENDER_LOCAL_SAVE=PASS 3/3'

    Invoke-Button 'Done*' 'return to idle and restart preview'
    [void](Wait-Button 'Take Photos*' 'idle start button' 10)
    [void](Wait-Text '*LIVE CAMERA PREVIEW*' 'live preview after completed session' $PreviewTimeoutSeconds)
    $previewAfter = $true
    Write-Host 'PREVIEW_AFTER_CAPTURE=PASS'
    $status = 'PASS'
} catch {
    $failure = $_.Exception.Message
    Write-Host 'WAILS_CAMERA_PREVIEW_SMOKE=FAIL'
    Write-Host "FAILURE=$failure"
    Write-Host "UI_TEXT=$((Get-WindowText) -join ' | ')"
} finally {
    if ($app) {
        $process = Get-Process -Id $app.Id -ErrorAction SilentlyContinue
        if ($process) { [void]$process.CloseMainWindow(); if (!$process.WaitForExit(3000)) { Stop-Process -Id $app.Id -Force -ErrorAction SilentlyContinue } }
    }
    [Environment]::SetEnvironmentVariable('PHOTOBOOTH_DATA_DIR', $previousDataRoot, 'Process')
    if (Test-Path $dataRoot) { Remove-Item $dataRoot -Recurse -Force -ErrorAction SilentlyContinue }
    $dataCleaned = !(Test-Path $dataRoot)
    $report = [ordered]@{
        created_utc = [DateTime]::UtcNow.ToString('o'); status = $status; failure = $failure
        camera = $Device; camera_instance_id = $cameraInstanceId; preview_before_capture = $previewBefore
        preview_after_capture = $previewAfter; session_id = $completedSession; capture_count = $captureCount
        trigger_sources = $triggerSources; mouse_source_verified = (@($triggerSources | Where-Object { $_ -eq 'mouse' }).Count -eq 3)
        rendered = $rendered; local_output = $localOutput; temp_data_cleaned = $dataCleaned
        capture_mode = 'Wails UI / Windows Media Foundation / timed customer photo session / native Win32 mouse input'
        preview_max_fps = 5; preview_ack_timeout_seconds = 2; preview_stop_timeout_seconds = 7
    }
    $report | ConvertTo-Json -Depth 8 | Set-Content -Path $reportPath -Encoding utf8
    Remove-Item $stdoutPath -Force -ErrorAction SilentlyContinue
    Write-Host "TEMP_TEST_DATA_CLEANED=$dataCleaned"
    Write-Host "REPORT_RETAINED=$reportPath"
}

if ($status -ne 'PASS') { exit 1 }
Write-Host 'WAILS_CAMERA_PREVIEW_SMOKE=PASS'
exit 0
