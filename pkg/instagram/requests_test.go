package instagram
import("testing";"context")
func TestReadReceiptPrecision(t *testing.T){
 raw,e:=Decode([]byte("{\"thread\":{\"last_seen_at\":{\"123\":{\"item_id\":9007199254740993,\"timestamp\":1234567890000000}}}}"));if e!=nil{t.Fatal(e)}
 v,e:=parseReceipts(raw);if e!=nil||Str(Obj(v["123"])["item_id"])!="9007199254740993"{t.Fatalf("%v %v",v,e)}
 if _,e=parseReceipts(Object{});e==nil{t.Fatal("missing receipt schema accepted")}
 c:=&Client{};if _,e=c.ReadReceipts(context.Background(),"../x");e==nil{t.Fatal("invalid path accepted")}
}
