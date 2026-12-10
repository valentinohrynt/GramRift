package main
import (
 "context"
 "encoding/json"
 "os"
 "path/filepath"
 "time"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func sharedProtocolPath(p *runtimeProfile,account string)string{return filepath.Join(p.dir,"shared-protocols-"+account+".json")}
func sharedProtocolCandidate(p *runtimeProfile,account,op,path string,now time.Time)(autopilot.Candidate,bool){
 if !instagram.ValidThreadID(account){return autopilot.Candidate{},false}
 file:=sharedProtocolPath(p,account);info,e:=os.Stat(file);if e!=nil||info.Size()>64*1024{return autopilot.Candidate{},false}
 b,e:=os.ReadFile(file);if e!=nil{return autopilot.Candidate{},false}
 var s autopilot.SharedSnapshot;if json.Unmarshal(b,&s)!=nil{return autopilot.Candidate{},false}
 return s.Candidate(op,path,now)
}
func syncSharedProtocols(ctx context.Context,p *runtimeProfile,c *instagram.Client,gh *autopilot.GitHubClient,global autopilot.Store,account string,s autopilot.State,now time.Time){
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.GithubConsent||s.ResourceBlock!=""||now.Before(s.RateBlockedUntil)||!p.g.AutopilotCurrent(c,account){return}
 for _,j:=range s.Jobs{switch j.State{case "candidate_ready","validating","canary","retry_scheduled","ready","promoting":return}}
 needed:=false
 for _,i:=range s.Incidents{
  if i.State!="waiting_evidence"||!autopilot.RepairAllowed(i.Operation,i.Path)||c.AutopilotRevision(i.Operation,i.Path)!=i.Revision{continue}
  if v,ok:=repairCandidate(p,account,i.Operation,i.Path,now,true);ok&&!v.CapturedAt.Before(i.First){continue}
  needed=true;break
 }
 if !needed{return}
 ok,e:=global.ReserveGlobal(ctx,"registry",now);if e!=nil||!ok{return}
 snapshot,result:=gh.SharedRegistry(ctx,now)
 if result.State!=""{
  if result.Reason=="github_rate_limit"||result.Reason=="github_unavailable"{delay:=result.Retry;if delay<30*time.Minute{delay=30*time.Minute};_ =global.DeferGlobal(ctx,"registry",now.Add(delay));_ =global.DeferGlobal(ctx,"github",now.Add(delay))}
  return
 }
 if ctx.Err()!=nil||!p.g.AutopilotCurrent(c,account){return}
 _ =atomicJSON(sharedProtocolPath(p,account),snapshot)
}
