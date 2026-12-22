[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$ArchivePath,
    [Parameter(Mandatory = $true)][string]$StagingDirectory,
    [switch]$Activate,
    [int]$TimeoutSeconds = 30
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

function Invoke-GramRiftGpgDecrypt {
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

$archiveFull = [System.IO.Path]::GetFullPath($ArchivePath)
if (-not (Test-Path -LiteralPath $archiveFull -PathType Leaf)) { throw "Archive not found: $archiveFull" }
$stagingFull = [System.IO.Path]::GetFullPath($StagingDirectory)
$dataRoot = [System.IO.Path]::GetFullPath($script:GramRiftDataDir).TrimEnd('\') + '\'
if ($stagingFull.Equals([System.IO.Path]::GetFullPath($script:GramRiftDataDir), [StringComparison]::OrdinalIgnoreCase) -or $stagingFull.StartsWith($dataRoot, [StringComparison]::OrdinalIgnoreCase)) {
    throw 'Restore staging directory must be separate from the live data directory.'
}
if (Test-Path -LiteralPath $stagingFull) {
    $existing = @(Get-ChildItem -LiteralPath $stagingFull -Force -ErrorAction SilentlyContinue)
    if ($existing.Count -gt 0) { throw 'Restore staging directory must be new or empty.' }
} else {
    New-Item -ItemType Directory -Path $stagingFull | Out-Null
}
Set-GramRiftPrivateAcl -Path $stagingFull -Directory

$workDirectory = Join-Path ([System.IO.Path]::GetTempPath()) ('gramrift-windows-restore-' + [Guid]::NewGuid().ToString('N'))
$passphrase = $null
$createdStaging = $false
$extracted = $false
try {
    New-Item -ItemType Directory -Path $workDirectory | Out-Null
    Set-GramRiftPrivateAcl -Path $workDirectory -Directory

    $tarPath = $archiveFull
    $wasEncrypted = $archiveFull.EndsWith('.gpg', [StringComparison]::OrdinalIgnoreCase)
    if ($wasEncrypted) {
        $gpgCommand = Get-Command gpg -ErrorAction SilentlyContinue
        if (-not $gpgCommand) { throw 'GPG is required to decrypt this .gpg archive but is not installed.' }
        $secure = Read-Host -AsSecureString -Prompt 'Enter backup decryption passphrase (not stored)'
        $passphrase = ConvertFrom-GramRiftSecureString $secure
        $tarPath = Join-Path $workDirectory 'archive.tar'
        $decryptArgs = '--batch --yes --pinentry-mode loopback --passphrase-fd 0 --output ' + (Quote-GramRiftProcessArgument $tarPath) + ' --decrypt ' + (Quote-GramRiftProcessArgument $archiveFull)
        $code = Invoke-GramRiftGpgDecrypt -Arguments $decryptArgs -Passphrase $passphrase
        if ($code -ne 0 -or -not (Test-Path -LiteralPath $tarPath)) { throw 'GPG decryption or integrity verification failed.' }
    } else {
        Write-GramRiftWarning 'The selected archive is an unencrypted .tar file. Treat it as sensitive private data.'
    }

    $listing = @(& tar -tf $tarPath 2>$null)
    if ($LASTEXITCODE -ne 0 -or $listing.Count -eq 0) { throw 'Archive listing failed or archive is empty.' }
    $verbose = @(& tar -tvf $tarPath 2>$null)
    foreach ($line in $verbose) {
        $trimmedLine = ([string]$line).TrimStart()
        if ($trimmedLine.Length -gt 0 -and $trimmedLine[0] -ne '-' -and $trimmedLine[0] -ne 'd') {
            throw 'Archive contains a symlink, hardlink, or unsupported member type; restore rejected.'
        }
    }

    $hasData = $false
    $hasManifest = $false
    $hasCompose = $false
    foreach ($rawName in $listing) {
        $name = ([string]$rawName).Trim().Replace('\', '/')
        if ($name -eq '.' -or $name -eq './' -or $name -eq '') { continue }
        if ($name.StartsWith('./')) { $name = $name.Substring(2) }
        if ($name.StartsWith('/') -or $name -match '^[A-Za-z]:' -or $name -match '(^|/)\.\.($|/)') {
            throw 'Archive contains an unsafe absolute or parent-traversal path; restore rejected.'
        }
        if ($name -match '^(data|config)(/.*)?$' -or $name -eq 'metadata.txt' -or $name -eq 'manifest.sha256') {
            if ($name -eq 'data' -or $name.StartsWith('data/')) { $hasData = $true }
            if ($name -eq 'manifest.sha256') { $hasManifest = $true }
            if ($name -eq 'config/compose.windows.yaml') { $hasCompose = $true }
        } else {
            throw 'Archive contains an unexpected top-level member; restore rejected.'
        }
    }
    if (-not $hasData -or -not $hasManifest -or -not $hasCompose) {
        throw 'Archive is missing required GramRift Windows backup content (data, manifest.sha256, config/compose.windows.yaml).'
    }

    & tar -xf $tarPath -C $stagingFull
    if ($LASTEXITCODE -ne 0) { throw 'Archive extraction failed.' }
    $extracted = $true

    $manifestPath = Join-Path $stagingFull 'manifest.sha256'
    if (-not (Test-Path -LiteralPath $manifestPath -PathType Leaf)) { throw 'Extracted manifest.sha256 is missing.' }
    $manifestEntries = @{}
    foreach ($line in Get-Content -LiteralPath $manifestPath) {
        if ([string]::IsNullOrWhiteSpace($line)) { continue }
        if ($line -notmatch '^([0-9a-f]{64})\s{2}(.+)$') { throw 'Invalid manifest entry in archive.' }
        $expectedHash = $Matches[1].ToLowerInvariant()
        $relative = $Matches[2].Replace('\', '/')
        if ($relative.StartsWith('/') -or $relative -match '^[A-Za-z]:' -or $relative -match '(^|/)\.\.($|/)') {
            throw 'Manifest contains an unsafe path.'
        }
        if ($manifestEntries.ContainsKey($relative)) { throw 'Manifest contains duplicate paths.' }
        $manifestEntries[$relative] = $expectedHash
    }
    if ($manifestEntries.Count -eq 0) { throw 'Manifest is empty.' }

    $verifiedFiles = 0
    foreach ($relative in $manifestEntries.Keys) {
        $candidate = [System.IO.Path]::GetFullPath((Join-Path $stagingFull ($relative.Replace('/', '\'))))
        if (-not $candidate.StartsWith($stagingFull.TrimEnd('\') + '\', [StringComparison]::OrdinalIgnoreCase)) {
            throw 'Manifest path escapes the staging directory.'
        }
        if (-not (Test-Path -LiteralPath $candidate -PathType Leaf)) { throw 'Manifest-listed file is missing after extraction.' }
        $actual = (Get-FileHash -LiteralPath $candidate -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actual -ne $manifestEntries[$relative]) { throw "Manifest hash mismatch for $relative." }
        $verifiedFiles++
    }
    $extractedFiles = @(Get-ChildItem -LiteralPath $stagingFull -Recurse -Force -File | Where-Object { $_.Name -ne 'manifest.sha256' -or $_.DirectoryName -ne $stagingFull })
    if ($extractedFiles.Count -ne $verifiedFiles) { throw 'Extracted file count does not match manifest; unexpected files found.' }

    $stagedData = Join-Path $stagingFull 'data'
    if (-not (Test-Path -LiteralPath $stagedData -PathType Container)) { throw 'Extracted data directory is missing.' }
    if (-not (Test-Path -LiteralPath (Join-Path $stagingFull 'config\compose.windows.yaml') -PathType Leaf)) { throw 'Extracted deployment configuration is missing.' }
    $databaseCount = 0
    $python = Get-Command python -ErrorAction SilentlyContinue
    foreach ($db in @(Get-ChildItem -LiteralPath $stagedData -Recurse -Force -File -Filter 'gateway.db' -ErrorAction SilentlyContinue)) {
        $databaseCount++
        if ($python) {
            $check = & $python.Source -c "import sqlite3,sys; c=sqlite3.connect('file:'+sys.argv[1]+'?mode=ro',uri=True); print(c.execute('PRAGMA integrity_check').fetchone()[0]); c.close()" $db.FullName 2>$null
            if ($LASTEXITCODE -ne 0 -or ([string]($check | Select-Object -First 1)).Trim() -ne 'ok') {
                throw 'Restored SQLite database failed integrity_check.'
            }
        }
    }
    $sessionPresent = (Test-Path -LiteralPath (Join-Path $stagedData 'session.enc')) -or (Test-Path -LiteralPath (Join-Path $stagedData 'session.json'))
    Write-GramRiftStep "Restore staging verified: $stagingFull ($verifiedFiles files; databases=$databaseCount; session_files_present=$sessionPresent)."
    Write-GramRiftStep 'The live data directory and running service were not changed by staging.'

    if ($Activate) {
        $containerId = Get-GramRiftContainerId
        if ($containerId) {
            $state = [string](@((& docker inspect $containerId 2>$null | ConvertFrom-Json))[0].State.Status)
            if ($state -eq 'running' -or $state -eq 'restarting') {
                Write-GramRiftStep 'Stopping GramRift before switching the live data directory.'
                Invoke-GramRiftCompose -ComposeArgs @('stop', '--timeout', [string]$TimeoutSeconds, 'gramrift')
                if ($LASTEXITCODE -ne 0) { throw 'Failed to stop GramRift before restoring the data directory.' }
                $state = [string](@((& docker inspect $containerId 2>$null | ConvertFrom-Json))[0].State.Status)
                if ($state -ne 'exited') { throw 'GramRift did not stop safely; activation aborted.' }
            }
        }

        $oldData = ''
        if (Test-Path -LiteralPath $script:GramRiftDataDir) {
            $oldData = $script:GramRiftDataDir + '.before-restore-' + (Get-Date -Format 'yyyyMMdd-HHmmss')
            if (Test-Path -LiteralPath $oldData) { throw 'Previous-data recovery path already exists.' }
            Move-Item -LiteralPath $script:GramRiftDataDir -Destination $oldData
        }
        try {
            New-Item -ItemType Directory -Path $script:GramRiftDataDir | Out-Null
            $robocopy = Get-Command robocopy.exe -ErrorAction SilentlyContinue
            if ($robocopy) {
                & robocopy $stagedData $script:GramRiftDataDir /E /COPY:DAT /DCOPY:DAT /R:1 /W:1 /NFL /NDL /NJH /NJS /NP | Out-Null
                if ($LASTEXITCODE -gt 7) { throw 'Failed to copy restored data into the live data directory.' }
            } else {
                Get-ChildItem -LiteralPath $stagedData -Force | ForEach-Object {
                    Copy-Item -LiteralPath $_.FullName -Destination $script:GramRiftDataDir -Recurse -Force
                }
            }
            Set-GramRiftPrivateAcl -Path $script:GramRiftDataDir -Directory
            $stagedFiles = @(Get-ChildItem -LiteralPath $stagedData -Recurse -Force -File)
            $liveFiles = @(Get-ChildItem -LiteralPath $script:GramRiftDataDir -Recurse -Force -File)
            $stagedBytes = ($stagedFiles | Measure-Object Length -Sum).Sum
            $liveBytes = ($liveFiles | Measure-Object Length -Sum).Sum
            if ($stagedFiles.Count -ne $liveFiles.Count -or $stagedBytes -ne $liveBytes) {
                throw 'Restored live data copy verification failed (file count/byte mismatch).'
            }
            $liveVerified = 0
            foreach ($relative in $manifestEntries.Keys) {
                if (-not $relative.StartsWith('data/') -or $relative.Length -le 5) { continue }
                $liveRelative = $relative.Substring(5).Replace('/', '\')
                $livePath = Join-Path $script:GramRiftDataDir $liveRelative
                if (-not (Test-Path -LiteralPath $livePath -PathType Leaf)) { throw 'Restored live data file missing during verification.' }
                $liveHash = (Get-FileHash -LiteralPath $livePath -Algorithm SHA256).Hash.ToLowerInvariant()
                if ($liveHash -ne $manifestEntries[$relative]) { throw 'Restored live data hash verification failed.' }
                $liveVerified++
            }
            Write-GramRiftStep "Restored data activated at $script:GramRiftDataDir (verified $liveVerified data file hashes)."
            if ($oldData) { Write-GramRiftStep "Original live data preserved at: $oldData" }
            Write-GramRiftStep 'The container remains STOPPED. Review webhook destinations and pending delivery/queue state before starting GramRift; pending webhooks may replay after a full restore.'
            Write-GramRiftStep 'After review, start with scripts/windows-up.ps1 and validate the Instagram session and dashboard.'
        } catch {
            if (Test-Path -LiteralPath $script:GramRiftDataDir) {
                Remove-Item -LiteralPath $script:GramRiftDataDir -Recurse -Force -ErrorAction SilentlyContinue
            }
            if ($oldData -and (Test-Path -LiteralPath $oldData)) {
                Move-Item -LiteralPath $oldData -Destination $script:GramRiftDataDir -ErrorAction SilentlyContinue
            }
            throw
        }
    } else {
        Write-GramRiftStep 'Staged restore ready. Nothing was activated and no service was started.'
        Write-GramRiftStep 'Review the staged contents and webhook destinations, then re-run with -Activate to stop GramRift safely, preserve the old data directory, and switch the live data.'
    }
} finally {
    $passphrase = $null
    if (Test-Path -LiteralPath $workDirectory) {
        Remove-Item -LiteralPath $workDirectory -Recurse -Force -ErrorAction SilentlyContinue
    }
    if (-not $Activate -and $extracted -eq $false -and (Test-Path -LiteralPath $stagingFull)) {
        $remaining = @(Get-ChildItem -LiteralPath $stagingFull -Force -ErrorAction SilentlyContinue)
        if ($remaining.Count -eq 0) { Remove-Item -LiteralPath $stagingFull -Force -ErrorAction SilentlyContinue }
    }
}
