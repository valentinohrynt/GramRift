[CmdletBinding()]
param(
    [int]$TimeoutSeconds = 180
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

Assert-GramRiftPrerequisites
if (-not (Get-GramRiftContainerId)) {
    throw 'GramRift Windows container does not exist yet. Run scripts/windows-up.ps1 first.'
}
[void](Assert-GramRiftDotEnv)

Write-GramRiftStep 'Restarting only the GramRift Windows container.'
Invoke-GramRiftCompose -ComposeArgs @('restart', '--timeout', '30', 'gramrift')
if ($LASTEXITCODE -ne 0) { throw 'GramRift restart failed.' }

try {
    $ready = Wait-GramRiftReady -TimeoutSeconds $TimeoutSeconds
} catch {
    Show-GramRiftRecentLogs -Tail 30
    throw
}

Write-GramRiftStep "GramRift restarted and is healthy (container health: $($ready.Health))."
Write-GramRiftStep 'Dashboard:      http://127.0.0.1:18743'
Write-GramRiftStep 'noVNC browser:  http://127.0.0.1:18745/vnc.html'
