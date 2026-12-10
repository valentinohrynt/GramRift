package main

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// A passive sweep uses the already connected client's bounded local ring.
// It never opens a browser, refreshes a session, calls Instagram or changes
// the adaptive registry. The DB transaction checks consent again at commit.
func autopilotSweep(ctx context.Context,p *runtimeProfile,d *doctor,gh *autopilot.GitHubClient,global autopilot.Store,now time.Time)error{
 account:=p.g.Account()
 if !instagram.ValidThreadID(account){return nil}
 db:=autopilot.Store{DB:p.s.DB}
 state,e:=db.Read(ctx,account);if e!=nil{return e}
 if !state.Settings.Enabled||state.Settings.Paused{return nil}
 c,e:=p.g.Client();if e!=nil{return nil}
 if c.Session().AccountID!=account{return nil}
 rows:=c.AutopilotObservations()
 if p.g.Account()!=account||c.Session().AccountID!=account{return nil}
 if len(rows)>0{state,e=db.Observe(ctx,account,now,rows);if e!=nil{return e}}
 if !state.Settings.Enabled||state.Settings.Paused||!state.Settings.ReadRepair{return nil}
 if e=repairStep(ctx,p,c,d,db,global,account,rows,now);e!=nil{return e}
 return autopilotGithubStep(ctx,p,c,gh,db,global,account,time.Now().UTC())
}
func runAutopilot(ctx context.Context,profiles *profileManager,d *doctor,gh *autopilot.GitHubClient){
 ticker:=time.NewTicker(time.Minute);defer ticker.Stop()
 for{
  select{
  case <-ctx.Done():return
  case wake:=<-autopilotWake:
   root:=profiles.lookup("default");p:=profiles.lookup(wake.Profile);if root==nil||p==nil||p.g.Account()!=wake.Account{continue}
   work,cancel:=context.WithTimeout(ctx,60*time.Second);_=autopilotSweep(work,p,d,gh,autopilot.Store{DB:root.s.DB},time.Now().UTC());cancel()
  case <-ticker.C:
   root:=profiles.lookup("default");if root==nil{continue};global:=autopilot.Store{DB:root.s.DB}
   for _,row:=range profiles.list(){
    if ctx.Err()!=nil{return}
    id,_:=row["id"].(string);p:=profiles.lookup(id);if p==nil{continue}
    c,cancel:=context.WithTimeout(ctx,60*time.Second)
    // An unavailable store never causes an upstream retry or blocks another profile.
    _=autopilotSweep(c,p,d,gh,global,time.Now().UTC());cancel()
   }
  }
 }
}
func autopilotRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile,gh *autopilot.GitHubClient){
 admin:=func(w http.ResponseWriter,r *http.Request)bool{
  if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return false}
  if !sameOrigin(r){fail(w,403,"origin denied");return false}
  w.Header().Set("Cache-Control","no-store");return true
 }
 autopilotMoreRoutes(mux,current,admin)
 mux.HandleFunc("GET /app/autopilot",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r);account:=p.g.Account()
  if !instagram.ValidThreadID(account){
   write(w,200,map[string]any{"status":"blocked_auth","state":autopilot.New(),"mode":"observe_only","capture":"manual_only","promotion":"disabled","github_configured":gh.Configured(),"coverage":autopilot.Manifest()});return
  }
  s,e:=(autopilot.Store{DB:p.s.DB}).Read(r.Context(),account)
  if e!=nil{fail(w,503,"Autopilot store unavailable");return}
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  status:="disabled"
  if s.Settings.Enabled{status="observing";if s.Settings.Paused{status="paused"}}
  if _,e:=p.g.Client();e!=nil&&s.Settings.Enabled&&!s.Settings.Paused{status="blocked_auth"}
  mode,promotion,capture:="observe_only","disabled","manual_only";if s.Settings.ReadRepair{mode="read_repair";promotion="bounded_feed_reels"};if s.Settings.CaptureConsent{capture="guarded_own_feed_reels"}
  evidence:=autopilotEvidence(p,account,s,time.Now().UTC())
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  write(w,200,map[string]any{"status":status,"state":s,"mode":mode,"capture":capture,"promotion":promotion,"github_configured":gh.Configured(),"coverage":autopilot.Manifest(),"candidate_hints":evidence})
 })
 mux.HandleFunc("PUT /app/autopilot/settings",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r)
  var in struct{Account string `json:"account_id"`;Revision *uint64 `json:"revision"`;Settings autopilot.Settings `json:"settings"`;Consent bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Consent||in.Revision==nil||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||in.Settings.Validate()!=nil{
   fail(w,400,"matching account, revision, valid settings and confirmation required");return
  }
  if in.Settings.Enabled&&!in.Settings.Paused{
   c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"matching connected account required");return}
  }
  autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
  s,e:=(autopilot.Store{DB:p.s.DB}).Configure(r.Context(),in.Account,*in.Revision,in.Settings,time.Now().UTC())
  if e!=nil{fail(w,409,"settings changed or store unavailable; reload");return}
  if !in.Settings.Enabled||in.Settings.Paused||!in.Settings.ReadRepair||!in.Settings.CaptureConsent{p.g.CancelAutopilot()}
  if p.g.Account()!=in.Account{fail(w,409,"account changed; only original account settings saved");return}
  write(w,200,s)
 })
}

// Candidate hints are fresh, unambiguous entries from a complete local
// capture; they are not validation receipts and cannot activate a contract.
func autopilotEvidence(p *runtimeProfile,account string,s autopilot.State,now time.Time)[]map[string]any{
 out:=[]map[string]any{}
 if !s.Settings.Enabled||s.Settings.Paused{return out}
 report,e:=instagram.ReadWebCapture(p.dir,account)
 manual:=e==nil&&report.Complete&&!report.At.After(now)&&!report.At.Before(now.Add(-24*time.Hour))
 for _,i:=range s.Incidents{
  if i.State!="waiting_evidence"{continue}
  if v,ok:=repairCandidate(p,account,i.Operation,i.Path,now);ok&&!v.CapturedAt.Before(i.First){
   out=append(out,map[string]any{"incident":i.ID,"operation":v.Operation,"path":v.Path,"doc_id":v.Document,"capture_at":v.CapturedAt,"evidence_digest":v.Digest(),"state":"pending_semantic_validation"});continue
  }
  if !manual||report.At.Before(i.First){continue}
  doc:=report.UniqueDocument(i.Operation,i.Path)
  if doc==""{continue}
  for _,r:=range report.ReadCandidates(){
   if r["operation"]!=i.Operation||r["path"]!=i.Path||r["doc_id"]!=doc||r["response_shape_available"]!=true||r["ambiguous"]!=false{continue}
   flags:=report.ObservedReadFlags(i.Operation,i.Path,doc)
   metadata:=map[string]any{"operation":i.Operation,"path":i.Path,"doc_id":doc,"flags":flags,"capture_at":report.At}
   b,e:=json.Marshal(metadata);if e!=nil{continue};digest:=sha256.Sum256(b)
   out=append(out,map[string]any{"incident":i.ID,"operation":i.Operation,"path":i.Path,"doc_id":doc,"capture_at":report.At,"evidence_digest":hex.EncodeToString(digest[:]),"state":"pending_semantic_validation"})
   break
  }
 }
 return out
}
