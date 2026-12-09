package main

import (
 "errors"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "time"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

var webPublishRequestID=regexp.MustCompile("^[A-Za-z0-9_-]{8,80}$")

type webPublishPending struct{
 RequestID string `json:"request_id"`
 AccountID string `json:"account_id"`
 Kind string `json:"kind"`
 Started time.Time `json:"started_at"`
}

func(s *socialService) webPublishRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile){
 mux.HandleFunc("POST /social/web/publish-photo",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();if !instagram.ValidThreadID(account){fail(w,409,"connected account required");return}
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return}
  r.Body=http.MaxBytesReader(w,r.Body,instagram.MaxMediaSize+(1<<20))
  if e=r.ParseMultipartForm(1<<20);e!=nil{fail(w,400,"invalid or oversized photo");return};defer r.MultipartForm.RemoveAll()
  id,kind,caption:=r.FormValue("request_id"),r.FormValue("kind"),r.FormValue("caption")
  if !webPublishRequestID.MatchString(id)||(kind!="story"&&kind!="feed")||r.FormValue("account_id")!=account||r.FormValue("confirm")!="true"||r.FormValue("experimental")!="true"||len([]rune(caption))>2200||kind=="story"&&caption!=""{fail(w,400,"request ID, matching account, kind, confirm=true and experimental=true required; invalid caption rejected");return}
  file,h,e:=r.FormFile("file");if e!=nil{fail(w,400,"photo file required");return};defer file.Close()
  b,e:=io.ReadAll(io.LimitReader(file,instagram.MaxMediaSize+1));if e!=nil||len(b)>instagram.MaxMediaSize{fail(w,400,"photo exceeds 24 MiB");return}
  typ,e:=instagram.MediaType(h.Filename,b,false);if e!=nil||(typ!="image/jpeg"&&typ!="image/png"&&typ!="image/webp"){fail(w,400,"JPEG, PNG or WebP photo required");return}
  dir:=filepath.Join(p.dir,"web-publish",account);if e=os.MkdirAll(dir,0700);e!=nil{fail(w,500,"publish journal unavailable");return}
  pending:=filepath.Join(dir,"pending.json");receipt:=filepath.Join(dir,"receipt-"+id+".json")
  if _,e=os.Stat(pending);!os.IsNotExist(e){fail(w,409,"pending publish or journal error; inspect Instagram and resolve before publishing again");return}
  if _,e=os.Stat(receipt);!os.IsNotExist(e){fail(w,409,"request ID already used or receipt unavailable");return}
  if e=atomicJSON(pending,webPublishPending{id,account,kind,time.Now().UTC()});e!=nil{fail(w,500,"cannot persist pending publish");return}
  if p.g.Account()!=account{_ = os.Remove(pending);fail(w,409,"account changed");return}
  out,e:=c.PublishPhotoWeb(r.Context(),kind,h.Filename,caption,b)
  if e!=nil{
   stage,reason,unknown:=instagram.ExplainMediaError(e)
   if !unknown{if removeErr:=os.Remove(pending);removeErr!=nil{fail(w,500,"publish not attempted but journal cleanup failed; inspect pending state");return}}
   status:=502;if errors.Is(e,instagram.ErrRate){status=429}
   write(w,status,map[string]any{"error":reason,"stage":stage,"outcome_unknown":unknown,"request_id":id});return
  }
  out["request_id"]=id;out["kind"]=kind
  if e=atomicJSON(receipt,out);e!=nil{fail(w,500,"publish acknowledged but receipt persistence failed; inspect Instagram before retry");return}
  if e=os.Remove(pending);e!=nil{fail(w,500,"publish acknowledged but pending cleanup failed; inspect Instagram");return}
  write(w,200,out)
 })
 mux.HandleFunc("GET /social/web/publish-pending",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();if !instagram.ValidThreadID(account){fail(w,409,"connected account required");return}
  var pending webPublishPending
  e:=readWebPublishPending(filepath.Join(p.dir,"web-publish",account,"pending.json"),&pending)
  if os.IsNotExist(e){write(w,200,map[string]any{"pending":nil});return};if e!=nil||pending.AccountID!=account||!webPublishRequestID.MatchString(pending.RequestID){fail(w,500,"publish journal unavailable");return}
  write(w,200,map[string]any{"pending":pending})
 })
 mux.HandleFunc("POST /social/web/publish-resolve",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();if !instagram.ValidThreadID(account){fail(w,409,"connected account required");return}
  var in struct{RequestID string `json:"request_id"`;AccountID string `json:"account_id"`;Confirm bool `json:"confirm"`;Checked bool `json:"checked_instagram"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Checked||in.AccountID!=account||!webPublishRequestID.MatchString(in.RequestID){fail(w,400,"matching account, request ID and explicit Instagram inspection required");return}
  dir:=filepath.Join(p.dir,"web-publish",account);path:=filepath.Join(dir,"pending.json");var pending webPublishPending
  if e:=readWebPublishPending(path,&pending);e!=nil||pending.AccountID!=account||pending.RequestID!=in.RequestID{fail(w,409,"matching pending publish unavailable");return}
  receipt:=filepath.Join(dir,"receipt-"+in.RequestID+".json")
  if _,e:=os.Stat(receipt);os.IsNotExist(e){if e=atomicJSON(receipt,map[string]any{"status":"manually_resolved","request_id":in.RequestID,"account_id":account,"verification_required":true});e!=nil{fail(w,500,"cannot persist resolution");return}}else if e!=nil{fail(w,500,"receipt unavailable");return}
  if e:=os.Remove(path);e!=nil{fail(w,500,"cannot clear pending publish");return}
  write(w,200,map[string]any{"status":"manually_resolved","request_id":in.RequestID})
 })
}

func readWebPublishPending(path string,v *webPublishPending)error{b,e:=os.ReadFile(path);if e!=nil{return e};return json.Unmarshal(b,v)}
