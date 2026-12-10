package autopilot

import (
 "encoding/json"
 "regexp"
 "time"
)
const MaxProposals=32
var gitSHA=regexp.MustCompile(`^[a-f0-9]{40}$`)
const ProposalRepository="valentinohrynt/GramRift"
const ProposalBase="main"

type Proposal struct{
 ID string `json:"id"`
 Job string `json:"job"`
 Candidate Candidate `json:"candidate"`
 Source *SourceReview `json:"source_review,omitempty"`
 Validator int `json:"validator_version"`
 PayloadVersion int `json:"payload_version,omitempty"`
 ReviewCheckedAt time.Time `json:"review_checked_at,omitempty"`
 BaseSHA string `json:"base_sha,omitempty"`
 State string `json:"state"`
 Reason string `json:"reason,omitempty"`
 Attempts int `json:"attempts"`
 PR int `json:"pr_number,omitempty"`
 Created time.Time `json:"created"`
 Updated time.Time `json:"updated"`
 Next time.Time `json:"next,omitempty"`
 Lease time.Time `json:"lease_until,omitempty"`
}
func(p Proposal) Branch()string{return "autopilot/"+p.ID}
func(p Proposal) File()string{return "docs/autopilot-proposals/"+p.ID+".json"}
func(p Proposal) Payload()([]byte,error){
 if p.Source!=nil{return p.Source.Payload()}
 // Fixed metadata only; never export account/profile, raw captures, tokens,
 // provider text or arbitrary code. This is a review proposal, not a hotfix.
 if p.PayloadVersion==2||p.PayloadVersion==4{
  return json.MarshalIndent(struct{
   Version int `json:"schema_version"`
   Layout string `json:"response_layout,omitempty"`
   Operation string `json:"operation"`
   Path string `json:"path"`
   Document string `json:"doc_id"`
   Flags map[string]bool `json:"read_flags,omitempty"`
   Digest string `json:"evidence_digest"`
   Validator int `json:"validator_version"`
   Tests []string `json:"review_tests"`
   Limits []string `json:"limitations"`
  }{p.PayloadVersion,p.Candidate.ResponseLayout,p.Candidate.Operation,p.Candidate.Path,p.Candidate.Document,p.Candidate.Flags,p.ID,p.Validator,[]string{"owner_identity","media_type","pagination","duplicate_items","empty_state","semantic_canary","rollback","linux_windows_ci"},[]string{"local_account_validation_only","no_automatic_source_activation","human_review_and_independent_acceptance_required"}},"","  ")
 }
 return json.MarshalIndent(struct{
  Version int `json:"schema_version"`
  Operation string `json:"operation"`
  Path string `json:"path"`
  Document string `json:"doc_id"`
  Flags map[string]bool `json:"read_flags,omitempty"`
  Digest string `json:"evidence_digest"`
  Validator int `json:"validator_version"`
  Notice string `json:"notice"`
 }{1,p.Candidate.Operation,p.Candidate.Path,p.Candidate.Document,p.Candidate.Flags,p.ID,p.Validator,"Locally observed and semantically validated read contract; repository review, CI and independent live acceptance required."},"","  ")
}
func(p Proposal) Valid()bool{
 if !hexDigest.MatchString(p.ID)||!hexDigest.MatchString(p.Job)||p.Validator!=ValidatorVersion||p.Attempts<0||p.Attempts>4||p.Created.IsZero()||p.Updated.IsZero(){return false}
 if p.Source!=nil{
  if p.PayloadVersion!=3||!p.Source.Valid()||p.ID!=p.Source.Digest()||p.Job!=p.Source.Incident||p.Candidate.Operation!=""{return false}
 }else{
  if p.ID!=p.Candidate.Digest()||!p.Candidate.Valid(p.Candidate.CapturedAt)||!oneOfPayloadVersion(p.PayloadVersion)||p.Candidate.ResponseLayout!=""&&p.PayloadVersion!=4{return false}
 }
 if p.BaseSHA!=""&&!gitSHA.MatchString(p.BaseSHA){return false}
 if !oneOf(p.State,"pending","sending","retry_scheduled","review_open","review_closed","conflict","blocked","unknown"){return false}
 if (p.State=="review_open"||p.State=="review_closed")&&p.PR<=0{return false}
 return p.PR>=0
}
func oneOfPayloadVersion(v int)bool{return v==0||v==2||v==4}
func(s *State) ProposalPlan(now time.Time)bool{
 if !s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.GithubConsent||s.ResourceBlock!=""{return false}
 changed:=false
 for _,j:=range s.Jobs{
  if j.State!="stable"||j.Candidate.SharedCommit!=""||j.Validator!=ValidatorVersion||len(s.Proposals)>=MaxProposals{continue}
  found:=false;for _,p:=range s.Proposals{if p.ID==j.Digest||p.Candidate.SameContract(j.Candidate){found=true;break}}
  if found{continue}
  p:=Proposal{ID:j.Digest,Job:j.ID,Candidate:j.Candidate,Validator:j.Validator,PayloadVersion:4,State:"pending",Created:now.UTC(),Updated:now.UTC()}
  if !p.Valid(){continue};s.Proposals=append(s.Proposals,p);s.Revision++;s.addAudit(j.Incident,"github_proposal_pending",now);changed=true
 }
 return s.planSourceReviews(now)||changed
}
func(s *State) proposal(id string)*Proposal{for i:=range s.Proposals{if s.Proposals[i].ID==id{return &s.Proposals[i]}};return nil}
func(s *State) ProposalClaim(id string,now time.Time)bool{
 p:=s.proposal(id)
 if p==nil||!s.Settings.Enabled||s.Settings.Paused||!s.Settings.ReadRepair||!s.Settings.GithubConsent||s.ResourceBlock!=""||now.Before(p.Next)||p.Attempts>=3||!oneOf(p.State,"pending","retry_scheduled"){return false}
 if !s.ProposalEligible(*p,now){return false}
 incident:=p.Job;if p.Source==nil{incident=s.job(p.Job).Incident}
 p.Attempts++;p.State="sending";p.Lease=now.Add(LeaseDuration);p.Updated=now.UTC();s.Revision++;s.addAudit(incident,"github_proposal_sending",now);return true
}
func(s *State) ProposalBase(id,base string,now time.Time)bool{
 p:=s.proposal(id);if p==nil||p.State!="sending"||!now.Before(p.Lease)||!gitSHA.MatchString(base)||p.BaseSHA!=""&&p.BaseSHA!=base||!s.Settings.GithubConsent||!s.Settings.Enabled||s.Settings.Paused{return false}
 p.BaseSHA=base;p.Updated=now.UTC();s.Revision++;return true
}
type ProposalResult struct{State,Reason string;PR int;Retry time.Duration}
func(s *State) ProposalFinish(id string,attempt int,r ProposalResult,now time.Time)bool{
 p:=s.proposal(id);if p==nil||p.State!="sending"||p.Attempts!=attempt||!now.Before(p.Lease){return false}
 if !oneOf(r.State,"retry_scheduled","review_open","review_closed","conflict","blocked","unknown"){return false}
 if !oneOf(r.Reason,"github_rate_limit","github_unavailable","credential_or_permission","base_changed","branch_conflict","review_created","review_exists","write_outcome_unknown","retry_budget_exhausted","consent_changed"){return false}
 if (r.State=="review_open"||r.State=="review_closed")&&r.PR<=0{return false}
 if r.State=="retry_scheduled"&&p.Attempts>=3{r.State="blocked";r.Reason="retry_budget_exhausted"}
 p.State=r.State;p.Reason=r.Reason;p.PR=r.PR;p.Lease=time.Time{};p.Updated=now.UTC()
 if r.State=="retry_scheduled"{delay:=30*time.Minute*time.Duration(1<<(p.Attempts-1));if r.Retry>delay{delay=r.Retry};if delay>24*time.Hour{delay=24*time.Hour};p.Next=now.Add(delay)}
 if r.State=="unknown"{p.Next=now.Add(30*time.Minute)}
 s.Revision++;s.addAudit("","github_"+r.State,now);return true
}
func(s *State) RecoverProposals(now time.Time)bool{
 changed:=false
 for i:=range s.Proposals{p:=&s.Proposals[i];if p.State=="sending"&&!now.Before(p.Lease){p.State="unknown";p.Reason="write_outcome_unknown";p.Lease=time.Time{};p.Next=now.Add(30*time.Minute);p.Updated=now.UTC();s.Revision++;s.addAudit("","github_unknown",now);changed=true}}
 return changed
}
func(s *State) ReconcileProposal(id string,r ProposalResult,now time.Time)bool{
 p:=s.proposal(id)
 if p==nil||p.State!="unknown"||p.Attempts>=4||now.Before(p.Next)||!s.Settings.GithubConsent||!s.Settings.Enabled||s.Settings.Paused{return false}
 p.Attempts=4;p.Updated=now.UTC();p.Next=time.Time{}
 if oneOf(r.State,"review_open","review_closed")&&r.PR>0{p.State=r.State;p.PR=r.PR;p.Reason="review_exists"}
 s.Revision++;s.addAudit("","github_reconciled",now);return true
}
func(s State) ValidProposals()bool{
 if len(s.Proposals)>MaxProposals{return false};seen:=map[string]bool{}
 for _,p:=range s.Proposals{if !p.Valid()||seen[p.ID]{return false};seen[p.ID]=true}
 return true
}

// A review refresh is read-only and never marks source as validated or merged.
func(s *State) RefreshReview(id string,r ProposalResult,now time.Time)bool{
 p:=s.proposal(id)
 if p==nil||p.State!="review_open"||!s.Settings.Enabled||s.Settings.Paused||!s.Settings.GithubConsent{return false}
 if !p.ReviewCheckedAt.IsZero()&&now.Sub(p.ReviewCheckedAt)<time.Hour{return false}
 p.ReviewCheckedAt=now.UTC();p.Updated=now.UTC()
 if r.PR==p.PR&&r.State=="review_closed"{p.State="review_closed";p.Reason="review_exists";s.addAudit("","github_review_closed",now)}
 s.Revision++;return true
}

func(s State) ProposalEligible(p Proposal,now time.Time)bool{
 if p.Source!=nil{return s.SourceReviewCurrent(*p.Source,now)}
 for _,j:=range s.Jobs{if j.ID==p.Job&&j.State=="stable"&&j.Digest==p.ID{return true}}
 return false
}
