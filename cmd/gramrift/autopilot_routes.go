package main

import (
 "net/http"
 "strconv"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
type autopilotWakeRequest struct{Profile,Account string}
var autopilotWake=make(chan autopilotWakeRequest,1)
type autopilotControlInput struct{
 Account string `json:"account_id"`
 Revision *uint64 `json:"revision"`
 Confirm bool `json:"confirm"`
}
func autopilotPage(r *http.Request,n int)(int,int,bool){
 offset,limit:=0,25
 var e error
 if raw:=r.URL.Query().Get("offset");raw!=""{offset,e=strconv.Atoi(raw);if e!=nil||offset<0||offset>256{return 0,0,false}}
 if raw:=r.URL.Query().Get("limit");raw!=""{limit,e=strconv.Atoi(raw);if e!=nil||limit<1||limit>50{return 0,0,false}}
 if offset>n{offset=n};return offset,min(offset+limit,n),true
}
func autopilotMoreRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile,admin func(http.ResponseWriter,*http.Request)bool){
 load:=func(w http.ResponseWriter,r *http.Request)(*runtimeProfile,string,autopilot.State,bool){
  if !admin(w,r){return nil,"",autopilot.State{},false}
  p:=current(r);account:=p.g.Account()
  if !instagram.ValidThreadID(account){fail(w,409,"matching account required");return nil,"",autopilot.State{},false}
  s,e:=(autopilot.Store{DB:p.s.DB}).Read(r.Context(),account)
  if e!=nil{fail(w,503,"Autopilot store unavailable");return nil,"",autopilot.State{},false}
  if p.g.Account()!=account{fail(w,409,"account changed");return nil,"",autopilot.State{},false}
  return p,account,s,true
 }
 mux.HandleFunc("GET /app/autopilot/settings",func(w http.ResponseWriter,r *http.Request){
  _,_,s,ok:=load(w,r);if !ok{return};write(w,200,map[string]any{"revision":s.Revision,"settings":s.Settings})
 })
 mux.HandleFunc("GET /app/autopilot/incidents",func(w http.ResponseWriter,r *http.Request){
  _,_,s,ok:=load(w,r);if !ok{return};a,b,ok:=autopilotPage(r,len(s.Incidents));if !ok{fail(w,400,"invalid pagination");return}
  write(w,200,map[string]any{"items":s.Incidents[a:b],"total":len(s.Incidents),"offset":a})
 })
 mux.HandleFunc("GET /app/autopilot/incidents/{id}",func(w http.ResponseWriter,r *http.Request){
  _,_,s,ok:=load(w,r);if !ok{return}
  for _,i:=range s.Incidents{if i.ID==r.PathValue("id"){
   jobs:=[]autopilot.RepairJob{};for _,j:=range s.Jobs{if j.Incident==i.ID{jobs=append(jobs,j)}}
   write(w,200,map[string]any{"incident":i,"jobs":jobs});return
  }};fail(w,404,"incident not found")
 })
 mux.HandleFunc("GET /app/autopilot/audit",func(w http.ResponseWriter,r *http.Request){
  _,_,s,ok:=load(w,r);if !ok{return};a,b,ok:=autopilotPage(r,len(s.Audit));if !ok{fail(w,400,"invalid pagination");return}
  write(w,200,map[string]any{"items":s.Audit[a:b],"total":len(s.Audit),"offset":a})
 })
 control:=func(action string)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
  p,account,s,ok:=load(w,r);if !ok{return}
  var in autopilotControlInput
  if safeInput(r,&in)!=nil||!in.Confirm||in.Account!=account||in.Revision==nil||*in.Revision!=s.Revision{fail(w,409,"matching account, revision and confirmation required");return}
  if action=="run"{
   if !s.Settings.Enabled||s.Settings.Paused{fail(w,409,"Autopilot disabled or paused");return}
   select{case autopilotWake<-autopilotWakeRequest{p.id,account}:write(w,202,map[string]string{"status":"queued"});default:fail(w,409,"Autopilot run already queued")}
   return
  }
  autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
  db:=autopilot.Store{DB:p.s.DB}
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  if action=="rollback"{
   var job *autopilot.RepairJob
   for i:=range s.Jobs{if s.Jobs[i].ID==r.PathValue("id"){job=&s.Jobs[i];break}}
   if job==nil{fail(w,404,"repair job not found");return}
   client,e:=p.g.Client();if e!=nil||!p.g.AutopilotCurrent(client,account)||client.AutopilotRevision(job.Candidate.Operation,job.Candidate.Path)!=job.Active{fail(w,409,"exact active revision required");return}
   v,e:=db.Update(r.Context(),account,*in.Revision,func(x *autopilot.State)(bool,error){e:=x.BeginManualRollback(job.ID,job.Active,time.Now().UTC());return e==nil,e})
   if e!=nil{fail(w,409,"rollback intent rejected");return}
   cancelAutopilotSweep(p)
   _=p.g.AutopilotRollback(client,account,job.Candidate.Operation,job.Candidate.Path,job.Active)
   revision:=client.AutopilotRevision(job.Candidate.Operation,job.Candidate.Path)
   v,e=db.Update(r.Context(),account,v.Revision,func(x *autopilot.State)(bool,error){e:=x.FinishManualRollback(job.ID,revision,time.Now().UTC());return e==nil,e})
   if e!=nil{fail(w,409,"rollback result pending reconciliation");return}
   if revision!=job.Base{fail(w,409,"rollback unconfirmed; Autopilot paused");return};write(w,200,v);return
  }
  if action=="cancel"{
   cancelled:=false
   v,e:=db.Update(r.Context(),account,*in.Revision,func(x *autopilot.State)(bool,error){cancelled=x.CancelJob(r.PathValue("id"),time.Now().UTC());return cancelled,nil})
   if e!=nil||!cancelled{fail(w,409,"job no longer cancellable");return};cancelAutopilotSweep(p);write(w,200,v);return
  }
  cfg:=s.Settings
  if !cfg.Enabled{fail(w,409,"Autopilot disabled");return}
  cfg.Paused=action=="pause"
  if !cfg.Paused&&time.Now().Before(s.RateBlockedUntil){fail(w,409,"upstream rate-limit cooldown still active");return}
  if !cfg.Paused{c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=account{fail(w,409,"matching connected account required");return}}
  v,e:=db.Configure(r.Context(),account,*in.Revision,cfg,time.Now().UTC());if e!=nil{fail(w,409,"settings changed");return}
  if cfg.Paused{cancelAutopilotSweep(p)};write(w,200,v)
 }}
 mux.HandleFunc("POST /app/autopilot/pause",control("pause"))
 mux.HandleFunc("POST /app/autopilot/resume",control("resume"))
 mux.HandleFunc("POST /app/autopilot/run",control("run"))
 mux.HandleFunc("POST /app/autopilot/jobs/{id}/cancel",control("cancel"))
 mux.HandleFunc("POST /app/autopilot/jobs/{id}/rollback",control("rollback"))
}
