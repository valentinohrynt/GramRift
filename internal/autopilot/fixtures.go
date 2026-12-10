package autopilot

import (
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "time"
)

const MaxFixtures=128
// FixtureEvidence is an administrator-attested ledger of an explicitly
// authorized disposable fixture. It never executes a gateway action and
// cannot authorize automatic promotion. All references are opaque hashes.
type FixtureEvidence struct {
 ID string `json:"id"`
 Operation string `json:"operation"`
 FixtureDigest string `json:"fixture_digest"`
 Commit string `json:"commit"`
 Preconditions string `json:"precondition_digest"`
 CleanupPlan string `json:"cleanup_plan_digest"`
 State string `json:"state"`
 Outcome string `json:"outcome,omitempty"`
 Receipt string `json:"receipt_digest,omitempty"`
 Readback string `json:"readback_digest,omitempty"`
 Cleanup string `json:"cleanup_digest,omitempty"`
 Created time.Time `json:"created"`
 Updated time.Time `json:"updated"`
 Expires time.Time `json:"expires"`
}
type FixtureAuthorization struct {
 Operation string `json:"operation"`
 FixtureDigest string `json:"fixture_digest"`
 Commit string `json:"commit"`
 Preconditions string `json:"precondition_digest"`
 CleanupPlan string `json:"cleanup_plan_digest"`
}
func fixtureID(operation,digest string)string{
 b:=sha256.Sum256([]byte(operation+"|"+digest));return hex.EncodeToString(b[:])
}
func(f FixtureEvidence) Valid()bool{
 o,ok:=Operation(f.Operation);if !ok||o.Risk!="write"{return false}
 if !hexDigest.MatchString(f.FixtureDigest)||f.ID!=fixtureID(f.Operation,f.FixtureDigest)||!gitSHA.MatchString(f.Commit)||!hexDigest.MatchString(f.Preconditions)||!hexDigest.MatchString(f.CleanupPlan)||f.Created.IsZero()||f.Updated.Before(f.Created)||!f.Expires.Equal(f.Created.Add(time.Hour)){return false}
 for _,d:=range []string{f.Receipt,f.Readback,f.Cleanup}{if d!=""&&!hexDigest.MatchString(d){return false}}
 switch f.State{
 case "authorized","expired":return f.Outcome==""&&f.Receipt==""&&f.Readback==""&&f.Cleanup==""
 case "started":return f.Outcome==""&&f.Receipt==""&&f.Readback==""&&f.Cleanup==""
 case "reconcile_only":return f.Outcome=="unknown"&&f.Receipt!=""&&f.Cleanup==""
 case "readback_required":return oneOf(f.Outcome,"acknowledged","rejected")&&f.Receipt!=""&&f.Readback==""&&f.Cleanup==""
 case "cleanup_required":return oneOf(f.Outcome,"acknowledged","rejected","unknown")&&f.Receipt!=""&&f.Readback!=""&&f.Cleanup==""
 case "operator_reported":return oneOf(f.Outcome,"acknowledged","rejected","unknown")&&f.Receipt!=""&&f.Readback!=""&&f.Cleanup!=""
 }
 return false
}
func(s State) ValidFixtures()bool{
 if len(s.Fixtures)>MaxFixtures{return false};seen:=map[string]bool{};digests:=map[string]bool{}
 for _,f:=range s.Fixtures{if !f.Valid()||seen[f.ID]||digests[f.FixtureDigest]{return false};seen[f.ID]=true;digests[f.FixtureDigest]=true}
 return true
}
func(s *State) AuthorizeFixture(a FixtureAuthorization,now time.Time)(FixtureEvidence,error){
 f:=FixtureEvidence{ID:fixtureID(a.Operation,a.FixtureDigest),Operation:a.Operation,FixtureDigest:a.FixtureDigest,Commit:a.Commit,Preconditions:a.Preconditions,CleanupPlan:a.CleanupPlan,State:"authorized",Created:now.UTC(),Updated:now.UTC(),Expires:now.UTC().Add(time.Hour)}
 if len(s.Fixtures)>=MaxFixtures||!f.Valid(){return FixtureEvidence{},errors.New("invalid fixture or ledger full")}
 for _,v:=range s.Fixtures{
  // A disposable reference cannot be reused even for a different operation.
  if v.ID==f.ID||v.FixtureDigest==f.FixtureDigest{return FixtureEvidence{},errors.New("fixture reference already consumed")}
 }
 s.Fixtures=append(s.Fixtures,f);s.Revision++;s.addAudit("","fixture_authorized",now);return f,nil
}
type FixtureTransition struct{
 Action string `json:"action"`
 Outcome string `json:"outcome,omitempty"`
 Digest string `json:"evidence_digest,omitempty"`
}
// Start is a one-shot authorization receipt, not a network executor. A crash
// after Start is unknown and must be reconciled by an operator, never retried.
func(s *State) AdvanceFixture(id string,in FixtureTransition,now time.Time)(FixtureEvidence,error){
 for i:=range s.Fixtures{
  f:=s.Fixtures[i];if f.ID!=id{continue}
  if now.Before(f.Updated){return FixtureEvidence{},errors.New("fixture timestamp conflict")}
  switch in.Action{
  case "start":
   if f.State!="authorized"||!now.Before(f.Expires)||now.Before(s.RateBlockedUntil)||in.Outcome!=""||in.Digest!=""{return FixtureEvidence{},errors.New("fixture not startable")}
   f.State="started"
  case "result":
   if f.State!="started"||!oneOf(in.Outcome,"acknowledged","rejected","unknown")||!hexDigest.MatchString(in.Digest){return FixtureEvidence{},errors.New("fixture result rejected")}
   f.Outcome=in.Outcome;f.Receipt=in.Digest
   if in.Outcome=="unknown"{f.State="reconcile_only"}else{f.State="readback_required"}
  case "readback":
   if !oneOf(f.State,"reconcile_only","readback_required")||in.Outcome!=""||!hexDigest.MatchString(in.Digest){return FixtureEvidence{},errors.New("fixture readback rejected")}
   f.Readback=in.Digest;f.State="cleanup_required"
  case "cleanup":
   if f.State!="cleanup_required"||in.Outcome!=""||!hexDigest.MatchString(in.Digest){return FixtureEvidence{},errors.New("fixture cleanup rejected")}
   f.Cleanup=in.Digest;f.State="operator_reported"
  default:return FixtureEvidence{},errors.New("invalid fixture transition")
  }
  f.Updated=now.UTC();if !f.Valid(){return FixtureEvidence{},errors.New("invalid fixture state")}
  s.Fixtures[i]=f;s.Revision++;s.addAudit("","fixture_"+f.State,now);return f,nil
 }
 return FixtureEvidence{},errors.New("fixture not found")
}
func(s *State) RecoverFixtures(now time.Time)bool{
 changed:=false
 for i:=range s.Fixtures{
  f:=&s.Fixtures[i];if now.Before(f.Expires){continue}
  if f.State=="authorized"{f.State="expired"}else if f.State=="started"{
   // Deterministic local marker records uncertainty, not an upstream receipt.
   b:=sha256.Sum256([]byte("interrupted_fixture|"+f.ID));f.Receipt=hex.EncodeToString(b[:]);f.Outcome="unknown";f.State="reconcile_only"
  }else{continue}
  f.Updated=now.UTC();s.Revision++;s.addAudit("","fixture_"+f.State,now);changed=true
 }
 return changed
}
