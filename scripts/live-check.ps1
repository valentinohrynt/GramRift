param(
 [ValidateSet(24,48,72)][int]$Hours=24,
 [ValidateRange(15,300)][int]$IntervalSeconds=30,
 [ValidateRange(1,65535)][int]$Port=18743,
 [string]$Profile="default",
 [string]$OutputFile="gramrift-live-check.jsonl"
)
$ErrorActionPreference="Stop"
if(Test-Path -LiteralPath $OutputFile){throw "Choose a new report filename; refusing to overwrite a prior run."}
$credential=Get-Credential -Message "Local GramRift Basic Auth (not your Instagram password)"
if(!$credential){throw "Credentials required."}
$token=[Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($credential.UserName+":"+$credential.GetNetworkCredential().Password))
$headers=@{Authorization="Basic $token";"X-GramRift-Profile"=$Profile}
$base="http://127.0.0.1:$Port"
function Read-Local([string]$Path){Invoke-RestMethod -Method Get -Uri ($base+$Path) -Headers $headers -TimeoutSec 15}
function Write-Report($row){$row | ConvertTo-Json -Depth 8 -Compress | Add-Content -LiteralPath $OutputFile -Encoding UTF8}
$start=[DateTime]::UtcNow
$end=$start.AddHours($Hours)
$samples=0;$connected=0;$errors=0
$initial=Read-Local "/app/status"
if($initial.state -ne "CONNECTED"){throw "Connect the selected authorized Instagram profile first."}
$expectedAccount=[string]$initial.account_id
Write-Report @{kind="start";utc=$start.ToString("o");hours=$Hours;interval_seconds=$IntervalSeconds;profile=$Profile;note="Observational samples only; manual message and webhook verification required"}
while([DateTime]::UtcNow -lt $end){
 $samples++
 try{
  $status=Read-Local "/app/status"
  $diag=Read-Local "/app/diagnostics"
  if([string]$status.account_id -ne $expectedAccount){throw "Account changed during test."}
  if($status.state -eq "CONNECTED"){$connected++}
  Write-Report @{kind="sample";utc=[DateTime]::UtcNow.ToString("o");state=$status.state;transport=$diag.transport;cursor=$diag.cursor;reconnects=$diag.reconnects;deltas=$diag.deltas;unhandled=$diag.unhandled_deltas;recovery_result=$diag.recovery_result}
 }catch{$errors++;Write-Report @{kind="sample_error";utc=[DateTime]::UtcNow.ToString("o");note="Request failed or account changed"}}
 Start-Sleep -Seconds $IntervalSeconds
}
Write-Report @{kind="end";utc=[DateTime]::UtcNow.ToString("o");samples=$samples;connected_samples=$connected;request_errors=$errors;acceptance="manual_review_required"}
Write-Host "Observation report: $OutputFile. Check controlled test messages and webhook receiver logs before declaring acceptance."
