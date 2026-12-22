[CmdletBinding()]
param(
    [int]$TimeoutSeconds = 180
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

Assert-GramRiftPrerequisites
if ($TimeoutSeconds -lt 10 -or $TimeoutSeconds -gt 900) {
    throw 'TimeoutSeconds must be between 10 and 900.'
}

# Validate or create the secure local .env and data directory.
& (Join-Path $PSScriptRoot 'windows-setup.ps1')
if ($LASTEXITCODE -ne 0) { throw 'Windows setup validation failed.' }
[void](Assert-GramRiftDotEnv)

Write-GramRiftStep 'Building the GramRift browser target locally (no registry pull of GramRift image).'
Invoke-GramRiftCompose -ComposeArgs @('build', 'gramrift')
if ($LASTEXITCODE -ne 0) { throw 'Docker image build failed.' }

Write-GramRiftStep 'Starting the GramRift Windows deployment on loopback-only published ports.'
Invoke-GramRiftCompose -ComposeArgs @('up', '-d', '--no-build', '--force-recreate', '--remove-orphans', 'gramrift')
if ($LASTEXITCODE -ne 0) { throw 'Docker Compose startup failed.' }

try {
    $ready = Wait-GramRiftReady -TimeoutSeconds $TimeoutSeconds
} catch {
    Show-GramRiftRecentLogs -Tail 30
    throw
}

Write-GramRiftStep "GramRift is healthy (container health: $($ready.Health))."
Write-GramRiftStep 'Dashboard:      http://127.0.0.1:18743'
Write-GramRiftStep 'noVNC browser:  http://127.0.0.1:18745/vnc.html'
Write-GramRiftStep "Persistent data: $script:GramRiftDataDir"
Write-GramRiftStep 'Credentials are stored in .env and are not displayed. Complete Instagram login manually in noVNC.'
