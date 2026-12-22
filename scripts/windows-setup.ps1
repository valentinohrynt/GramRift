[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-common.ps1')
Set-Location $script:GramRiftRoot

Assert-GramRiftPrerequisites

if (-not (Test-Path -LiteralPath (Join-Path $script:GramRiftRoot 'compose.windows.yaml'))) {
    throw 'compose.windows.yaml is missing; run this script from the GramRift repository checkout.'
}

# Create the isolated Windows Docker data directory if necessary.
if (Test-Path -LiteralPath $script:GramRiftDataDir -PathType Leaf) {
    throw 'data-windows-docker exists as a file; expected a directory.'
}
if (-not (Test-Path -LiteralPath $script:GramRiftDataDir)) {
    New-Item -ItemType Directory -Path $script:GramRiftDataDir | Out-Null
}
Set-GramRiftPrivateAcl -Path $script:GramRiftDataDir -Directory

if (-not (Test-Path -LiteralPath $script:GramRiftEnvFile)) {
    $random = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    try {
        $basicBytes = New-Object byte[] 32
        $random.GetBytes($basicBytes)
        $basicPassword = ([System.BitConverter]::ToString($basicBytes)).Replace('-', '').ToLowerInvariant()
        $alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789'
        $limit = 256 - (256 % $alphabet.Length)
        $vncChars = New-Object System.Collections.Generic.List[string]
        while ($vncChars.Count -lt 8) {
            $buffer = New-Object byte[] 32
            $random.GetBytes($buffer)
            foreach ($byte in $buffer) {
                if ([int]$byte -lt $limit) {
                    $vncChars.Add([string]$alphabet[([int]$byte % $alphabet.Length)])
                    if ($vncChars.Count -eq 8) { break }
                }
            }
        }
        $vncPassword = -join $vncChars
    } finally {
        $random.Dispose()
    }
    $lines = @(
        '# GramRift Windows Docker Desktop credentials. Generated locally; do not commit or share.',
        "APP_BASIC_AUTH=admin:${basicPassword}",
        "GRAMRIFT_VNC_PASSWORD=${vncPassword}"
    )
    [System.IO.File]::WriteAllLines($script:GramRiftEnvFile, $lines, (New-Object System.Text.ASCIIEncoding))
    $basicPassword = $null
    $vncPassword = $null
    Write-GramRiftStep 'Created a private .env with generated Basic Auth and separate VNC credentials (values hidden).'
} else {
    Write-GramRiftStep 'Preserving existing .env; validating required configuration without displaying values.'
}

Set-GramRiftPrivateAcl -Path $script:GramRiftEnvFile
[void](Assert-GramRiftDotEnv)

Invoke-GramRiftCompose -ComposeArgs @('config', '--quiet')
if ($LASTEXITCODE -ne 0) {
    throw 'compose.windows.yaml configuration validation failed.'
}

Write-GramRiftStep "Private data directory is ready: $script:GramRiftDataDir"
Write-GramRiftStep 'Windows Docker configuration is valid. Credentials are stored in .env with restricted ACLs.'
Write-GramRiftStep 'Next: run scripts/windows-up.ps1 to build and start GramRift.'
