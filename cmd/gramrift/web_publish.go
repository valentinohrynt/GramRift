package main

import (
 "context"
 "errors"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strings"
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
  if e=r.ParseMultipartForm(1<<20);e!=nil{fail(w,400,"invalid or oversized media upload");return};defer r.MultipartForm.RemoveAll()
  id,kind,caption:=r.FormValue("request_id"),r.FormValue("kind"),r.FormValue("caption")
  if !webPublishRequestID.MatchString(id)||(kind!="story"&&kind!="feed"&&kind!="carousel"&&kind!="story-video"&&kind!="reel")||r.FormValue("account_id")!=account||r.FormValue("confirm")!="true"||r.FormValue("experimental")!="true"||len([]rune(caption))>2200||(kind=="story"||kind=="story-video")&&caption!=""{fail(w,400,"request ID, matching account, kind, confirm=true and experimental=true required; invalid caption rejected");return}
  files:=r.MultipartForm.File["file"]
  if kind=="reel"&&len(r.MultipartForm.File["cover"])!=1{fail(w,400,"Reel requires one cover photo");return}
  if kind!="reel"&&len(r.MultipartForm.File["cover"])!=0{fail(w,400,"cover is accepted only for Reels");return}
  if kind=="carousel"&&(len(files)<2||len(files)>10)||kind!="carousel"&&len(files)!=1{fail(w,400,"one media file or 2–10 carousel items required");return}
  assets:=make([]instagram.PublishPhotoAsset,0,len(files));total:=0
  for _,h:=range files{
   file,e:=h.Open();if e!=nil{fail(w,400,"photo unavailable");return}
   b,e:=io.ReadAll(io.LimitReader(file,int64(instagram.MaxMediaSize-total)+1));file.Close()
   if e!=nil||len(b)>instagram.MaxMediaSize-total{fail(w,400,"combined media exceeds 24 MiB");return}
   typ,e:=instagram.MediaType(h.Filename,b,false);if e!=nil||(kind=="story-video"||kind=="reel")&&typ!="video/mp4"||kind!="story-video"&&kind!="reel"&&(typ!="image/jpeg"&&typ!="image/png"&&typ!="image/webp"&&!(kind=="carousel"&&typ=="video/mp4")){fail(w,400,"supported photo or MP4 video required");return}
   assets=append(assets,instagram.PublishPhotoAsset{Name:h.Filename,Data:b});total+=len(b)
  }
  var cover instagram.PublishPhotoAsset
  if kind=="reel"{
   h:=r.MultipartForm.File["cover"][0];f,e:=h.Open();if e!=nil{fail(w,400,"cover unavailable");return}
   b,e:=io.ReadAll(io.LimitReader(f,int64(instagram.MaxMediaSize-total)+1));f.Close()
   if e!=nil||len(b)>instagram.MaxMediaSize-total{fail(w,400,"video and cover exceed 24 MiB");return}
   cover=instagram.PublishPhotoAsset{Name:h.Filename,Data:b}
  }
  if at:=r.FormValue("scheduled_at");at!=""{
   due,e:=time.Parse(time.RFC3339,at);if e!=nil||due.Before(time.Now().Add(time.Minute))||due.After(time.Now().Add(30*24*time.Hour)){fail(w,400,"schedule must be RFC3339, between 1 minute and 30 days ahead");return}
   job:=webScheduledPublish{RequestID:id,AccountID:account,Kind:kind,Caption:caption,Due:due.UTC(),State:"queued",Assets:assets,Cover:cover}
   if e=queueWebPublish(p,job);e!=nil{fail(w,409,e.Error());return}
   write(w,202,job.public());return
  }
  if _,e=os.Stat(webSchedulePath(p,account,id));!os.IsNotExist(e){fail(w,409,"request ID already scheduled or journal unavailable");return}
  code,out:=executeWebPublish(r.Context(),p,c,account,id,kind,caption,assets,cover);write(w,code,out)
 })
 mux.HandleFunc("GET /social/web/owned-media-presence",func(w http.ResponseWriter,r *http.Request){
  if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return}
  p:=current(r);account:=p.g.Account();id:=r.URL.Query().Get("media_id")
  if !instagram.ValidThreadID(account)||r.URL.Query().Get("account_id")!=account||!instagram.ValidSocialID(id){fail(w,400,"matching connected account and media ID required");return}
  if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return}
  out,e:=c.CheckOwnedProfileMedia(r.Context(),account,id,r.URL.Query().Get("kind"))
  if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{fail(w,502,"Own profile read: "+instagram.SocialErrorCategory(e))};return}
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  if kind:=r.URL.Query().Get("kind");kind!=""{if path,e:=ownedDeleteJournalPath(p.dir,account,id,kind);e==nil{_,statErr:=os.Stat(path);out["delete_attempt_pending"]=!os.IsNotExist(statErr)}}
  write(w,200,out)
 })
 mux.HandleFunc("GET /social/web/publish-receipts",func(w http.ResponseWriter,r *http.Request){
  if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return}
  p:=current(r);account:=p.g.Account()
  if !instagram.ValidThreadID(account){fail(w,409,"connected account required");return}
  rows:=publicationReceiptList(p.dir,account,true)
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  write(w,200,instagram.Object{"items":rows})
 })
 mux.HandleFunc("GET /social/web/publish-verify",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();id:=r.URL.Query().Get("request_id")
  if !instagram.ValidThreadID(account)||!webPublishRequestID.MatchString(id){fail(w,400,"connected account and receipt request ID required");return}
  path:=filepath.Join(p.dir,"web-publish",account,"receipt-"+id+".json");b,e:=os.ReadFile(path);if e!=nil||len(b)>65536{fail(w,404,"publication receipt unavailable");return}
  var receipt instagram.Object;if json.Unmarshal(b,&receipt)!=nil||instagram.Str(receipt["account_id"])!=account||instagram.Str(receipt["request_id"])!=id||!instagram.ValidSocialID(instagram.Str(receipt["media_id"])){fail(w,409,"publication receipt lacks confirmed media identity");return}
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return}
  out,e:=c.VerifyPublishedWeb(r.Context(),instagram.Str(receipt["kind"]),instagram.Str(receipt["media_id"]),instagram.Str(receipt["media_code"]));if e!=nil{fail(w,502,"publication readback: "+instagram.SocialErrorCategory(e));return}
  // A transient read failure must not downgrade a previously verified receipt.
  if instagram.Str(receipt["status"])!="verified"||instagram.Str(out["status"])=="verified"{
   for _,key:=range []string{"status","verification_required","verification_reason","permalink","verification_source"}{if v,ok:=out[key];ok{receipt[key]=v}else{delete(receipt,key)}}
  }
  if code:=instagram.Str(out["media_code"]);code!=""&&out["status"]=="verified"{receipt["media_code"]=code}
  if e=atomicJSON(path,receipt);e!=nil{fail(w,500,"cannot persist verification");return};write(w,200,receipt)
 })
 mux.HandleFunc("GET /social/web/publish-pending",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();if !instagram.ValidThreadID(account){fail(w,409,"connected account required");return}
  var pending webPublishPending
  e:=readWebPublishPending(filepath.Join(p.dir,"web-publish",account,"pending.json"),&pending)
  if os.IsNotExist(e){write(w,200,map[string]any{"pending":nil});return};if e!=nil||pending.AccountID!=account||!webPublishRequestID.MatchString(pending.RequestID){fail(w,500,"publish journal unavailable");return}
  dir:=filepath.Join(p.dir,"web-publish",account)
  recovered,e:=recoverAcknowledgedPublish(dir,account,pending);if e!=nil{fail(w,500,"publication journal recovery unavailable");return}
  if recovered{write(w,200,map[string]any{"pending":nil,"recovered_acknowledgement":true});return}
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

func executeWebPublish(ctx context.Context,p *runtimeProfile,c *instagram.Client,account,id,kind,caption string,assets []instagram.PublishPhotoAsset,cover instagram.PublishPhotoAsset)(int,instagram.Object){
  dir:=filepath.Join(p.dir,"web-publish",account);if e:=os.MkdirAll(dir,0700);e!=nil{return 500,instagram.Object{"error":"publish journal unavailable"}}
  pending:=filepath.Join(dir,"pending.json");receipt:=filepath.Join(dir,"receipt-"+id+".json")
  if _,e:=os.Stat(pending);!os.IsNotExist(e){
   var old webPublishPending;recovered:=false
   if e==nil&&readWebPublishPending(pending,&old)==nil{recovered,_=recoverAcknowledgedPublish(dir,account,old)}
   if !recovered{return 409,instagram.Object{"error":"pending publish or journal error; inspect Instagram and resolve before publishing again"}}
  }
  if _,e:=os.Stat(receipt);!os.IsNotExist(e){return 409,instagram.Object{"error":"request ID already used or receipt unavailable"}}
  if e:=atomicJSON(pending,webPublishPending{id,account,kind,time.Now().UTC()});e!=nil{return 500,instagram.Object{"error":"cannot persist pending publish"}}
  if p.g.Account()!=account{_ = os.Remove(pending);return 409,instagram.Object{"error":"account changed"}}
  var out instagram.Object
  var e error
  if kind=="reel"{out,e=c.PublishReelWeb(ctx,caption,assets[0].Data,cover.Name,cover.Data)}else if kind=="story-video"{out,e=c.PublishVideoStoryWeb(ctx,assets[0].Data,cover.Name,cover.Data)}else if kind=="carousel"{out,e=c.PublishPhotoCarouselWeb(ctx,caption,assets)}else{out,e=c.PublishPhotoWeb(ctx,kind,assets[0].Name,caption,assets[0].Data)}
  if e!=nil{
   stage,reason,unknown:=instagram.ExplainMediaError(e)
   if !unknown{if removeErr:=os.Remove(pending);removeErr!=nil{return 500,instagram.Object{"error":"publish not attempted but journal cleanup failed; inspect pending state"}}}
   status:=502;if errors.Is(e,instagram.ErrRate){status=429}
   return status,instagram.Object{"error":reason,"stage":stage,"outcome_unknown":unknown,"request_id":id}
  }
  out["request_id"]=id;out["kind"]=kind
  // Persist upstream acknowledgement before any optional network readback.
  if e=atomicJSON(receipt,out);e!=nil{return 500,instagram.Object{"error":"publish acknowledged but receipt persistence failed; inspect Instagram before retry"}}
  if e=os.Remove(pending);e!=nil{return 500,instagram.Object{"error":"publication acknowledged and receipt saved; journal cleanup failed"}}
  check,stop:=context.WithTimeout(ctx,12*time.Second)
  verified,verifyErr:=c.VerifyPublishedWeb(check,kind,instagram.Str(out["media_id"]),instagram.Str(out["media_code"]));stop()
  if verifyErr==nil{for _,key:=range []string{"status","verification_required","verification_reason","permalink","verification_source"}{if v,ok:=verified[key];ok{out[key]=v}}}else{out["verification_reason"]=instagram.SocialErrorCategory(verifyErr)}

  if code:=instagram.Str(verified["media_code"]);code!=""&&verified["status"]=="verified"{out["media_code"]=code}
  if e=atomicJSON(receipt,out);e!=nil{return 500,instagram.Object{"error":"publication acknowledgement saved; verification update persistence failed; inspect existing receipt before retry"}}
  return 200,out
}

// Recover only a durable, exact, same-account acknowledgement. Unknown
// outcomes and manually resolved journals still require operator inspection.
func recoverAcknowledgedPublish(dir,account string,pending webPublishPending)(bool,error){
 if !instagram.ValidThreadID(account)||pending.AccountID!=account||!webPublishRequestID.MatchString(pending.RequestID){return false,nil}
 path:=filepath.Join(dir,"receipt-"+pending.RequestID+".json")
 b,e:=os.ReadFile(path);if os.IsNotExist(e){return false,nil};if e!=nil{return false,e};if len(b)>65536{return false,nil}
 var r instagram.Object;if json.Unmarshal(b,&r)!=nil{return false,nil}
 if instagram.Str(r["request_id"])!=pending.RequestID||instagram.Str(r["account_id"])!=account||instagram.Str(r["kind"])!=pending.Kind{return false,nil}
 status,id:=instagram.Str(r["status"]),instagram.Str(r["media_id"])
 if (status!="acknowledged"&&status!="verified")||!instagram.ValidSocialID(id){return false,nil}
 parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{return false,nil}
 if e=os.Remove(filepath.Join(dir,"pending.json"));e!=nil&&!os.IsNotExist(e){return false,e}
 return true,nil
}
