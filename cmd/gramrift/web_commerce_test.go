package main
import("context";"path/filepath";"strconv";"testing";"time";"github.com/valentinohrynt/GramRift/internal/store";"github.com/valentinohrynt/GramRift/pkg/instagram")
type webDMFixture struct{calls int}
func(f *webDMFixture) SendNew(_ context.Context,name,id,text string)(instagram.Object,error){f.calls++;return instagram.Object{"message_id":"mid.web"},nil}
func TestWebWatchAndDM(t *testing.T){
 now:=time.Now().Unix();cfg,e:=normalizeWatch(webWatchConfig{},"123",true,180,[]string{"https://www.instagram.com/p/B/","1"},now-100);if e!=nil||len(cfg.Posts)!=1{t.Fatal(cfg,e)}
 raw:=instagram.Object{"id":"456","sender_id":"789","username":"buyer","text":"DM me please","timestamp":strconv.FormatInt(now-50,10)}
 v:=webObservation("123","1",raw,now-100,now);if v==nil{t.Fatal("new comment not observed")};if webObservation("123","1",raw,now,now)!=nil{t.Fatal("old comment observed")}
 db,e:=store.Open(filepath.Join(t.TempDir(),"web.db"));if e!=nil{t.Fatal(e)};defer db.DB.Close();ctx:=context.Background();if e=db.Save(ctx,"123",0,0,"event","comment.received",v,"");e!=nil{t.Fatal(e)}
 client:=&webDMFixture{};for i:=0;i<2;i++{out,e:=sendObservedCommentDM(ctx,db,client,"123","456","Thanks");if e!=nil||out.State!="acknowledged"{t.Fatal(out,e)}};if client.calls!=1{t.Fatal("duplicate DM")};if _,e=sendObservedCommentDM(ctx,db,client,"999","456","Thanks");e==nil{t.Fatal("cross account DM")}
}
