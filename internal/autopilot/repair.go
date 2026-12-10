package autopilot

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "regexp"
 "time"
)

const MaxJobs=64
const ValidatorVersion=1
const ProbeSpacing=15*time.Minute
const EvidenceLifetime=24*time.Hour
const LeaseDuration=2*time.Minute
var hexDigest=regexp.MustCompile(`^[a-f0-9]{64}$`)
var readFlag=regexp.MustCompile(`^__relay_internal__pv__Polaris[A-Za-z0-9_]{1,96}relayprovider$`)

// Only compiled, owner-verified Feed initial/pagination and dedicated Reels readers.
// Other operations, alternate paths and mutation contracts require review.
func RepairAllowed(op,path string)bool{
 return op=="PolarisProfilePostsQuery"&&path=="/api/graphql" ||
 op=="PolarisProfilePostsTabContentQuery_connection"&&path=="/graphql/query" ||
 op=="PolarisProfileReelsTabContentQuery"&&path=="/graphql/query"
}
type Candidate struct{
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Flags map[string]bool `json:"read_flags,omitempty"`
 CapturedAt time.Time `json:"captured_at"`
 StructureHash string `json:"structure_hash,omitempty"`
 ResponseLayout string `json:"response_layout,omitempty"`
 SharedCommit string `json:"shared_commit,omitempty"`
}
func(c Candidate) Valid(now time.Time)bool{
 if c.SharedCommit!=""&&(!gitSHA.MatchString(c.SharedCommit)||c.StructureHash==""){return false}
 if c.StructureHash!=""&&!hexDigest.MatchString(c.StructureHash){return false}
 if !LayoutAllowed(c.Operation,c.Path,c.ResponseLayout)||c.ResponseLayout!=""&&c.StructureHash==""{return false}
 if !RepairAllowed(c.Operation,c.Path)||!documentPattern.MatchString(c.Document)||c.CapturedAt.IsZero()||c.CapturedAt.After(now)||now.Sub(c.CapturedAt)>EvidenceLifetime||len(c.Flags)>24{return false}
 for k:=range c.Flags{if !readFlag.MatchString(k){return false}}
 return true
}
func(c Candidate) SameContract(other Candidate)bool{
 if c.Operation!=other.Operation||c.Path!=other.Path||c.Document!=other.Document||c.ResponseLayout!=other.ResponseLayout||len(c.Flags)!=len(other.Flags){return false};for k,v:=range c.Flags{if b,ok:=other.Flags[k];!ok||b!=v{return false}};return true
}
func(c Candidate) Digest()string{
 b,_:=json.Marshal(c);h:=sha256.Sum256(b);return hex.EncodeToString(h[:])
}
type RepairJob struct{
 ID string `json:"id"`
 Incident string `json:"incident"`
 Candidate Candidate `json:"candidate"`
 Digest string `json:"evidence_digest"`
 Base string `json:"base_revision"`
 Active string `json:"active_revision,omitempty"`
 PromotionTarget string `json:"promotion_target,omitempty"`
 Receipts []ValidationReceipt `json:"validation_receipts,omitempty"`
 State string `json:"state"`
 Reason string `json:"reason,omitempty"`
 Validator int `json:"validator_version"`
 Attempts int `json:"attempts"`
 Failures int `json:"failures"`
 Checks int `json:"checks"`
 FirstCheck time.Time `json:"first_check,omitempty"`
 LastCheck time.Time `json:"last_check,omitempty"`
 Next time.Time `json:"next_retry,omitempty"`
 LeaseUntil time.Time `json:"lease_until,omitempty"`
 Created time.Time `json:"created"`
 Updated time.Time `json:"updated"`
 PromotedAt time.Time `json:"promoted_at,omitempty"`
 MonitorFirst time.Time `json:"monitor_first,omitempty"`
 MonitorLast time.Time `json:"monitor_last,omitempty"`
 MonitorCount int `json:"monitor_count,omitempty"`
 DoctorState string `json:"doctor_state,omitempty"`
 DoctorAt time.Time `json:"doctor_at,omitempty"`
 Advisory *Advisory `json:"doctor_advisory,omitempty"`
}
func activeJob(state string)bool{
 switch state{case "candidate_ready","validating","canary","retry_scheduled","ready","promoting":return true}
 return false
}
func(s *State) job(id string)*RepairJob{
 for i:=range s.Jobs{if s.Jobs[i].ID==id{return &s.Jobs[i]}}
 return nil
}
func(s *State) eligible(j *RepairJob,now time.Time)bool{
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||s.ResourceBlock!=""||!j.Candidate.Valid(now)||j.Digest!=j.Candidate.Digest()||j.Validator!=ValidatorVersion{return false}
 for _,i:=range s.Incidents{if i.ID==j.Incident&&i.State=="waiting_evidence"&&i.Operation==j.Candidate.Operation&&i.Path==j.Candidate.Path&&i.Revision==j.Base&& !j.Candidate.CapturedAt.Before(i.First){return true}}
 return false
}
func(s *State) updateJob(j *RepairJob,state,reason string,now time.Time){
 j.State=state;j.Reason=reason;j.Updated=now.UTC();s.Revision++;s.addAudit(j.Incident,"repair_"+state,now)
}
func(s *State) Plan(incident string,c Candidate,base string,now time.Time)bool{
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||s.ResourceBlock!=""||len(s.Jobs)>=MaxJobs||!hexDigest.MatchString(base)||!c.Valid(now){return false}
 for _,j:=range s.Jobs{if activeJob(j.State)||j.Incident==incident&&j.Digest==c.Digest(){return false};if (j.State=="quarantined"||j.State=="rolled_back")&&j.Candidate.SameContract(c){return false}}
 var first time.Time
 for _,i:=range s.Incidents{if i.ID==incident&&i.State=="waiting_evidence"&&i.Operation==c.Operation&&i.Path==c.Path&&i.Revision==base&&!c.CapturedAt.Before(i.First){first=i.First;break}}
 if first.IsZero(){return false}
 attempts:=0;for _,j:=range s.Jobs{if j.Incident==incident&&!j.Created.Before(first){attempts++}}
 if attempts>=s.Settings.RepairCandidates(){return false}
 h:=sha256.Sum256([]byte(incident+"|"+c.Digest()))
 s.Jobs=append(s.Jobs,RepairJob{ID:hex.EncodeToString(h[:]),Incident:incident,Candidate:c,Digest:c.Digest(),Base:base,State:"candidate_ready",Validator:ValidatorVersion,Created:now.UTC(),Updated:now.UTC()})
 s.Revision++;s.addAudit(incident,"repair_candidate_ready",now);return true
}
// A crash consumes the recorded attempt. An expired lease cannot be reused.
func(s *State) Recover(now time.Time)bool{
 changed:=false
 for i:=range s.Jobs{
  j:=&s.Jobs[i]
  if j.DoctorState=="requesting"&&now.Sub(j.DoctorAt)>2*time.Minute{if s.DoctorFinish(j.ID,"interrupted",nil,now){changed=true}}
  if j.State=="validating"&&!now.Before(j.LeaseUntil){
   j.Failures++;j.LeaseUntil=time.Time{};j.Checks=0;j.FirstCheck=time.Time{};j.LastCheck=time.Time{}
   if j.Failures>=3||j.Attempts>=6{s.updateJob(j,"quarantined","attempt_budget_exhausted",now)}else{j.Next=now.Add(s.Settings.RetryDelay(j.Failures,j.ID));s.updateJob(j,"retry_scheduled","interrupted_read",now)}
   changed=true
  }else if j.State=="ready"&&s.eligible(j,now){
   if j.Attempts>=6{s.updateJob(j,"quarantined","fresh_proof_unavailable",now)}else{j.Next=now.Add(ProbeSpacing);s.updateJob(j,"canary","fresh_proof_required",now)};changed=true
  }else if activeJob(j.State)&&j.State!="promoting"&&!s.eligible(j,now){
   j.LeaseUntil=time.Time{};s.updateJob(j,"cancelled","consent_incident_or_evidence_changed",now);changed=true
  }
 }
 return changed
}
func(s *State) Claim(id string,now time.Time)(RepairJob,error){
 j:=s.job(id)
 if j==nil||!s.eligible(j,now)||now.Before(s.NextProbe)||now.Before(j.Next)||j.Attempts>=6||j.Failures>=3{return RepairJob{},errors.New("read job not due")}
 switch j.State{case "candidate_ready","canary","retry_scheduled":default:return RepairJob{},errors.New("read job not claimable")}
 for _,other:=range s.Jobs{if other.ID!=id&&(other.State=="validating"||other.State=="promoting"){return RepairJob{},errors.New("read job busy")}}
 j.Attempts++;j.LeaseUntil=now.Add(LeaseDuration);s.NextProbe=now.Add(ProbeSpacing)
 s.updateJob(j,"validating","",now)
 return *j,nil
}
// Result strings are internal fixed categories; no upstream error text.
type ValidationReceipt struct{
 Attempt int `json:"attempt"`
 Digest string `json:"evidence_digest"`
 Base string `json:"base_revision"`
 Validator int `json:"validator_version"`
 Result string `json:"result"`
 At time.Time `json:"at"`
}
func(s *State) Finish(id string,attempt int,result string,now time.Time)error{
 j:=s.job(id)
 if j==nil||j.State!="validating"||j.Attempts!=attempt||!now.Before(j.LeaseUntil){return errors.New("read lease no longer current")}
 j.LeaseUntil=time.Time{}
 if !s.eligible(j,now){s.updateJob(j,"cancelled","consent_incident_or_evidence_changed",now);return nil}
 if !oneOf(result,"ok","blocked_auth","blocked_rate_limit","waiting_fixture","retry","quarantined"){return errors.New("invalid read result")}
 j.Receipts=append(j.Receipts,ValidationReceipt{attempt,j.Digest,j.Base,j.Validator,result,now.UTC()})
 switch result{
 case "ok":
  if j.Checks==0{j.FirstCheck=now.UTC()}
  j.Checks++;j.LastCheck=now.UTC();j.Next=now.Add(ProbeSpacing)
  if j.Checks>=s.Settings.CanaryChecks()&&now.Sub(j.FirstCheck)>=s.Settings.CanaryWindow(){s.updateJob(j,"ready","spaced_semantic_checks",now)}else if j.Attempts>=6{s.updateJob(j,"quarantined","attempt_budget_exhausted",now)}else{s.updateJob(j,"canary","",now)}
 case "blocked_auth","blocked_rate_limit":
  s.Settings.Paused=true;if result=="blocked_rate_limit"{s.ExtendRateBlock(now.Add(s.Settings.Cooldown()),now)};s.updateJob(j,result,result,now)
 case "waiting_fixture":
  s.updateJob(j,result,"owned_media_required",now)
 case "retry":
  j.Failures++;j.Checks=0;j.FirstCheck=time.Time{};j.LastCheck=time.Time{}
  if j.Failures>=3||j.Attempts>=6{s.updateJob(j,"quarantined","attempt_budget_exhausted",now)}else{
   delay:=s.Settings.RetryDelay(j.Failures,j.ID);j.Next=now.Add(delay);s.updateJob(j,"retry_scheduled","transport_or_provider_unavailable",now)
  }
 case "quarantined":
  j.Failures++;s.updateJob(j,"quarantined","semantic_or_revision_mismatch",now)
 default:return errors.New("invalid read result")
 }
 return nil
}
func(s *State) BeginPromotion(id string,attempt int,now time.Time,target ...string)error{
 j:=s.job(id)
 if j==nil||!s.eligible(j,now)||j.State!="ready"||j.Attempts!=attempt||j.Checks<s.Settings.CanaryChecks()||now.Sub(j.FirstCheck)<s.Settings.CanaryWindow()||now.Sub(j.LastCheck)>2*time.Minute||now.Before(j.LastCheck){return errors.New("promotion prerequisites not met")}
 if len(target)>1||len(target)==1&&(!hexDigest.MatchString(target[0])||target[0]==j.Base){return errors.New("invalid promotion target")}
 // Persisted counters alone cannot authorize a promotion: require three
 // consecutive matching successful receipts, each separated by the policy.
 if !j.ConfirmedReceiptsWithPolicy(now,s.Settings.CanaryChecks(),s.Settings.CanaryWindow()){return errors.New("semantic receipt sequence incomplete")}
 if len(target)==1{j.PromotionTarget=target[0]}
 s.updateJob(j,"promoting","",now);return nil
}
func(s *State) EndPromotion(id,result,revision string,now time.Time)error{
 j:=s.job(id)
 if j==nil||j.State!="promoting"{return errors.New("promotion not pending")}
 switch result{
 case "promoted","promotion_reconciled":
  if !hexDigest.MatchString(revision)||revision==j.Base||j.PromotionTarget!=""&&revision!=j.PromotionTarget{return errors.New("invalid active revision")}
  j.Active=revision;j.PromotedAt=now.UTC();s.updateJob(j,"promoted",result,now)
  for k:=range s.Incidents{if s.Incidents[k].ID==j.Incident{s.Incidents[k].State="promoted";s.Incidents[k].Last=now.UTC();s.Incidents[k].Count=0}}
 case "resolved_no_change","quarantined":
  s.updateJob(j,result,result,now)
 default:return errors.New("invalid promotion result")
 }
 return nil
}
func(s *State) Monitor(id,revision string,rows []Observation,now time.Time)bool{
 j:=s.job(id)
 if j==nil||(j.State!="promoted"&&j.State!="stable"){return false}
 if revision!=j.Active{s.updateJob(j,"superseded","active_contract_changed_or_rolled_back",now);return true}
 changed:=false
 for _,o:=range rows{
  if !o.Valid()||o.Revision!=j.Active||o.Operation!=j.Candidate.Operation||o.Path!=j.Candidate.Path||o.Document!=j.Candidate.Document||o.At.After(now)||!o.At.After(j.PromotedAt)||!o.At.After(j.MonitorLast){continue}
  if o.Kind=="schema_drift"{s.updateJob(j,"quarantined","post_promotion_schema_drift",now);return true}
  if j.State=="promoted"&&oneOf(o.Kind,"semantic_unconfirmed","other","auth","rate_limit","identity_mismatch","empty_data","network","upstream_outage","permission","cancelled"){
   j.MonitorCount=0;j.MonitorFirst=time.Time{};j.MonitorLast=o.At;changed=true;continue
  }
  if o.Kind=="semantic_ok"&&j.State=="promoted"{
   if j.MonitorCount==0{j.MonitorFirst=o.At}
   j.MonitorLast=o.At;j.MonitorCount++;changed=true
  }
 }
 if j.State=="promoted"&&j.MonitorCount>=s.Settings.CanaryChecks()&&j.MonitorLast.Sub(j.MonitorFirst)>=s.Settings.CanaryWindow(){s.updateJob(j,"stable","passive_semantic_observations",now);return true}
 if changed{s.Revision++}
 return changed
}

