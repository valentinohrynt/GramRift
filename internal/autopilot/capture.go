package autopilot

import "time"

type CaptureProgress struct{
 State string `json:"state,omitempty"`
 Attempts int `json:"attempts"`
 At time.Time `json:"at,omitempty"`
 Next time.Time `json:"next,omitempty"`
 LeaseUntil time.Time `json:"lease_until,omitempty"`
}
func(s *State) CaptureClaim(id,revision string,now time.Time)bool{
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.CaptureConsent||s.ResourceBlock!=""||now.Before(s.NextCapture){return false}
 for _,j:=range s.Jobs{if activeJob(j.State){return false}}
 for _,i:=range s.Incidents{if i.Capture.State=="collecting"{return false}}
 for k:=range s.Incidents{
  i:=&s.Incidents[k];p:=&i.Capture
  if i.ID!=id||i.State!="waiting_evidence"||i.Revision!=revision||!RepairAllowed(i.Operation,i.Path)||!hexDigest.MatchString(revision)||p.Attempts>=3||now.Before(p.Next){continue}
  if !oneOf(p.State,"","pending_evidence","retry_scheduled","captured"){continue}
  p.Attempts++;p.State="collecting";p.At=now.UTC();p.LeaseUntil=now.Add(LeaseDuration);s.NextCapture=now.Add(30*time.Minute)
  s.Revision++;s.addAudit(i.ID,"capture_collecting",now);return true
 }
 return false
}
func(s *State) CaptureFinish(id string,attempt int,result string,now time.Time)bool{
 for k:=range s.Incidents{
  i:=&s.Incidents[k];p:=&i.Capture
  if i.ID!=id||p.State!="collecting"||p.Attempts!=attempt||!now.Before(p.LeaseUntil){continue}
  if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.CaptureConsent||i.State!="waiting_evidence"{result="cancelled"}
  if !oneOf(result,"captured","pending_evidence","retry_scheduled","blocked_auth","blocked_rate_limit","cancelled"){return false}
  p.LeaseUntil=time.Time{};p.At=now.UTC()
  if result=="blocked_auth"||result=="blocked_rate_limit"{s.Settings.Paused=true;i.State=result;if result=="blocked_rate_limit"{s.ExtendRateBlock(now.Add(s.Settings.Cooldown()),now)}}
  if result=="pending_evidence"||result=="retry_scheduled"{
   if p.Attempts>=3{result="exhausted"}else{p.Next=now.Add(s.Settings.RetryDelay(p.Attempts,i.ID))}
  }
  if result=="captured"{p.Next=now.Add(30*time.Minute)}
  p.State=result;s.Revision++;s.addAudit(i.ID,"capture_"+result,now);return true
 }
 return false
}
func(s *State) RecoverCaptures(now time.Time)bool{
 changed:=false
 for k:=range s.Incidents{
  i:=&s.Incidents[k];p:=&i.Capture
  if p.State!="collecting"{continue}
  if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.CaptureConsent||i.State!="waiting_evidence"{p.State="cancelled"}else if !now.Before(p.LeaseUntil){if p.Attempts>=3{p.State="exhausted"}else{p.State="retry_scheduled";p.Next=now.Add(s.Settings.RetryDelay(p.Attempts,i.ID))}}else{continue}
  p.LeaseUntil=time.Time{};p.At=now.UTC();s.Revision++;s.addAudit(i.ID,"capture_"+p.State,now);changed=true
 }
 return changed
}
