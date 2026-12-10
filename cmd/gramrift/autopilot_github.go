package main

import(
 "context"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func autopilotGithubStep(ctx context.Context,p *runtimeProfile,c *instagram.Client,gh *autopilot.GitHubClient,db,global autopilot.Store,account string,now time.Time)error{
 s,e:=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){a:=x.RecoverProposals(now);b:=x.ProposalPlan(now);return a||b,nil})
 if e!=nil||!s.Settings.Enabled||s.Settings.Paused||!s.Settings.GithubConsent||!gh.Configured(){return e}
 if deadline,ok:=ctx.Deadline();ok&&time.Until(deadline)<30*time.Second{return nil}
 for _,proposal:=range s.Proposals{
  if now.Before(proposal.Next)||!p.g.AutopilotCurrent(c,account){continue}
  if proposal.State!="unknown"&&proposal.State!="pending"&&proposal.State!="retry_scheduled"{continue}
  if proposal.State=="unknown"&&proposal.Attempts>=4{continue}
  if proposal.State!="unknown"&&proposal.Attempts>=3{continue}
  if proposal.State!="unknown"&&!s.ProposalEligible(proposal,now){continue}
  reserved,e:=global.ReserveGlobal(ctx,"github",now);if e!=nil||!reserved{return e}
  if proposal.State=="unknown"{
   result:=gh.Reconcile(ctx,proposal)
   _,e=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){return x.ReconcileProposal(proposal.ID,result,time.Now().UTC()),nil});return e
  }
  claimed:=false
  s,e=db.Update(ctx,account,s.Revision,func(x *autopilot.State)(bool,error){claimed=x.ProposalClaim(proposal.ID,now);return claimed,nil})
  if e!=nil||!claimed{return e}
  for _,v:=range s.Proposals{if v.ID==proposal.ID{proposal=v;break}}
  finish:=func(result autopilot.ProposalResult)error{
   if result.Reason=="github_rate_limit"||result.Reason=="github_unavailable"{delay:=result.Retry;if delay<30*time.Minute{delay=30*time.Minute};if e:=global.DeferGlobal(ctx,"github",time.Now().Add(delay));e!=nil{return e}}
   _,e:=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){return x.ProposalFinish(proposal.ID,proposal.Attempts,result,time.Now().UTC()),nil});return e
  }
  base,result:=gh.MainSHA(ctx)
  if result.State!=""{return finish(result)}
  if proposal.BaseSHA!=""&&proposal.BaseSHA!=base{return finish(autopilot.ProposalResult{State:"conflict",Reason:"base_changed"})}
  s,e=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){return x.ProposalBase(proposal.ID,base,time.Now().UTC()),nil})
  if e!=nil{return e}
  for _,v:=range s.Proposals{if v.ID==proposal.ID{proposal=v;break}}
  allowed:=func()bool{
   if ctx.Err()!=nil||!p.g.AutopilotCurrent(c,account){return false}
   state,e:=db.Read(ctx,account);if e!=nil||!state.Settings.Enabled||state.Settings.Paused||!state.Settings.ReadRepair||!state.Settings.GithubConsent{return false}
   pending:=false;for _,v:=range state.Proposals{if v.ID==proposal.ID&&v.State=="sending"&&v.Attempts==proposal.Attempts&&v.BaseSHA==base&&time.Now().Before(v.Lease){pending=true}}
   if !pending{return false}
   if proposal.Source!=nil{return state.SourceReviewCurrent(*proposal.Source,time.Now().UTC())}
   for _,j:=range state.Jobs{if j.ID==proposal.Job&&j.State=="stable"&&j.Active==c.AutopilotRevision(j.Candidate.Operation,j.Candidate.Path){return true}}
   return false
  }
  result=gh.Submit(ctx,proposal,allowed)
  return finish(result)
 }
 // Open draft proposals are polled read-only with the same persisted budget.
 for _,proposal:=range s.Proposals{
  if proposal.State!="review_open"||!proposal.ReviewCheckedAt.IsZero()&&now.Sub(proposal.ReviewCheckedAt)<time.Hour||!p.g.AutopilotCurrent(c,account){continue}
  reserved,e:=global.ReserveGlobal(ctx,"github",now);if e!=nil||!reserved{return e}
  result:=gh.ReviewStatus(ctx,proposal)
  if result.Reason=="github_rate_limit"||result.Reason=="github_unavailable"{delay:=result.Retry;if delay<30*time.Minute{delay=30*time.Minute};if e=global.DeferGlobal(ctx,"github",time.Now().Add(delay));e!=nil{return e}}
  _,e=repairUpdate(ctx,db,account,func(x *autopilot.State)(bool,error){return x.RefreshReview(proposal.ID,result,time.Now().UTC()),nil});return e
 }
 return nil
}
