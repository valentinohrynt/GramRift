package main
import("testing";"net/http";"net/http/httptest")
func TestOperatorRestriction(t *testing.T){
 s,e:=openOperators(t.TempDir());if e!=nil{t.Fatal(e)}
 a,password,e:=s.create("Example","viewer","default");if e!=nil||a.Hash!=""{t.Fatal(e)}
 dispatch:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if v,ok:=requestOperator(r);!ok||v.Profile!="default"{t.Error("missing scope")};w.WriteHeader(204)})
 admin:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(401)})
 handler:=s.middleware(dispatch,admin,nil)
 for _,tc:=range []struct{method,path,profile string;code int}{{"GET","/","",204},{"GET","/app/access","other",204},{"GET","/chats","",204},{"GET","/chats","other",403},{"POST","/send/message","",403},{"GET","/app/settings","",403},{"GET","/app/maintenance/backups","",403},{"POST","/app/operators","",403}}{
 r:=httptest.NewRequest(tc.method,tc.path,nil);r.SetBasicAuth(a.Username,password);r.Header.Set("X-GramRift-Profile",tc.profile);w:=httptest.NewRecorder();handler.ServeHTTP(w,r);if w.Code!=tc.code{t.Fatal(tc,w.Code)}}
 if e=s.revoke(a.Username);e!=nil{t.Fatal(e)};r:=httptest.NewRequest("GET","/chats",nil);r.SetBasicAuth(a.Username,password);if _,ok:=s.match(r);ok{t.Fatal("revoked login accepted")}
}
