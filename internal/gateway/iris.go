package gateway

import(
 "context"
 "errors"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func(g *Gateway) TransportMode()string{
 b,e:=os.ReadFile(filepath.Join(g.dir,"transport.txt"));if e!=nil{return "dgw"};s:=strings.TrimSpace(string(b));if s=="iris"||s=="auto"{return s};return "dgw"
}
func(g *Gateway) SetTransport(mode string)error{
 if mode!="dgw"&&mode!="iris"&&mode!="auto"{return errors.New("unsupported transport")}
 g.mu.Lock();defer g.mu.Unlock();if g.active{return errors.New("disconnect before changing transport")}
 return os.WriteFile(filepath.Join(g.dir,"transport.txt"),[]byte(mode+"\n"),0600)
}
func(g *Gateway) IrisAction(ctx context.Context,p instagram.Object)(instagram.Object,error){
 g.mu.RLock();iris:=g.iris;g.mu.RUnlock();if iris==nil||!iris.Ready(){return nil,errors.New("Iris transport is not connected")};return iris.Action(ctx,p)
}
var irisItemPath=regexp.MustCompile("^/direct_v2/threads/([0-9]+)/items/([^/]+)$")
func(g *Gateway) runIris(ctx context.Context,c *instagram.Client,s instagram.Session,inbox instagram.Object,readAgent *autoReadAgent){
 key:=s.AccountID+"#iris";seq,snapshot,e:=g.store.Cursor(ctx,key);if e!=nil{g.failure(e);return}
 if seq==0{seq=instagram.Int(inbox["iris_inactive_subscription_uq_seq_id"]);snapshot=instagram.Int(inbox["snapshot_at_ms"]);if seq<=0{g.failure(instagram.ErrDrift);return};if e=g.store.ResetCursor(ctx,key,seq,snapshot);e!=nil{g.failure(e);return}
  if e=g.store.Save(ctx,s.AccountID,0,0,s.AccountID+":iris:"+instagram.ID(),"stream.resnapshot",map[string]string{"warning":"Iris cursor initialized; possible gap or cross-transport duplicate. Compare inbox."},g.Target());e!=nil{g.failure(e);return}
 }
 g.mu.Lock();g.transport="IRIS";g.cursor=seq;g.mu.Unlock()
 backoff:=time.Second
 for attempt:=0;attempt<6&&ctx.Err()==nil;attempt++{
  iris:=instagram.NewIris(c.Session());g.mu.Lock();g.iris=iris;g.mu.Unlock();g.status("CONNECTING","Waiting for Iris subscription")
  readyAt:=time.Time{}
  e=iris.Run(ctx,seq,snapshot,func(){readyAt=time.Now();g.mu.Lock();g.lastReady=readyAt;g.mu.Unlock();g.status("CONNECTED","Experimental Iris transport")},func(p instagram.IrisPatch)error{
   for ordinal,op:=range p.Operations{
    match:=irisItemPath.FindStringSubmatch(instagram.Str(op["path"]));event:="";id,thread:="","";var data any
    if len(match)==3{
     thread,id=match[1],match[2];kind:=instagram.Str(op["op"])
     if kind=="remove"{event="message.deleted";data=instagram.Object{"message_id":id,"item_id":id,"thread_fbid":thread,"thread_id":thread}}
     if kind=="add"||kind=="replace"{
      raw:=instagram.Obj(op["value"]);if raw==nil{if text:=instagram.Str(op["value"]);text!=""{raw,_=instagram.Decode([]byte(text))}}
      if raw==nil{return instagram.ErrDrift}
      uid:=instagram.Str(raw["user_id"]);if uid==""{return instagram.ErrDrift}
      event="message.received";if uid==s.AccountID{event="message.sent"}
      mid:=instagram.Str(raw["message_id"]);if mid!=""{id=mid}
      body:=map[string]any{"message_id":id,"item_id":match[2],"thread_fbid":thread,"thread_id":thread,"sender_id":uid,"text":instagram.Str(raw["text"]),"timestamp_ms":instagram.Int(raw["timestamp"])/1000,"content_type":instagram.Str(raw["item_type"]),"source":"iris"};instagram.NormalizeMessage(body,raw,s.AccountID);if thread!=""{meta:=g.resolveThreadMeta(ctx,c,thread);applyThreadMetadata(body,meta)};data=body
     }
    }
    eid:="";if event!=""{eid=s.AccountID+":"+event+":"+id}else if extra,body:=extendedIris(op);extra!=""{event=extra;data=body;eid=derivedID(s.AccountID,event,"iris",p.Seq,ordinal,body)}
    if event!=""{if e:=g.store.Save(ctx,s.AccountID,0,0,eid,event,data,g.Target());e!=nil{return e};if event=="message.received"&&instagram.Str(op["op"])=="add"{if body,ok:=data.(map[string]any);ok{if typ:=instagram.Str(body["content_type"]);typ=="text"||typ=="media"||typ=="voice_media"{readAgent.submit(thread,id,instagram.Str(body["sender_id"]),s.AccountID,func()int64{n,_:=body["timestamp_ms"].(int64);return n}())}}}}
    g.mu.Lock();g.deltaCount++;g.lastDelta=time.Now();if event==""{g.unknownCount++};g.mu.Unlock()
   }
   // Advance only after all patches were persisted. On crash, event IDs dedupe replay.
   if p.Seq>seq{if e:=g.store.ResetCursor(ctx,key,p.Seq,snapshot);e!=nil{return e};seq=p.Seq;g.mu.Lock();g.cursor=seq;g.mu.Unlock()};return nil
  })
  g.mu.Lock();g.iris=nil;g.mu.Unlock()
  if ctx.Err()!=nil{return}
  if errors.Is(e,instagram.ErrAuth)||errors.Is(e,instagram.ErrRate)||errors.Is(e,instagram.ErrDrift)||errors.Is(e,instagram.ErrRejected){g.failure(e);return}
  if !readyAt.IsZero()&&time.Since(readyAt)>time.Minute{attempt=0;backoff=time.Second}
  g.mu.Lock();g.reconnectCount++;g.mu.Unlock();g.status("RECONNECTING","Iris transport interrupted");g.recoverAfterGap(ctx,c,s.AccountID)
  timer:=time.NewTimer(backoff);select{case <-ctx.Done():timer.Stop();return;case <-timer.C:};backoff=min(30*time.Second,backoff*2)
 }
 if ctx.Err()==nil{g.status("FAILED","Iris transport repeatedly failed")}
}
