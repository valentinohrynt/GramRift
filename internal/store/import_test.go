package store
import("context";"testing";"path/filepath")
func TestImportHistoryNoReplay(t *testing.T){
 ctx:=context.Background();src,e:=Open(filepath.Join(t.TempDir(),"db"));if e!=nil{t.Fatal(e)};defer src.DB.Close()
 if e=src.Save(ctx,"1",55,1,"old","message.received",map[string]any{"text":"sample"},"https://example.test");e!=nil{t.Fatal(e)}
 snap,e:=src.Snapshot(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 dst,e:=Open(filepath.Join(t.TempDir(),"db"));if e!=nil{t.Fatal(e)};defer dst.DB.Close()
 n,e:=dst.ImportHistory(ctx,snap);if e!=nil||n!=1{t.Fatal(n,e)}
 sum,e:=dst.Summary(ctx,"1",7);if e!=nil||sum.Skipped!=1||sum.Pending!=0{t.Fatal(sum,e)}
 seq,_,e:=dst.Cursor(ctx,"1");if e!=nil||seq!=0{t.Fatal(seq,e)}
 if _,e=dst.Due(ctx);e==nil{t.Fatal("old delivery replayed")}
}
