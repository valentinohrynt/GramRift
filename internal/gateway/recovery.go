package gateway
import("context";"errors";"os";"path/filepath";"time";"github.com/valentinohrynt/GramRift/pkg/instagram")
func(g *Gateway) RecoveryEnabled()bool{b,e:=os.ReadFile(filepath.Join(g.dir,"recovery.txt"));return e==nil&&string(b)=="enabled\n"}
func(g *Gateway) SetRecovery(enabled bool)error{
 g.mu.Lock();defer g.mu.Unlock();if g.retired{return errors.New("profile archived")}
 path:=filepath.Join(g.dir,"recovery.txt");if !enabled{e:=os.Remove(path);if os.IsNotExist(e){return nil};return e}
 return os.WriteFile(path,[]byte("enabled\n"),0600)
}
// RecoverRecent is deliberately bounded. No messages are sent to Instagram.
// Only messages with stable IDs, known ownership and supported content are journaled.
func(g *Gateway) recoverRecent(ctx context.Context,c *instagram.Client,account string,since time.Time)(int,error){
 ctx,cancel:=context.WithTimeout(ctx,35*time.Second);defer cancel()
 inbox,e:=c.Inbox(ctx);if e!=nil{return 0,e};g.rememberInboxThreads(inbox)
 count,checked:=0,0
 seen:=map[string]bool{}
 var walk func(any,int)
 keys:=[]string{}
 walk=func(v any,depth int){if depth>8||len(keys)>=5{return};switch x:=v.(type){case []any:for _,n:=range x{walk(n,depth+1)};case map[string]any:
 if id:=first(x["thread_key"],x["thread_v2_id"]);instagram.ValidThreadID(id)&&!seen[id]{seen[id]=true;keys=append(keys,id);return}
 // traverse only connection fields, not arbitrary message content
 for _,k:=range []string{"edges","node","as_ig_direct_thread","threads","threads_by_folder"}{if x[k]!=nil{walk(x[k],depth+1)}}
 }}
 walk(inbox["threads_by_folder"],0)
 for _,key:=range keys{
  if ctx.Err()!=nil{return count,ctx.Err()}
  if !g.RecoveryEnabled(){return count,nil}
  raw,e:=c.Thread(ctx,key,20);if e!=nil{return count,e};checked++;g.rememberThreadObject(raw)
  edges,_:=instagram.Obj(raw["slide_messages"])["edges"].([]any)
  thread:=first(raw["thread_fbid"],raw["thread_id"]);if thread==""{continue}
  rawMeta,_:=g.threadMetaLookup(thread)
  for _,edge:=range edges{
   n:=instagram.Obj(instagram.Obj(edge)["node"]);id:=first(n["message_id"],n["id"]);item:=first(n["item_id"])
   ms:=instagram.Int(n["timestamp_ms"]);if id==""||ms<=0||time.UnixMilli(ms).Before(since)||time.UnixMilli(ms).After(time.Now().Add(time.Minute)){continue}
   content:=instagram.Obj(n["content"]);text:=first(n["text_body"],content["text_body"])
   sender:=instagram.Obj(n["sender"]);uid:=first(sender["igid"],instagram.Obj(sender["user_dict"])["id"]);if uid==""{continue}
   own,known:=n["is_sent_by_viewer"].(bool);if !known{own=uid==account}
   kind:="message.received";if own{kind="message.sent"}
   observed,e:=g.store.ObservedMessage(ctx,account,id,item);if e!=nil{return count,e};if observed{continue}
   data:=map[string]any{"message_id":id,"item_id":item,"thread_fbid":thread,"sender_id":uid,"text":text,"timestamp_ms":ms,"content_type":first(content["__typename"],n["item_type"]),"thread_key":key,"source":"history_recovery","recovered":true}
   instagram.NormalizeMessage(data,n,account);applyThreadMetadata(data,rawMeta);if data["type"]=="unknown"||data["type"]=="ephemeral"{continue}
   if e=g.store.Save(ctx,account,0,0,account+":"+kind+":"+id,kind,data,g.Target());e!=nil{return count,e};count++
  }
  // Respect a modest pace and stop immediately on cancellation.
  if checked<len(keys){timer:=time.NewTimer(time.Second);select{case <-ctx.Done():timer.Stop();return count,ctx.Err();case <-timer.C:}}
 }
 return count,nil
}
func(g *Gateway) recoverAfterGap(ctx context.Context,c *instagram.Client,account string){
 if !g.RecoveryEnabled()||ctx.Err()!=nil{return}
 count,e:=g.recoverRecent(ctx,c,account,time.Now().Add(-10*time.Minute))
 g.mu.Lock();g.recoveryAt=time.Now();g.recoveryCount=count;g.recoveryResult="completed";if e!=nil{g.recoveryResult="partial_or_failed"};g.mu.Unlock()
}
