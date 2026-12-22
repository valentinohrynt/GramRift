[CmdletBinding()]
param(
    [string]$OutputPath = '',
    [int]$TimeoutSeconds = 30,
    [switch]$AllowUnencrypted
)

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

function ConvertFrom-GramRiftSecureString {
    param([Security.SecureString]$SecureValue)
    $bstr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($SecureValue)
    try { return [Runtime.InteropServices.Marshal]::PtrToStringBSTR($bstr) }
    finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($bstr) }
}

function Quote-GramRiftProcessArgument {
    param([string]$Value)
    return '"' + $Value.Replace('"', '\"') + '"'
}

function Invoke-GramRiftGpg {
    param([string]$Arguments, [string]$Passphrase)
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = 'gpg'
    $psi.Arguments = $Arguments
    $psi.UseShellExecute = $false
    $psi.RedirectStandardInput = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.CreateNoWindow = $true
    $proc = [System.Diagnostics.Process]::Start($psi)
    try {
        $proc.StandardInput.WriteLine($Passphrase)
        $proc.StandardInput.Close()
        [void]$proc.StandardOutput.ReadToEnd()
        [void]$proc.StandardError.ReadToEnd()
        $proc.WaitForExit()
        return $proc.ExitCode
    } finally {
        $proc.Dispose()
    }
}

Assert-GramRiftPrerequisites
if ($TimeoutSeconds -lt 5 -or $TimeoutSeconds -gt 300) { throw 'TimeoutSeconds must be between 5 and 300.' }
if (-not (Test-Path -LiteralPath $script:GramRiftDataDir -PathType Container)) {
    throw "Persistent data directory not found: $script:GramRiftDataDir"
}

