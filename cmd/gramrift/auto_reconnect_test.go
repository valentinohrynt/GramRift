package main
import("context";"os";"path/filepath";"testing";"time";"github.com/valentinohrynt/GramRift/internal/gateway";"github.com/valentinohrynt/GramRift/internal/store")
func TestAutoReconnectFailedState(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 dir:=t.TempDir()
 if e:=os.WriteFile(filepath.Join(dir,"session.key"),make([]byte,32),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,"session.enc"),[]byte("corrupt"),0600);e!=nil{t.Fatal(e)}
 m,e:=OpenSettings(dir,Settings{Host:"127.0.0.1",Port:18743,Auth:"admin:admin",UIEnabled:true,AutoReconnect:true});if e!=nil{t.Fatal(e)}
 s,e:=store.Open(filepath.Join(dir,"gateway.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close()
 g:=gateway.New(ctx,dir,"","",s)
 wait:=func(state string){deadline:=time.Now().Add(2*time.Second);for{st:=g.Status();if st["state"]==state&&st["active"]==false{return};if time.Now().After(deadline){t.Fatalf("state not reached: %v",st)};time.Sleep(5*time.Millisecond)}}
 if e=g.Start(false);e!=nil{t.Fatal(e)};wait("FAILED")
 o,e:=openOperations(dir);if e!=nil{t.Fatal(e)}
 v:=&runtimeProfile{id:"default",dir:dir,g:g,s:s}
 p:=&profileManager{settings:m,profiles:map[string]*runtimeProfile{"default":v}}
 other:=&runtimeProfile{id:"other",config:profileConfig{AutoReconnect:false}}
 if p.autoReconnectEnabled("other",other){t.Fatal("profile setting ignored")}
 other.config.AutoReconnect=true
 if !p.autoReconnectEnabled("other",other){t.Fatal("profile setting ignored")}
 o.autoReconnect(p,"default",v,"FAILED",false)
 if len(o.recent())!=1||o.recent()[0].Event!="session_reconnect"{t.Fatal("FAILED state was not retried")}
 wait("FAILED")
 off:=&profileManager{settings:&SettingsManager{value:Settings{AutoReconnect:false}},profiles:map[string]*runtimeProfile{"default":v}}
 o.autoReconnect(off,"default",v,"FAILED",false)
 if len(o.recent())!=1{t.Fatal("disabled auto reconnect was ignored")}
 o.autoReconnect(p,"default",v,"CONNECTED",false)
 if len(o.recent())!=1{t.Fatal("connected state was retried")}
}
