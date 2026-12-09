package store
import("testing";"context";"path/filepath")
func TestDedupeAndCursor(t *testing.T){
 s,e:=Open(filepath.Join(t.TempDir(),"test.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close();ctx:=context.Background()
 for i:=0;i<2;i++{if e=s.Save(ctx,"a",10,100,"a:message:1","message.received",map[string]string{"text":"test"},"https://example.com");e!=nil{t.Fatal(e)}}
 ev,e:=s.Recent(ctx,"a");if e!=nil||len(ev)!=1{t.Fatalf("events %v %v",ev,e)}
 seq,_,e:=s.Cursor(ctx,"a");if e!=nil||seq!=10{t.Fatalf("cursor %v %v",seq,e)}
 d,e:=s.Due(ctx);if e!=nil{t.Fatal(e)};if e=s.Complete(ctx,d,true);e!=nil{t.Fatal(e)}
 if _,e=s.Due(ctx);e==nil{t.Fatal("delivered event selected again")}
}

func TestCrossTransportAliasBridge(t *testing.T){
 path:=filepath.Join(t.TempDir(),"aliases.db");ctx:=context.Background()
 s,e:=Open(path);if e!=nil{t.Fatal(e)}
 save:=func(account,id string,seq int64,data map[string]any){t.Helper();if e=s.Save(ctx,account,seq,100,id,"message.received",data,"https://example.com");e!=nil{t.Fatal(e)}}
 save("a","event-a",1,map[string]any{"message_id":"mid.a"})
 save("a","event-b",2,map[string]any{"message_id":"mid.a","item_id":"123"})
 if e=s.DB.Close();e!=nil{t.Fatal(e)}
 s,e=Open(path);if e!=nil{t.Fatal(e)};defer s.DB.Close()
 save("a","event-c",3,map[string]any{"item_id":"123"})
 save("b","event-d",1,map[string]any{"item_id":"123"})
 for _,a:=range []string{"a","b"}{ev,e:=s.Recent(ctx,a);if e!=nil||len(ev)!=1{t.Fatal(a,ev,e)}}
 seq,_,e:=s.Cursor(ctx,"a");if e!=nil||seq!=3{t.Fatal(seq,e)}
 var deliveries int;if e=s.DB.QueryRow("SELECT COUNT(*) FROM webhook_deliveries").Scan(&deliveries);e!=nil||deliveries!=2{t.Fatal(deliveries,e)}
}

func TestScopedTransportContext(t *testing.T){
 s,e:=Open(filepath.Join(t.TempDir(),"contexts.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close();ctx:=context.Background()
 save:=func(id,mid,thread,sender string,seq int64){t.Helper();if e=s.Save(ctx,"a",seq,100,id,"message.received",map[string]any{"message_id":mid,"thread_fbid":thread,"sender_id":sender,"client_context":"same-context"},"https://example.com");e!=nil{t.Fatal(e)}}
 save("ev1","mid.a","123","456",1);save("ev2","mid.b","123","456",2);save("ev3","mid.c","124","456",3);save("ev4","mid.d","123","457",4)
 rows,e:=s.Recent(ctx,"a");if e!=nil||len(rows)!=3{t.Fatal(rows,e)}
}
