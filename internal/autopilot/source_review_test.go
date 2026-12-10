package autopilot

import(
 "encoding/json"
 "strings"
 "testing"
 "time"
)
func TestSourceReviewEscalatesOnlyConfirmedReadDrift(t *testing.T){
 now:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 s:=New();s.Settings.Enabled=true;s.Settings.ReadRepair=true;s.Settings.GithubConsent=true
 i:=Incident{ID:strings.Repeat("a",64),Operation:"PolarisDirectInboxQuery",Path:"/api/graphql",Document:"123456789",Count:3,State:"waiting_evidence",First:now.Add(-time.Minute),Last:now}
 s.Incidents=[]Incident{i}
 if !s.ProposalPlan(now)||len(s.Proposals)!=1||s.Proposals[0].Source==nil{t.Fatal("source escalation missing")}
 p:=s.Proposals[0];if !p.Valid()||p.Source.Reason!="compiled_adapter_required"||!s.ProposalEligible(p,now){t.Fatal(p)}
 if s.ProposalPlan(now){t.Fatal("duplicate source review")}
 b,e:=p.Payload();if e!=nil||!json.Valid(b)||!strings.Contains(string(b),"pkg/instagram/graphql.go")||strings.Contains(string(b),"account_id"){t.Fatal("invalid review payload")}
 if !s.ProposalClaim(p.ID,now){t.Fatal("eligible review not claimed")}
 s.Incidents[0].State="resolved_no_change"
 if s.ProposalEligible(p,now){t.Fatal("resolved source review remains eligible")}
}
func TestSourceReviewDoesNotTreatMissingFixtureAsCodeDefect(t *testing.T){
 s,_,_,now:=repairFixture(t)
 s.Settings.GithubConsent=true
 s.Jobs[0].State="waiting_fixture"
 if s.ProposalPlan(now.Add(25*time.Hour)){t.Fatal("missing fixture escalated")}
 s.Jobs[0].State="quarantined"
 if !s.ProposalPlan(now.Add(time.Minute))||s.Proposals[0].Source.Reason!="candidate_quarantined"{t.Fatal("quarantined drift not escalated")}
}
func TestCandidateLayoutChangesDigestAndRequiresEvidence(t *testing.T){
 _,c,_,now:=repairFixture(t)
 other:=c;other.ResponseLayout="connection_nodes_v1"
 if c.SameContract(other)||c.Digest()==other.Digest(){t.Fatal("layout not bound to identity")}
 other.StructureHash="";if other.Valid(now){t.Fatal("layout without structure evidence")}
 other.StructureHash=strings.Repeat("a",64);if !other.Valid(now){t.Fatal("bounded layout rejected")}
 other.ResponseLayout="arbitrary_code";if other.Valid(now){t.Fatal("unknown layout accepted")}
}
