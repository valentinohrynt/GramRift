package instagram

import "testing"

func TestMediaIdentityIndexAccountScopeAndExactCode(t *testing.T){
 dir:=t.TempDir();idx:=openMediaIdentityIndex(dir,"456")
 code:="Dabcdefghijklmnopqrstuvwxyz0123456789"
 rows:=[]any{Object{"pk":"123","id":"123_456","code":code,"user":Object{"pk":"456"}},Object{"pk":"124","code":"B","user":Object{"pk":"999"}}}
 if e:=idx.remember(rows);e!=nil{t.Fatal(e)}
 reopened:=openMediaIdentityIndex(dir,"456");m,ok:=reopened.lookup("123");if !ok||m.Code!=code{t.Fatal(m,ok)}
 if _,ok=reopened.lookup("124");ok{t.Fatal("foreign media persisted")}
 if _,ok=openMediaIdentityIndex(dir,"999").lookup("123");ok{t.Fatal("cross-account hint")}
 if s,e:=SocialPostCode(Origin+"/p/"+code+"/?igsh=fixture");e!=nil||s!=code{t.Fatal(s,e)}
 for _,bad:=range []string{"https://evil.example/p/"+code,Origin+"/share/p/"+code,Origin+"/p/a%2Fb/"}{if _,e:=SocialPostCode(bad);e==nil{t.Fatal("invalid link",bad)}}
 raw:=Object{"data":Object{"xdt_api__v1__media__shortcode__web_info":Object{"items":rows}}}
 if _,e:=decodePostWeb(raw,"",code);e!=nil{t.Fatal(e)}
 if _,e:=decodePostWeb(raw,"",code+"x");e==nil{t.Fatal("unmatched token")}
}
