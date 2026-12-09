package store
import("context";"path/filepath";"testing")
func TestObservedMessage(t *testing.T){
 ctx:=context.Background();s,e:=Open(filepath.Join(t.TempDir(),"events.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close()
 if e=s.Save(ctx,"a",0,0,"a:message.received:x","message.received",map[string]string{"message_id":"x","item_id":"alternate"},"");e!=nil{t.Fatal(e)}
 for _,tc:=range []struct{account,id string;want bool}{{"a","x",true},{"a","alternate",true},{"b","x",false},{"a","missing",false}}{got,e:=s.ObservedMessage(ctx,tc.account,tc.id);if e!=nil||got!=tc.want{t.Fatalf("%+v: %v %v",tc,got,e)}}
}
