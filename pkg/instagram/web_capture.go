package instagram

import (
 "context"
 "encoding/json"
 "errors"
 "net/url"
 "os"
 "path/filepath"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
 "github.com/chromedp/cdproto/cdp"
 "strings"
 "sort"
 "strconv"
)

type WebCaptureReport struct{
 Schema string `json:"schema"`
 Flow string `json:"flow"`
 At time.Time `json:"at"`
 Complete bool `json:"complete"`
 Records []captureRecord `json:"records"`
 ID string `json:"id,omitempty"`
 Coverage *captureCoverage `json:"coverage,omitempty"`
}
const webCaptureSchema="gramrift.web-capture"
func supportedWebCaptureSchema(s string)bool{return s==webCaptureSchema||s=="gramrift.web-capture.v1"}
var webCaptureFlows=[]string{"all","inbox","messages","message-actions","groups","requests","stories","story-reply","story-comments","story-delete","feed","feed-delete","publisher","reels","reel-delete","carousel","carousel-delete","notes","collections","stickers","presence","people","notifications","calls","realtime","commerce"}
func WebCaptureFlows()[]string{return append([]string{},webCaptureFlows...)}
func ValidCaptureFlow(flow string)bool{for _,v:=range webCaptureFlows{if v==flow{return true}};return false}
func webCaptureFile(dir,account string)string{return filepath.Join(dir,"capture-latest-"+account+".json")}
func ReadWebCapture(dir,account string)(WebCaptureReport,error){
 var v WebCaptureReport;if !ValidThreadID(account){return v,ErrAuth}
 f,e:=os.Open(webCaptureFile(dir,account));if e!=nil{return v,e};defer f.Close()
 info,e:=f.Stat();if e!=nil||info.Size()>maxCaptureReportBytes{return v,ErrDrift}
 if e=json.NewDecoder(f).Decode(&v);e!=nil||!supportedWebCaptureSchema(v.Schema)||!ValidCaptureFlow(v.Flow)||len(v.Records)>maxCaptureRows{return WebCaptureReport{},ErrDrift}
 return v,nil
}
func(c *protocolCapture) writeWebCapture(dir,account,flow string,complete bool)error{
 if complete{c.finishResponses()}
 c.mu.Lock();rows:=append([]captureRecord{},c.rows...);coverage:=summarizeCoverage(c.coverage,rows);c.mu.Unlock()
 f,e:=os.CreateTemp(dir,".capture-*");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 v:=WebCaptureReport{Schema:webCaptureSchema,Flow:flow,At:c.started.UTC(),Complete:complete,Records:rows,ID:strconv.FormatInt(c.started.UnixMilli(),10),Coverage:&coverage}
 b,e:=json.Marshal(v);if e!=nil||len(b)>maxCaptureReportBytes{f.Close();return ErrDrift};if _,e=f.Write(b);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 if e=os.Rename(name,webCaptureFile(dir,account));e!=nil{return e}
 if complete{
  b,e:=json.Marshal(v);if e!=nil{return e}
  archive:=filepath.Join(dir,"capture-history-"+account+"-"+v.ID+".json")
  if e=os.WriteFile(archive,b,0600);e!=nil{return e}
  if e=persistReadCandidates(dir,account);e!=nil{return e}
  names:=webCaptureHistoryNames(dir,account);for _,old:=range names[ min(12,len(names)): ]{_ =os.Remove(filepath.Join(dir,old))}
 }
 return nil
}
func(v WebCaptureReport) ContainsDocument(operation,path,doc string)bool{
 if !v.Complete||!captureOperation.MatchString(operation)||!docPattern.MatchString(doc){return false}
 for _,r:=range v.Records{if r.Operation==operation&&r.Endpoint==path&&r.Document==doc&&r.HTTPStatus==200{return true}}
 return false
}
// Doctor receives only fixed operation names/IDs and categorical response
// metadata. Payload shapes, raw page data and account identity are excluded.
func(v WebCaptureReport) DoctorEvidence()[]Object{
 out:=[]Object{}
 rows:=append([]captureRecord{},v.Records...)
 sort.SliceStable(rows,func(i,j int)bool{return doctorEvidenceRank(rows[i])<doctorEvidenceRank(rows[j])})
 for _,r:=range rows{
  if len(out)>=60{break}
  if r.Operation!=""&&(!captureOperation.MatchString(r.Operation)||!docPattern.MatchString(r.Document)){continue}
  if r.Endpoint==""||r.Document!=""&&!docPattern.MatchString(r.Document){continue}
  raw:=Origin+r.Endpoint;if strings.HasPrefix(r.Endpoint,"i.instagram.com/")||strings.HasPrefix(r.Endpoint,"www.instagram.com/"){raw="https://"+r.Endpoint};if captureEndpoint(raw,false)!=r.Endpoint{continue}
  // Only accept endpoints re-derived from the fixed capture allowlist.
  // Browser-generated reports are local; do not accept imported arbitrary files.
  if r.Method!="POST"&&r.Method!="GET"&&r.Method!="DELETE"&&r.Method!="PUT"&&r.Method!="PATCH"{continue}
  row:=Object{"method":r.Method,"operation":r.Operation,"endpoint":r.Endpoint,"doc_id":r.Document,"http_status":r.HTTPStatus,"body_unavailable":r.BodyMissing}
  switch r.ResponseStatus{case "ok","fail","error","pending","processing","completed":row["response_status"]=r.ResponseStatus}
  switch r.DeletePath{case "/api/v1/web/create/{media_id}/delete","/api/v1/web/media/{media_id}/delete","/api/v1/web/{media_id}/delete","/api/v1/media/{media_id}/delete":
   row["delete_path_template"]=r.DeletePath
   switch r.DeleteHost{case "www.instagram.com","instagram.com","i.instagram.com":row["delete_host"]=r.DeleteHost}
   switch r.DeletePathEnding{case "slash","none":row["delete_path_ending"]=r.DeletePathEnding}
  }
  if row["delete_path_template"]!=nil||r.Operation==storyDeleteProfile.Name{switch r.MediaIDFormat{case "numeric","numeric_with_owner","opaque":row["media_id_format"]=r.MediaIDFormat}}
  if len(r.ReadFlags)>0&&validPostFlags(r.Operation,r.ReadFlags){row["read_feature_flags"]=r.ReadFlags}
  switch r.ResponseType{case "json","ndjson","multipart","html","text","other":row["response_type"]=r.ResponseType};switch r.ResponseIssue{case "capture_limit","body_unavailable","empty_body","unsupported_response","shape_limit","network_failed","response_not_selected","response_not_observed":row["response_issue"]=r.ResponseIssue}
  fields:=[]string{};for _,k:=range r.Fields{if captureKeys[k]{fields=append(fields,k)}};row["form_fields"]=fields
  if r.Shape!=nil{row["payload_shape"]=captureShape(r.Shape,0)};if r.ResponseShape!=nil{row["response_shape"]=captureShape(r.ResponseShape,0)}
  if len(JSON(out))+len(JSON(row))>20000{continue}
  out=append(out,row)
 }
 return out
}
func doctorEvidenceRank(r captureRecord)int{
 if strings.HasSuffix(r.Endpoint,"/delete")||r.Operation==storyDeleteProfile.Name||strings.HasPrefix(r.Endpoint,"/api/v1/media/configure"){return 0}
 if capturePriority(r){return 1};return 2
}
// Visible, user-operated browser capture. No navigation to arbitrary caller
// URLs, no automated actions, no credentials or raw response bodies in reports.
func captureNavigation(flow string,targets []string)(string,error){
 if len(targets)==0{return Origin+"/",nil}
 if len(targets)!=1{return "",ErrDrift}
 u,e:=url.Parse(targets[0]);if e!=nil||u.Scheme!="https"||u.Host!="www.instagram.com"||u.User!=nil||u.RawQuery!=""||u.Fragment!=""{return "",ErrDrift}
 p:=strings.Split(strings.Trim(u.Path,"/"),"/")
 switch flow{
 case "story-delete":if len(p)!=3||p[0]!="stories"||!usernamePattern.MatchString(p[1])||!ValidThreadID(p[2]){return "",ErrDrift}
 case "feed-delete","reel-delete","carousel-delete":
  expected:="p";if flow=="reel-delete"{expected="reel"}
  if len(p)!=2||p[0]!=expected||!validationPostToken.MatchString(p[1]){return "",ErrDrift}
 default:return "",ErrDrift
 }
 return Origin+"/"+strings.Join(p,"/")+"/",nil
}
func CaptureWebProtocol(ctx context.Context,dir,executable string,s Session,flow string,targets ...string)error{
 if !ValidCaptureFlow(flow)||!s.Valid()||!ValidThreadID(s.AccountID){return ErrAuth}
 target,e:=captureNavigation(flow,targets);if e!=nil{return e}
 // Keep Chrome alive while Stop drains pending CDP response reads.
 work,cancel:=context.WithTimeout(context.WithoutCancel(ctx),5*time.Minute+15*time.Second);defer cancel()
 deadline:=time.NewTimer(5*time.Minute);defer deadline.Stop()
 opts:=append([]chromedp.ExecAllocatorOption{},chromedp.DefaultExecAllocatorOptions[:]...)
 opts=append(opts,chromedp.UserDataDir(filepath.Join(dir,"browser-profile")),chromedp.Flag("headless",false),chromedp.WindowSize(1440,900))
 opts=append(opts,egressChromeOptions()...)
 if executable!=""{opts=append(opts,chromedp.ExecPath(executable))}
 alloc,stop:=chromedp.NewExecAllocator(work,opts...);defer stop()
 browser,closeBrowser:=chromedp.NewContext(alloc);defer closeBrowser()
 if e:=restoreBrowserSession(browser,s);e!=nil{return e}
 recorder:=&protocolCapture{started:time.Now(),requests:map[network.RequestID]int{},sockets:map[network.RequestID]string{}}
 if e:=recorder.writeWebCapture(dir,s.AccountID,flow,false);e!=nil{return e}
 recorder.loadResponse=func(id network.RequestID)([]byte,error){
  target:=chromedp.FromContext(browser).Target;if target==nil{return nil,ErrDrift}
  bounded,done:=context.WithTimeout(browser,3*time.Second);defer done()
  return network.GetResponseBody(id).Do(cdp.WithExecutor(bounded,target))
 }
 recorder.loadPost=func(id network.RequestID)(string,error){
  target:=chromedp.FromContext(browser).Target;if target==nil{return "",ErrDrift}
  bounded,done:=context.WithTimeout(browser,3*time.Second);defer done()
  return network.GetRequestPostData(id).Do(cdp.WithExecutor(bounded,target))
 }
 targetsObserver:=newCaptureTargets(browser,recorder);defer targetsObserver.close()
 chromedp.ListenTarget(browser,func(ev any){recorder.listen(ev);targetsObserver.observe(ev)})
 if e:=chromedp.Run(browser,network.Enable().WithMaxPostDataSize(65536),chromedp.Navigate(target));e!=nil{return errors.New("capture browser could not open Instagram")}
 if e:=verifyBrowserAccount(browser,s.AccountID);e!=nil{return e}
 targetsObserver.scan()
 ticker:=time.NewTicker(2*time.Second);defer ticker.Stop()
 verify:=time.NewTicker(10*time.Second);defer verify.Stop()
 for{
  select{
  case <-ctx.Done():return recorder.writeWebCapture(dir,s.AccountID,flow,true)
  case <-deadline.C:return recorder.writeWebCapture(dir,s.AccountID,flow,true)
  case <-work.Done():return recorder.writeWebCapture(dir,s.AccountID,flow,true)
  case <-browser.Done():return recorder.writeWebCapture(dir,s.AccountID,flow,true)
  case <-ticker.C:targetsObserver.scan();if e:=recorder.writeWebCapture(dir,s.AccountID,flow,false);e!=nil{return e}
  case <-verify.C:if e:=verifyBrowserAccount(browser,s.AccountID);e!=nil{return errors.New("capture stopped: browser account not confirmed")}
  }
 }
}

