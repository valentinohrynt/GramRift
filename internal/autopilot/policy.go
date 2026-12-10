// Package autopilot contains the passive, bounded incident policy. It never
// calls Instagram, runs code, or activates a protocol contract.
package autopilot

import (
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "regexp"
 "sort"
 "time"
)

const Version = 1
const MaxIncidents = 128
const MaxAudit = 256
const MaxObservations = 128

type Settings struct {
 Enabled bool `json:"enabled"`
 Paused bool `json:"paused"`
 ReadRepair bool `json:"read_repair"`
 DoctorConsent bool `json:"doctor_consent"`
 CaptureConsent bool `json:"capture_consent"`
 GithubConsent bool `json:"github_consent"`
 Threshold int `json:"threshold"`
 WindowMinutes int `json:"window_minutes"`
 SweepSeconds int `json:"sweep_seconds,omitempty"`
 CaptureTimeoutSeconds int `json:"capture_timeout_seconds,omitempty"`
 RetentionDays int `json:"retention_days,omitempty"`
 CooldownMinutes int `json:"cooldown_minutes,omitempty"`
 MaxRepairCandidates int `json:"max_repair_candidates,omitempty"`
 CanaryMinChecks int `json:"canary_min_checks,omitempty"`
 CanaryWindowMinutes int `json:"canary_window_minutes,omitempty"`
}
func Defaults() Settings { return Settings{Threshold:3,WindowMinutes:15} }
// Zero values preserve the defaults of existing stored configurations.
func(s Settings) SweepInterval()time.Duration{if s.SweepSeconds==0{return time.Minute};return time.Duration(s.SweepSeconds)*time.Second}
func(s Settings) CaptureTimeout()time.Duration{if s.CaptureTimeoutSeconds==0{return 45*time.Second};return time.Duration(s.CaptureTimeoutSeconds)*time.Second}
func(s Settings) RetentionPeriod()time.Duration{if s.RetentionDays==0{return Retention};return time.Duration(s.RetentionDays)*24*time.Hour}
func(s Settings) Cooldown()time.Duration{if s.CooldownMinutes==0{return 30*time.Minute};return time.Duration(s.CooldownMinutes)*time.Minute}
func(s Settings) RepairCandidates()int{if s.MaxRepairCandidates==0{return 3};return s.MaxRepairCandidates}
func(s Settings) CanaryChecks()int{if s.CanaryMinChecks==0{return 3};return s.CanaryMinChecks}
func(s Settings) CanaryWindow()time.Duration{if s.CanaryWindowMinutes==0{return 30*time.Minute};return time.Duration(s.CanaryWindowMinutes)*time.Minute}
func (s Settings) Validate() error {
 if s.CooldownMinutes!=0&&(s.CooldownMinutes<30||s.CooldownMinutes>1440)||s.MaxRepairCandidates!=0&&(s.MaxRepairCandidates<1||s.MaxRepairCandidates>3)||s.CanaryMinChecks!=0&&(s.CanaryMinChecks<3||s.CanaryMinChecks>5)||s.CanaryWindowMinutes!=0&&(s.CanaryWindowMinutes<30||s.CanaryWindowMinutes>60){return errors.New("cooldown 30–1440 minutes; candidates 1–3; canary 3–5 checks, 30–60 minutes")}

 if s.SweepSeconds!=0&&(s.SweepSeconds<60||s.SweepSeconds>300)||s.CaptureTimeoutSeconds!=0&&(s.CaptureTimeoutSeconds<15||s.CaptureTimeoutSeconds>45)||s.RetentionDays!=0&&(s.RetentionDays<7||s.RetentionDays>90){return errors.New("sweep 60–300 seconds; capture 15–45 seconds; retention 7–90 days")}
 if s.GithubConsent&&!s.ReadRepair{return errors.New("GitHub consent requires read repair")}
 if s.CaptureConsent&&!s.ReadRepair{return errors.New("capture consent requires read repair")}
 if s.DoctorConsent&&!s.ReadRepair{return errors.New("Doctor consent requires read repair")}
 if s.ReadRepair&&!s.Enabled{return errors.New("read repair requires enabled Autopilot")}
 if s.Threshold<3 || s.Threshold>10 || s.WindowMinutes<5 || s.WindowMinutes>60 {
  return errors.New("threshold must be 3–10; window 5–60 minutes")
 }
 return nil
}
type Observation struct {
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Kind string `json:"kind"`
 Revision string `json:"contract_revision,omitempty"`
 At time.Time `json:"at"`
}
var operationPattern=regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
var documentPattern=regexp.MustCompile(`^[0-9]{1,40}$`)
func (o Observation) Valid() bool {
 if !operationPattern.MatchString(o.Operation)||!documentPattern.MatchString(o.Document)||o.At.IsZero()||o.Revision!=""&&!hexDigest.MatchString(o.Revision){return false}
 switch o.Path {case "/api/graphql","/graphql/query","/api/v1/web/graphql":default:return false}
 switch o.Kind {case "schema_drift","semantic_unconfirmed","semantic_ok","auth","rate_limit","other","identity_mismatch","empty_data","network","upstream_outage","permission","cancelled":return true}
 return false
}
type Incident struct {
 ID string `json:"id"`
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Revision string `json:"contract_revision,omitempty"`
 State string `json:"state"`
 Count int `json:"count"`
 First time.Time `json:"first"`
 Last time.Time `json:"last"`
 Capture CaptureProgress `json:"capture,omitempty"`
}
type Audit struct {
 Incident string `json:"incident,omitempty"`
 Action string `json:"action"`
 At time.Time `json:"at"`
}
type State struct {
 Version int `json:"schema_version"`
 Revision uint64 `json:"revision"`
 Settings Settings `json:"settings"`
 Cursor time.Time `json:"cursor"`
 Incidents []Incident `json:"incidents"`
 Audit []Audit `json:"audit"`
 Jobs []RepairJob `json:"jobs,omitempty"`
 NextProbe time.Time `json:"next_probe,omitempty"`
 NextCapture time.Time `json:"next_capture,omitempty"`
 Proposals []Proposal `json:"proposals,omitempty"`
 ResourceBlock string `json:"resource_block,omitempty"`
 LastSweep time.Time `json:"last_sweep,omitempty"`
 RateBlockedUntil time.Time `json:"rate_blocked_until,omitempty"`
 Fixtures []FixtureEvidence `json:"fixtures,omitempty"`
}
func New() State {return State{Version:Version,Settings:Defaults(),Incidents:[]Incident{},Audit:[]Audit{}}}
func(s *State) addAudit(id,action string,now time.Time){
 s.Audit=append(s.Audit,Audit{id,action,now.UTC()})
 if len(s.Audit)>MaxAudit{s.Audit=s.Audit[len(s.Audit)-MaxAudit:]}
}
func(s *State) Configure(expected uint64,c Settings,now time.Time)error{
 if s.Revision!=expected{return errors.New("settings revision changed")}
 if e:=c.Validate();e!=nil{return e}
 if c.Enabled&&!c.Paused&&now.Before(s.RateBlockedUntil){return errors.New("upstream cooldown is still active")}
 if s.Settings==c{return nil}
 old:=s.Settings
 s.Settings=c
 s.RecoverCaptures(now)
 if !c.Enabled||c.Paused||!c.ReadRepair||old.CanaryChecks()!=c.CanaryChecks()||old.CanaryWindow()!=c.CanaryWindow(){for i:=range s.Jobs{j:=&s.Jobs[i];if activeJob(j.State)&&j.State!="promoting"{j.LeaseUntil=time.Time{};s.updateJob(j,"cancelled","settings_changed",now)}}}
 // Do not retroactively act on observations made before consent or while paused.
 s.Cursor=now.UTC()
 // An interrupted streak must never count toward a later incident.
 for i:=range s.Incidents {if s.Incidents[i].State=="detected"||s.Incidents[i].State=="blocked_auth"||s.Incidents[i].State=="blocked_rate_limit"{s.Incidents[i].State="resolved_no_change";s.Incidents[i].Count=0}}
 s.Revision++
 s.addAudit("","settings_changed",now)
 return nil
}
func fingerprint(o Observation)string{
 key:=o.Operation+"|"+o.Path+"|"+o.Document+"|schema_drift";if o.Revision!=""{key+="|"+o.Revision}
 b:=sha256.Sum256([]byte(key))
 return hex.EncodeToString(b[:])
}
func(s *State) Apply(now time.Time, observations []Observation)bool {
 if !s.Settings.Enabled||s.Settings.Paused||s.Settings.Validate()!=nil{return false}
 now=now.UTC()
 window:=time.Duration(s.Settings.WindowMinutes)*time.Minute
 rows:=append([]Observation(nil),observations...)
 sort.SliceStable(rows,func(i,j int)bool{return rows[i].At.Before(rows[j].At)})
 changed:=false
 for _,o:=range rows {
  if !o.Valid()||!o.At.After(s.Cursor)||o.At.After(now)||o.At.Before(now.Add(-window)){continue}
  s.Cursor=o.At.UTC();changed=true
  id:=fingerprint(o)
  index:=-1
  for i:=range s.Incidents {if s.Incidents[i].ID==id{index=i;break}}
  switch o.Kind {
  case "auth","rate_limit":
   // Pause the whole account until explicit administrator review; never retry.
   s.Settings.Paused=true
   state:="blocked_auth";if o.Kind=="rate_limit"{state="blocked_rate_limit";s.ExtendRateBlock(now.Add(s.Settings.Cooldown()),now)}
   for i:=range s.Incidents{if s.Incidents[i].State=="detected"||s.Incidents[i].State=="waiting_evidence"{s.Incidents[i].State=state}}
   s.addAudit("",state,now)
   s.Revision++
   return true
  case "schema_drift":
   if index<0{
    if len(s.Incidents)>=MaxIncidents{continue}
    s.Incidents=append(s.Incidents,Incident{ID:id,Operation:o.Operation,Path:o.Path,Document:o.Document,Revision:o.Revision,State:"detected",Count:1,First:o.At,Last:o.At})
    index=len(s.Incidents)-1
    s.addAudit(id,"detected",o.At)
   }else{
    v:=&s.Incidents[index]
    if v.State=="blocked_auth"||v.State=="blocked_rate_limit"{continue}
    if v.State!="waiting_evidence"&&(v.State=="resolved_no_change"||o.At.Sub(v.First)>window){v.State="detected";v.Count=0;v.First=o.At;v.Capture=CaptureProgress{}}
    if v.Count<1000000{v.Count++};v.Last=o.At
   }
   v:=&s.Incidents[index]
   if v.State=="detected"&&v.Count>=s.Settings.Threshold{v.State="waiting_evidence";s.addAudit(id,"waiting_evidence",o.At)}
  case "semantic_ok","other","semantic_unconfirmed","identity_mismatch","empty_data","network","upstream_outage","permission","cancelled":
   // Unknown decoder errors (including possible identity mismatch) are not
   // proof of schema drift. A semantic success closes a pending incident.
   if index>=0 {
    v:=&s.Incidents[index]
    if v.State=="detected"||(o.Kind=="semantic_ok"&&v.State=="waiting_evidence"){
     v.State="resolved_no_change";v.Count=0;v.Last=o.At;s.addAudit(id,v.State,o.At)
    }
   }
  }
 }
 if changed{s.Revision++}
 return changed
}

// A persisted rate-limit stop survives disconnect/restart and cannot be
// shortened by administrator resume or a subsequent shorter Retry-After.
func(s *State) ExtendRateBlock(until,now time.Time)bool{
 if !until.After(now)||!until.After(s.RateBlockedUntil){return false}
 s.RateBlockedUntil=until.UTC();s.Revision++;s.addAudit("","rate_limit_cooldown",now);return true
}
