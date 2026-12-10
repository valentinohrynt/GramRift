package main

import (
 "context"
 "errors"
 "sync"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// Serializes administrator consent changes and local promotion/rollback.
// Never held while doing upstream network calls.
var autopilotControlMu sync.Mutex

func repairResult(e error)string{
 switch{
 case e==nil:return "ok"
 case errors.Is(e,instagram.ErrAuth):return "blocked_auth"
 case errors.Is(e,instagram.ErrRate):return "blocked_rate_limit"
 case errors.Is(e,instagram.ErrValidationPostRequired):return "waiting_fixture"
 case errors.Is(e,instagram.ErrDrift),errors.Is(e,instagram.ErrRecipient),errors.Is(e,instagram.ErrValidationPostReference):return "quarantined"
 default:return "retry"
 }
}
func repairCandidate(p *runtimeProfile,account,operation,path string,now time.Time,shared ...bool)(autopilot.Candidate,bool){
 var best autopilot.Candidate;found:=false
 for _,read:=range []func()(instagram.WebCaptureReport,error){
  func()(instagram.WebCaptureReport,error){return instagram.ReadWebCapture(p.dir,account)},
  func()(instagram.WebCaptureReport,error){return instagram.ReadAutopilotCapture(p.dir,account,operation,path)},
 }{report,e:=read();if e!=nil{continue};v,ok:=report.AutopilotCandidate(operation,path,now);if ok&&(!found||v.CapturedAt.After(best.CapturedAt)){best=v;found=true}}
 if len(shared)>0&&shared[0]{if v,ok:=sharedProtocolCandidate(p,account,operation,path,now);ok&&(!found||v.CapturedAt.After(best.CapturedAt)){best=v;found=true}}
 return best,found
}
func repairDrift(j autopilot.RepairJob,rows []autopilot.Observation,now time.Time)bool{
 for _,o:=range rows{
  if o.Valid()&&o.Kind=="schema_drift"&&o.Revision==j.Active&&o.Operation==j.Candidate.Operation&&o.Path==j.Candidate.Path&&o.Document==j.Candidate.Document&&o.At.After(j.PromotedAt)&&!o.At.After(now){return true}
 }
 return false
}
func repairUpdate(ctx context.Context,db autopilot.Store,account string,fn func(*autopilot.State)(bool,error))(autopilot.State,error){
 s,e:=db.Read(ctx,account);if e!=nil{return s,e}
 return db.Update(ctx,account,s.Revision,fn)
}
func repairMonitor(ctx context.Context,p *runtimeProfile,c *instagram.Client,db autopilot.Store,account string,rows []autopilot.Observation,now time.Time)error{
 autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
 s,e:=db.Read(ctx,account);if e!=nil{return e}
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!p.g.AutopilotCurrent(c,account){return nil}
 for _,j:=range s.Jobs{
  if j.State!="promoting"&&j.State!="rolling_back"&&j.State!="promoted"&&j.State!="stable"{continue}
  v:=j.Candidate;revision:=c.AutopilotRevision(v.Operation,v.Path)
  if j.State=="rolling_back"{
   // A previously committed rollback intent is reconciled locally; do not
   // repeat a rollback against an unrelated or manually changed revision.
   if revision==j.Active{if p.g.AutopilotRollback(c,account,v.Operation,v.Path,j.Active)==nil{revision=c.AutopilotRevision(v.Operation,v.Path)}}
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){return true,x.FinishManualRollback(j.ID,revision,now)})
  }else if j.State=="promoting"{
   // Crash recovery: never replay promotion. Only reconcile an exact
   // already-active document, otherwise quarantine and demand new evidence.
   result:="quarantined"
   if j.PromotionTarget!=""&&revision==j.PromotionTarget&&revision!=j.Base&&c.AutopilotActive(v.Operation,v.Path,v.Document,v.Flags,v.ResponseLayout){result="promotion_reconciled"}
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){return true,x.EndPromotion(j.ID,result,revision,now)})
  }else if repairDrift(j,rows,now)&&(revision==j.Active||revision==j.Base){
   // Native registry may already have rolled back on the original response.
   // Otherwise perform one exact revision CAS rollback. No upstream request.
   // Persist intent before local rollback, even for an automatic regression.
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){err:=x.BeginAutomaticRollback(j.ID,j.Active,now);return err==nil,err});if e!=nil{return e}
   if revision==j.Active{_ =p.g.AutopilotRollback(c,account,v.Operation,v.Path,j.Active);revision=c.AutopilotRevision(v.Operation,v.Path)}
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){err:=x.FinishManualRollback(j.ID,revision,now);return err==nil,err})
  }else{
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){return x.Monitor(j.ID,revision,rows,now),nil})
  }
  if e!=nil{return e};if s.Settings.Paused{return nil}
 }
 return nil
}
func repairStep(ctx context.Context,p *runtimeProfile,c *instagram.Client,d *doctor,db,global autopilot.Store,account string,rows []autopilot.Observation,now time.Time)error{
 if !p.g.AutopilotCurrent(c,account){return nil}
 if e:=repairMonitor(ctx,p,c,db,account,rows,now);e!=nil{return e}
 s,e:=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){a:=x.Recover(now);b:=x.RecoverCaptures(now);return a||b,nil})
 if e!=nil||!s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair{return e}
 for _,i:=range s.Incidents{
  if i.State!="waiting_evidence"||!autopilot.RepairAllowed(i.Operation,i.Path){continue}
  base:=c.AutopilotRevision(i.Operation,i.Path)
  if base==""||base!=i.Revision{continue}
  v,ok:=repairCandidate(p,account,i.Operation,i.Path,now,s.Settings.GithubConsent)
  if !ok||v.CapturedAt.Before(i.First)||c.AutopilotActive(v.Operation,v.Path,v.Document,v.Flags,v.ResponseLayout){continue}
  next,e:=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){return x.Plan(i.ID,v,base,now),nil})
  if e!=nil{return e};s=next
 }
 if ran,e:=autopilotDoctorStep(ctx,p,c,d,db,global,account,s,now);ran||e!=nil{return e}
 for _,j:=range s.Jobs{
  switch j.State{case "candidate_ready","canary","retry_scheduled":default:continue}
  if now.Before(j.Next)||now.Before(s.NextProbe)||!p.g.AutopilotCurrent(c,account){continue}
  v:=j.Candidate
  fresh,ok:=repairCandidate(p,account,v.Operation,v.Path,now,s.Settings.GithubConsent)
  if !ok||fresh.Digest()!=j.Digest||c.AutopilotRevision(v.Operation,v.Path)!=j.Base{
   _,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){return x.CancelJob(j.ID,now),nil});return e
  }
  reserved,e:=global.ReserveGlobal(ctx,"probe",now)
  if e!=nil||!reserved{return e}
  var claimed autopilot.RepairJob
  _,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){
   var err error;claimed,err=x.Claim(j.ID,now);return err==nil,err
  })
  if e!=nil{return e}
  // Durable lease reserved before network work. No blind replay after crash.
  probe,cancel:=context.WithTimeout(ctx,45*time.Second)
  proof,err:=p.g.AutopilotProbe(probe,c,account,v,j.Base);cancel()
  finished:=time.Now().UTC();rateUntil:=c.RateLimitUntil()
  s,e=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){
   result:=repairResult(err);e:=x.Finish(claimed.ID,claimed.Attempts,result,finished);if e==nil&&result=="blocked_rate_limit"{x.ExtendRateBlock(rateUntil,finished)};return e==nil,e
  })
  if e!=nil||proof==nil||err!=nil{return e}
  ready:=false;for _,r:=range s.Jobs{if r.ID==j.ID&&r.State=="ready"{ready=true;break}}
  if !ready{return nil}
  return repairPromote(ctx,p,c,db,account,claimed,proof)
 }
 return autopilotCaptureStep(ctx,p,c,db,global,account,s,now)
}
func repairPromote(ctx context.Context,p *runtimeProfile,c *instagram.Client,db autopilot.Store,account string,j autopilot.RepairJob,proof *instagram.AutopilotProof)error{
 autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
 now:=time.Now().UTC()
 if ctx.Err()!=nil||!p.g.AutopilotCurrent(c,account){return ctx.Err()}
 state,e:=db.Read(ctx,account);if e!=nil{return e}
 fresh,ok:=repairCandidate(p,account,j.Candidate.Operation,j.Candidate.Path,now,state.Settings.GithubConsent)
 if !ok||fresh.Digest()!=j.Digest{return nil}
 // Commit intent BEFORE touching registry; a crash after activation is
 // reconciled on restart from the exact persisted candidate and base.
 s,e:=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){err:=x.BeginPromotion(j.ID,j.Attempts,now,proof.TargetRevision());return err==nil,err})
 if e!=nil{return e}
 revision,err:=p.g.AutopilotPromote(c,account,proof)
 result:="quarantined"
 if err==nil{if revision==j.Base{result="resolved_no_change"}else{result="promoted"}}
 _,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){err:=x.EndPromotion(j.ID,result,revision,time.Now().UTC());return err==nil,err})
 return e
}