func webCaptureHistoryNames(dir,account string)[]string{
 out:=[]string{};if !ValidThreadID(account){return out}
 files,e:=os.ReadDir(dir);if e!=nil{return out}
 prefix:="capture-history-"+account+"-"
 for _,f:=range files{n:=f.Name();if !f.IsDir()&&strings.HasPrefix(n,prefix)&&strings.HasSuffix(n,".json"){
  id:=strings.TrimSuffix(strings.TrimPrefix(n,prefix),".json");if len(id)==13{if _,e:=strconv.ParseInt(id,10,64);e==nil{out=append(out,n)}}
 }}
 sort.Sort(sort.Reverse(sort.StringSlice(out)));return out
}
func WebCaptureHistory(dir,account string)[]Object{
 out:=[]Object{}
 for _,n:=range webCaptureHistoryNames(dir,account){if len(out)>=12{break};f,e:=os.Open(filepath.Join(dir,n));if e!=nil{continue}
  info,e:=f.Stat();if e!=nil||info.Size()>maxCaptureReportBytes{f.Close();continue};var v WebCaptureReport;e=json.NewDecoder(f).Decode(&v);f.Close()
  if e==nil&&supportedWebCaptureSchema(v.Schema)&&v.Complete&&ValidCaptureFlow(v.Flow){out=append(out,Object{"id":v.ID,"flow":v.Flow,"at":v.At,"records":len(v.Records)})}
 }
 return out
}
func ReadHistoricalWebCapture(dir,account,id string)(WebCaptureReport,error){
 var v WebCaptureReport;if !ValidThreadID(account)||len(id)!=13{return v,ErrDrift};if _,e:=strconv.ParseInt(id,10,64);e!=nil||strings.HasPrefix(id,"-"){return v,ErrDrift}
 f,e:=os.Open(filepath.Join(dir,"capture-history-"+account+"-"+id+".json"));if e!=nil{return v,e};defer f.Close()
 info,e:=f.Stat();if e!=nil||info.Size()>maxCaptureReportBytes{return v,ErrDrift}
 if e=json.NewDecoder(f).Decode(&v);e!=nil||!supportedWebCaptureSchema(v.Schema)||!v.Complete||v.ID!=id||!ValidCaptureFlow(v.Flow)||len(v.Records)>maxCaptureRows{return WebCaptureReport{},ErrDrift};return v,nil
}
func(v WebCaptureReport) UniqueDocument(operation,path string)string{
 if !v.Complete||!adaptiveAllowed(operation,path){return ""}
 found:="";for _,r:=range v.Records{
  if r.Operation!=operation||r.Endpoint!=path||r.HTTPStatus!=200||!docPattern.MatchString(r.Document){continue}
  if found!=""&&found!=r.Document{return ""};found=r.Document
 };return found
}

// ReadCandidates is the single source of eligibility for dashboard display.
// HTTP 200 is only evidence to attempt a semantic read, never proof of repair.
func(v WebCaptureReport) ReadCandidates()[]Object{
 out:=[]Object{};if !v.Complete{return out}
 seen:=map[string]bool{}
 for _,r:=range v.Records{
  if r.HTTPStatus!=200||!docPattern.MatchString(r.Document)||!adaptiveAllowed(r.Operation,r.Endpoint){continue}
  k:=r.Operation+"|"+r.Endpoint+"|"+r.Document;if seen[k]{continue};seen[k]=true
  for _,c:=range AdaptiveReadContracts(){if c.Operation==r.Operation&&c.Path==r.Endpoint{
   out=append(out,Object{"operation":c.Operation,"path":c.Path,"feature":c.Feature,"doc_id":r.Document,"requires_owned_media":c.RequiresOwnedMedia,"response_shape_available":r.ResponseShape!=nil,"ambiguous":v.UniqueDocument(c.Operation,c.Path)==""});break
  }}
 }
 return out
}
