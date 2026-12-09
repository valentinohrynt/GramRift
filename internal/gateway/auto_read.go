package gateway

import(
 "context"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func(g *Gateway) AutoReadEnabled()bool{b,e:=os.ReadFile(filepath.Join(g.dir,"auto-read.txt"));return e==nil&&string(b)=="enabled\n"}
func(g *Gateway) SetAutoRead(enabled bool)error{
 g.mu.Lock();defer g.mu.Unlock();if g.retired{return errors.New("profile archived")}
 p:=filepath.Join(g.dir,"auto-read.txt")
 // Retain an explicit disabled value; never re-enable after restart implicitly.
 value:="disabled\n";if enabled{value="enabled\n"}
 return os.WriteFile(p,[]byte(value),0600)
}
type readTask struct{thread,mid string;timestamp int64}
type autoReadAgent struct{
 g *Gateway
 ctx context.Context
 queue chan readTask
 started time.Time
 threads map[string]string
 mu sync.Mutex
 seen map[string]bool
 order []string
}
func newAutoRead(ctx context.Context,g *Gateway,inbox instagram.Object)*autoReadAgent{
 a:=&autoReadAgent{g:g,ctx:ctx,queue:make(chan readTask,32),started:time.Now(),threads:map[string]string{},seen:map[string]bool{}}
 a.updateInbox(inbox);return a
}
// Use the actual long thread_id returned by the mailbox, never assume FBID and thread_id are interchangeable.
func(a *autoReadAgent) updateInbox(inbox instagram.Object){
 a.mu.Lock();defer a.mu.Unlock()
 var walk func(any,int)
 walk=func(v any,depth int){if depth>8||len(a.threads)>=5000{return};switch n:=v.(type){
 case []any:for _,x:=range n{walk(x,depth+1)}
 case map[string]any:
  long:=instagram.Str(n["thread_id"]);fbid:=instagram.Str(n["thread_fbid"])
  if instagram.ValidThreadID(long){a.threads[long]=long;if instagram.ValidThreadID(fbid){a.threads[fbid]=long}}
  for _,key:=range []string{"threads_by_folder","edges","node","as_ig_direct_thread","threads"}{if n[key]!=nil{walk(n[key],depth+1)}}
 }}
 walk(inbox,0)
}
func(a *autoReadAgent) submit(thread,mid,sender,account string,ms int64){
 if a==nil||a.ctx.Err()!=nil||!a.g.AutoReadEnabled()||sender==""||sender==account||!strings.HasPrefix(mid,"mid.")||len(mid)>512||strings.ContainsAny(mid,"\r\n\x00"){return}
 now:=time.Now();at:=time.UnixMilli(ms);if at.Before(a.started.Add(-5*time.Second))||now.Sub(at)>time.Minute||at.After(now.Add(5*time.Second)){return}
 a.mu.Lock();defer a.mu.Unlock()
 long:=a.threads[thread];if long==""||a.seen[mid]{return}
 a.seen[mid]=true;a.order=append(a.order,mid);if len(a.order)>1000{delete(a.seen,a.order[0]);a.order=a.order[1:]}
 // A full queue drops the optional read action, never the durable message.
 select{case a.queue<-readTask{long,mid,ms}:default:}
}
func(a *autoReadAgent) run(){
 tick:=time.NewTicker(2*time.Second);defer tick.Stop()
 for{select{case <-a.ctx.Done():return;case <-tick.C:
  select{case t:=<-a.queue:
   if a.ctx.Err()!=nil||!a.g.AutoReadEnabled()||time.Since(time.UnixMilli(t.timestamp))>time.Minute{continue}
   c,e:=a.g.Client();if e!=nil{continue}
   ctx,cancel:=context.WithTimeout(a.ctx,15*time.Second);_,e=c.MarkRead(ctx,t.thread,t.mid);cancel()
   result:="acknowledged";if e!=nil{result="not_confirmed"}
   a.g.mu.Lock();a.g.autoReadAt=time.Now().UTC();a.g.autoReadResult=result;a.g.mu.Unlock()
   // Pause until next gateway start on any error; no repeating failed read actions.
   if e!=nil{return}
  default:}
 }}
}
