package instagram

import "testing"

func TestMediaIdentityObservedCode(t *testing.T){
 code:="Dabcdefghijklmnopqrstuvwxyz0123456789"
 raw:=Object{"pk":"123","id":"123_456","code":code,"user":Object{"pk":"456"},"media_type":8}
 m,e:=mediaIdentity(raw);if e!=nil||m.PK!="123"||m.ID!="123_456"||m.Code!=code||m.Kind!="carousel"||m.permalink()!=Origin+"/p/"+code+"/"{t.Fatal(m,e)}
 target:=m.target();if target.ID!="123"||target.Code!=code{t.Fatal(target)}
 for _,bad:=range []Object{
  {"pk":"123","id":"124_456","user":Object{"pk":"456"}},
  {"pk":"123","id":"123_999","user":Object{"pk":"456"}},
  {"pk":"123","user":Object{"pk":"456"},"owner":Object{"pk":"999"}},
  {"pk":"123","code":"B","shortcode":"C","user":Object{"pk":"456"}},
 }{if _,e=mediaIdentity(bad);e==nil{t.Fatal("accepted conflicting identity",bad)}}
 u,e:=captureNavigation("feed-delete",[]string{Origin+"/p/"+code+"/"});if e!=nil||u!=Origin+"/p/"+code+"/"{t.Fatal(u,e)}
}
