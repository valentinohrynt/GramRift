package gateway
import (
 "context"
 "errors"
 "log"
 "os"
 "path/filepath"
 "sync"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
 "github.com/valentinohrynt/GramRift/internal/store"
)
type Gateway struct{
 mu sync.RWMutex
 threadMu sync.RWMutex
 threads map[string]threadMeta
 threadMiss map[string]time.Time
 vaultMu sync.Mutex
 browserMu sync.Mutex
 browserCall *instagram.LocalBrowserCall
 browserCallID,browserCallAccount string
 captureCancel context.CancelFunc
 autopilotCancel context.CancelFunc
 captureAccount,captureFlow,captureState,captureUpdate string
 captureResults []instagram.Object
 root context.Context
 dir,browser,target string
 state,account,reason string
 client *instagram.Client
 sessionContext context.Context
 cancel context.CancelFunc
 active bool
 retired bool
 transport string
 iris *instagram.Iris
 lastReady,lastDelta time.Time
 inboxValidatedAt time.Time
 recoveryAt time.Time
 recoveryCount int
 recoveryResult string
 autoReadAt time.Time
 autoReadResult string
 cursor int64
 deltaCount,unknownCount,reconnectCount uint64
 store *store.Store
}
func New(ctx context.Context,dir,browser,target string,s *store.Store)*Gateway{return &Gateway{root:ctx,dir:dir,browser:browser,target:target,state:"DISCONNECTED",store:s}}
func (g *Gateway) Configure(browser,target string){g.mu.Lock();g.browser=browser;g.target=target;g.mu.Unlock()}
func (g *Gateway) Target()string{g.mu.RLock();defer g.mu.RUnlock();return g.target}
func (g *Gateway) Status()map[string]any{g.mu.RLock();defer g.mu.RUnlock();return map[string]any{"state":g.state,"account_id":g.account,"reason":g.reason,"active":g.active,"protocol":g.protocolVersion(),"webhook_configured":g.target!="","transport":g.transport,"iris_actions":g.iris!=nil&&g.iris.Ready()}}
// Diagnostics is deliberately metadata-only: no cookies, messages or raw deltas.
func (g *Gateway) Diagnostics()map[string]any{
 g.mu.RLock();defer g.mu.RUnlock()
 out:=map[string]any{"transport":g.transport,"transport_mode":g.TransportMode(),"protocol_profile":g.protocolVersion(),"state":g.state,"reason":g.reason,"cursor":g.cursor,"deltas":g.deltaCount,"unhandled_deltas":g.unknownCount,"reconnects":g.reconnectCount}
 out["auto_read_enabled"]=g.AutoReadEnabled();out["auto_read_result"]=g.autoReadResult;if !g.autoReadAt.IsZero(){out["auto_read_at"]=g.autoReadAt.UTC()}
 out["recovery_enabled"]=g.RecoveryEnabled();out["recovery_result"]=g.recoveryResult;out["recovery_count"]=g.recoveryCount;if !g.recoveryAt.IsZero(){out["recovery_at"]=g.recoveryAt.UTC()}
 if !g.lastReady.IsZero(){out["last_stream_ready"]=g.lastReady.UTC()}
 if !g.lastDelta.IsZero(){out["last_delta"]=g.lastDelta.UTC()}
 out["saved_session"]=g.HasSession()
 out["session_validated"]=g.active&&g.client!=nil&&!g.inboxValidatedAt.IsZero()&&g.state!="SESSION_EXPIRED"&&g.state!="RELOGIN_REQUIRED"&&g.sessionContext!=nil&&g.sessionContext.Err()==nil
 out["dm_api_ready"]=g.client!=nil&&g.state=="CONNECTED"
 out["stream_connected"]=g.state=="CONNECTED"&&g.sessionContext!=nil&&g.sessionContext.Err()==nil
 if !g.inboxValidatedAt.IsZero(){out["last_inbox_validation"]=g.inboxValidatedAt.UTC()}
 return out
}
func (g *Gateway) status(state,reason string){g.mu.Lock();g.state=state;g.reason=reason;g.mu.Unlock()}
func (g *Gateway) Account()string{g.mu.RLock();defer g.mu.RUnlock();return g.account}
func (g *Gateway) Client()(*instagram.Client,error){c,_,err:=g.ClientSession();return c,err}
func (g *Gateway) IrisReady()bool{g.mu.RLock();iris:=g.iris;g.mu.RUnlock();return iris!=nil&&iris.Ready()}
func (g *Gateway) ClientSession()(*instagram.Client,context.Context,error){
 g.mu.RLock()
 defer g.mu.RUnlock()
 if g.client==nil||g.state!="CONNECTED"{return nil,nil,errors.New("DM stream is not connected")}
 return g.client,g.sessionContext,nil
}
func (g *Gateway) save(s instagram.Session)error{g.vaultMu.Lock();defer g.vaultMu.Unlock();return seal(g.dir,s)}
func (g *Gateway) HasSession()bool{for _,name:=range []string{"session.enc","session.json"}{if _,e:=os.Stat(filepath.Join(g.dir,name));e==nil{return true}};return false}
func (g *Gateway) SessionInfo()map[string]any{
 g.mu.RLock();c:=g.client;state:=g.state;g.mu.RUnlock()
 var s instagram.Session;var e error
 if c!=nil{s=c.Session()}else{g.vaultMu.Lock();s,e=unseal(g.dir);g.vaultMu.Unlock()}
 info:=map[string]any{"state":state,"saved":g.HasSession()}
 if e!=nil{return info}
 info["account_id"]=s.AccountID
 for k,v:=range map[string]time.Time{"authenticated_at":s.AuthenticatedAt,"cookie_expires_at":s.CookieExpiresAt,"last_validated_at":s.LastValidatedAt}{if !v.IsZero(){info[k]=v}}
 return info
}
func (g *Gateway) Validate(ctx context.Context)error{
 c,e:=g.Client();if e!=nil{return e}
 inbox,e:=c.Inbox(ctx);if e!=nil{return e};g.rememberInboxThreads(inbox)
 g.mu.Lock();defer g.mu.Unlock();if g.client!=c||!g.active{return errors.New("session changed during validation")}
 g.inboxValidatedAt=time.Now()
 return g.save(c.Session())
}
func (g *Gateway) Forget()error{
 if !g.browserMu.TryLock(){return errors.New("browser in use; close native browser first")};defer g.browserMu.Unlock()
 g.mu.Lock();defer g.mu.Unlock()
 if g.active{return errors.New("disconnect before removing the local session")}
 g.vaultMu.Lock();defer g.vaultMu.Unlock()
 for _,name:=range []string{"session.enc","session.json","session.key"}{if e:=os.Remove(filepath.Join(g.dir,name));e!=nil&&!os.IsNotExist(e){return e}}
 if e:=os.RemoveAll(filepath.Join(g.dir,"browser-profile"));e!=nil{return e}
 g.account="";g.state="DISCONNECTED";g.reason="";return nil
}
func (g *Gateway) Start(login bool)error{
 g.mu.Lock();if g.retired{g.mu.Unlock();return errors.New("profile archived")};if g.active{g.mu.Unlock();return errors.New("session operation already active")}
 if login&&!g.browserMu.TryLock(){g.mu.Unlock();return errors.New("browser in use; close native browser first")}
 browser:=g.browser;ctx,cancel:=context.WithCancel(g.root);g.active=true;g.cancel=cancel;g.sessionContext=ctx;g.state="STARTING";g.reason="";g.transport="DGW";g.lastReady=time.Time{};g.lastDelta=time.Time{};g.inboxValidatedAt=time.Time{};g.cursor=0;g.deltaCount=0;g.unknownCount=0;g.reconnectCount=0;g.mu.Unlock()
 go func(){
  defer func(){g.mu.Lock();g.active=false;g.client=nil;g.cancel=nil;g.sessionContext=nil;if ctx.Err()!=nil{g.state="DISCONNECTED";g.reason=""};g.mu.Unlock();cancel()}()
  var session instagram.Session;var e error
  if login{session,e=instagram.BrowserLogin(ctx,filepath.Join(g.dir,"browser-profile"),browser,func(s string){g.status(s,"")});g.browserMu.Unlock()}else{
   g.vaultMu.Lock();session,e=unseal(g.dir);g.vaultMu.Unlock()
   if e!=nil{if os.IsNotExist(e){g.status("DISCONNECTED","No saved session")}else{g.status("FAILED","Saved session cannot be read; login or recover local storage")};return}
  }
  if e!=nil{g.failure(e);return}
  if !session.Valid(){g.failure(instagram.ErrAuth);return}
  if e=g.save(session);e!=nil{g.status("FAILED","Could not persist session");return}
  g.mu.Lock();g.account=session.AccountID;g.mu.Unlock()
  g.run(ctx,session)
 }()
 return nil
}
func (g *Gateway) Stop(){g.mu.RLock();cancel:=g.cancel;call:=g.browserCall;capture:=g.captureCancel;auto:=g.autopilotCancel;g.mu.RUnlock();if auto!=nil{auto()};if capture!=nil{capture()};if call!=nil{call.Close()};if cancel!=nil{cancel()}}
func (g *Gateway) failure(e error){
 log.Printf("gateway failure: %v",e)
 switch{case errors.Is(e,instagram.ErrAuth):g.status("SESSION_EXPIRED","Login again in the browser");case errors.Is(e,instagram.ErrRate):g.status("RATE_LIMITED","Instagram restricted requests; do not retry repeatedly");case errors.Is(e,instagram.ErrDrift):g.status("PROTOCOL_INCOMPATIBLE","The upstream protocol response does not match this profile");case errors.Is(e,instagram.ErrRejected):g.status("RELOGIN_REQUIRED","Stream rejected after one resnapshot; manual login required");default:g.status("FAILED","Connection or local storage failed")}
}
func (g *Gateway) run(ctx context.Context,s instagram.Session){
 registry,e:=g.ProtocolRegistry();if e!=nil{g.failure(instagram.ErrDrift);return};protocol,e:=registry.Profile();if e!=nil{g.failure(instagram.ErrDrift);return}
 c,e:=instagram.NewClient(s,protocol);if e!=nil{g.failure(e);return}
 _=c.EnableAdaptiveRegistry(g.dir)
 g.mu.Lock();g.client=c;g.mu.Unlock()
 g.runWithRecovery(ctx,time.Second,func()error{return g.runConnected(ctx,c,s,protocol)})
}
func(g *Gateway) runConnected(ctx context.Context,c *instagram.Client,s instagram.Session,protocol instagram.Profile)error{
 g.mu.Lock();g.transport="DGW";g.state="VALIDATING_SESSION";g.reason="";g.mu.Unlock()
 inbox,e:=c.Inbox(ctx);if e!=nil{return e};g.rememberInboxThreads(inbox)
 g.mu.Lock();g.inboxValidatedAt=time.Now();g.mu.Unlock()
 if e=g.save(c.Session());e!=nil{return e}
 readCtx,stopRead:=context.WithCancel(ctx);defer stopRead();readAgent:=newAutoRead(readCtx,g,inbox);go readAgent.run()
 mode:=g.TransportMode();if mode=="iris"{return g.runIris(ctx,c,s,inbox,readAgent)}
 seq,snapshot,e:=g.store.Cursor(ctx,s.AccountID);if e!=nil{return e}
 freshSeq:=instagram.Int(inbox["iris_inactive_subscription_uq_seq_id"]);freshSnapshot:=instagram.Int(inbox["snapshot_at_ms"])
 if seq==0{seq=freshSeq;snapshot=freshSnapshot;if seq==0{return instagram.ErrDrift};if e=g.store.ResetCursor(ctx,s.AccountID,seq,snapshot);e!=nil{return e}}
 g.mu.Lock();g.cursor=seq;g.mu.Unlock()
 resnap:=false;backoff:=time.Second;failures:=0
 for ctx.Err()==nil{
  g.status("CONNECTING","Waiting for Instagram stream acknowledgement")
  readyAt:=time.Time{}
  e=instagram.Stream(ctx,c.Session(),protocol,seq,snapshot,func(){readyAt=time.Now();g.mu.Lock();g.lastReady=readyAt;g.mu.Unlock();g.status("CONNECTED","")},func(d instagram.Object)error{
   next:=instagram.Int(d["uq_seq_id"]);if next<seq{next=seq}
   kind:=instagram.Str(d["__typename"]);node:=instagram.Obj(d["message"]);id:=instagram.Str(node["message_id"]);if id==""{id=instagram.Str(node["id"])};if id==""{id=instagram.Str(d["message_id"])}
   event:="";var data any
   if kind=="SlideUQPPNewMessage"||kind=="SlideUQPPNewRavenMessage" {
    if id==""{return instagram.ErrDrift}
    sender:=instagram.Obj(node["sender"]);uid:=instagram.Str(sender["igid"]);if uid==""{uid=instagram.Str(instagram.Obj(sender["user_dict"])["id"])}
    content:=instagram.Obj(node["content"]);text:=instagram.Str(node["text_body"]);if text==""{text=instagram.Str(content["text_body"])};if text==""{text=instagram.Str(content["xma_text_body"])}
    thread:=instagram.Str(d["thread_fbid"]);if thread==""{thread=instagram.Str(node["thread_fbid"])}
    event="message.received";if own,_:=node["is_sent_by_viewer"].(bool);own||uid==s.AccountID{event="message.sent"}
    body:=map[string]any{"message_id":id,"item_id":instagram.Str(node["item_id"]),"thread_fbid":thread,"sender_id":uid,"text":text,"timestamp_ms":instagram.Int(node["timestamp_ms"]),"content_type":instagram.Str(content["__typename"]),"source":"dgw"};if x:=instagram.Str(d["thread_key"]);x!=""{body["thread_key"]=x};if x:=instagram.Str(d["thread_id"]);x!=""{body["thread_id"]=x};if kind=="SlideUQPPNewRavenMessage"{node["is_ephemeral"]=true};instagram.NormalizeMessage(body,node,s.AccountID);if thread!=""{meta:=g.resolveThreadMeta(ctx,c,thread);applyThreadMetadata(body,meta)};data=body
   }else if kind=="SlideUQPPDeleteMessage"&&id!=""{event="message.deleted";data=map[string]any{"message_id":id,"thread_fbid":instagram.Str(d["thread_fbid"])}}
   eid:="";if event!=""{eid=s.AccountID+":"+event+":"+id}else if extra,p:=extendedDGW(d);extra!=""{event=extra;data=p;eid=derivedID(s.AccountID,event,"dgw",next,0,p)}
   if err:=g.store.Save(ctx,s.AccountID,next,snapshot,eid,event,data,g.Target());err!=nil{return err}
   if kind=="SlideUQPPNewMessage"&&event=="message.received"{if body,ok:=data.(map[string]any);ok{if own,_:=node["is_sent_by_viewer"].(bool);!own{readAgent.submit(instagram.Str(body["thread_fbid"]),id,instagram.Str(body["sender_id"]),s.AccountID,instagram.Int(node["timestamp_ms"]))}}}
   seq=next;g.mu.Lock();g.cursor=seq;g.deltaCount++;g.lastDelta=time.Now();if event==""{g.unknownCount++};g.mu.Unlock();return nil
  })
  _=g.save(c.Session())
  if ctx.Err()!=nil{return nil}
  if errors.Is(e,instagram.ErrAuth)||errors.Is(e,instagram.ErrRate)||errors.Is(e,instagram.ErrDrift){return e}
  if !readyAt.IsZero()&&time.Since(readyAt)>time.Minute{failures=0;backoff=time.Second;resnap=false}
  if errors.Is(e,instagram.ErrRejected){
   if resnap{return e};resnap=true
   g.status("RESNAPSHOTTING","Stream rejected; trying one fresh inbox snapshot")
   inbox,e=c.Inbox(ctx);if e!=nil{return e};g.rememberInboxThreads(inbox);readAgent.updateInbox(inbox)
   seq=instagram.Int(inbox["iris_inactive_subscription_uq_seq_id"]);snapshot=instagram.Int(inbox["snapshot_at_ms"]);if seq==0{return instagram.ErrDrift}
   // A new cursor can skip events: expose an explicit reconciliation warning.
   if e=g.store.Save(ctx,s.AccountID,0,0,s.AccountID+":resnapshot:"+instagram.ID(),"stream.resnapshot",map[string]string{"warning":"Possible gap: reconcile inbox history"},g.Target());e!=nil{return e}
   if e=g.store.ResetCursor(ctx,s.AccountID,seq,snapshot);e!=nil{return e}
   g.recoverAfterGap(ctx,c,s.AccountID)
   continue
  }
  failures++;if failures>=6{if mode=="auto"{g.status("CONNECTING","DGW transport exhausted; trying Iris");fresh,err:=c.Inbox(ctx);if err!=nil{return err};g.rememberInboxThreads(fresh);readAgent.updateInbox(fresh);return g.runIris(ctx,c,s,fresh,readAgent)};g.status("FAILED","Repeated transport failures; reconnect manually");return nil}
  g.mu.Lock();g.reconnectCount++;g.mu.Unlock();g.status("RECONNECTING","Temporary transport interruption");g.recoverAfterGap(ctx,c,s.AccountID)
  timer:=time.NewTimer(backoff);select{case <-ctx.Done():timer.Stop();return nil;case <-timer.C:}
  backoff=min(backoff*2,30*time.Second)
 }
 return nil
}

