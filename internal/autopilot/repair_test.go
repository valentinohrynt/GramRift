package autopilot

import(
 "context"
 "database/sql"
 "path/filepath"
 "strings"
 "testing"
 "time"
 _ "modernc.org/sqlite"
)
func repairFixture(t *testing.T)(State,Candidate,string,time.Time){
 t.Helper()
 now:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 s:=New();cfg:=Defaults();cfg.Enabled=true;cfg.ReadRepair=true
 if e:=s.Configure(0,cfg,now);e!=nil{t.Fatal(e)}
 base:=strings.Repeat("a",64)
 for i:=1;i<=3;i++{o:=fixture(now.Add(time.Duration(i)*time.Second),"schema_drift");o.Revision=base;s.Apply(now.Add(time.Minute),[]Observation{o})}
 if len(s.Incidents)!=1||s.Incidents[0].State!="waiting_evidence"{t.Fatal(s)}
 now=now.Add(time.Minute)
 c:=Candidate{Operation:s.Incidents[0].Operation,Path:s.Incidents[0].Path,Document:"987654321012345",CapturedAt:now}
 if !s.Plan(s.Incidents[0].ID,c,base,now){t.Fatal("plan rejected")}
 return s,c,base,now
}
func TestRepairCanaryAndPromotionGates(t *testing.T){
 s,c,base,now:=repairFixture(t)
 id:=s.Jobs[0].ID
 if s.Plan(s.Incidents[0].ID,c,base,now){t.Fatal("duplicate plan")}
 if e:=s.BeginPromotion(id,0,now);e==nil{t.Fatal("promotion without checks")}
 for i:=1;i<=3;i++{
  j,e:=s.Claim(id,now);if e!=nil||j.Attempts!=i{t.Fatal(j,e)}
  if _,e=s.Claim(id,now);e==nil{t.Fatal("duplicate lease")}
  if e=s.Finish(id,i,"ok",now.Add(time.Second));e!=nil{t.Fatal(e)}
  if i<3{
   if s.Jobs[0].State!="canary"{t.Fatal(s.Jobs[0])}
   if e=s.BeginPromotion(id,i,now.Add(time.Second));e==nil{t.Fatal("premature promotion")}
   if _,e=s.Claim(id,now.Add(time.Minute));e==nil{t.Fatal("spacing bypass")}
   now=now.Add(ProbeSpacing+time.Second)
  }
 }
 now=now.Add(time.Second)
 if s.Jobs[0].State!="ready"{t.Fatal(s.Jobs[0])}
 if e:=s.BeginPromotion(id,3,now);e!=nil{t.Fatal(e)}
 revision:=strings.Repeat("b",64)
 if e:=s.EndPromotion(id,"promoted",revision,now);e!=nil{t.Fatal(e)}
 j:=s.Jobs[0]
 if j.State!="promoted"||j.Active!=revision{t.Fatal(j)}
 // Unattributed success cannot certify the promoted revision.
 o:=Observation{Operation:c.Operation,Path:c.Path,Document:c.Document,Kind:"semantic_ok",At:now.Add(time.Second)}
 if s.Monitor(id,revision,[]Observation{o},o.At){t.Fatal("unattributed observation counted")}
 for i:=0;i<3;i++{o.Revision=revision;o.At=now.Add(time.Second+time.Duration(i)*ProbeSpacing);s.Monitor(id,revision,[]Observation{o},o.At)}
 if s.Jobs[0].State!="stable"{t.Fatal(s.Jobs[0])}
 if !s.RollbackResult(id,revision,true,now.Add(time.Hour))||s.Jobs[0].State!="rolled_back"{t.Fatal(s.Jobs[0])}
}
func TestRepairLeaseExpiryAndPause(t *testing.T){
 s,_,_,now:=repairFixture(t);id:=s.Jobs[0].ID
 j,e:=s.Claim(id,now);if e!=nil{t.Fatal(e)}
 now=now.Add(LeaseDuration+time.Second)
 if !s.Recover(now)||s.Jobs[0].State!="retry_scheduled"{t.Fatal(s.Jobs[0])}
 if e=s.Finish(id,j.Attempts,"ok",now);e==nil{t.Fatal("expired lease committed")}
 now=s.Jobs[0].Next
 j,e=s.Claim(id,now);if e!=nil{t.Fatal(e)}
 if e=s.Finish(id,j.Attempts,"blocked_rate_limit",now.Add(time.Second));e!=nil{t.Fatal(e)}
 if !s.Settings.Paused||s.Jobs[0].State!="blocked_rate_limit"{t.Fatal(s)}
 if _,e=s.Claim(id,now.Add(time.Hour));e==nil{t.Fatal("rate limit bypass")}
}
func TestRepairRejectsUnsafeEvidenceAndStaleRevision(t *testing.T){
 s,c,base,now:=repairFixture(t)
 id:=s.Jobs[0].ID;s.CancelJob(id,now)
 c.Document="888888888888";c.Path="/api/v1/media/delete"
 if c.Valid(now)||s.Plan(s.Incidents[0].ID,c,base,now){t.Fatal("unsafe path")}
 c.Path="/api/graphql";c.Flags=map[string]bool{"arbitrary":true}
 if c.Valid(now){t.Fatal("unsafe flags")}
 c.Flags=nil
 if s.Plan(s.Incidents[0].ID,c,strings.Repeat("c",64),now){t.Fatal("wrong baseline")}
 c.CapturedAt=now.Add(-25*time.Hour)
 if c.Valid(now){t.Fatal("stale capture")}
}
func TestRepairPersistentGlobalBudget(t *testing.T){
 path:=filepath.Join(t.TempDir(),"budget.db")
 open:=func()*sql.DB{d,e:=sql.Open("sqlite",path);if e!=nil{t.Fatal(e)};if _,e=d.Exec(GlobalSchema);e!=nil{t.Fatal(e)};return d}
 now:=time.Date(2026,12,10,0,0,0,0,time.UTC);ctx:=context.Background()
 d:=open();s:=Store{d}
 ok,e:=s.ReserveGlobal(ctx,"probe",now);if e!=nil||!ok{t.Fatal(ok,e)}
 d.Close();d=open();defer d.Close();s=Store{d}
 ok,e=s.ReserveGlobal(ctx,"probe",now.Add(time.Minute));if e!=nil||ok{t.Fatal("restart refunded reservation",ok,e)}
 ok,e=s.ReserveGlobal(ctx,"probe",now.Add(5*time.Minute));if e!=nil||!ok{t.Fatal(ok,e)}
}

