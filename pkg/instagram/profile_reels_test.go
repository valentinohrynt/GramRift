package instagram

import "testing"
func TestDedicatedReelIdentityAndCursor(t *testing.T){
 m:=Object{"pk":"123","id":"123_456","code":"Dabcdefghijklmnopqrstuvwxyz0123456789","media_type":2,"user":Object{"pk":"456","username":"fixture"}}
 raw:=Object{"data":Object{"xdt_api__v1__clips__user__connection_v2":Object{"edges":[]any{Object{"node":Object{"media":m}}},"page_info":Object{"has_next_page":true,"end_cursor":"next"}}}}
 out,e:=decodeProfileReels(raw,"fixture","456","");if e!=nil||out["next_max_id"]!="next"{t.Fatal(out,e)}
 rows:=out["items"].([]any);id,e:=mediaIdentity(Obj(rows[0]));if e!=nil||id.Kind!="reel"||id.PK!="123"{t.Fatal(id,e)}
 if m["product_type"]!=nil{t.Fatal("source object mutated")}
 for _,owner:=range []string{"999"}{if _,e=decodeProfileReels(raw,"fixture",owner,"");e==nil{t.Fatal("wrong owner")}}
 if _,e=decodeProfileReels(raw,"fixture","456","next");e==nil{t.Fatal("repeated cursor")}
 if _,e=decodeProfileReels(Object{"data":Object{}},"fixture","456","");e==nil{t.Fatal("unknown connection")}
}