func(g *Gateway) BrowserStory(ctx context.Context,account,id,action,text string)(instagram.Object,error){
 if !g.browserMu.TryLock(){return nil,errors.New("browser already in use")};defer g.browserMu.Unlock()
 c,e:=g.Client();if e!=nil{return nil,e}
 if c.Session().AccountID!=account{return nil,instagram.ErrAuth}
 target,e:=c.StoryActionURL(ctx,id,action,text);if e!=nil{return nil,e}
 g.mu.RLock();browser,dir:=g.browser,g.dir;ok:=g.client==c&&g.state=="CONNECTED"&&!g.retired&&g.account==account;g.mu.RUnlock()
 if !ok{return nil,instagram.ErrAuth}
 return instagram.BrowserStoryAction(ctx,filepath.Join(dir,"browser-profile"),browser,c.Session(),target,action,text)
}

func(g *Gateway) StartBrowserCall(ctx context.Context,account,key,mode string)(instagram.Object,error){
 if !g.browserMu.TryLock(){return nil,errors.New("browser already in use")}
 release:=true;defer func(){if release{g.browserMu.Unlock()}}()
 c,e:=g.Client();if e!=nil{return nil,e};if c.Session().AccountID!=account{return nil,instagram.ErrAuth}
 thread,e:=c.BrowserCallThread(ctx,key);if e!=nil{return nil,e}
 g.mu.RLock();browser,dir:=g.browser,g.dir;ok:=g.client==c&&g.state=="CONNECTED"&&!g.retired&&g.account==account;g.mu.RUnlock();if !ok{return nil,instagram.ErrAuth}
 call,e:=instagram.StartLocalBrowserCall(g.root,ctx,filepath.Join(dir,"browser-profile"),browser,c.Session(),thread,mode);if e!=nil{return nil,e}
 id:=instagram.ID()
 g.mu.Lock();if g.client!=c||g.state!="CONNECTED"||g.account!=account||g.retired{g.mu.Unlock();call.Close();<-call.Done;return nil,errors.New("account changed; inspect native call before retry")}
 g.browserCall=call;g.browserCallID=id;g.browserCallAccount=account;g.mu.Unlock()
 release=false
 go func(){<-call.Done;g.mu.Lock();if g.browserCall==call{g.browserCall=nil;g.browserCallID="";g.browserCallAccount=""};g.mu.Unlock();g.browserMu.Unlock()}()
 return instagram.Object{"status":"submitted_unverified","call_id":id,"mode":mode,"transport":"local_native_browser","media_in_gateway":false},nil
}
func(g *Gateway) BrowserCallStatus(account string)instagram.Object{
 g.mu.RLock();defer g.mu.RUnlock();if g.browserCall==nil||g.browserCallAccount!=account{return instagram.Object{"active":false}}
 return instagram.Object{"active":true,"call_id":g.browserCallID,"status":"browser_open","transport":"local_native_browser","media_in_gateway":false}
}
func(g *Gateway) StopBrowserCall(account,id string)error{
 g.mu.RLock();call:=g.browserCall;ok:=call!=nil&&g.browserCallID==id&&g.browserCallAccount==account;g.mu.RUnlock()
 if !ok{return errors.New("matching browser call unavailable")};call.Close();return nil
}

