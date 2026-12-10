package main

import (
 "errors"
 "net/http"
 "strings"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// All operations are administrator-only, using existing origin and credential
// middleware. The browser capture is read-only observation of user actions.
func protocolCenterRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile,d *doctor){
 admin:=func(w http.ResponseWriter,r *http.Request)bool{if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return false};return true}
 mux.HandleFunc("GET /app/protocol-center",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r);v:=p.g.ProtocolCaptureStatus();v["validation_posts"]=validationPublicationReceipts(p.dir,p.g.Account());v["native_delete_contracts"]=instagram.OwnedDeleteCapabilities(p.dir,p.g.Account())
  if c,e:=p.g.Client();e==nil{v["registry"]=c.AdaptiveSnapshot()}else{v["registry"]=instagram.Object{"available":false}}
  write(w,200,v)
 })
 mux.HandleFunc("GET /app/protocol-center/history",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};v,e:=current(r).g.HistoricalProtocolCapture(r.URL.Query().Get("id"));if e!=nil{fail(w,404,"capture report unavailable");return};write(w,200,v)
 })
 mux.HandleFunc("POST /app/protocol-center/capture",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};var in struct{Account string `json:"account_id"`;Flow string `json:"flow"`;Consent bool `json:"consent"`;AutoRead bool `json:"auto_read_updates"`;Media string `json:"own_media_id"`}
  if safeInput(r,&in)!=nil||!in.Consent||!instagram.ValidThreadID(in.Account)||!instagram.ValidCaptureFlow(in.Flow)||len(in.Media)>2048{fail(w,400,"matching account, capture flow and consent required");return}
  if e:=current(r).g.StartProtocolCapture(in.Account,in.Flow,in.AutoRead,in.Media);e!=nil{fail(w,409,"capture unavailable; check connection or browser use");return};write(w,202,map[string]string{"status":"starting"})
 })
 mux.HandleFunc("POST /app/protocol-center/delete-capture",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r)
  var in struct{Account string `json:"account_id"`;Kind string `json:"kind"`;Media string `json:"media_id"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||!instagram.ValidSocialID(in.Media)||(in.Kind!="feed"&&in.Kind!="reel"&&in.Kind!="story"&&in.Kind!="carousel"){fail(w,400,"confirmed exact own media and matching account required");return}
  c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"connected account required");return}
  target,e:=c.OwnedDeletionTarget(r.Context(),in.Kind,in.Media);if e!=nil{fail(w,409,"ownership or exact media not confirmed; use manual capture instead");return}
  flow:=in.Kind+"-delete"
  if e=p.g.StartProtocolCapture(in.Account,flow,false,"",target);e!=nil{fail(w,409,"browser capture unavailable");return}
  write(w,202,map[string]string{"status":"manual_deletion_capture","flow":flow})
 })
 mux.HandleFunc("POST /app/protocol-center/stop",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};var in struct{Account string `json:"account_id"`}
  if safeInput(r,&in)!=nil||!instagram.ValidThreadID(in.Account){fail(w,400,"matching account required");return}
  if e:=current(r).g.StopProtocolCapture(in.Account);e!=nil{fail(w,409,"matching capture not running");return};write(w,202,map[string]string{"status":"processing"})
 })
 mux.HandleFunc("POST /app/protocol-center/activate",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};var in struct{Account string `json:"account_id"`;Operation string `json:"operation"`;Path string `json:"path"`;Document string `json:"doc_id"`;Media string `json:"own_media_id"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.Account){fail(w,400,"explicit confirmation required");return}
  if len(in.Media)>2048{fail(w,400,"invalid post reference");return}
  if e:=current(r).g.ActivateCapturedDocument(r.Context(),in.Account,in.Operation,in.Path,in.Document,strings.TrimSpace(in.Media));e!=nil{
   if errors.Is(e,instagram.ErrValidationPostReference){fail(w,400,"Invalid post reference: paste a direct Instagram post/reel URL or numeric media ID. Do not paste a document ID.");return}
   if errors.Is(e,instagram.ErrValidationPostRequired){
    if in.Operation=="PolarisProfileReelsTabContentQuery"{fail(w,409,"Reels validation pending: the dedicated reader returned no eligible own Reels. If you have no Reels, leave this candidate pending. Existing contracts are unchanged.");return}
    if in.Operation=="PolarisProfilePostsQuery"||in.Operation=="PolarisProfilePostsTabContentQuery_connection"{fail(w,409,"Profile posts validation pending: no eligible own posts were returned. Existing contracts are unchanged.");return}
    fail(w,409,"Post readback validation pending: no eligible existing owned post was found in the bounded profile lookup. If you have an existing post, use its direct link or receipt; otherwise leave this candidate pending. Existing contracts are unchanged.");return
   }
   if instagram.SocialErrorCategory(e)=="GRAPHQL_REQUIRED_VARIABLE_CHANGED"{detail:=instagram.GraphQLDiagnosticSummary(e);fail(w,409,"Required GraphQL variable changed. "+detail+"; the active contract is unchanged.");return}
   if instagram.SocialErrorCategory(e)=="POST_UNAVAILABLE_OR_ID_MISMATCH"{fail(w,409,"Post identity not confirmed. Select the receipt of a post still visible on Instagram. The active contract is unchanged.");return}
   detail:=instagram.GraphQLDiagnosticSummary(e);if detail!=""{detail=" · "+detail}
   fail(w,409,"candidate not activated: "+instagram.SocialErrorCategory(e)+detail+"; the active contract is unchanged");return};write(w,200,map[string]string{"status":"verified"})
 })
 mux.HandleFunc("POST /app/protocol-center/rollback",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r);var in struct{Account string `json:"account_id"`;Operation string `json:"operation"`;Path string `json:"path"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.Account)||p.g.Account()!=in.Account{fail(w,400,"matching account and confirmation required");return}
  c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"connected account required");return};if e=c.AdaptiveRollback(in.Operation,in.Path);e!=nil{fail(w,409,"rollback unavailable");return};write(w,200,map[string]string{"status":"completed"})
 })
 mux.HandleFunc("POST /app/protocol-center/analyze",func(w http.ResponseWriter,r *http.Request){
  if !admin(w,r){return};p:=current(r);var in struct{Consent bool `json:"consent"`;Account string `json:"account_id"`;Question string `json:"question"`}
  if safeInput(r,&in)!=nil||!in.Consent||!instagram.ValidThreadID(in.Account)||p.g.Account()!=in.Account||len(in.Question)>1500{fail(w,400,"matching account, consent and bounded question required");return}
  capture,e:=p.g.ProtocolCaptureReport();if e!=nil||!capture.Complete{fail(w,409,"complete local capture required");return}
  c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"connected account required");return}
  snapshot:=c.AdaptiveSnapshot()
  report:=doctorReport{Checks:[]doctorCheck{{"Protocol capture","ok","Local capture completed; HTTP success alone does not prove semantic success"}},Evidence:map[string]any{"flow":capture.Flow,"observations":capture.DoctorEvidence(),"capture_coverage":capture.Coverage,"runtime_health":snapshot["health"],"policy":"read-only analysis; never execute code or retry writes"}}
  v,e:=d.analyze(r.Context(),report,"Compare the observed protocol documents and response statuses. Propose reviewable changes only. "+strings.TrimSpace(in.Question));if e!=nil{fail(w,502,e.Error());return};write(w,200,v)
 })
}
