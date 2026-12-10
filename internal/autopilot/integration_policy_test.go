package autopilot

import(
 "encoding/json"
 "strings"
 "testing"
 "time"
)
func TestDoctorStrictAdvisory(t *testing.T){
 digest:=strings.Repeat("a",64)
 a:=Advisory{Version:1,EvidenceDigest:digest,Category:"schema_drift",Confidence:"medium",Recommendation:"validate_observed_candidate",Reason:"observed_document",MissingEvidence:[]string{"live_semantics"},Tests:[]string{"owner_identity"}}
 b,_:=json.Marshal(a);if _,e:=ParseAdvisory(b,digest);e!=nil{t.Fatal(e)}
 for _,bad:=range []string{string(b)+"{}",strings.TrimSuffix(string(b),"}")+",\"command\":\"run arbitrary code\"}",strings.Replace(string(b),"validate_observed_candidate","execute_patch",1),strings.Replace(string(b),digest,strings.Repeat("b",64),1)}{if _,e:=ParseAdvisory([]byte(bad),digest);e==nil{t.Fatal("untrusted advisory accepted")}}
}
func TestCaptureLeaseAndConsent(t *testing.T){
 s,_,base,now:=repairFixture(t);s.Jobs=nil
 id:=s.Incidents[0].ID
 if s.CaptureClaim(id,base,now){t.Fatal("no capture consent")}
 s.Settings.CaptureConsent=true
 if !s.CaptureClaim(id,base,now)||s.CaptureClaim(id,base,now){t.Fatal("capture lease")}
 if !s.CaptureFinish(id,1,"blocked_rate_limit",now.Add(time.Second))||!s.Settings.Paused{t.Fatal("rate limit not paused")}
 if s.CaptureClaim(id,base,now.Add(time.Hour)){t.Fatal("paused capture")}
}
func TestProposalOutboxAndAmbiguousWriteRecovery(t *testing.T){
 s,_,_,now:=repairFixture(t)
 s.Jobs[0].State="stable";s.Jobs[0].Active=strings.Repeat("b",64)
 if s.ProposalPlan(now){t.Fatal("proposal without consent")}
 s.Settings.GithubConsent=true
 if !s.ProposalPlan(now)||s.ProposalPlan(now){t.Fatal("proposal dedup")}
 p:=s.Proposals[0];payload,e:=p.Payload();if e!=nil||strings.Contains(string(payload),"account_id")||strings.Contains(string(payload),"profile_id")||strings.Contains(string(payload),"token"){t.Fatal("unsafe export")}
 if !s.ProposalClaim(p.ID,now)||!s.ProposalBase(p.ID,strings.Repeat("c",40),now){t.Fatal("proposal claim")}
 if !s.RecoverProposals(now.Add(LeaseDuration+time.Second))||s.Proposals[0].State!="unknown"{t.Fatal("missing crash recovery")}
 later:=now.Add(time.Hour)
 if s.ProposalClaim(p.ID,later){t.Fatal("ambiguous write replay")}
 if !s.ReconcileProposal(p.ID,ProposalResult{State:"review_open",PR:42},later)||s.Proposals[0].PR!=42{t.Fatal("reconciliation")}
}
