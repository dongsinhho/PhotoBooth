$ErrorActionPreference = 'Stop'
$scriptPath = Join-Path $PSScriptRoot 'repair-lan-firewall-windows.ps1'
$id = 'PhotoBooth-LAN-Delivery-' + ('A' * 26)
$global:PBTestRemoved = 0
$global:PBTestListening = $false
$global:PBTestPort = '8765'
$global:PBTestListenerFailure = $false
$global:PBTestRule = [pscustomobject]@{ Name=$id; Description=$id; Group='PhotoBooth'; Direction='Inbound'; Action='Allow' }
function Get-NetFirewallRule { param($PolicyStore) $global:PBTestRule }
function Get-NetFirewallPortFilter { process { [pscustomobject]@{Protocol='TCP'; LocalPort=$global:PBTestPort} } }
function Get-NetFirewallAddressFilter { process { [pscustomobject]@{LocalAddress='192.168.1.11'; RemoteAddress='192.168.1.0/24'} } }
function Get-NetFirewallApplicationFilter { process { [pscustomobject]@{Program='C:\PhotoBooth\PhotoBooth.exe'} } }
function Get-NetFirewallInterfaceFilter { process { [pscustomobject]@{InterfaceAlias='Wi-Fi'} } }
function Get-NetTCPConnection { param($State) if ($global:PBTestListenerFailure) { throw 'inspection failed' }; if ($global:PBTestListening) { [pscustomobject]@{LocalPort=8765} } }
function Remove-NetFirewallRule { process { $global:PBTestRemoved++ } }
function ExpectFailure([scriptblock]$block) {
    $failed = $false
    try { & $block | Out-Null } catch { $failed = $true }
    if (-not $failed) { throw 'Expected operation to fail.' }
}

& $scriptPath -Action Inspect -RuleName $id | Out-Null
if ($global:PBTestRemoved -ne 0) { throw 'Inspect removed a rule.' }
ExpectFailure { & $scriptPath -Action Remove -RuleName $id -ConfirmRuleName $id }
ExpectFailure { & $scriptPath -Action Remove -RuleName $id -ConfirmRuleName 'wrong' -ConfirmPlayerStopped }
ExpectFailure { & $scriptPath -Action Remove -RuleName 'PhotoBooth-LAN-Delivery-*' -ConfirmPlayerStopped }
$global:PBTestListening = $true
ExpectFailure { & $scriptPath -Action Remove -RuleName $id -ConfirmRuleName $id -ConfirmPlayerStopped }
$global:PBTestListening = $false
$global:PBTestListenerFailure = $true
ExpectFailure { & $scriptPath -Action Remove -RuleName $id -ConfirmRuleName $id -ConfirmPlayerStopped }
$global:PBTestListenerFailure = $false
$global:PBTestPort = 'Any'
ExpectFailure { & $scriptPath -Action Remove -RuleName $id -ConfirmRuleName $id -ConfirmPlayerStopped }
$global:PBTestPort = '8765'
$global:PBTestRule.Group = 'Other'
ExpectFailure { & $scriptPath -Action Remove -RuleName $id -ConfirmRuleName $id -ConfirmPlayerStopped }
$global:PBTestRule.Group = 'PhotoBooth'
if ($global:PBTestRemoved -ne 0) { throw 'A refused operation removed a rule.' }
& $scriptPath -Action Remove -RuleName $id -ConfirmRuleName $id -ConfirmPlayerStopped | Out-Null
if ($global:PBTestRemoved -ne 1) { throw 'The exact confirmed rule was not removed once.' }
$v2 = 'PhotoBooth-LAN-Delivery-V2-' + ('B' * 26)
$global:PBTestRule = [pscustomobject]@{ Name=$v2; Description=$v2; Group='PhotoBooth'; Direction='Inbound'; Action='Allow' }
& $scriptPath -Action Inspect -RuleName $v2 | Out-Null
if ($global:PBTestRemoved -ne 1) { throw 'V2 inspection removed a rule.' }
Write-Output 'PASS: LAN firewall repair mock checks'
