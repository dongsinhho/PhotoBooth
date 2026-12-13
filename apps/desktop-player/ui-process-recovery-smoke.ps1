[CmdletBinding()]
param(
    [string]$Device = 'B525 HD Webcam',
    [ValidateRange(15,60)][int]$StartupTimeoutSeconds = 30,
    [ValidateRange(10,45)][int]$PreviewTimeoutSeconds = 20,
    [ValidateRange(10,60)][int]$RecoveryTimeoutSeconds = 30,
    [string]$TestPIN = '13572468',
    [switch]$KeepDataOnFailure,
    [string]$ExecutablePath = ''
)

$ErrorActionPreference = 'Stop'
$moduleRoot = $PSScriptRoot
$repoRoot = (Resolve-Path (Join-Path $moduleRoot '..\..\..')).Path
if ($TestPIN -notmatch '^[0-9]{8}$') { throw 'TestPIN must contain exactly 8 digits.' }
if ([string]::IsNullOrWhiteSpace($ExecutablePath)) {
    $exe = Join-Path $moduleRoot 'build\bin\PhotoBooth.exe'
} else {
    $exe = (Resolve-Path -LiteralPath $ExecutablePath).Path
}
if (!(Test-Path -LiteralPath $exe -PathType Leaf)) { throw "PhotoBooth executable is missing: $exe" }

Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes

if (-not ('PhotoBoothRecoveryMouse' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class PhotoBoothRecoveryMouse {
    [StructLayout(LayoutKind.Sequential)]
    public struct POINT { public int X, Y; }
    [DllImport("user32.dll", SetLastError=true)]
    public static extern bool ClientToScreen(IntPtr hWnd, ref POINT point);
    [DllImport("user32.dll")]
    public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")]
    public static extern bool SetForegroundWindow(IntPtr hWnd);
    [DllImport("user32.dll")]
    public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extraInfo);
}
'@
}

$runId = [guid]::NewGuid().ToString('N')
$dataRoot = Join-Path $env:TEMP "photobooth-process-recovery-$runId"
$sessionsRoot = Join-Path $dataRoot 'sessions'
$outputRoot = Join-Path $dataRoot 'photos'
$configPath = Join-Path $dataRoot 'store-config-v1.json'
$reportPath = Join-Path $env:TEMP "photobooth-process-recovery-$runId.json"
$previousEnv = @{}
foreach ($name in @('PHOTOBOOTH_DATA_DIR','PHOTOBOOTH_SYNTHETIC_ONLY','PHOTOBOOTH_DISABLE_CAMERA_PREVIEW')) {
    $previousEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
$app = $null
$status = 'FAIL'
$failure = $null
$sessionId = $null
$firstCapture = $null
$previewBeforeKill = $false
$previewAfterRestart = $false
$recoveryCardFound = $false
$recoveredGallery = $false
$operatorSetupCompleted = $false
$dataCleaned = $false
$dataPreservedForDebug = $false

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

function Get-WindowText {
    $window = Get-Window
    if (!$window) { return @() }
    $values = [System.Collections.Generic.List[string]]::new()
    foreach ($element in $window.FindAll(
        [System.Windows.Automation.TreeScope]::Descendants,
        [System.Windows.Automation.Condition]::TrueCondition
    )) {
        if ($element.Current.Name) { $values.Add($element.Current.Name) | Out-Null }
    }
    return $values.ToArray()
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

function Wait-Text([string]$Pattern, [string]$Label, [int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        foreach ($value in @(Get-WindowText)) {
            if ($value -like $Pattern) { return $value }
        }
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw "PhotoBooth exited while waiting for '$Label'." }
        Start-Sleep -Milliseconds 150
    }
    throw "Timed out waiting for '$Label'. UI text: $((Get-WindowText) -join ' | ')"
}

function Wait-Button([string]$Pattern, [string]$Label, [int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        $button = Find-Button $Pattern
        if ($button) { return $button }
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw "PhotoBooth exited while waiting for '$Label'." }
        Start-Sleep -Milliseconds 150
    }
    throw "Timed out waiting for '$Label'. UI text: $((Get-WindowText) -join ' | ')"
}

function Invoke-Button([string]$Pattern, [string]$Label, [int]$TimeoutSeconds = 20) {
    $button = Wait-Button $Pattern $Label $TimeoutSeconds
    $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
    Write-Host "UI_ACTION=$Label"
}

function Wait-NewSession([string[]]$Before, [int]$TimeoutSeconds) {
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        $newIds = @(Get-ChildItem $sessionsRoot -Directory -ErrorAction SilentlyContinue |
            ForEach-Object { $_.Name } | Where-Object { $Before -notcontains $_ })
        if ($newIds.Count -eq 1) { return $newIds[0] }
        if ($newIds.Count -gt 1) { throw "Expected one new session, found: $($newIds -join ', ')" }
        Start-Sleep -Milliseconds 100
    }
    throw 'Photo session directory was not created.'
}

