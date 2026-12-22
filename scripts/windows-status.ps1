[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

Assert-GramRiftPrerequisites
$containerId = Get-GramRiftContainerId
if (-not $containerId) {
    Write-Host 'GramRift Windows container: not created'
    Write-Host 'Dashboard:      http://127.0.0.1:18743 (not running)'
    Write-Host 'noVNC browser:  http://127.0.0.1:18745/vnc.html (not running)'
    exit 0
}

$inspectRaw = & docker inspect $containerId 2>$null
if ($LASTEXITCODE -ne 0 -or -not $inspectRaw) { throw 'Unable to inspect GramRift container.' }
$info = @($inspectRaw | ConvertFrom-Json)[0]
$state = [string]$info.State.Status
$health = if ($info.State.Health) { [string]$info.State.Health.Status } else { 'none' }
$startedAt = [DateTimeOffset]::Parse([string]$info.State.StartedAt)
$uptime = [TimeSpan]([DateTimeOffset]::UtcNow - $startedAt)
$uptimeText = if ($state -eq 'running') { '{0:hh\:mm\:ss}' -f $uptime } else { 'not running' }
$dataMount = @($info.Mounts | Where-Object { $_.Destination -eq '/app/data' } | ForEach-Object { "$($_.Source) -> $($_.Destination)" })
$ports = @(& docker port $containerId 2>$null)

Write-Host "Container:              $($info.Name.TrimStart('/')) ($containerId)"
Write-Host "Container state:        $state"
Write-Host "Health state:           $health"
Write-Host "Image:                  $($info.Config.Image) ($($info.Image))"
Write-Host "Runtime uptime:         $uptimeText"
Write-Host "Restart count:          $($info.RestartCount)"
Write-Host "Dashboard endpoint:     http://127.0.0.1:18743"
Write-Host "noVNC endpoint:         http://127.0.0.1:18745/vnc.html"
Write-Host "Persistent data mount:  $($dataMount -join '; ')"
Write-Host "Published ports:        $($ports -join '; ')"

# Separate process health from Instagram session/connection state.
try {
    $healthHttp = Invoke-GramRiftHttp -Url 'http://127.0.0.1:18743/health' -TimeoutSeconds 5
    $auth = Get-GramRiftBasicAuthHeader
    $diagHttp = Invoke-GramRiftHttp -Url 'http://127.0.0.1:18743/app/diagnostics' -AuthHeader $auth -TimeoutSeconds 5
    $statusHttp = Invoke-GramRiftHttp -Url 'http://127.0.0.1:18743/app/status' -AuthHeader $auth -TimeoutSeconds 5
    $appHealthy = ($healthHttp.StatusCode -eq 200 -and $state -eq 'running')
    $diag = if ($diagHttp.StatusCode -eq 200) { $diagHttp.Content | ConvertFrom-Json } else { $null }
    $status = if ($statusHttp.StatusCode -eq 200) { $statusHttp.Content | ConvertFrom-Json } else { $null }
    $saved = if ($diag -and $null -ne $diag.saved_session) { [bool]$diag.saved_session } else { $false }
    $connected = if ($diag -and $null -ne $diag.stream_connected) { [bool]$diag.stream_connected } elseif ($status -and $status.state) { [string]$status.state -eq 'CONNECTED' } else { $false }
    $inboxValidated = if ($diag -and $null -ne $diag.session_validated) { [bool]$diag.session_validated } else { $false }
    $igState = if ($status -and $status.state) { [string]$status.state } else { 'unavailable' }
    Write-Host "Application healthy:    $appHealthy (HTTP health $($healthHttp.StatusCode))"
    Write-Host "Instagram session saved: $saved"
    Write-Host "Instagram connected:    $connected (state: $igState)"
    Write-Host "Instagram inbox validated: $inboxValidated"
} catch {
    Write-Host 'Application diagnostics: unavailable (check container health and local .env)'
    Write-Host 'Instagram session saved: unknown'
    Write-Host 'Instagram connected:    unknown'
    Write-Host 'Instagram inbox validated: unknown'
}
