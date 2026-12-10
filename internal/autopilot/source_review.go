package autopilot

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "time"
)

// SourceReview is an escalation for confirmed drift that the compiled
// runtime cannot resolve. It is a review work order, never an executable
// patch, an authorization to widen scope, or proof of a repaired contract.
type SourceReview struct{
 Incident string `json:"incident"`
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Revision string `json:"contract_revision,omitempty"`
 Reason string `json:"reason"`
}
func sourceReviewTarget(op,path string)string{
 switch{
 case op=="PolarisProfilePostsQuery"&&path=="/api/graphql",op=="PolarisProfilePostsTabContentQuery_connection"&&path=="/graphql/query":return "pkg/instagram/profile_posts.go"
 case op=="PolarisProfileReelsTabContentQuery"&&(path=="/graphql/query"||path=="/api/graphql"):return "pkg/instagram/profile_reels.go"
 case op=="PolarisStoriesV3ReelPageStandaloneQuery"&&path=="/api/graphql":return "pkg/instagram/social.go"
 case (op=="PolarisPostRootQuery"||op=="PolarisPostActionLoadPostQueryShortcodeQuery")&&path=="/api/graphql":return "pkg/instagram/social_protocol.go"
 case op=="PolarisDirectInboxQuery"&&path=="/api/graphql":return "pkg/instagram/graphql.go"
 case op=="IGDInboxTrayQuery"&&path=="/api/graphql":return "pkg/instagram/notes_web.go"
 case op=="PolarisProfileSavedTabContentQuery"&&path=="/api/graphql":return "pkg/instagram/social_extended.go"
 case op=="IGDComposerRichContentStickersV2Query"&&path=="/api/graphql":return "pkg/instagram/sticker_web.go"
 }
 return ""
}
func(r SourceReview) Valid()bool{
 return hexDigest.MatchString(r.Incident)&&sourceReviewTarget(r.Operation,r.Path)!=""&&documentPattern.MatchString(r.Document)&&(r.Revision==""||hexDigest.MatchString(r.Revision))&&oneOf(r.Reason,"compiled_adapter_required","capture_exhausted","candidate_quarantined","evidence_unavailable")
}
func(r SourceReview) Digest()string{b,_:=json.Marshal(r);h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func(s State) sourceReviewFor(i Incident,now time.Time)(SourceReview,bool){
 if i.State!="waiting_evidence"||i.Count<s.Settings.Threshold||sourceReviewTarget(i.Operation,i.Path)==""||i.First.IsZero()||now.Before(i.Last){return SourceReview{},false}
 // Do not escalate a transient incident, a restriction, or a pending
 // validation. Only confirmed drift with no active repair is eligible.
 reason:=""
 if !RepairAllowed(i.Operation,i.Path){reason="compiled_adapter_required"}
 if reason==""{
  for _,j:=range s.Jobs{if j.Incident==i.ID&&(activeJob(j.State)||oneOf(j.State,"waiting_fixture","blocked_auth","blocked_rate_limit")){return SourceReview{},false}}
  if i.Capture.State=="exhausted"{reason="capture_exhausted"}
  for _,j:=range s.Jobs{if j.Incident==i.ID&&j.State=="quarantined"{reason="candidate_quarantined"}}
  if reason==""&&now.Sub(i.First)>=EvidenceLifetime{reason="evidence_unavailable"}
 }
 if reason==""{return SourceReview{},false}
 r:=SourceReview{i.ID,i.Operation,i.Path,i.Document,i.Revision,reason}
 return r,r.Valid()
}
func(s State) SourceReviewCurrent(r SourceReview,now time.Time)bool{
 if !r.Valid(){return false}
 for _,i:=range s.Incidents{if i.ID==r.Incident{v,ok:=s.sourceReviewFor(i,now);return ok&&v==r}}
 return false
}
func(r SourceReview) Payload()([]byte,error){
 return json.MarshalIndent(struct{
  Version int `json:"schema_version"`
  Kind string `json:"kind"`
  Evidence SourceReview `json:"evidence"`
  Target string `json:"review_target"`
  Tests []string `json:"required_tests"`
  Notice string `json:"notice"`
 }{3,"source_review_required",r,sourceReviewTarget(r.Operation,r.Path),[]string{"verify_fresh_authorized_evidence","preserve_identity_and_permission_checks","prove_read_only_semantics","reject_ambiguous_contracts","linux_windows_ci","verify_rollback"},"Confirmed local drift, not a validated repair. Review the compiled adapter and propose a source change only from independently verified evidence. No executable patch, account data or credentials included."},"","  ")
}
func(s *State) planSourceReviews(now time.Time)bool{
 changed:=false
 for _,i:=range s.Incidents{
  if len(s.Proposals)>=MaxProposals{break}
  r,ok:=s.sourceReviewFor(i,now);if !ok{continue}
  exists:=false
  for _,p:=range s.Proposals{if p.Source!=nil&&p.Source.Incident==r.Incident{exists=true;break}}
  if exists{continue}
  p:=Proposal{ID:r.Digest(),Job:r.Incident,Source:&r,Validator:ValidatorVersion,PayloadVersion:3,State:"pending",Created:now.UTC(),Updated:now.UTC()}
  if !p.Valid(){continue}
  s.Proposals=append(s.Proposals,p);s.Revision++;s.addAudit(i.ID,"source_review_pending",now);changed=true
 }
 return changed
}