function Start-App {
    $script:app = Start-Process -FilePath $exe -WorkingDirectory $moduleRoot -PassThru
    $deadline = (Get-Date).AddSeconds($StartupTimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        if (Get-Window) { Write-Host "WAILS_WINDOW=READY pid=$($app.Id)"; return }
        if (!(Get-Process -Id $app.Id -ErrorAction SilentlyContinue)) { throw 'PhotoBooth exited before creating its main window.' }
        Start-Sleep -Milliseconds 200
    }
    throw 'PhotoBooth main window did not appear.'
}

function Click-OperatorEntryGesture {
    $window = Get-Window
    if (!$window) { throw 'PhotoBooth window is unavailable for the operator-entry gesture.' }
    $handle = [IntPtr]$window.Current.NativeWindowHandle
    if ($handle -eq [IntPtr]::Zero) { throw 'PhotoBooth window has no native handle.' }
    # The PB mark is at the left edge of the client-area top bar.
    $point = New-Object PhotoBoothRecoveryMouse+POINT
    $point.X = 34
    $point.Y = 30
    if (![PhotoBoothRecoveryMouse]::ClientToScreen($handle, [ref]$point)) {
        throw 'Could not convert the PB mark position to screen coordinates.'
    }
    [void][PhotoBoothRecoveryMouse]::SetForegroundWindow($handle)
    for ($tap = 1; $tap -le 5; $tap++) {
        [void][PhotoBoothRecoveryMouse]::SetCursorPos($point.X, $point.Y)
        [PhotoBoothRecoveryMouse]::mouse_event([uint32]0x0002, [uint32]0, [uint32]0, [uint32]0, [UIntPtr]::Zero)
        Start-Sleep -Milliseconds 35
        [PhotoBoothRecoveryMouse]::mouse_event([uint32]0x0004, [uint32]0, [uint32]0, [uint32]0, [UIntPtr]::Zero)
        Start-Sleep -Milliseconds 90
    }
    Write-Host 'OPERATOR_ENTRY_GESTURE=5 mouse clicks'
}

function Enter-PIN([string]$PIN, [string]$Label) {
    foreach ($digit in $PIN.ToCharArray()) {
        Invoke-Button ([string]$digit) "$Label keypad digit $digit" 10
    }
}

