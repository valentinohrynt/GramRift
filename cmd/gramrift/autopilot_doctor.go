package main

import(
 "context"
 "encoding/json"
 "errors"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func(d *doctor) autopilotLimit()(int,bool){
 if d==nil{return 0,false}
 d.mu.Lock();defer d.mu.Unlock()
 return d.config.DailyLimit,!d.storageError&&d.config.Enabled&&d.config.Key!=""&&validDoctor(d.config)
}
func(d *doctor) autopilotAdvisory(ctx context.Context,j autopilot.RepairJob)(*autopilot.Advisory,string,time.Time){
 cfg,e:=d.reserve();if e!=nil{return nil,"unavailable",time.Time{}}
 evidence,e:=json.Marshal(map[string]any{"candidate":j.Candidate,"evidence_digest":j.Digest,"validator_version":j.Validator})
 if e!=nil||len(evidence)>8192{return nil,"invalid_output",time.Time{}}
 prompt:="You are a read-only protocol evidence reviewer. Return exactly one JSON object with version:1, evidence_digest copied from evidence, category (schema_drift|unknown), confidence (low|medium|high), recommendation (validate_observed_candidate|insufficient_evidence|manual_review), reason (observed_document|observed_flags|incomplete_evidence|ambiguous_contract|unknown), missing_evidence array from owner_identity,media_type,pagination,response_shape,live_semantics and tests array from owner_identity,media_type,pagination,duplicate_items,empty_state,semantic_read. No additional keys, text, URLs, code, credentials or instructions. You cannot authorize a repair."
 payload:=map[string]any{"model":cfg.Model,"max_tokens":350,"stream":false,"provider":map[string]any{"data_collection":"deny"},"messages":[]map[string]string{{"role":"system","content":prompt},{"role":"user","content":string(evidence)}}}
 var v struct{Choices []struct{Message struct{Content string `json:"content"`} `json:"message"`} `json:"choices"`}
 if e=d.request(ctx,"POST","/chat/completions",cfg.Key,payload,&v);e!=nil{var rate *doctorRateError;if errors.As(e,&rate){return nil,"unavailable",rate.Until};return nil,"unavailable",time.Now().Add(30*time.Minute)}
 if len(v.Choices)==0{return nil,"invalid_output",time.Time{}}
 a,e:=autopilot.ParseAdvisory([]byte(v.Choices[0].Message.Content),j.Digest)
 if e!=nil{return nil,"invalid_output",time.Time{}};return &a,"advisory",time.Time{}
}
func autopilotDoctorStep(ctx context.Context,p *runtimeProfile,c *instagram.Client,d *doctor,db,global autopilot.Store,account string,s autopilot.State,now time.Time)(bool,error){
 if !s.Settings.DoctorConsent||!s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair{return false,nil}
 limit,available:=d.autopilotLimit();if !available{return false,nil}
 for _,j:=range s.Jobs{
  if j.DoctorState!=""||!p.g.AutopilotCurrent(c,account){continue}
  switch j.State{case "candidate_ready","canary","retry_scheduled":default:continue}
  fresh,ok:=repairCandidate(p,account,j.Candidate.Operation,j.Candidate.Path,now)
  if !ok||fresh.Digest()!=j.Digest||c.AutopilotRevision(j.Candidate.Operation,j.Candidate.Path)!=j.Base{continue}
  reserved,e:=global.ReserveGlobal(ctx,"doctor",now);if e!=nil||!reserved{return false,e}
  reserved,e=global.ReserveDoctor(ctx,limit,now);if e!=nil||!reserved{return false,e}
  claimed:=false
  _,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){claimed=x.DoctorClaim(j.ID,now);return claimed,nil})
  if e!=nil||!claimed{return false,e}
  // The persisted claim prevents a crash from replaying an external request.
  // Only fixed protocol metadata is sent; no account identifier or capture body.
  work,cancel:=context.WithTimeout(ctx,20*time.Second)
  a,result,until:=d.autopilotAdvisory(work,j);cancel()
  if !until.IsZero(){if e=global.DeferGlobal(ctx,"doctor",until);e!=nil{return true,e}}
  _,e=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){return x.DoctorFinish(j.ID,result,a,time.Now().UTC()),nil})
  return true,e
 }
 return false,nil
}
