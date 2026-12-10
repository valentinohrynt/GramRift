package autopilot

// Summary contains bounded state-derived metrics, not lifetime counters.
// Labels are fixed, and no account, message, or session data is included.
type Summary struct{
 Incidents int `json:"incidents"`
 ActiveJobs int `json:"active_jobs"`
 StableJobs int `json:"stable_jobs"`
 Rollbacks int `json:"rollbacks"`
 PendingProposals int `json:"pending_proposals"`
 ValidationChecks int `json:"validation_checks"`
 CaptureAttempts int `json:"capture_attempts"`
 DoctorRequests int `json:"doctor_requests"`
}
func(s State) Summary()Summary{
 out:=Summary{Incidents:len(s.Incidents)}
 for _,i:=range s.Incidents{out.CaptureAttempts+=i.Capture.Attempts}
 for _,j:=range s.Jobs{
  if activeJob(j.State)||j.State=="rolling_back"{out.ActiveJobs++}
  if j.State=="stable"{out.StableJobs++}
  if j.State=="rolled_back"{out.Rollbacks++}
  out.ValidationChecks+=len(j.Receipts)
  if j.DoctorState!=""{out.DoctorRequests++}
 }
 for _,p:=range s.Proposals{if p.State!="review_closed"&&p.State!="review_open"{out.PendingProposals++}}
 return out
}
