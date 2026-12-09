package store
import("context";"testing";"path/filepath")
func TestSummarySnapshot(t *testing.T){ctx:=context.Background();s,e:=Open(filepath.Join(t.TempDir(),"db"));if e!=nil{t.Fatal(e)};defer s.DB.Close();if e=s.Save(ctx,"1",1,1,"id","message.received",map[string]any{"text":"synthetic"},"https://example.test");e!=nil{t.Fatal(e)};v,e:=s.Summary(ctx,"1",7);if e!=nil||v.Events!=1||v.Pending!=1{t.Fatal(v,e)};path,e:=s.Snapshot(ctx,t.TempDir());if e!=nil{t.Fatal(e)};copy,e:=Open(path);if e!=nil{t.Fatal(e)};defer copy.DB.Close();v,e=copy.Summary(ctx,"1",7);if e!=nil||v.Received!=1{t.Fatal(v,e)}}
