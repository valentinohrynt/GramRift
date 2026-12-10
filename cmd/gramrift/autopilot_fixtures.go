package main

import (
 "net/http"
 "context"
 "strings"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// These routes are local acceptance bookkeeping, not upstream executors.
// They deliberately never call a send, publish, delete or other mutation.
func autopilotFixtureRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile,admin func(http.ResponseWriter,*http.Request)bool){
 mux.HandleFunc("GET /app/autopilot/operations",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return}
  rows:=autopilot.Operations()
  flow:=r.URL.Query().Get("flow");risk:=r.URL.Query().Get("risk")
  if flow!=""||risk!=""{filtered:=[]autopilot.OperationCoverage{};for _,v:=range rows{if (flow==""||v.Flow==flow)&&(risk==""||v.Risk==risk){filtered=append(filtered,v)}};rows=filtered}
  a,b,ok:=autopilotPage(r,len(rows));if !ok{fail(w,400,"invalid pagination");return}
  write(w,200,map[string]any{"items":rows[a:b],"total":len(rows),"offset":a})
 })
 load:=func(w http.ResponseWriter,r *http.Request)(*runtimeProfile,string,autopilot.State,bool){
  if !admin(w,r){return nil,"",autopilot.State{},false}
  p:=current(r);account:=p.g.Account()
  if !instagram.ValidThreadID(account){fail(w,409,"matching account required");return nil,"",autopilot.State{},false}
  s,e:=(autopilot.Store{DB:p.s.DB}).Read(r.Context(),account)
  if e!=nil{fail(w,503,"Autopilot state unavailable");return nil,"",autopilot.State{},false}
  if p.g.Account()!=account{fail(w,409,"account changed");return nil,"",autopilot.State{},false}
  return p,account,s,true
 }
 mux.HandleFunc("GET /app/autopilot/readiness",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r);account:=p.g.Account()
  status:="blocked_auth";ready:=false
  if !instagram.ValidThreadID(account){write(w,200,map[string]any{"service_alive":true,"ready":ready,"status":status});return}
  s,e:=(autopilot.Store{DB:p.s.DB}).Read(r.Context(),account);if e!=nil{write(w,200,map[string]any{"service_alive":true,"ready":false,"status":"blocked_storage"});return}
  now:=time.Now().UTC()
  switch{case !s.Settings.Enabled:status="disabled";case now.Before(s.RateBlockedUntil):status="blocked_rate_limit";case s.Settings.Paused:status="paused";case s.ResourceBlock!="":status="blocked_policy";default:
   if c,e:=p.g.Client();e==nil&&p.g.AutopilotCurrent(c,account){status="observing";if s.Settings.ReadRepair{status="read_repair"};ready=true}
  }
  write(w,200,map[string]any{"service_alive":true,"ready":ready,"status":status,"resource_block":s.ResourceBlock,"rate_blocked_until":s.RateBlockedUntil,"last_sweep":s.LastSweep,"metrics":s.Summary()})
 })
 mux.HandleFunc("POST /app/autopilot/review",func(w http.ResponseWriter,r *http.Request){
  p,account,s,ok:=load(w,r);if !ok{return}
  var in struct{
   Account string `json:"account_id"`
   Revision *uint64 `json:"revision"`
   Confirm bool `json:"confirm"`
   Operation string `json:"operation"`
   Path string `json:"path"`
   Document string `json:"doc_id"`
   Media string `json:"own_media_id"`
  }
  if safeInput(r,&in)!=nil||!in.Confirm||in.Account!=account||in.Revision==nil||*in.Revision!=s.Revision||len(in.Operation)>128||len(in.Path)>64||len(in.Document)>40||len(in.Media)>2048{fail(w,409,"matching account, revision and bounded review confirmation required");return}
  now:=time.Now().UTC()
  if now.Before(s.RateBlockedUntil){fail(w,409,"upstream cooldown active");return}
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  db:=autopilot.Store{DB:p.s.DB}
  reserved,e:=db.ReserveGlobal(r.Context(),"probe",now);if e!=nil||!reserved{fail(w,409,"review budget unavailable");return}
  ctx,cancel:=context.WithTimeout(r.Context(),45*time.Second);defer cancel()
  receipt,e:=p.g.ReviewCapturedDocument(ctx,account,in.Operation,in.Path,in.Document,strings.TrimSpace(in.Media))
  if e!=nil{fail(w,409,"candidate review incomplete: "+instagram.ClassifyAutopilotError(e,true));return}
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  write(w,200,map[string]any{"receipt":receipt,"activated":false,"scope":"manual_review_only"})
 })
 mux.HandleFunc("GET /app/autopilot/fixtures",func(w http.ResponseWriter,r *http.Request){
  _,_,s,ok:=load(w,r);if !ok{return}
  a,b,ok:=autopilotPage(r,len(s.Fixtures));if !ok{fail(w,400,"invalid pagination");return}
  write(w,200,map[string]any{"items":s.Fixtures[a:b],"total":len(s.Fixtures),"offset":a,"revision":s.Revision,"attestation":"operator_reported_only"})
 })
 mux.HandleFunc("POST /app/autopilot/fixtures",func(w http.ResponseWriter,r *http.Request){
  p,account,s,ok:=load(w,r);if !ok{return}
  var in struct{
   Account string `json:"account_id"`
   Revision *uint64 `json:"revision"`
   Confirm bool `json:"confirm"`
   Disposable bool `json:"disposable"`
   Fixture autopilot.FixtureAuthorization `json:"fixture"`
  }
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Disposable||in.Account!=account||in.Revision==nil||*in.Revision!=s.Revision{fail(w,409,"current account, revision and disposable fixture confirmation required");return}
  autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
  c,e:=p.g.Client();if e!=nil||!p.g.AutopilotCurrent(c,account){fail(w,409,"matching connected account required");return}
  var result autopilot.FixtureEvidence
  next,e:=(autopilot.Store{DB:p.s.DB}).Update(r.Context(),account,s.Revision,func(x *autopilot.State)(bool,error){
   var err error;result,err=x.AuthorizeFixture(in.Fixture,time.Now().UTC());return err==nil,err
  })
  if e!=nil{fail(w,409,"fixture authorization rejected or state changed");return}
  write(w,201,map[string]any{"fixture":result,"revision":next.Revision,"execution":"manual_only"})
 })
 mux.HandleFunc("POST /app/autopilot/fixtures/{id}/transition",func(w http.ResponseWriter,r *http.Request){
  p,account,s,ok:=load(w,r);if !ok{return}
  var in struct{
   Account string `json:"account_id"`
   Revision *uint64 `json:"revision"`
   Confirm bool `json:"confirm"`
   Transition autopilot.FixtureTransition `json:"transition"`
  }
  if safeInput(r,&in)!=nil||!in.Confirm||in.Account!=account||in.Revision==nil||*in.Revision!=s.Revision{fail(w,409,"current account, revision and confirmation required");return}
  autopilotControlMu.Lock();defer autopilotControlMu.Unlock()
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  if in.Transition.Action=="start"{
   c,e:=p.g.Client();if e!=nil||!p.g.AutopilotCurrent(c,account){fail(w,409,"matching connected account required");return}
   if c.RateLimitUntil().After(time.Now()){fail(w,409,"upstream cooldown active");return}
  }
  var result autopilot.FixtureEvidence
  next,e:=(autopilot.Store{DB:p.s.DB}).Update(r.Context(),account,s.Revision,func(x *autopilot.State)(bool,error){
   var err error;result,err=x.AdvanceFixture(r.PathValue("id"),in.Transition,time.Now().UTC());return err==nil,err
  })
  if e!=nil{fail(w,409,"fixture transition rejected; never replay an uncertain mutation");return}
  write(w,200,map[string]any{"fixture":result,"revision":next.Revision,"execution":"manual_only"})
 })
}