func(g *Gateway) StartProtocolCapture(account,flow string,autoRead bool,ownMedia string,targets ...string)error{
 if !instagram.ValidCaptureFlow(flow)||!instagram.ValidThreadID(account){return instagram.ErrDrift}
 if !g.browserMu.TryLock(){return errors.New("browser already in use")}
 c,e:=g.Client();if e!=nil{g.browserMu.Unlock();return e}
 sess:=c.Session()
 g.mu.Lock()
 if g.client!=c||g.state!="CONNECTED"||g.account!=account||sess.AccountID!=account||g.retired{g.mu.Unlock();g.browserMu.Unlock();return instagram.ErrAuth}
 ctx,cancel:=context.WithCancel(g.root);g.captureCancel=cancel;g.captureAccount=account;g.captureFlow=flow;g.captureState="running";g.captureUpdate="";g.captureResults=nil;dir,browser:=g.dir,g.browser;g.mu.Unlock()
 go func(){
  defer g.browserMu.Unlock();defer cancel()
  e:=instagram.CaptureWebProtocol(ctx,dir,browser,sess,flow,targets...)
  update:="";results:=[]instagram.Object{}
  if e==nil&&autoRead{
   update="no_eligible_candidate";activated,pending:=0,0;halted:=false
   report,readErr:=instagram.ReadWebCapture(dir,account)
   if readErr==nil&&report.Complete{
    for _,contract:=range instagram.AdaptiveReadContracts(){
     operation:=contract.Operation
     doc:=report.UniqueDocument(operation,contract.Path);if doc==""{continue}
     g.mu.RLock();ok:=g.client==c&&g.account==account&&g.state=="CONNECTED"&&!g.retired;g.mu.RUnlock();if !ok{update="connection_changed";halted=true;break}
     probe,done:=context.WithTimeout(g.root,20*time.Second)
     err:=c.ValidateAdaptive(probe,operation,contract.Path,doc,ownMedia,report.ObservedReadFlags(operation,contract.Path,doc));done()
     result:=instagram.Object{"operation":operation,"doc_id":doc,"feature":contract.Feature}
     if err==nil{result["state"]="validated";activated++;results=append(results,result);continue}
     result["state"]="pending";result["reason"]=instagram.SocialErrorCategory(err)
     if errors.Is(err,instagram.ErrValidationPostRequired){result["reason"]="OWNED_POST_REQUIRED"}
     results=append(results,result);pending++
     if stopAutoValidation(err){update="validation_stopped";halted=true;break}
    }
    if !halted{switch{case activated>0&&pending>0:update="validated_with_pending";case activated>0:update="validated_read_activated";case pending>0:update="candidates_pending"}}
   }
  }
  g.mu.Lock();g.captureCancel=nil;g.captureUpdate=update;g.captureResults=results;g.captureState="complete";if e!=nil{g.captureState="failed"};g.mu.Unlock()
 }()
 return nil
}

