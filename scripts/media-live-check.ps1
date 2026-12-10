param(
 [ValidateRange(1,65535)][int]$Port=18743,
 [ValidatePattern('^(default|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})$')][string]$Profile="default",
 [string]$OutputFile=("gramrift-media-check-"+[DateTime]::UtcNow.ToString("yyyyMMddTHHmmssZ")+".json"),
 [ValidateRange(15,90)][int]$TimeoutSeconds=35,
 [switch]$VerifyReceipt
)
$ErrorActionPreference="Stop"
if(Test-Path -LiteralPath $OutputFile){throw "Choose a new report filename."}
Write-Host "GramRift media check - no Instagram publishing or deletion."
Write-Host "Enter LOCAL GramRift Basic Auth below (not Instagram credentials)."
$username=Read-Host "GramRift username"
if([string]::IsNullOrWhiteSpace($username)){throw "Local username required."}
$password=Read-Host "GramRift password" -AsSecureString
$credential=[System.Management.Automation.PSCredential]::new($username,$password)
$token=[Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($credential.UserName+":"+$credential.GetNetworkCredential().Password))
$headers=@{Authorization="Basic $token";"X-GramRift-Profile"=$Profile}
$base="http://127.0.0.1:$Port"
function Read-Local([string]$Path){
 # Never print query values, credentials, or raw upstream responses.
 $label=($Path -split '\?',2)[0]
 $timeout=$TimeoutSeconds
 if($label -in @("/app/status","/social/capabilities","/social/web/publish-receipts")){$timeout=10}
 $timer=[System.Diagnostics.Stopwatch]::StartNew()
 Write-Host ("[{0:HH:mm:ss}] Checking {1} (timeout {2}s)..." -f (Get-Date),$label,$timeout)
 try{
  $result=Invoke-RestMethod -Method Get -Uri ($base+$Path) -Headers $headers -TimeoutSec $timeout
  Write-Host ("  Response received in {0:N1}s" -f $timer.Elapsed.TotalSeconds)
  return $result
 }catch{
  Write-Host ("  Request failed after {0:N1}s (HTTP {1})" -f $timer.Elapsed.TotalSeconds,(Http-Code $_)) -ForegroundColor Yellow
  throw
 }
}
function Http-Code($Failure){
 try{if($Failure.Exception.Response){return [int]$Failure.Exception.Response.StatusCode}}catch{}
 return 0
}
function Assert-Account {
 $state=Read-Local "/app/status"
 if($state.state -ne "CONNECTED" -or [string]$state.account_id -ne $expectedAccount){throw "Account changed or disconnected."}
}
$steps=New-Object 'System.Collections.Generic.List[object]'
$start=[DateTime]::UtcNow.ToString("o")
try {
 $status=Read-Local "/app/status"
 $expectedAccount=[string]$status.account_id
 if($status.state -ne "CONNECTED" -or $expectedAccount -notmatch '^\d{1,40}$'){throw "Connect an authorized profile first."}
 $caps=Read-Local "/social/capabilities"
 Assert-Account
 if([string]$caps.account_id -ne $expectedAccount){throw "Capability account changed."}
 $ready=@{}
 foreach($kind in @("feed","carousel","reel")){$ready[$kind]=[bool]($caps.native_delete_contracts.$kind)}
 $steps.Add(@{step="native_delete_evidence";state="local_only";available=$ready})
 $receipts=Read-Local "/social/web/publish-receipts"
 Assert-Account
 $receiptRows=@($receipts.items | Where-Object { $_ -ne $null })
 $counts=@{}
 foreach($kind in @("feed","carousel","reel","story","story-video")){
  $counts[$kind]=@($receiptRows | Where-Object { $_.kind -eq $kind }).Count
 }
 $steps.Add(@{step="publication_receipts";state="local_only";counts=$counts})
 $id=[Uri]::EscapeDataString($expectedAccount)
 $targets=@(
  @{step="feed";path="/social/web/user-feed?id="+$id;owned=$true},
  @{step="reels";path="/social/web/user-reels?id="+$id;owned=$true},
  @{step="stories";path="/social/web/user-stories?id="+$id;owned=$true},
  @{step="notes";path="/social/web/notes";owned=$false}
 )
 $halt=$false
 foreach($target in $targets){
  if($halt){$steps.Add(@{step=$target.step;state="not_run"});continue}
  try{
   Assert-Account
   $data=Read-Local $target.path
   Assert-Account
   $rows=@($data.items | Where-Object { $_ -ne $null })
   $mode="observed"
   if($target.step -eq "reels" -and [string]$data.notice -like "Limited fallback*"){$mode="grid_only_fallback"}
   if($rows.Count -eq 0 -and $mode -eq "observed"){$mode="empty"}
   $mismatch=0
   if($target.owned){
    $mismatch=@($rows | Where-Object { [string]$_.user_id -ne $expectedAccount }).Count
   }
   if($mismatch -gt 0){$mode="identity_mismatch";$halt=$true}
   $steps.Add(@{step=$target.step;state=$mode;items=$rows.Count;ownership_mismatches=$mismatch;next_page=[bool]$data.cursor})
   Write-Host ("  {0}: {1} ({2} items)" -f $target.step,$mode,$rows.Count)
  }catch{
   $steps.Add(@{step=$target.step;state="error";http_status=(Http-Code $_)})
   $halt=$true
   Write-Host "Stopping upstream checks after a failed request; remaining steps will be marked not_run."
  }
 }
 if($VerifyReceipt -and !$halt){
  $receipt=$receiptRows | Where-Object { $_.kind -in @("feed","carousel","reel") -and $_.request_id -match '^[A-Za-z0-9_-]{8,80}$' } | Select-Object -First 1
  if(!$receipt){$steps.Add(@{step="receipt_readback";state="no_eligible_receipt"})}
  else{
   try{
    Assert-Account
    $v=Read-Local ("/social/web/publish-verify?request_id="+[Uri]::EscapeDataString([string]$receipt.request_id))
    Assert-Account
    $result="unconfirmed";if($v.status -eq "verified"){$result="receipt_verified"}elseif($v.status -eq "acknowledged"){$result="acknowledged_pending"}
    $steps.Add(@{step="receipt_readback";state=$result;kind=[string]$receipt.kind;note="Historical receipt status; does not prove a new publication or current visibility."})
   }catch{$steps.Add(@{step="receipt_readback";state="error";http_status=(Http-Code $_)})}
  }
 }elseif($VerifyReceipt){$steps.Add(@{step="receipt_readback";state="not_run"})}
}catch{
 $steps.Add(@{step="local_preflight";state="error";http_status=(Http-Code $_)})
 Write-Host "Local preflight failed; check that GramRift is running, the credentials are correct, and the selected profile is connected." -ForegroundColor Yellow
}finally{
 # Only categorical state and counts are exported. No account IDs,
 # media IDs, captions, URLs, API responses or credentials are included.
 $report=@{schema="gramrift.media-check";started_at=$start;finished_at=[DateTime]::UtcNow.ToString("o");steps=$steps.ToArray();acceptance="live_mutations_not_tested"}
 $report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $OutputFile -Encoding UTF8
 $headers.Clear();Remove-Variable token,credential,password,username -ErrorAction SilentlyContinue
}
$steps | Format-Table step,state,items,http_status -AutoSize
Write-Host "Report saved to $OutputFile. No Instagram publication or deletion was submitted."
