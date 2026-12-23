package instagram

import (
 "context"
 "encoding/json"
 "errors"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "sync/atomic"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/cdp"
 "github.com/chromedp/cdproto/fetch"
 "github.com/chromedp/cdproto/network"
 "github.com/chromedp/cdproto/target"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

func autopilotCaptureFlow(op,path string)string{
 if !autopilot.RepairAllowed(op,path){return ""}
 if op==profileInitialPostsProfile.Name||op==profilePostsProfile.Name{return "feed"}
 return "reels"
}
func autopilotCaptureFile(dir,account,op,path string)string{
 flow:=autopilotCaptureFlow(op,path)
 if flow==""||!ValidThreadID(account){return ""}
 if op==profilePostsProfile.Name{flow="feed-page"}
 return filepath.Join(dir,"autopilot-read-"+flow+"-"+account+".json")
}
func autopilotNavigation(username,op,path string)string{
 if !usernamePattern.MatchString(username){return ""}
 switch autopilotCaptureFlow(op,path){case "feed":return Origin+"/"+username+"/";case "reels":return Origin+"/"+username+"/reels/"}
 return ""
}
func captureAuthPage(raw string)bool{
 u,e:=url.Parse(raw);if e!=nil{return false}
 return (u.Host=="www.instagram.com"||u.Host=="instagram.com")&&(strings.Contains(u.Path,"/accounts/login")||strings.Contains(u.Path,"/challenge")||strings.Contains(u.Path,"/checkpoint")||strings.Contains(u.Path,"/two_factor"))
}
func allowedCaptureVariables(raw,op,username,account string)bool{
 if len(raw)==0||len(raw)>65536{return false}
 var v Object;if json.Unmarshal([]byte(raw),&v)!=nil||v==nil{return false}
 if op=="PolarisProfilePageContentQuery"{if Str(v["id"])!=account{return false}}else if Str(v["username"])!=username{return false}
 for k,b:=range v{
  switch k{
  case "username":if Str(b)!=username{return false}
  case "id":if Str(b)!=account{return false}
  case "render_surface":if b!="PROFILE"{return false}
  case "include_multi_captions","enable_integrity_filters":if _,ok:=b.(bool);!ok{return false}
  case "after","before":if b!=nil{if x,ok:=b.(string);!ok||len(x)>2048{return false}}
  case "first","last":if b!=nil{if x,ok:=b.(float64);!ok||x<1||x>50||float64(int(x))!=x{return false}}
  case "data":
   x,ok:=b.(map[string]any);if !ok||len(x)>5{return false}
   for key,val:=range x{switch key{
   case "count":if n,ok:=val.(float64);!ok||n<1||n>50||float64(int(n))!=n{return false}
   case "include_reel_media_seen_timestamp","include_relationship_info","latest_besties_reel_media","latest_reel_media":if _,ok:=val.(bool);!ok{return false}
   default:return false}}
  default:if !postProviderFlag.MatchString(k){return false};if _,ok:=b.(bool);!ok{return false}
  }
 }
 return true
}
// Strict request gate for a first-party own-profile page. Unknown requests
// are blocked, not worked around. No user-supplied URL or mutation operation.
func allowedAutopilotBrowserRequest(method,raw,resource,body,nav,username,account string)bool{
 if len(raw)>16384{return false}
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.Fragment!=""{return false}
 first:=u.Host=="www.instagram.com"||u.Host=="instagram.com"
 if method=="GET"||method=="HEAD"{
  if resource=="Document"{return raw==nav}
  asset:=resource=="Script"||resource=="Stylesheet"||resource=="Image"||resource=="Font"
  return asset&&(strings.HasSuffix(u.Host,".cdninstagram.com")||strings.HasSuffix(u.Host,".fbcdn.net")||first&&strings.HasPrefix(u.Path,"/static/"))
 }
 if method!="POST"||!first||u.RawQuery!=""||len(body)>65536{return false}
 p:=strings.TrimSuffix(u.Path,"/")
 if p!="/api/graphql"&&p!="/graphql/query"{return false}
 f,e:=url.ParseQuery(body);if e!=nil||len(f["fb_api_req_friendly_name"])!=1||len(f["doc_id"])!=1||len(f["variables"])!=1||!docPattern.MatchString(f.Get("doc_id")){return false}
 op:=f.Get("fb_api_req_friendly_name")
 switch op{
 case "PolarisProfilePageContentQuery",profileInitialPostsProfile.Name:if p!="/api/graphql"{return false}
 case profilePostsProfile.Name:if p!=profilePostsProfile.Path{return false}
 case profileReelsProfile.Name: // both known read paths, capture only the selected compiled path
 default:return false
 }
 return allowedCaptureVariables(f.Get("variables"),op,username,account)
}
func ReadAutopilotCapture(dir,account,op,path string)(WebCaptureReport,error){
 var v WebCaptureReport
 name:=autopilotCaptureFile(dir,account,op,path);if name==""{return v,ErrDrift}
 f,e:=os.Open(name);if e!=nil{return v,e};defer f.Close()
 info,e:=f.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()>maxCaptureReportBytes{return v,ErrDrift}
 if e=json.NewDecoder(f).Decode(&v);e!=nil||!v.Complete||!supportedWebCaptureSchema(v.Schema)||v.Flow!=autopilotCaptureFlow(op,path)||len(v.Records)>maxCaptureRows{return WebCaptureReport{},ErrDrift}
 for _,r:=range v.Records{if r.Operation!=op||r.Endpoint!=path{return WebCaptureReport{},ErrDrift}}
 return v,nil
}
func saveAutopilotCapture(dir,account,op,path string,v WebCaptureReport)error{
 name:=autopilotCaptureFile(dir,account,op,path);if name==""{return ErrDrift}
 b,e:=json.Marshal(v);if e!=nil||len(b)>maxCaptureReportBytes{return ErrDrift}
 f,e:=os.CreateTemp(dir,".autopilot-capture-");if e!=nil{return e};tmp:=f.Name();defer os.Remove(tmp)
 if _,e=f.Write(b);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 return os.Rename(tmp,name)
}
// Capture only a bounded own-profile navigation in a fresh local browser
// directory. No clicks, scrolling, login, challenge handling or replay.
// Child targets are paused rather than allowed to run unguarded.
func(c *Client) CaptureAutopilotRead(ctx context.Context,dir,executable,account,op,path string)error{
 if !autopilot.RepairAllowed(op,path){return ErrDrift}
 work,cancel:=context.WithTimeout(ctx,45*time.Second);defer cancel()
 s:=c.Session();if s.AccountID!=account||!s.Valid()||!ValidThreadID(account)||!s.CookieExpiresAt.IsZero()&&!time.Now().Before(s.CookieExpiresAt){return ErrAuth}
 username,e:=c.profileUsername(context.WithValue(work,adaptiveProbeKey{},true),account);if e!=nil{return e}
 nav:=autopilotNavigation(username,op,path);if nav==""{return ErrDrift}
 temp,e:=os.MkdirTemp(dir,".autopilot-browser-");if e!=nil{return e};defer os.RemoveAll(temp)
 opts:=append([]chromedp.ExecAllocatorOption{},chromedp.DefaultExecAllocatorOptions[:]...)
 opts=append(opts,chromedp.UserDataDir(temp),chromedp.Flag("headless",true),chromedp.WindowSize(1280,900))
 opts=append(opts,egressChromeOptions()...)
 if executable!=""{opts=append(opts,chromedp.ExecPath(executable))}
 alloc,stop:=chromedp.NewExecAllocator(work,opts...);defer stop()
 browser,closeBrowser:=chromedp.NewContext(alloc);defer closeBrowser()
 if e=restoreBrowserSession(browser,s);e!=nil{return e}
 if e=verifyBrowserAccount(browser,account);e!=nil{return e}
 recorder:=&protocolCapture{started:time.Now(),requests:map[network.RequestID]int{},sockets:map[network.RequestID]string{}}
 executor:=func()(context.Context,context.CancelFunc){
  x,done:=context.WithTimeout(browser,3*time.Second);return cdp.WithExecutor(x,chromedp.FromContext(browser).Target),done
 }
 recorder.loadResponse=func(id network.RequestID)([]byte,error){x,done:=executor();defer done();return network.GetResponseBody(id).Do(x)}
 recorder.loadPost=func(id network.RequestID)(string,error){x,done:=executor();defer done();return network.GetRequestPostData(id).Do(x)}
 var failure,total,pending,blocked,children atomic.Int32
 abort:=func(code int32){failure.CompareAndSwap(0,code);cancel()}
 chromedp.ListenTarget(browser,func(ev any){
  switch v:=ev.(type){
  case *fetch.EventRequestPaused:
   if v.Request==nil||total.Add(1)>500||pending.Add(1)>24{abort(3);return}
   go func(){
    defer pending.Add(-1)
    x,done:=executor();defer done()
    r:=v.Request;body:=""
    if r.Method=="POST"{body=capturePostData(r);if body==""&&v.NetworkID!=""{body,_=network.GetRequestPostData(v.NetworkID).Do(x)}}
    if captureAuthPage(r.URL){abort(1);return}
    var err error
    if allowedAutopilotBrowserRequest(r.Method,r.URL,string(v.ResourceType),body,nav,username,account){err=fetch.ContinueRequest(v.RequestID).Do(x)}else{blocked.Add(1);err=fetch.FailRequest(v.RequestID,network.ErrorReasonBlockedByClient).Do(x)}
    if err!=nil&&work.Err()==nil{abort(3)}
   }()
  case *network.EventResponseReceived:
   if v.Response!=nil{
    u,err:=url.Parse(v.Response.URL)
    if err==nil&&(u.Host=="www.instagram.com"||u.Host=="instagram.com"){
     switch int(v.Response.Status){case 429:abort(2);case 401,403:abort(1)}
    }
   }
  case *target.EventAttachedToTarget:
   children.Add(1)
   if !v.WaitingForDebugger{abort(3)}
  }
  recorder.listen(ev)
 })
 // Guard before navigation. No alternate device/account or login attempts.
 e=chromedp.Run(browser,network.Enable().WithMaxPostDataSize(65536),network.SetBypassServiceWorker(true),network.SetBlockedURLs([]string{"ws://*","wss://*"}),target.SetAutoAttach(true,true).WithFlatten(true),fetch.Enable(),chromedp.Navigate(nav))
 failed:=func()error{
  switch failure.Load(){case 1:return ErrAuth;case 2:return ErrRate;case 3:return errors.New("read capture guard stopped")}
  if ctx.Err()!=nil{return ctx.Err()};if work.Err()!=nil{return work.Err()}
  return errors.New("read navigation unavailable")
 }
 if e!=nil{return failed()}
 timer:=time.NewTimer(10*time.Second);defer timer.Stop()
 select{case <-work.Done():return failed();case <-timer.C:}
 var href string;var login bool
 if e=chromedp.Run(browser,chromedp.Location(&href),chromedp.Evaluate("Boolean(document.querySelector('input[name=password],input[name=verificationCode],input[name=security_code]'))",&login));e!=nil{return failed()}
 if login||captureAuthPage(href){return ErrAuth};if href!=nav{return ErrDrift}
 if e=verifyBrowserAccount(browser,account);e!=nil{return ErrAuth}
 recorder.finishResponses()
 if work.Err()!=nil||failure.Load()!=0{return failed()}
 if e=verifyBrowserAccount(browser,account);e!=nil{return ErrAuth}
 if c.Session().AccountID!=account{return ErrAuth}
 recorder.mu.Lock()
 rows:=[]captureRecord{}
 for _,r:=range recorder.rows{if r.Operation==op&&r.Endpoint==path{rows=append(rows,r)}}
 coverage:=summarizeCoverage(recorder.coverage,recorder.rows)
 recorder.mu.Unlock()
 coverage.UnobservedWorkers+=int(children.Load())
 coverage.UnclassifiedAPI+=int(blocked.Load())
 v:=WebCaptureReport{Schema:webCaptureSchema,Flow:autopilotCaptureFlow(op,path),At:recorder.started.UTC(),Complete:true,Records:rows,Coverage:&coverage}
 if _,ok:=v.AutopilotCandidate(op,path,time.Now().UTC());!ok{return ErrDrift}
 return saveAutopilotCapture(dir,account,op,path,v)
}

var autopilotTempName=regexp.MustCompile(`^\.autopilot-(browser|capture)-[0-9]+$`)
// Run only during profile startup under the data-directory lock. Residual
// temporary browser directories from a crash are never reused.
func CleanupAutopilotTemps(dir string)error{
 entries,e:=os.ReadDir(dir);if e!=nil{return e}
 for _,entry:=range entries{if autopilotTempName.MatchString(entry.Name()){if e=os.RemoveAll(filepath.Join(dir,entry.Name()));e!=nil{return e}}}
 return nil
}
