package store
import("testing";"context";"path/filepath")
func TestRetryAndStream(t *testing.T){
 s,e:=Open(filepath.Join(t.TempDir(),"journal.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close();ctx:=context.Background()
 if e=s.Save(ctx,"1",1,1,"event1","message.received",map[string]string{"text":"hello"},"https://example.com");e!=nil{t.Fatal(e)}
 if _,e=s.DB.Exec("UPDATE webhook_deliveries SET dead=1,attempts=10 WHERE event_id='event1'");e!=nil{t.Fatal(e)}
 if e=s.RetryDead(ctx,"2","event1","https://example.com");e==nil{t.Fatal("cross account retry accepted")}
 if e=s.RetryDead(ctx,"1","event1","https://other.example");e==nil{t.Fatal("changed destination accepted")}
 if e=s.RetryDead(ctx,"1","event1","https://example.com");e!=nil{t.Fatal(e)}
 d,e:=s.Due(ctx);if e!=nil||d.Attempts!=0{t.Fatalf("retry: %v %v",d,e)}
 events,e:=s.After(ctx,"1",0);if e!=nil||len(events)!=1{t.Fatalf("events: %v %v",events,e)}
 events,e=s.After(ctx,"1",events[0].Cursor);if e!=nil||len(events)!=0{t.Fatal("replay cursor failed")}
}
