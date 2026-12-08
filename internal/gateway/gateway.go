package gateway
import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "sync"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
 "github.com/valentinohrynt/GramRift/internal/store"
)
type Gateway struct{
 mu sync.RWMutex
 root context.Context
 dir,browser,target string
 state,account,reason string
 client *instagram.Client
 cancel context.CancelFunc
 active bool
 store *store.Store
}
func New(ctx context.Context,dir,browser,target string,s *store.Store)*Gateway{return &Gateway{root:ctx,dir:dir,browser:browser,target:target,state:"DISCONNECTED",store:s}}
func (g *Gateway) Configure(browser,target string){g.mu.Lock();g.browser=browser;g.target=target;g.mu.Unlock()}
func (g *Gateway) Target()string{g.mu.RLock();defer g.mu.RUnlock();return g.target}
func (g *Gateway) Status()map[string]any{g.mu.RLock();defer g.mu.RUnlock();return map[string]any{"state":g.state,"account_id":g.account,"reason":g.reason,"active":g.active,"protocol":instagram.DefaultProfile.Version,"webhook_configured":g.target!=""}}
func (g *Gateway) status(state,reason string){g.mu.Lock();g.state=state;g.reason=reason;g.mu.Unlock()}
func (g *Gateway) Account()string{g.mu.RLock();defer g.mu.RUnlock();return g.account}
func (g *Gateway) Client()(*instagram.Client,error){g.mu.RLock();defer g.mu.RUnlock();if g.client==nil||g.state!="CONNECTED"{return nil,errors.New("DM stream is not connected")};return g.client,nil}
func (g *Gateway) save(s instagram.Session)error{
 b,e:=json.Marshal(s);if e!=nil{return e};p:=filepath.Join(g.dir,"session.json");if e=os.WriteFile(p+".tmp",b,0600);e!=nil{return e};return os.Rename(p+".tmp",p)
}
func (g *Gateway) Start(login bool)error{
 g.mu.Lock();if g.active{g.mu.Unlock();return errors.New("session operation already active")}
 browser:=g.browser;ctx,cancel:=context.WithCancel(g.root);g.active=true;g.cancel=cancel;g.state="STARTING";g.reason="";g.mu.Unlock()
 go func(){
  defer func(){g.mu.Lock();g.active=false;g.client=nil;g.cancel=nil;if ctx.Err()!=nil{g.state="DISCONNECTED";g.reason=""};g.mu.Unlock();cancel()}()
  var session instagram.Session;var e error
  if login{session,e=instagram.BrowserLogin(ctx,filepath.Join(g.dir,"browser-profile"),browser,func(s string){g.status(s,"")})}else{
   var b []byte;b,e=os.ReadFile(filepath.Join(g.dir,"session.json"));if e==nil{e=json.Unmarshal(b,&session)}
   if e!=nil{g.status("DISCONNECTED","No saved session");return}
  }
  if e!=nil{g.failure(e);return}
  if !session.Valid(){g.failure(instagram.ErrAuth);return}
  if e=g.save(session);e!=nil{g.status("FAILED","Could not persist session");return}
  g.mu.Lock();g.account=session.AccountID;g.mu.Unlock()
  g.run(ctx,session)
 }()
 return nil
}
func (g *Gateway) Stop(){g.mu.RLock();cancel:=g.cancel;g.mu.RUnlock();if cancel!=nil{cancel()}}
func (g *Gateway) failure(e error){
 switch{case errors.Is(e,instagram.ErrAuth):g.status("SESSION_EXPIRED","Login again in the browser");case errors.Is(e,instagram.ErrRate):g.status("RATE_LIMITED","Instagram restricted requests; do not retry repeatedly");case errors.Is(e,instagram.ErrDrift):g.status("PROTOCOL_INCOMPATIBLE","The upstream protocol response does not match this profile");case errors.Is(e,instagram.ErrRejected):g.status("RELOGIN_REQUIRED","Stream rejected after one resnapshot; manual login required");default:g.status("FAILED","Connection or local storage failed")}
}
func (g *Gateway) run(ctx context.Context,s instagram.Session){
 c,e:=instagram.NewClient(s,instagram.DefaultProfile);if e!=nil{g.failure(e);return}
 g.mu.Lock();g.client=c;g.mu.Unlock()
 g.status("VALIDATING_SESSION","")
 inbox,e:=c.Inbox(ctx);if e!=nil{g.failure(e);return}
 seq,snapshot,e:=g.store.Cursor(ctx,s.AccountID);if e!=nil{g.failure(e);return}
 freshSeq:=instagram.Int(inbox["iris_inactive_subscription_uq_seq_id"]);freshSnapshot:=instagram.Int(inbox["snapshot_at_ms"])
 if seq==0{seq=freshSeq;snapshot=freshSnapshot;if seq==0{g.failure(instagram.ErrDrift);return};if e=g.store.ResetCursor(ctx,s.AccountID,seq,snapshot);e!=nil{g.failure(e);return}}
 resnap:=false;backoff:=time.Second;failures:=0
 for ctx.Err()==nil{
  g.status("CONNECTING","Waiting for Instagram stream acknowledgement")
  readyAt:=time.Time{}
  e=instagram.Stream(ctx,c.Session(),instagram.DefaultProfile,seq,snapshot,func(){readyAt=time.Now();g.status("CONNECTED","")},func(d instagram.Object)error{
   next:=instagram.Int(d["uq_seq_id"]);if next<seq{next=seq}
   kind:=instagram.Str(d["__typename"]);node:=instagram.Obj(d["message"]);id:=instagram.Str(node["message_id"]);if id==""{id=instagram.Str(node["id"])};if id==""{id=instagram.Str(d["message_id"])}
   event:="";var data any
   if kind=="SlideUQPPNewMessage"||kind=="SlideUQPPNewRavenMessage" {
    if id==""{return instagram.ErrDrift}
    sender:=instagram.Obj(node["sender"]);uid:=instagram.Str(sender["igid"]);if uid==""{uid=instagram.Str(instagram.Obj(sender["user_dict"])["id"])}
    content:=instagram.Obj(node["content"]);text:=instagram.Str(node["text_body"]);if text==""{text=instagram.Str(content["text_body"])};if text==""{text=instagram.Str(content["xma_text_body"])}
    thread:=instagram.Str(d["thread_fbid"]);if thread==""{thread=instagram.Str(node["thread_fbid"])}
    event="message.received";if uid==s.AccountID{event="message.sent"}
    data=map[string]any{"message_id":id,"thread_fbid":thread,"sender_id":uid,"text":text,"timestamp_ms":instagram.Int(node["timestamp_ms"]),"content_type":instagram.Str(content["__typename"])}
   }else if kind=="SlideUQPPDeleteMessage"&&id!=""{event="message.deleted";data=map[string]any{"message_id":id,"thread_fbid":instagram.Str(d["thread_fbid"])}}
   eid:="";if event!=""{eid=s.AccountID+":"+event+":"+id}
   if err:=g.store.Save(ctx,s.AccountID,next,snapshot,eid,event,data,g.Target());err!=nil{return err};seq=next;return nil
  })
  _=g.save(c.Session())
  if ctx.Err()!=nil{return}
  if errors.Is(e,instagram.ErrAuth)||errors.Is(e,instagram.ErrRate)||errors.Is(e,instagram.ErrDrift){g.failure(e);return}
  if !readyAt.IsZero()&&time.Since(readyAt)>time.Minute{failures=0;backoff=time.Second;resnap=false}
  if errors.Is(e,instagram.ErrRejected){
   if resnap{g.failure(e);return};resnap=true
   g.status("RESNAPSHOTTING","Stream rejected; trying one fresh inbox snapshot")
   inbox,e=c.Inbox(ctx);if e!=nil{g.failure(e);return}
   seq=instagram.Int(inbox["iris_inactive_subscription_uq_seq_id"]);snapshot=instagram.Int(inbox["snapshot_at_ms"]);if seq==0{g.failure(instagram.ErrDrift);return}
   // A new cursor can skip events: expose an explicit reconciliation warning.
   if e=g.store.Save(ctx,s.AccountID,0,0,s.AccountID+":resnapshot:"+instagram.ID(),"stream.resnapshot",map[string]string{"warning":"Possible gap: reconcile inbox history"},g.Target());e!=nil{g.failure(e);return}
   if e=g.store.ResetCursor(ctx,s.AccountID,seq,snapshot);e!=nil{g.failure(e);return}
   continue
  }
  failures++;if failures>=6{g.status("FAILED","Repeated transport failures; reconnect manually");return}
  g.status("RECONNECTING","Temporary transport interruption")
  timer:=time.NewTimer(backoff);select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
  backoff=min(backoff*2,30*time.Second)
 }
}
