package store
import("context";"testing";"path/filepath")
func TestWebhookFanout(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"db");s,e:=Open(path);if e!=nil{t.Fatal(e)}
 const a="https://a.example/webhook";const b="https://b.example/webhook";const c="https://c.example/webhook"
 if e=s.Save(ctx,"1",1,1,"m1","message.received",map[string]string{"text":"test"},a+"\n"+b+","+a);e!=nil{t.Fatal(e)}
 if e=s.Save(ctx,"1",1,1,"m1","message.received",nil,c);e!=nil{t.Fatal(e)}
 first,e:=s.Due(ctx);if e!=nil||first.Target!=a{t.Fatalf("first: %v %v",first,e)}
 if e=s.Complete(ctx,first,false);e!=nil{t.Fatal(e)}
 second,e:=s.Due(ctx);if e!=nil||second.Target!=b{t.Fatalf("other destination blocked: %v %v",second,e)}
 if e=s.Complete(ctx,second,true);e!=nil{t.Fatal(e)}
 if _,e=s.Due(ctx);e==nil{t.Fatal("duplicate or newly added destination queued")}
 if e=s.DB.Close();e!=nil{t.Fatal(e)};s,e=Open(path);if e!=nil{t.Fatal(e)};defer s.DB.Close()
 var n int;if e=s.DB.QueryRow("SELECT COUNT(*) FROM webhook_deliveries").Scan(&n);e!=nil||n!=2{t.Fatalf("migration duplicate: %d %v",n,e)}
 events,e:=s.Recent(ctx,"1");if e!=nil||len(events)!=1{t.Fatalf("journal: %v %v",events,e)}
}
func TestLegacyDeliveryMigration(t *testing.T){
 path:=filepath.Join(t.TempDir(),"db");s,e:=Open(path);if e!=nil{t.Fatal(e)}
 if _,e=s.DB.Exec("INSERT INTO events(id,account,kind,created,body,target,next,attempts,delivered) VALUES('legacy','1','message.received',1,'{}','https://a.example',0,2,1)");e!=nil{t.Fatal(e)}
 s.DB.Close();s,e=Open(path);if e!=nil{t.Fatal(e)};defer s.DB.Close()
 var n,delivered int;if e=s.DB.QueryRow("SELECT attempts,delivered FROM webhook_deliveries WHERE event_id='legacy'").Scan(&n,&delivered);e!=nil||n!=2||delivered!=1{t.Fatalf("legacy status lost: %d %d %v",n,delivered,e)}
}