func(g *Gateway) StopProtocolCapture(account string)error{
 g.mu.RLock();cancel:=g.captureCancel;ok:=g.captureAccount==account&&g.account==account;g.mu.RUnlock()
 if !ok||cancel==nil{return errors.New("matching capture is not running")};cancel();return nil
}
func(g *Gateway) ProtocolCaptureStatus()instagram.Object{
 g.mu.RLock();account,dir,flow,state,owner,update:=g.account,g.dir,g.captureFlow,g.captureState,g.captureAccount,g.captureUpdate;results:=append([]instagram.Object{},g.captureResults...);g.mu.RUnlock()
 if owner!=account{flow="";state="";update="";results=nil}
 out:=instagram.Object{"state":state,"flow":flow,"flows":instagram.WebCaptureFlows(),"auto_update":update,"auto_validation_results":results,"contracts":instagram.AdaptiveReadContracts(),"candidates":[]instagram.Object{}}
 if instagram.ValidThreadID(account){if v,e:=instagram.ReadWebCapture(dir,account);e==nil{out["report"]=v};out["candidates"]=instagram.RetainedReadCandidates(dir,account);out["history"]=instagram.WebCaptureHistory(dir,account)}
 return out
}
func(g *Gateway) ProtocolCaptureReport()(instagram.WebCaptureReport,error){
 return instagram.ReadWebCapture(g.dir,g.Account())
}
func(g *Gateway) ActivateCapturedDocument(ctx context.Context,account,operation,path,doc,ownMedia string)error{
 g.mu.RLock();running:=g.captureCancel!=nil;g.mu.RUnlock();if running{return errors.New("finish capture before activation")}
 c,e:=g.Client();if e!=nil{return e};if c.Session().AccountID!=account||g.Account()!=account{return instagram.ErrAuth}
 if !instagram.HasRetainedReadCandidate(g.dir,account,operation,path,doc){return errors.New("candidate must be observed in a completed local capture")}
 return c.ValidateAdaptive(ctx,operation,path,doc,ownMedia,instagram.RetainedReadFlags(g.dir,account,operation,path,doc))
}

func(g *Gateway) HistoricalProtocolCapture(id string)(instagram.WebCaptureReport,error){return instagram.ReadHistoricalWebCapture(g.dir,g.Account(),id)}

// Continue only for known contract/target mismatch errors. Never continue
// after rate limits, authentication failures, transport or unknown errors.
func stopAutoValidation(e error)bool{
 if e==nil{return false}
 if errors.Is(e,instagram.ErrRate)||errors.Is(e,instagram.ErrAuth){return true}
 return !(errors.Is(e,instagram.ErrDrift)||errors.Is(e,instagram.ErrValidationPostRequired)||errors.Is(e,instagram.ErrValidationPostReference)||errors.Is(e,instagram.ErrRecipient))
}