// Disabled/paused reconciliation never starts a probe or promotion. An
// explicit rollback intent may complete locally; an interrupted promotion
// is only observed, never replayed.
func reconcileAutopilotIntents(ctx context.Context,p *runtimeProfile,c *instagram.Client,db autopilot.Store,account string,now time.Time)error{
 autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
 if !p.g.AutopilotCurrent(c,account){return nil}
 s,e:=db.Read(ctx,account);if e!=nil{return e}
 for _,j:=range s.Jobs{
  if j.State!="promoting"&&j.State!="rolling_back"{continue}
  v:=j.Candidate;revision:=c.AutopilotRevision(v.Operation,v.Path)
  if j.State=="rolling_back"{
   if revision==j.Active{if p.g.AutopilotRollback(c,account,v.Operation,v.Path,j.Active)==nil{revision=c.AutopilotRevision(v.Operation,v.Path)}}
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){err:=x.FinishManualRollback(j.ID,revision,now);return err==nil,err})
  }else{
   result:="quarantined"
   if j.PromotionTarget!=""&&revision==j.PromotionTarget&&revision!=j.Base{result="promotion_reconciled"}
   s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){err:=x.EndPromotion(j.ID,result,revision,now);return err==nil,err})
  }
  if e!=nil{return e}
 }
 return nil
}
