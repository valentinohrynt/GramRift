[CmdletBinding()]
param(
    [int]$TimeoutSeconds = 30
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

Assert-GramRiftPrerequisites
if ($TimeoutSeconds -lt 5 -or $TimeoutSeconds -gt 300) {
    throw 'TimeoutSeconds must be between 5 and 300.'
}

$containerId = Get-GramRiftContainerId
if (-not $containerId) {
    Write-GramRiftStep 'GramRift Windows container is not present; nothing to stop.'
    exit 0
}

Invoke-GramRiftCompose -ComposeArgs @('stop', '--timeout', [string]$TimeoutSeconds, 'gramrift')
if ($LASTEXITCODE -ne 0) { throw 'GramRift stop failed.' }

Write-GramRiftStep "GramRift stopped gracefully. Container and persistent data are preserved: $script:GramRiftDataDir"
