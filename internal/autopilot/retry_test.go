package autopilot

import (
 "testing"
 "time"
)

func TestRetryAndCanaryConfigBounds(t *testing.T){
 s:=Defaults()
 if s.Cooldown()!=30*time.Minute||s.RepairCandidates()!=3||s.CanaryChecks()!=3||s.CanaryWindow()!=30*time.Minute{t.Fatal("defaults changed")}
 for _,v:=range []Settings{
  {Threshold:3,WindowMinutes:15,CooldownMinutes:29},
  {Threshold:3,WindowMinutes:15,MaxRepairCandidates:4},
  {Threshold:3,WindowMinutes:15,CanaryMinChecks:2},
  {Threshold:3,WindowMinutes:15,CanaryWindowMinutes:29},
 }{if v.Validate()==nil{t.Fatal("unsafe policy accepted",v)}}
 s.CooldownMinutes=90
 for i:=1;i<=8;i++{d:=s.RetryDelay(i,"fixture");if d<90*time.Minute||d>24*time.Hour||d!=s.RetryDelay(i,"fixture"){t.Fatal(d)}}
}
func TestStricterCanaryRequiresEntireReceiptSequence(t *testing.T){
 s,_,_,now:=repairFixture(t)
 s.Settings.CanaryMinChecks=4;s.Settings.CanaryWindowMinutes=45
 id:=s.Jobs[0].ID
 for i:=1;i<=4;i++{
  j,e:=s.Claim(id,now);if e!=nil{t.Fatal(e)}
  end:=now.Add(time.Second);if e=s.Finish(id,j.Attempts,"ok",end);e!=nil{t.Fatal(e)}
  if i<4&&s.Jobs[0].State!="canary"{t.Fatal("premature stricter canary",s.Jobs[0])}
  if i==4{
   if s.Jobs[0].State!="ready"||!s.Jobs[0].ConfirmedReceiptsWithPolicy(end,4,45*time.Minute){t.Fatal(s.Jobs[0])}
   if s.Jobs[0].ConfirmedReceiptsWithPolicy(end,4,60*time.Minute){t.Fatal("short streak passed")}
  }
  now=end.Add(ProbeSpacing)
 }
}
