package autopilot

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
 "time"
)

const AdvisoryVersion=1
// Strict, bounded, non-executable advisory. The provider cannot select a
// network destination, document, operation, variable value or source patch.
type Advisory struct {
 Version int `json:"version"`
 EvidenceDigest string `json:"evidence_digest"`
 Category string `json:"category"`
 Confidence string `json:"confidence"`
 Recommendation string `json:"recommendation"`
 Reason string `json:"reason"`
 MissingEvidence []string `json:"missing_evidence"`
 Tests []string `json:"tests"`
}
func oneOf(v string,choices ...string)bool{for _,s:=range choices{if v==s{return true}};return false}
func boundedEnumList(rows []string,choices ...string)bool{
 if rows==nil||len(rows)>len(choices){return false};seen:=map[string]bool{}
 for _,v:=range rows{if seen[v]||!oneOf(v,choices...){return false};seen[v]=true};return true
}
func(a Advisory) Valid(digest string)bool{
 return a.Version==AdvisoryVersion&&hexDigest.MatchString(digest)&&a.EvidenceDigest==digest&&
 oneOf(a.Category,"schema_drift","unknown")&&oneOf(a.Confidence,"low","medium","high")&&
 oneOf(a.Recommendation,"validate_observed_candidate","insufficient_evidence","manual_review")&&
 oneOf(a.Reason,"observed_document","observed_flags","incomplete_evidence","ambiguous_contract","unknown")&&
 boundedEnumList(a.MissingEvidence,"owner_identity","media_type","pagination","response_shape","live_semantics")&&
 boundedEnumList(a.Tests,"owner_identity","media_type","pagination","duplicate_items","empty_state","semantic_read")
}
func ParseAdvisory(raw []byte,digest string)(Advisory,error){
 var a Advisory
 if len(raw)==0||len(raw)>4096{return a,errors.New("invalid Doctor advisory size")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if e:=d.Decode(&a);e!=nil||!a.Valid(digest){return Advisory{},errors.New("invalid Doctor advisory")}
 var extra any;if d.Decode(&extra)!=io.EOF{return Advisory{},errors.New("unexpected Doctor output")}
 return a,nil
}
func(s *State) DoctorClaim(id string,now time.Time)bool{
 j:=s.job(id)
 if j==nil||!s.Settings.DoctorConsent||s.ResourceBlock!=""||!s.eligible(j,now)||j.DoctorState!=""{return false}
 switch j.State{case "candidate_ready","canary","retry_scheduled":default:return false}
 j.DoctorState="requesting";j.DoctorAt=now.UTC();s.Revision++;s.addAudit(j.Incident,"doctor_requested",now);return true
}
func(s *State) DoctorFinish(id,state string,a *Advisory,now time.Time)bool{
 j:=s.job(id)
 if j==nil||j.DoctorState!="requesting"{return false}
 if !s.Settings.DoctorConsent||!s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair{state="cancelled";a=nil}
 if state=="advisory"&&(a==nil||!a.Valid(j.Digest)){state="invalid_output";a=nil}
 if !oneOf(state,"advisory","invalid_output","unavailable","interrupted","cancelled"){return false}
 j.DoctorState=state;j.DoctorAt=now.UTC();j.Advisory=a;s.Revision++;s.addAudit(j.Incident,"doctor_"+state,now);return true
}
