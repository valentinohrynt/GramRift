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