try {
    $camera = @(Get-B525)
    if ($camera.Count -ne 1 -or $camera[0].Status -ne 'OK') {
        throw "Expected one healthy physical Logitech B525; found $($camera.Count)."
    }

    New-Item -ItemType Directory -Path $dataRoot -Force | Out-Null
    $cfg = [ordered]@{
        schema_version = 1
        camera = [ordered]@{ provider = 'windowsmf'; device = $Device; width = 1280; height = 720; fps = 30 }
        capture = [ordered]@{ shots = 3; countdown = '0s'; interval = '0s' }
        frame = [ordered]@{ config_path = 'frames/photo-strip-v1.json' }
        storage = [ordered]@{ sessions_dir = 'sessions'; output_dir = 'photos' }
        media_delivery = [ordered]@{ mode = 'local' }
        payment = [ordered]@{ mode = 'disabled' }
    }
    [IO.File]::WriteAllText($configPath, ($cfg | ConvertTo-Json -Depth 8), [Text.UTF8Encoding]::new($false))
    [Environment]::SetEnvironmentVariable('PHOTOBOOTH_DATA_DIR', $dataRoot, 'Process')
    [Environment]::SetEnvironmentVariable('PHOTOBOOTH_SYNTHETIC_ONLY', $null, 'Process')
    [Environment]::SetEnvironmentVariable('PHOTOBOOTH_DISABLE_CAMERA_PREVIEW', $null, 'Process')

    Write-Host "WAILS_PROCESS_RECOVERY_SMOKE=START device=$Device"
    Write-Host 'This test force-terminates the real Wails process after one committed physical-camera capture, then relaunches against the same disposable data root.'
    Start-App

    [void](Wait-Text '*LIVE CAMERA PREVIEW*' 'idle live preview before session' $PreviewTimeoutSeconds)
    $previewBeforeKill = $true
    $before = @()
    if (Test-Path $sessionsRoot) {
        $before = @(Get-ChildItem $sessionsRoot -Directory | ForEach-Object { $_.Name })
    }
    Invoke-Button 'Take Photos*' 'start real camera timed session'
    $sessionId = Wait-NewSession $before 20
    [void](Wait-Button 'Take photo*' 'timed photo trigger' 20)
    Invoke-Button 'Take photo*' 'commit one physical still before abrupt process termination' 20
    [void](Wait-Text '*1/3 photos*' 'one durable committed photo' 20)

    $captureDir = Join-Path (Join-Path $sessionsRoot $sessionId) 'captures'
    $captureFiles = @(Get-ChildItem $captureDir -File -Filter 'capture-*.jpg')
    if ($captureFiles.Count -ne 1 -or $captureFiles[0].Length -le 0) {
        throw "Expected exactly one non-empty committed capture before termination; found $($captureFiles.Count)."
    }
    $firstCapture = $captureFiles[0].FullName
    $firstCaptureHash = (Get-FileHash -LiteralPath $firstCapture -Algorithm SHA256).Hash
    Write-Host "COMMITTED_CAPTURE=$firstCapture"

    $killedPid = $app.Id
    Stop-Process -Id $killedPid -Force
    $app.WaitForExit(10000)
    if (Get-Process -Id $killedPid -ErrorAction SilentlyContinue) {
        throw "Wails process $killedPid did not terminate."
    }
    $app = $null
    Write-Host "WAILS_PROCESS_FORCE_TERMINATED=$killedPid"

    # Re-launch with the same data root. Recovery controls are operator-only,
    # so authenticate with this disposable PIN before inspecting the card.
    Start-App
    [void](Wait-Text '*LIVE CAMERA PREVIEW*' 'camera preview after app relaunch' $PreviewTimeoutSeconds)
    $previewAfterRestart = $true
    Click-OperatorEntryGesture
    [void](Wait-Text '*Create operator PIN*' 'first-run disposable operator PIN setup' 10)
    Enter-PIN $TestPIN 'first PIN entry'
    [void](Wait-Text '*Enter the same 8-digit PIN again to confirm.*' 'PIN confirmation prompt' 10)
    Enter-PIN $TestPIN 'PIN confirmation'
    [void](Wait-Text '*OPERATOR CONFIGURATION*' 'operator settings after PIN setup' 20)
    $operatorSetupCompleted = $true

    [void](Wait-Text '*Interrupted sessions*' 'interrupted session recovery panel' $RecoveryTimeoutSeconds)
    [void](Wait-Text "*$sessionId*" 'interrupted session identifier' $RecoveryTimeoutSeconds)
    [void](Wait-Text '*TIMED SESSION INTERRUPTED*' 'timed-session interruption status' $RecoveryTimeoutSeconds)
    $recoveryCardFound = $true
    Write-Host "RECOVERY_CARD=PASS session=$sessionId"

    $captureFilesAfterRestart = @(Get-ChildItem $captureDir -File -Filter 'capture-*.jpg')
    if ($captureFilesAfterRestart.Count -ne 1) { throw "Recovery changed capture count: $($captureFilesAfterRestart.Count)." }
    $afterHash = (Get-FileHash -LiteralPath $firstCapture -Algorithm SHA256).Hash
    if ($afterHash -ne $firstCaptureHash) { throw 'The committed photo changed across process termination/relaunch.' }

    Invoke-Button 'Recover saved photos*' 'restore interrupted photo into customer Output Editing' 20
    [void](Wait-Text '*Choose your photos*' 'recovered customer editing gallery' 30)
    [void](Wait-Text '*Photo 1, selected*' 'preserved captured photo in gallery' 20)
    $recoveredGallery = $true
    Write-Host 'RECOVER_SAVED_PHOTOS=PASS'
    $status = 'PASS'
} catch {
    $failure = $_.Exception.Message
    Write-Host 'WAILS_PROCESS_RECOVERY_SMOKE=FAIL'
    Write-Host "FAILURE=$failure"
    Write-Host "UI_TEXT=$((Get-WindowText) -join ' | ')"
} finally {
    if ($app) {
        $process = Get-Process -Id $app.Id -ErrorAction SilentlyContinue
        if ($process) {
            [void]$process.CloseMainWindow()
            if (!$process.WaitForExit(5000)) { Stop-Process -Id $app.Id -Force -ErrorAction SilentlyContinue }
        }
    }
    foreach ($name in $previousEnv.Keys) {
        [Environment]::SetEnvironmentVariable($name, $previousEnv[$name], 'Process')
    }
    $keep = $KeepDataOnFailure -and $status -ne 'PASS'
    if (!$keep -and (Test-Path $dataRoot)) { Remove-Item -LiteralPath $dataRoot -Recurse -Force -ErrorAction SilentlyContinue }
    $dataCleaned = !(Test-Path $dataRoot)
    $dataPreservedForDebug = $keep -and !$dataCleaned
    $report = [ordered]@{
        created_utc = [DateTime]::UtcNow.ToString('o')
        status = $status
        failure = $failure
        camera = $Device
        session_id = $sessionId
        committed_capture = $firstCapture
        preview_before_kill = $previewBeforeKill
        preview_after_restart = $previewAfterRestart
        operator_setup_completed = $operatorSetupCompleted
        recovery_card_found = $recoveryCardFound
        recovered_gallery = $recoveredGallery
        temp_data_cleaned = $dataCleaned
        data_root = $dataRoot
        data_preserved_for_debug = $dataPreservedForDebug
        termination = 'Stop-Process -Force on the actual Wails desktop process'
    }
    $report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $reportPath -Encoding utf8
    Write-Host "TEMP_TEST_DATA_CLEANED=$dataCleaned"
    if ($dataPreservedForDebug) { Write-Host "DEBUG_DATA_ROOT=$dataRoot" }
    Write-Host "REPORT_RETAINED=$reportPath"
}

if ($status -ne 'PASS') { exit 1 }
Write-Host 'WAILS_PROCESS_RECOVERY_SMOKE=PASS'
exit 0
