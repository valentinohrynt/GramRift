package gateway
import("context";"testing";"time";"github.com/valentinohrynt/GramRift/pkg/instagram")
func TestAutoReadOnlyKnownFreshIncoming(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 g:=New(ctx,t.TempDir(),"","",nil)
 a:=newAutoRead(ctx,g,instagram.Object{"threads_by_folder":instagram.Object{"edges":[]any{instagram.Object{"node":instagram.Object{"as_ig_direct_thread":instagram.Object{"thread_id":"1234","thread_fbid":"5678"}}}}}})
 now:=time.Now().UnixMilli()
 a.submit("5678","mid.test","2","1",now);if len(a.queue)!=0{t.Fatal("enabled by default")}
 if e:=g.SetAutoRead(true);e!=nil{t.Fatal(e)}
 for _,v:=range []struct{thread,mid,sender string;at int64}{{"9999","mid.unknown","2",now},{"5678","mid.own","1",now},{"5678","mid.old","2",now-3600000},{"5678","not-mid","2",now},{"5678","mid.noactor","",now}}{a.submit(v.thread,v.mid,v.sender,"1",v.at)}
 if len(a.queue)!=0{t.Fatal("unsafe read queued")}
 a.submit("5678","mid.ok","2","1",now);a.submit("5678","mid.ok","2","1",now)
 if len(a.queue)!=1{t.Fatal("duplicate queued")};task:=<-a.queue;if task.thread!="1234"{t.Fatal("wrong thread ID")}
}
func TestUnreadDelta(t *testing.T){event,v:=extendedDGW(instagram.Object{"__typename":"SlideUQPPIGMarkThreadUnread","thread_fbid":"123"});if event!="message.unread"||v["marked_unread"]!=true{t.Fatal(event,v)}}
