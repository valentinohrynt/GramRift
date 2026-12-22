# Shared helpers for the GramRift Windows Docker Desktop deployment.

$script:GramRiftScriptsDir = $PSScriptRoot
$script:GramRiftRoot = Split-Path -Parent $PSScriptRoot
$script:GramRiftComposeFile = Join-Path $script:GramRiftRoot 'compose.windows.yaml'
$script:GramRiftProject = 'gramrift-windows'
$script:GramRiftDataDir = Join-Path $script:GramRiftRoot 'data-windows-docker'
$script:GramRiftEnvFile = Join-Path $script:GramRiftRoot '.env'

function Write-GramRiftStep {
    param([string]$Message)
    Write-Host "[GramRift Windows] $Message"
}

function Write-GramRiftWarning {
    param([string]$Message)
    Write-Warning "[GramRift Windows] $Message"
}

function Assert-GramRiftPrerequisites {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw 'Docker CLI not found. Install and start Docker Desktop.'
    }
    & docker version --format '{{.Server.Version}}' 2>$null | Out-Null
    if ($LASTEXITCODE -ne 0) {
        throw 'Docker Desktop engine is not reachable. Start Docker Desktop and try again.'
    }
    $osType = (& docker info --format '{{.OSType}}' 2>$null | Out-String).Trim()
    if ($LASTEXITCODE -ne 0 -or $osType -ne 'linux') {
        throw 'GramRift on Windows requires Docker Desktop with Linux containers enabled.'
    }
    & docker compose version 2>$null | Out-Null
    if ($LASTEXITCODE -ne 0) {
        throw 'Docker Compose plugin is not available.'
    }
    foreach ($relative in @('compose.windows.yaml', 'Dockerfile', 'deploy\remote-browser.sh')) {
        if (-not (Test-Path -LiteralPath (Join-Path $script:GramRiftRoot $relative))) {
            throw "Expected GramRift project file is missing: $relative"
        }
    }
}

function Invoke-GramRiftCompose {
    param([string[]]$ComposeArgs)
    & docker compose --project-name $script:GramRiftProject --file $script:GramRiftComposeFile --project-directory $script:GramRiftRoot @ComposeArgs
}

function Get-GramRiftContainerId {
    $id = @(& docker ps --all --filter "label=com.docker.compose.project=$script:GramRiftProject" --filter "label=com.docker.compose.service=gramrift" --format '{{.ID}}' 2>$null)
    if ($LASTEXITCODE -ne 0 -or $id.Count -eq 0) { return '' }
    return ([string]$id[0]).Trim()
}

function Read-GramRiftDotEnv {
    param([string]$Path = $script:GramRiftEnvFile)
    if (-not (Test-Path -LiteralPath $Path)) { return $null }
    $map = @{}
    foreach ($line in Get-Content -LiteralPath $Path) {
        $trimmed = $line.Trim()
        if ($trimmed.Length -eq 0 -or $trimmed.StartsWith('#')) { continue }
        $index = $trimmed.IndexOf('=')
        if ($index -lt 1) { throw 'Invalid entry in .env' }
        $key = $trimmed.Substring(0, $index).Trim()
        $value = $trimmed.Substring($index + 1).Trim()
        if ($value.Length -ge 2 -and (($value.StartsWith('"') -and $value.EndsWith('"')) -or ($value.StartsWith("'") -and $value.EndsWith("'")))) {
            $value = $value.Substring(1, $value.Length - 2)
        }
        $map[$key] = $value
    }
    return $map
}

function Assert-GramRiftDotEnv {
    param([string]$Path = $script:GramRiftEnvFile)
    if (-not (Test-Path -LiteralPath $Path)) {
        throw '.env is missing. Run scripts/windows-setup.ps1 first.'
    }
    $map = Read-GramRiftDotEnv -Path $Path
    foreach ($key in @('APP_BASIC_AUTH', 'GRAMRIFT_VNC_PASSWORD')) {
        if (-not $map.ContainsKey($key) -or [string]::IsNullOrWhiteSpace([string]$map[$key])) {
            throw ".env is missing required configuration key: $key"
        }
    }
    $entries = ([string]$map['APP_BASIC_AUTH']).Split(',')
    foreach ($entry in $entries) {
        $pair = $entry.Trim()
        $colon = $pair.IndexOf(':')
        if ($colon -lt 1 -or $colon -ge ($pair.Length - 1)) {
            throw 'APP_BASIC_AUTH must use username:password format.'
        }
        $password = $pair.Substring($colon + 1)
        if ($password.Length -lt 24 -or $password -eq 'admin' -or $password -eq 'password') {
            throw 'APP_BASIC_AUTH contains a weak or default password. Run scripts/windows-setup.ps1 with a private .env.'
        }
    }
    $vnc = [string]$map['GRAMRIFT_VNC_PASSWORD']
    if ($vnc.Length -lt 8) {
        throw 'GRAMRIFT_VNC_PASSWORD must contain at least 8 characters (legacy RFB maximum is 8).'
    }
    return $map
}

function Set-GramRiftPrivateAcl {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [switch]$Directory
    )
    if (-not (Test-Path -LiteralPath $Path)) { throw "Path not found for ACL: $Path" }
    $identity = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
    $args = @($Path, '/inheritance:r')
    if ($Directory) {
        $grants = @("${identity}:(OI)(CI)F", 'NT AUTHORITY\SYSTEM:(OI)(CI)F', 'BUILTIN\Administrators:(OI)(CI)F')
    } else {
        $grants = @("${identity}:F", 'NT AUTHORITY\SYSTEM:F', 'BUILTIN\Administrators:F')
    }
    foreach ($grant in $grants) { $args += @('/grant:r', $grant) }
    & icacls @args | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "Failed to restrict Windows ACL on $Path" }
}