$gpgCommand = Get-Command gpg -ErrorAction SilentlyContinue
$timestamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$backupDirectory = Join-Path $script:GramRiftRoot 'backups'
if (-not $OutputPath) {
    if (-not $AllowUnencrypted -and $gpgCommand) { $OutputPath = Join-Path $backupDirectory "gramrift-windows-$timestamp.tar.gpg" }
    else { $OutputPath = Join-Path $backupDirectory "gramrift-windows-$timestamp.tar" }
}
if ($AllowUnencrypted) {
    $encrypt = $false
} elseif ($OutputPath -match '\.gpg$') {
    if (-not $gpgCommand) {
        throw 'GPG is required for .gpg backup output but gpg is not installed. No backup archive was created.'
    }
    $encrypt = $true
} elseif ($OutputPath -match '\.tar$') {
    if ($gpgCommand) {
        throw 'Use .tar.gpg for an encrypted backup or pass -AllowUnencrypted for a clearly labeled .tar archive.'
    }
    $encrypt = $false
} else {
    throw 'Backup output must end with .tar.gpg (encrypted) or .tar (unencrypted).'
}
if ($encrypt -and $OutputPath -notmatch '\.gpg$') {
    throw 'Encrypted backup output must end with .gpg.'
}
if (-not $encrypt -and $OutputPath -notmatch '\.tar$') {
    throw 'Unencrypted backup output must end with .tar.'
}
if ($encrypt -and -not $gpgCommand) {
    throw 'GPG was requested (.gpg output) but gpg is not installed. No unencrypted archive was created.'
}
$outputFull = [System.IO.Path]::GetFullPath($OutputPath)
if (Test-Path -LiteralPath $outputFull) { throw "Backup output already exists: $outputFull" }
$dataFull = [System.IO.Path]::GetFullPath($script:GramRiftDataDir).TrimEnd('\') + '\'
if ($outputFull.StartsWith($dataFull, [StringComparison]::OrdinalIgnoreCase)) {
    throw 'Backup output must not be placed inside the live data directory.'
}

if (-not (Test-Path -LiteralPath $backupDirectory)) {
    New-Item -ItemType Directory -Path $backupDirectory | Out-Null
}

$passphrase = $null
if ($encrypt) {
    $secure1 = Read-Host -AsSecureString -Prompt 'Enter a backup encryption passphrase (not stored)'
    $secure2 = Read-Host -AsSecureString -Prompt 'Confirm backup encryption passphrase'
    $plain1 = ConvertFrom-GramRiftSecureString $secure1
    $plain2 = ConvertFrom-GramRiftSecureString $secure2
    if ($plain1 -ne $plain2 -or $plain1.Length -lt 12) {
        $plain1 = $null; $plain2 = $null
        throw 'Passphrase confirmation failed or passphrase is shorter than 12 characters.'
    }
    $passphrase = $plain1
    $plain1 = $null; $plain2 = $null
}

$containerId = Get-GramRiftContainerId
$wasRunning = $false
if ($containerId) {
    $inspectRaw = & docker inspect $containerId 2>$null
    if ($LASTEXITCODE -eq 0 -and $inspectRaw) {
        $state = [string](@($inspectRaw | ConvertFrom-Json)[0].State.Status)
        $wasRunning = ($state -eq 'running' -or $state -eq 'restarting')
    }
}

$tempDirectory = Join-Path ([System.IO.Path]::GetTempPath()) ('gramrift-windows-backup-' + [Guid]::NewGuid().ToString('N'))
$primaryError = $null
$restartError = $null

try {
    if ($wasRunning) {
        Write-GramRiftStep 'Stopping GramRift cleanly to capture a consistent data backup.'
        Invoke-GramRiftCompose -ComposeArgs @('stop', '--timeout', [string]$TimeoutSeconds, 'gramrift')
        if ($LASTEXITCODE -ne 0) { throw 'Failed to stop GramRift before backup.' }
        $afterStop = & docker inspect $containerId 2>$null | ConvertFrom-Json
        if ([string](@($afterStop)[0].State.Status) -ne 'exited') {
            throw 'GramRift did not reach a stopped state; backup aborted without copying active databases.'
        }
    } else {
        Write-GramRiftStep 'GramRift container is not running; creating a filesystem-consistent backup from the stopped data directory.'
    }

    New-Item -ItemType Directory -Path $tempDirectory | Out-Null
    Set-GramRiftPrivateAcl -Path $tempDirectory -Directory
    $stage = Join-Path $tempDirectory 'payload'
    New-Item -ItemType Directory -Path $stage | Out-Null
    $stageData = Join-Path $stage 'data'
    New-Item -ItemType Directory -Path $stageData | Out-Null
    $robocopy = Get-Command robocopy.exe -ErrorAction SilentlyContinue
    if ($robocopy) {
        & robocopy $script:GramRiftDataDir $stageData /E /COPY:DAT /DCOPY:DAT /R:1 /W:1 /NFL /NDL /NJH /NJS /NP | Out-Null
        if ($LASTEXITCODE -gt 7) { throw 'Failed to copy persistent data into the backup staging directory.' }
    } else {
        Get-ChildItem -LiteralPath $script:GramRiftDataDir -Force | ForEach-Object {
            Copy-Item -LiteralPath $_.FullName -Destination $stageData -Recurse -Force
        }
    }
    $configStage = Join-Path $stage 'config'
    New-Item -ItemType Directory -Path $configStage | Out-Null
    Copy-Item -LiteralPath (Join-Path $script:GramRiftRoot 'compose.windows.yaml') -Destination (Join-Path $configStage 'compose.windows.yaml') -Force
    Copy-Item -LiteralPath (Join-Path $script:GramRiftRoot '.env.example') -Destination (Join-Path $configStage '.env.example') -Force
    $restoreNotes = @(
        'GramRift Windows Docker backup payload',
        'This backup contains the complete private data directory (SQLite journals, encrypted session files, local key, browser profile, settings, webhook secrets, API keys and operational state).',
        'The repository .env with Basic Auth and VNC credentials is intentionally excluded and must be preserved separately in a secure location.',
        'Restore only with scripts/windows-restore.ps1 into a new staging directory, verify it, and keep the original data directory until the restored deployment is validated.',
        'Review webhook destinations and pending deliveries before starting a restored gateway; queued deliveries may replay.'
    )
    [System.IO.File]::WriteAllLines((Join-Path $configStage 'RESTORE-NOTES.txt'), $restoreNotes, (New-Object System.Text.UTF8Encoding($false)))
    $metaLines = @(
        'format=gramrift-windows-backup-v1',
        "created_utc=$((Get-Date).ToUniversalTime().ToString('o'))",
        'data_source=data-windows-docker',
        'excluded_secrets=.env (preserve separately)'
    )
    [System.IO.File]::WriteAllLines((Join-Path $stage 'metadata.txt'), $metaLines, (New-Object System.Text.UTF8Encoding($false)))

    $manifestLines = New-Object System.Collections.Generic.List[string]
    foreach ($file in @(Get-ChildItem -LiteralPath $stage -Recurse -Force -File | Sort-Object FullName)) {
        $relative = $file.FullName.Substring($stage.Length + 1).Replace('\', '/')
        if ($relative -eq 'manifest.sha256') { continue }
        $hash = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
        $manifestLines.Add("$hash  $relative")
    }
    if ($manifestLines.Count -eq 0) { throw 'Backup staging directory is unexpectedly empty.' }
    [System.IO.File]::WriteAllLines((Join-Path $stage 'manifest.sha256'), $manifestLines, (New-Object System.Text.UTF8Encoding($false)))

    $tempArchive = Join-Path $tempDirectory 'payload.tar'
    & tar -cf $tempArchive -C $stage .
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $tempArchive)) { throw 'Failed to create the staging tar archive.' }
    $archiveHash = (Get-FileHash -LiteralPath $tempArchive -Algorithm SHA256).Hash.ToLowerInvariant()
    $archiveListing = @(& tar -tf $tempArchive)
    if ($LASTEXITCODE -ne 0 -or $archiveListing.Count -eq 0 -or -not ($archiveListing | Where-Object { $_ -match '^(\./)?data(/|$)' })) {
        throw 'Staging archive verification failed.'
    }

    if ($encrypt) {
        $tempEncrypted = Join-Path $tempDirectory 'payload.tar.gpg'
        $encryptArgs = '--batch --yes --pinentry-mode loopback --passphrase-fd 0 --symmetric --cipher-algo AES256 --output ' + (Quote-GramRiftProcessArgument $tempEncrypted) + ' ' + (Quote-GramRiftProcessArgument $tempArchive)
        $code = Invoke-GramRiftGpg -Arguments $encryptArgs -Passphrase $passphrase
        if ($code -ne 0 -or -not (Test-Path -LiteralPath $tempEncrypted)) { throw 'GPG AES-256 encryption failed; no backup was published.' }
        $tempVerify = Join-Path $tempDirectory 'verify.tar'
        $decryptArgs = '--batch --yes --pinentry-mode loopback --passphrase-fd 0 --output ' + (Quote-GramRiftProcessArgument $tempVerify) + ' --decrypt ' + (Quote-GramRiftProcessArgument $tempEncrypted)
        $verifyCode = Invoke-GramRiftGpg -Arguments $decryptArgs -Passphrase $passphrase
        if ($verifyCode -ne 0 -or -not (Test-Path -LiteralPath $tempVerify)) { throw 'Encrypted backup verification failed; no archive was published.' }
        $verifyHash = (Get-FileHash -LiteralPath $tempVerify -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($verifyHash -ne $archiveHash) { throw 'Encrypted backup round-trip hash mismatch; no archive was published.' }
        $encryptedHash = (Get-FileHash -LiteralPath $tempEncrypted -Algorithm SHA256).Hash
        Move-Item -LiteralPath $tempEncrypted -Destination $outputFull -Force
        $publishedHash = (Get-FileHash -LiteralPath $outputFull -Algorithm SHA256).Hash
        if ($publishedHash -ne $encryptedHash) { throw 'Published backup hash mismatch.' }
        Set-GramRiftPrivateAcl -Path $outputFull
        $size = (Get-Item -LiteralPath $outputFull).Length
        Write-GramRiftStep "Encrypted backup created and verified: $outputFull ($size bytes, GPG AES-256)."
        Write-GramRiftStep 'Store the passphrase separately from the backup; it is not saved by GramRift.'
    } else {
        Move-Item -LiteralPath $tempArchive -Destination $outputFull -Force
        $publishedHash = (Get-FileHash -LiteralPath $outputFull -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($publishedHash -ne $archiveHash) { throw 'Published backup hash mismatch.' }
        Set-GramRiftPrivateAcl -Path $outputFull
        $size = (Get-Item -LiteralPath $outputFull).Length
        if (-not $gpgCommand) {
            Write-GramRiftWarning 'GPG is not installed on this machine. Created an UNENCRYPTED .tar backup archive; it is not encrypted.'
        } elseif ($AllowUnencrypted) {
            Write-GramRiftWarning 'Created an UNENCRYPTED .tar backup archive because -AllowUnencrypted was specified; it is not encrypted.'
        }
        Write-GramRiftStep "Backup created and verified: $outputFull ($size bytes, unencrypted .tar archive)."
        Write-GramRiftStep 'Protect the archive with offline/private storage and delete it when no longer needed.'
    }
} catch {
    $primaryError = $_
} finally {
    $passphrase = $null
    if (Test-Path -LiteralPath $tempDirectory) {
        Remove-Item -LiteralPath $tempDirectory -Recurse -Force -ErrorAction SilentlyContinue
    }
    if ($wasRunning) {
        Write-GramRiftStep 'Restarting GramRift after backup.'
        try {
            Invoke-GramRiftCompose -ComposeArgs @('start', 'gramrift')
            if ($LASTEXITCODE -ne 0) { throw 'Docker Compose start failed.' }
            [void](Wait-GramRiftReady -TimeoutSeconds 120)
            Write-GramRiftStep 'GramRift restarted and is healthy.'
        } catch {
            $restartError = $_
        }
    }
}

if ($primaryError) { throw $primaryError }
if ($restartError) {
    Show-GramRiftRecentLogs -Tail 30
    throw "Backup finished but GramRift restart/readiness failed: $($restartError.Exception.Message)"
}
