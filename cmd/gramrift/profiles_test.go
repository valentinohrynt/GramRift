package main
import("context";"testing";"path/filepath";"github.com/valentinohrynt/GramRift/internal/gateway";"github.com/valentinohrynt/GramRift/internal/store")
func TestProfileIsolation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel();dir:=t.TempDir()
 m,e:=OpenSettings(dir,Settings{Host:"127.0.0.1",Port:18743,Auth:"admin:admin",UIEnabled:true});if e!=nil{t.Fatal(e)}
 s,e:=store.Open(filepath.Join(dir,"gateway.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close()
 g:=gateway.New(ctx,dir,"","",s);p,e:=openProfiles(ctx,dir,m,g,s);if e!=nil{t.Fatal(e)}
 a,e:=p.create("First");if e!=nil{t.Fatal(e)};defer a.s.DB.Close()
 b,e:=p.create("Second");if e!=nil{t.Fatal(e)};defer b.s.DB.Close()
 if a.dir==b.dir||a.g==b.g||a.s==b.s||p.lookup("unknown")!=nil{t.Fatal("profile isolation failed")}
 if e=a.s.Save(ctx,"synthetic",1,1,"event","message.received",map[string]string{"text":"test"},"");e!=nil{t.Fatal(e)}
 rows,e:=b.s.Recent(ctx,"synthetic");if e!=nil||len(rows)!=0{t.Fatal("event leaked across profiles")}
 if len(p.list())!=3{t.Fatal("profile list incomplete")}
 cancel()
}
