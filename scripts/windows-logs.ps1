[CmdletBinding()]
param(
    [ValidateRange(1, 10000)]
    [int]$Tail = 100,
    [switch]$NoFollow
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

Assert-GramRiftPrerequisites
$composeArgs = @('logs', '--tail', [string]$Tail)
if (-not $NoFollow) { $composeArgs += '--follow' }
$composeArgs += 'gramrift'

Write-GramRiftStep "Showing GramRift container logs (tail=$Tail, follow=$(-not $NoFollow)). Do not share credentials or private session data."
Invoke-GramRiftCompose -ComposeArgs $composeArgs
exit $LASTEXITCODE
