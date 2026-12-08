package store
import("context";"testing";"path/filepath")
func TestCrossTransportAlias(t *testing.T){
 ctx:=context.Background();s,e:=Open(filepath.Join(t.TempDir(),"db"));if e!=nil{t.Fatal(e)};defer s.DB.Close()
 for _,tc:=range []struct{id string;data map[string]any;seq int64}{{"dgw",map[string]any{"message_id":"mid.123","item_id":"123"},1},{"iris",map[string]any{"message_id":"123"},2},{"different",map[string]any{"message_id":"mid.124"},3}}{if e=s.Save(ctx,"a",tc.seq,0,tc.id,"message.received",tc.data,"https://example.test");e!=nil{t.Fatal(e)}}
 var count int;if e=s.DB.QueryRow("SELECT COUNT(*) FROM events").Scan(&count);e!=nil||count!=2{t.Fatalf("expected two unique events: %d %v",count,e)}
 seq,_,e:=s.Cursor(ctx,"a");if e!=nil||seq!=3{t.Fatalf("cursor %d %v",seq,e)}
}
