package main

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

type webScheduledPublish struct{
 RequestID string `json:"request_id"`
 AccountID string `json:"account_id"`
 Kind string `json:"kind"`
 Caption string `json:"caption,omitempty"`
 Due time.Time `json:"scheduled_at"`
 State string `json:"state"`
 Assets []instagram.PublishPhotoAsset `json:"assets,omitempty"`
 Cover instagram.PublishPhotoAsset `json:"cover,omitempty"`
 Result instagram.Object `json:"result,omitempty"`
}
func(j webScheduledPublish)public()instagram.Object{return instagram.Object{"request_id":j.RequestID,"account_id":j.AccountID,"kind":j.Kind,"caption":j.Caption,"scheduled_at":j.Due,"state":j.State,"result":j.Result}}
func webScheduleDir(p *runtimeProfile,account string)string{return filepath.Join(p.dir,"web-publish",account)}
func webSchedulePath(p *runtimeProfile,account,id string)string{return filepath.Join(webScheduleDir(p,account),"schedule-"+id+".json")}
func readWebJob(path string)(webScheduledPublish,error){
 var j webScheduledPublish
 f,e:=os.Open(path);if e!=nil{return j,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,36<<20));if e!=nil{return j,e};e=json.Unmarshal(b,&j)
 if e!=nil||!webPublishRequestID.MatchString(j.RequestID)||!instagram.ValidThreadID(j.AccountID)||j.Due.IsZero(){return j,errors.New("invalid publication job")}
 return j,nil
}
func listWebJobs(p *runtimeProfile,account string)([]webScheduledPublish,error){
 dir:=webScheduleDir(p,account);entries,e:=os.ReadDir(dir);if os.IsNotExist(e){return []webScheduledPublish{},nil};if e!=nil{return nil,e}
 jobs:=[]webScheduledPublish{}
 for _,f:=range entries{
  if f.IsDir()||!strings.HasPrefix(f.Name(),"schedule-")||!strings.HasSuffix(f.Name(),".json"){continue}
  if len(jobs)>=1000{return nil,errors.New("schedule journal limit reached")}
  j,e:=readWebJob(filepath.Join(dir,f.Name()));if e!=nil||j.AccountID!=account||f.Name()!="schedule-"+j.RequestID+".json"{return nil,errors.New("schedule journal unavailable")}
  j.Assets=nil;j.Cover=instagram.PublishPhotoAsset{};jobs=append(jobs,j)
 }
 sort.Slice(jobs,func(i,k int)bool{return jobs[i].Due.Before(jobs[k].Due)})
 return jobs,nil
}
func queueWebPublish(p *runtimeProfile,j webScheduledPublish)error{
 dir:=webScheduleDir(p,j.AccountID);if e:=os.MkdirAll(dir,0700);e!=nil{return e}
 path:=webSchedulePath(p,j.AccountID,j.RequestID)
 for _,f:=range []string{path,filepath.Join(dir,"receipt-"+j.RequestID+".json")}{if _,e:=os.Stat(f);!os.IsNotExist(e){return errors.New("request ID already used or journal unavailable")}}
 var pending webPublishPending
 if e:=readWebPublishPending(filepath.Join(dir,"pending.json"),&pending);e==nil&&pending.RequestID==j.RequestID{return errors.New("request ID already pending")}else if e!=nil&&!os.IsNotExist(e){return errors.New("pending journal unavailable")}
 jobs,e:=listWebJobs(p,j.AccountID);if e!=nil{return e};active:=0;for _,v:=range jobs{if v.State=="queued"||v.State=="running"{active++}}
 if active>=10||len(jobs)>=1000{return errors.New("schedule capacity reached (10 queued, 1000 retained records)")}
 return atomicJSON(path,j)
}
func finishWebJob(path string,j webScheduledPublish,state string,result instagram.Object)error{
 j.State=state;j.Result=result;j.Assets=nil;j.Cover=instagram.PublishPhotoAsset{};return atomicJSON(path,j)
}
func(s *socialService) webScheduleRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile){
 mux.HandleFunc("GET /social/web/publish-schedule",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();if !instagram.ValidThreadID(account){fail(w,409,"connected account required");return}
  jobs,e:=listWebJobs(p,account);if e!=nil{fail(w,500,"schedule journal unavailable");return}
  out:=[]instagram.Object{};for _,j:=range jobs{out=append(out,j.public())};write(w,200,instagram.Object{"items":out})
 })
 mux.HandleFunc("POST /social/web/publish-cancel",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  var in struct{RequestID string `json:"request_id"`;AccountID string `json:"account_id"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.AccountID)||in.AccountID!=p.g.Account()||!webPublishRequestID.MatchString(in.RequestID){fail(w,400,"matching account, request ID and confirmation required");return}
  path:=webSchedulePath(p,in.AccountID,in.RequestID);j,e:=readWebJob(path);if e!=nil||j.AccountID!=in.AccountID||j.RequestID!=in.RequestID||j.State!="queued"{fail(w,409,"queued job not found");return}
  if e=finishWebJob(path,j,"cancelled",nil);e!=nil{fail(w,500,"cannot cancel job");return}
  write(w,200,instagram.Object{"request_id":in.RequestID,"state":"cancelled"})
 })
}
func(s *socialService) webScheduleRun(ctx context.Context,profiles *profileManager){
 t:=time.NewTicker(15*time.Second);defer t.Stop()
 for {select{case <-ctx.Done():return;case <-t.C:
  for _,row:=range profiles.list(){id,_:=row["id"].(string);p:=profiles.lookup(id);if p!=nil{s.runWebSchedule(ctx,p)};if ctx.Err()!=nil{return}}
 }}
}
func(s *socialService) runWebSchedule(ctx context.Context,p *runtimeProfile){
 if !s.lock(p.id){return};defer s.unlock(p.id)
 account:=p.g.Account();if !instagram.ValidThreadID(account)||p.get().Archived{return}
 jobs,e:=listWebJobs(p,account);if e!=nil{return}
 for _,summary:=range jobs{
  path:=webSchedulePath(p,account,summary.RequestID)
  if summary.State=="running"{
   _=finishWebJob(path,summary,"uncertain",instagram.Object{"error":"interrupted execution; inspect Instagram before retry","outcome_unknown":true});continue
  }
  if summary.State!="queued"||time.Now().Before(summary.Due){continue}
  if time.Since(summary.Due)>15*time.Minute{_=finishWebJob(path,summary,"expired",instagram.Object{"error":"schedule exceeded 15-minute execution window"});continue}
  if _,e:=os.Stat(filepath.Join(webScheduleDir(p,account),"pending.json"));!os.IsNotExist(e){return}
  c,e:=p.g.Client();if e!=nil||p.get().Archived{return}
  j,e:=readWebJob(path);if e!=nil||j.AccountID!=account||j.RequestID!=summary.RequestID||len(j.Assets)==0{return}
  if j.Kind!="carousel"&&len(j.Assets)!=1||j.Kind=="carousel"&&(len(j.Assets)<2||len(j.Assets)>10){_=finishWebJob(path,j,"failed",instagram.Object{"error":"invalid persisted media count"});return}
  j.State="running";if e=atomicJSON(path,j);e!=nil{return}
  work,cancel:=context.WithTimeout(ctx,3*time.Minute)
  code,result:=executeWebPublish(work,p,c,account,j.RequestID,j.Kind,j.Caption,j.Assets,j.Cover);cancel()
  state:="failed";if code==200{state="acknowledged"}else if result["outcome_unknown"]==true||code==500{state="uncertain"}
  _=finishWebJob(path,j,state,result)
  return
 }
}