func TestPromotionIntentAndValidationReceipts(t *testing.T){
 s,_,_,now:=repairFixture(t)
 id:=s.Jobs[0].ID
 for i:=1;i<=3;i++{
  j,e:=s.Claim(id,now);if e!=nil{t.Fatal(e)}
  if e=s.Finish(id,j.Attempts,"ok",now.Add(time.Second));e!=nil{t.Fatal(e)}
  now=now.Add(ProbeSpacing+time.Second)
 }
 now=now.Add(-ProbeSpacing)
 target:=strings.Repeat("b",64)
 if len(s.Jobs[0].Receipts)!=3||!s.ValidJobs(){t.Fatal("invalid receipt ledger")}
 if e:=s.BeginPromotion(id,3,now,target);e!=nil{t.Fatal(e)}
 if e:=s.EndPromotion(id,"promotion_reconciled",strings.Repeat("c",64),now);e==nil{t.Fatal("unrelated activation accepted")}
 if e:=s.EndPromotion(id,"promoted",target,now);e!=nil{t.Fatal(e)}
 if e:=s.BeginManualRollback(id,target,now);e!=nil{t.Fatal(e)}
 if e:=s.FinishManualRollback(id,s.Jobs[0].Base,now);e!=nil||s.Jobs[0].State!="rolled_back"{t.Fatal(s.Jobs[0],e)}
}
