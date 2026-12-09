[CmdletBinding()]
param(
    [ValidateSet('Feed','Reel','Carousel')]
    [string]$Mode = 'Feed',
    [string]$SpecimenDir = (Join-Path $env:USERPROFILE 'Downloads\speciment'),
    [switch]$Publish
)
$ErrorActionPreference = 'Stop'
$runner = Join-Path $PSScriptRoot 'publisher-capture.cjs'
if (-not (Test-Path -LiteralPath $runner -PathType Leaf)) { throw 'Missing publisher-capture.cjs. Update the repository first.' }
if (-not (Test-Path -LiteralPath $SpecimenDir -PathType Container)) { throw "Missing specimen folder: $SpecimenDir" }
$SpecimenDir = (Resolve-Path -LiteralPath $SpecimenDir).Path
if ($Mode -in @('Feed','Carousel') -and -not (Test-Path -LiteralPath (Join-Path $SpecimenDir 'Mail.png') -PathType Leaf)) { throw 'Missing Mail.png' }
if ($Mode -in @('Reel','Carousel')) {
    $videos = @(Get-ChildItem -LiteralPath $SpecimenDir -File -Filter 'LOADING*.mp4')
    if ($videos.Count -ne 1) { throw 'Expected exactly one LOADING*.mp4 file' }
}
$node = Get-Command node.exe -ErrorAction Stop
$npm = Get-Command npm.cmd -ErrorAction Stop
$runtime = Join-Path $env:LOCALAPPDATA 'GramRift\PublisherCapture\playwright-1.58.2'
$module = Join-Path $runtime 'node_modules\playwright-core'
if (-not (Test-Path -LiteralPath (Join-Path $module 'package.json') -PathType Leaf)) {
    New-Item -ItemType Directory -Path $runtime -Force | Out-Null
    & $npm.Source install --prefix $runtime --no-audit --no-fund --ignore-scripts playwright-core@1.58.2
    if ($LASTEXITCODE -ne 0) { throw 'Could not install the local capture dependency.' }
}
& $node.Source --check $runner
if ($LASTEXITCODE -ne 0) { throw 'Capture script syntax check failed.' }
$reports = Join-Path $SpecimenDir 'capture-results'
$report = Join-Path $reports ("publisher-$Mode-" + [Guid]::NewGuid().ToString('N') + '.json')
Write-Host "Mode: $Mode"
Write-Host "Media folder: $SpecimenDir"
Write-Host "Report: $report"
if ($Publish) {
    Write-Warning 'LIVE TEST: after you log in, the script will attempt to publish ONE actual post on that Instagram account, with a test caption. No automatic retry or deletion.'
} else {
    Write-Host 'Dry run: the script will stop before Share. Use -Publish to capture the actual publish request.'
}
$vars = @{
    GRAMRIFT_CAPTURE_MODE = $Mode
    GRAMRIFT_CAPTURE_SPECIMEN = $SpecimenDir
    GRAMRIFT_CAPTURE_OUTPUT = $report
    GRAMRIFT_CAPTURE_PLAYWRIGHT = $module
    GRAMRIFT_CAPTURE_PUBLISH = $(if ($Publish) { '1' } else { '0' })
}
$previous = @{}
try {
    foreach ($key in $vars.Keys) {
        $previous[$key] = [Environment]::GetEnvironmentVariable($key, 'Process')
        [Environment]::SetEnvironmentVariable($key, $vars[$key], 'Process')
    }
    & $node.Source $runner
    $code = $LASTEXITCODE
    if (Test-Path -LiteralPath $report -PathType Leaf) { Write-Host "Share only this sanitized JSON after reviewing: $report" }
    if ($code -ne 0) { throw "Capture stopped (exit $code). Inspect the actual Instagram account before trying again." }
} finally {
    foreach ($key in $previous.Keys) { [Environment]::SetEnvironmentVariable($key, $previous[$key], 'Process') }
}
