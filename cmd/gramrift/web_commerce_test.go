package main
import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/valentinohrynt/GramRift/internal/store"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)
type webDMFixture struct{calls int}
func(f *webDMFixture) SendNew(_ context.Context,name,id,text string)(instagram.Object,error){f.calls++;return instagram.Object{"message_id":"mid.web"},nil}
func TestWebWatchRetryThenPause(t *testing.T) {
	cfg := webWatchConfig{Enabled: true, Interval: 180, Posts: []webWatchEntry{{ID: "1", Since: 100, Next: 100, Status: "pending"}}}
	w := &cfg.Posts[0]
	now := int64(1_000)
	markWatchFailure(w, &cfg, instagram.ErrDrift, now)
	if !cfg.Enabled || w.Failures != 1 || w.Status != "retry:PROTOCOL_INCOMPATIBLE" || w.Next <= now {
		t.Fatalf("first transient failure: %#v", w)
	}
	markWatchFailure(w, &cfg, instagram.ErrDrift, now+60)
	if !cfg.Enabled || w.Failures != 2 || !strings.HasPrefix(w.Status, "retry:") {
		t.Fatalf("second transient failure: %#v", w)
	}
	markWatchFailure(w, &cfg, instagram.ErrDrift, now+120)
	if cfg.Enabled || w.Failures != 3 || !strings.HasPrefix(w.Status, "paused:") {
		t.Fatalf("third failure must pause: %#v", w)
	}
	rate := webWatchConfig{Enabled: true, Interval: 180, Posts: []webWatchEntry{{ID: "1"}}}
	markWatchFailure(&rate.Posts[0], &rate, instagram.ErrRate, now)
	if rate.Enabled || !strings.HasPrefix(rate.Posts[0].Status, "paused:") {
		t.Fatalf("rate limit must pause: %#v", rate.Posts[0])
	}
}
func TestWebWatchAndDM(t *testing.T){
 now:=time.Now().Unix();cfg,e:=normalizeWatch(webWatchConfig{},"123",true,180,[]string{"https://www.instagram.com/p/B/","1"},now-100);if e!=nil||len(cfg.Posts)!=1{t.Fatal(cfg,e)}
 raw:=instagram.Object{"id":"456","sender_id":"789","username":"buyer","text":"DM me please","timestamp":strconv.FormatInt(now-50,10)}
 v:=webObservation("123","1",raw,now-100,now);if v==nil{t.Fatal("new comment not observed")};if webObservation("123","1",raw,now,now)!=nil{t.Fatal("old comment observed")}
 db,e:=store.Open(filepath.Join(t.TempDir(),"web.db"));if e!=nil{t.Fatal(e)};defer db.DB.Close();ctx:=context.Background();if e=db.Save(ctx,"123",0,0,"event","comment.received",v,"");e!=nil{t.Fatal(e)}
 client:=&webDMFixture{};for i:=0;i<2;i++{out,e:=sendObservedCommentDM(ctx,db,client,"123","456","Thanks");if e!=nil||out.State!="acknowledged"{t.Fatal(out,e)}};if client.calls!=1{t.Fatal("duplicate DM")};if _,e=sendObservedCommentDM(ctx,db,client,"999","456","Thanks");e==nil{t.Fatal("cross account DM")}
}
