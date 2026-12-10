package autopilot

import (
 "testing"
 "time"
)
func TestResourceGuard(t *testing.T){
 good:=ResourceSample{DiskTotal:20<<30,DiskAvailable:5<<30,MemoryTotal:4<<30,MemoryAvailable:1<<30,Heap:64<<20}
 if ResourceStatus(good)!=""{t.Fatal("healthy host blocked")}
 bad:=good;bad.MemoryAvailable=64<<20
 if ResourceStatus(bad)!="memory_pressure"{t.Fatal("low memory not blocked")}
 bad=good;bad.DiskAvailable=100<<20
 if ResourceStatus(bad)!="disk_pressure"{t.Fatal("low disk not blocked")}
 if ResourceStatus(ResourceSample{})!="resource_metrics_unavailable"{t.Fatal("missing metrics allowed")}
 s:=New();now:=time.Now()
 if !s.SetResourceBlock("disk_pressure",now)||s.SetResourceBlock("disk_pressure",now)||!s.SetResourceBlock("",now){t.Fatal("resource audit dedup")}
}
func TestRetentionPinsActiveAndUncertain(t *testing.T){
 s,_,_,now:=repairFixture(t);old:=now.Add(-31*24*time.Hour)
 j:=s.Jobs[0];j.State="cancelled";j.Created=old;j.Updated=old;s.Jobs[0]=j
 s.Incidents[0].Last=old
 if !s.Compact(now)||len(s.Jobs)!=0||len(s.Incidents)!=0{t.Fatal("expired terminal state retained")}
 s,_,_,now=repairFixture(t);s.Jobs[0].Updated=old;s.Incidents[0].Last=old
 s.Compact(now)
 if len(s.Jobs)!=1||len(s.Incidents)!=1{t.Fatal("active job evicted")}
 s.Jobs[0].State="stable";s.Settings.GithubConsent=true
 if !s.ProposalPlan(now){t.Fatal("proposal missing")}
 s.Proposals[0].State="unknown";s.Proposals[0].Updated=old
 s.Jobs[0].State="superseded"
 s.Compact(now)
 if len(s.Proposals)!=1||len(s.Jobs)!=1||len(s.Incidents)!=1{t.Fatal("unknown proposal evidence evicted")}
}

func TestQuarantinedContractCannotReenterWithFreshTimestamp(t *testing.T){
 s,c,base,now:=repairFixture(t)
 s.Jobs[0].State="quarantined";c.CapturedAt=now.Add(time.Minute)
 if s.Plan(s.Incidents[0].ID,c,base,c.CapturedAt){t.Fatal("same quarantined contract accepted with new capture timestamp")}
}
func TestResourceBlockPreventsNewClaim(t *testing.T){
 s,_,_,now:=repairFixture(t);s.SetResourceBlock("memory_pressure",now)
 if _,e:=s.Claim(s.Jobs[0].ID,now);e==nil{t.Fatal("blocked resource claim succeeded")}
}

func TestGatewayRestrictionPersistsPause(t *testing.T){
 s,_,_,now:=repairFixture(t)
 if s.BlockConnection("DISCONNECTED",now){t.Fatal("ordinary disconnect classified as restriction")}
 if !s.BlockConnection("RATE_LIMITED",now)||!s.Settings.Paused||s.Jobs[0].State!="blocked_rate_limit"{t.Fatal(s)}
 if s.BlockConnection("RATE_LIMITED",now){t.Fatal("repeated restriction audit")}
 if _,e:=s.Claim(s.Jobs[0].ID,now.Add(time.Hour));e==nil{t.Fatal("restriction bypass")}
}