function Get-GramRiftBasicAuthHeader {
    $map = Assert-GramRiftDotEnv
    $first = ([string]$map['APP_BASIC_AUTH']).Split(',')[0].Trim()
    $colon = $first.IndexOf(':')
    $user = $first.Substring(0, $colon)
    $password = $first.Substring($colon + 1)
    $bytes = [System.Text.Encoding]::UTF8.GetBytes("${user}:${password}")
    return 'Basic ' + [System.Convert]::ToBase64String($bytes)
}

function Invoke-GramRiftHttp {
    param(
        [Parameter(Mandatory = $true)][string]$Url,
        [string]$AuthHeader = '',
        [int]$TimeoutSeconds = 10
    )
    $handler = New-Object System.Net.Http.HttpClientHandler
    $handler.UseProxy = $false
    $client = New-Object System.Net.Http.HttpClient -ArgumentList $handler
    $client.Timeout = [TimeSpan]::FromSeconds($TimeoutSeconds)
    try {
        $request = New-Object System.Net.Http.HttpRequestMessage
        $request.Method = [System.Net.Http.HttpMethod]::Get
        $request.RequestUri = [Uri]$Url
        if ($AuthHeader) { $request.Headers.TryAddWithoutValidation('Authorization', $AuthHeader) | Out-Null }
        $response = $client.SendAsync($request).GetAwaiter().GetResult()
        try {
            $content = $response.Content.ReadAsStringAsync().GetAwaiter().GetResult()
            return [pscustomobject]@{ StatusCode = [int]$response.StatusCode; Content = $content }
        } finally {
            $response.Dispose()
            $request.Dispose()
        }
    } finally {
        $client.Dispose()
        $handler.Dispose()
    }
}

function Test-GramRiftPublishedPorts {
    $containerId = Get-GramRiftContainerId
    if (-not $containerId) { throw 'GramRift container does not exist.' }
    $ports = @(& docker port $containerId 2>$null)
    if ($LASTEXITCODE -ne 0) { throw 'Unable to inspect published Docker ports.' }
    $expected = @('18743/tcp -> 127.0.0.1:18743', '18745/tcp -> 127.0.0.1:18745')
    foreach ($entry in $expected) {
        if ($ports -notcontains $entry) {
            throw "Unexpected published ports. Expected '$entry'; found: $($ports -join '; ')"
        }
    }
    foreach ($entry in $ports) {
        if ($entry -match '^18746/' -or ($entry -notmatch '^18743/tcp -> 127\.0\.0\.1:18743$' -and $entry -notmatch '^18745/tcp -> 127\.0\.0\.1:18745$')) {
            throw "Unexpected or non-loopback published port: $entry"
        }
    }
    return $ports
}

function Wait-GramRiftReady {
    param([int]$TimeoutSeconds = 180)
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    $last = 'container not created'
    while ((Get-Date) -lt $deadline) {
        $containerId = Get-GramRiftContainerId
        if ($containerId) {
            $inspectRaw = & docker inspect $containerId 2>$null
            if ($LASTEXITCODE -eq 0 -and $inspectRaw) {
                $info = @($inspectRaw | ConvertFrom-Json)[0]
                $state = [string]$info.State.Status
                $health = if ($info.State.Health) { [string]$info.State.Health.Status } else { 'none' }
                $last = "container=$state health=$health"
                if ($state -eq 'running' -and ($health -eq 'healthy' -or $health -eq 'none')) {
                    try {
                        $healthResult = Invoke-GramRiftHttp -Url 'http://127.0.0.1:18743/health' -TimeoutSeconds 3
                        $auth = Get-GramRiftBasicAuthHeader
                        $dashboardResult = Invoke-GramRiftHttp -Url 'http://127.0.0.1:18743/' -AuthHeader $auth -TimeoutSeconds 3
                        $novncResult = Invoke-GramRiftHttp -Url 'http://127.0.0.1:18745/vnc.html' -TimeoutSeconds 3
                        if ($healthResult.StatusCode -eq 200 -and $dashboardResult.StatusCode -eq 200 -and $novncResult.StatusCode -eq 200) {
                            [void](Test-GramRiftPublishedPorts)
                            return [pscustomobject]@{
                                ContainerId = $containerId
                                Health = $health
                                DashboardStatus = $dashboardResult.StatusCode
                                NoVNCStatus = $novncResult.StatusCode
                            }
                        }
                        $last = "container=$state health=$health endpoints health=$($healthResult.StatusCode) dashboard=$($dashboardResult.StatusCode) noVNC=$($novncResult.StatusCode)"
                    } catch {
                        $last = "container=$state health=$health endpoint check failed: $($_.Exception.Message)"
                    }
                }
            }
        }
        Start-Sleep -Seconds 2
    }
    throw "GramRift did not become ready within $TimeoutSeconds seconds ($last). Run scripts/windows-logs.ps1 for details."
}

function Show-GramRiftRecentLogs {
    param([int]$Tail = 30)
    $containerId = Get-GramRiftContainerId
    if (-not $containerId) { return }
    $raw = (& docker logs --tail $Tail $containerId 2>&1 | Out-String)
    try {
        $map = Read-GramRiftDotEnv
        if ($map) {
            foreach ($key in @('APP_BASIC_AUTH', 'GRAMRIFT_VNC_PASSWORD')) {
                $value = [string]$map[$key]
                if ($value) { $raw = $raw.Replace($value, '[redacted]') }
            }
        }
    } catch { }
    $raw = $raw -replace '(?i)(authorization\s*[:=]\s*)[^\r\n]+', '$1[redacted]'
    Write-Host "Recent GramRift container logs (secrets redacted):"
    Write-Host $raw.TrimEnd()
}
