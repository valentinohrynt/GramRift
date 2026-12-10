package main

import(
 "context"
 "errors"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func captureResult(e error)string{
 switch{
 case e==nil:return "captured"
 case errors.Is(e,instagram.ErrAuth):return "blocked_auth"
 case errors.Is(e,instagram.ErrRate):return "blocked_rate_limit"
 case errors.Is(e,instagram.ErrDrift),errors.Is(e,instagram.ErrRecipient):return "pending_evidence"
 default:return "retry_scheduled"
 }
}
func autopilotCaptureStep(ctx context.Context,p *runtimeProfile,c *instagram.Client,db,global autopilot.Store,account string,s autopilot.State,now time.Time)error{
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.CaptureConsent||now.Before(s.NextCapture){return nil}
 for _,j:=range s.Jobs{switch j.State{case "candidate_ready","validating","canary","retry_scheduled","ready","promoting":return nil}}
 for _,i:=range s.Incidents{
  if i.State!="waiting_evidence"||i.Capture.Attempts>=3||now.Before(i.Capture.Next)||!p.g.AutopilotCurrent(c,account){continue}
  base:=c.AutopilotRevision(i.Operation,i.Path);if base==""||base!=i.Revision{continue}
  if v,ok:=repairCandidate(p,account,i.Operation,i.Path,now,s.Settings.GithubConsent);ok&&!v.CapturedAt.Before(i.First){continue}
  reserved,e:=global.ReserveGlobal(ctx,"capture",now);if e!=nil||!reserved{return e}
  claimed:=false
  _,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){claimed=x.CaptureClaim(i.ID,base,now);return claimed,nil})
  if e!=nil||!claimed{return e}
  work,cancel:=context.WithTimeout(ctx,s.Settings.CaptureTimeout())
  err:=p.g.AutopilotCapture(work,c,account,i.Operation,i.Path,base);cancel()
  finished:=time.Now().UTC()
  if err==nil{
   r,re:=instagram.ReadAutopilotCapture(p.dir,account,i.Operation,i.Path)
   if re!=nil{err=instagram.ErrDrift}else if v,ok:=r.AutopilotCandidate(i.Operation,i.Path,finished);!ok||v.CapturedAt.Before(i.First){err=instagram.ErrDrift}
  }
  _,e=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){return x.CaptureFinish(i.ID,i.Capture.Attempts+1,captureResult(err),finished),nil})
  return e
 }
 return nil
}