func(s *State) RollbackResult(id,revision string,ok bool,now time.Time)bool{
 j:=s.job(id)
 if j==nil||(j.State!="promoted"&&j.State!="stable")||j.Active!=revision{return false}
 if ok{s.updateJob(j,"rolled_back","confirmed_schema_drift",now);for k:=range s.Incidents{if s.Incidents[k].ID==j.Incident{s.Incidents[k].State="rolled_back";s.Incidents[k].Last=now.UTC()}}}else{s.Settings.Paused=true;s.updateJob(j,"quarantined","rollback_unconfirmed",now)}
 return true
}
func(s State) ValidJobs()bool{
 if len(s.Jobs)>MaxJobs{return false}
 seen:=map[string]bool{}
 for _,j:=range s.Jobs{
  if !hexDigest.MatchString(j.ID)||seen[j.ID]||!hexDigest.MatchString(j.Incident)||!hexDigest.MatchString(j.Base)||j.Digest!=j.Candidate.Digest()||!j.Candidate.Valid(j.Candidate.CapturedAt)||j.Validator!=ValidatorVersion||j.Attempts<0||j.Attempts>6||j.Failures<0||j.Failures>3||j.Checks<0||j.Checks>6||j.Created.IsZero()||j.Updated.IsZero(){return false}
  if j.Active!=""&&!hexDigest.MatchString(j.Active){return false}
  if j.PromotionTarget!=""&&!hexDigest.MatchString(j.PromotionTarget){return false}
  if len(j.Receipts)>6{return false};last:=0;for _,r:=range j.Receipts{if r.Attempt<=last||r.Attempt>j.Attempts||r.Digest!=j.Digest||r.Base!=j.Base||r.Validator!=j.Validator||r.At.IsZero()||!oneOf(r.Result,"ok","blocked_auth","blocked_rate_limit","waiting_fixture","retry","quarantined"){return false};last=r.Attempt}
  if j.DoctorState!=""&&!oneOf(j.DoctorState,"requesting","advisory","invalid_output","unavailable","interrupted","cancelled"){return false}
  if j.Advisory!=nil&&(j.DoctorState!="advisory"||!j.Advisory.Valid(j.Digest)){return false}
  if j.DoctorState=="advisory"&&j.Advisory==nil{return false}
  switch j.State{case "candidate_ready","validating","canary","retry_scheduled","ready","promoting","rolling_back","promoted","stable","quarantined","blocked_auth","blocked_rate_limit","waiting_fixture","cancelled","resolved_no_change","superseded","rolled_back":default:return false}
  seen[j.ID]=true
 }
 return true
}

func(s *State) CancelJob(id string,now time.Time)bool{
 j:=s.job(id)
 if j==nil||!activeJob(j.State)||j.State=="promoting"{return false}
 j.LeaseUntil=time.Time{};s.updateJob(j,"cancelled","explicit_cancel_or_evidence_replaced",now);return true
}

func(s *State) BeginManualRollback(id,revision string,now time.Time)error{
 j:=s.job(id)
 if j==nil||!hexDigest.MatchString(revision)||j.Active!=revision||!oneOf(j.State,"promoted","stable"){return errors.New("active repair revision required")}
 s.updateJob(j,"rolling_back","administrator_requested",now);return nil
}
func(s *State) BeginAutomaticRollback(id,revision string,now time.Time)error{
 if e:=s.BeginManualRollback(id,revision,now);e!=nil{return e};j:=s.job(id);j.Reason="confirmed_schema_drift";s.addAudit(j.Incident,"automatic_rollback_intent",now);return nil
}
func(s *State) FinishManualRollback(id,revision string,now time.Time)error{
 j:=s.job(id)
 if j==nil||j.State!="rolling_back"{return errors.New("rollback intent missing")}
 if revision==j.Base{
  reason:="administrator_rollback";if j.Reason=="confirmed_schema_drift"{reason="confirmed_schema_drift"};s.updateJob(j,"rolled_back",reason,now)
  for k:=range s.Incidents{if s.Incidents[k].ID==j.Incident{s.Incidents[k].State="rolled_back";s.Incidents[k].Last=now.UTC()}}
 }else{
  s.Settings.Paused=true;s.updateJob(j,"quarantined","rollback_unconfirmed",now)
 }
 return nil
}

// ConfirmedReceipts checks the exact evidence and baseline from the current
// canary streak. Interrupted attempts create gaps and cannot be counted.
func(j RepairJob) ConfirmedReceipts(now time.Time)bool{return j.ConfirmedReceiptsWithPolicy(now,3,30*time.Minute)}
func(j RepairJob) ConfirmedReceiptsWithPolicy(now time.Time,checks int,window time.Duration)bool{
 if checks<3||window<30*time.Minute||len(j.Receipts)<checks{return false}
 count:=0;var first,last time.Time;previousAttempt:=j.Attempts+1
 for i:=len(j.Receipts)-1;i>=0;i--{
  r:=j.Receipts[i]
  if r.Result!="ok"||r.Digest!=j.Digest||r.Base!=j.Base||r.Validator!=ValidatorVersion||r.At.IsZero()||r.At.After(now)||r.Attempt!=previousAttempt-1{break}
  if count==0{last=r.At;if !last.Equal(j.LastCheck)||now.Sub(last)>2*time.Minute{return false}}else if first.Sub(r.At)<ProbeSpacing{break}
  first=r.At;previousAttempt=r.Attempt;count++
 }
 return count>=checks&&last.Sub(first)>=window
}
