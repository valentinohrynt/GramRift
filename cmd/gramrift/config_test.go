package main
import("testing";"net/http";"net/http/httptest")
func TestBasicAuth(t *testing.T){
 a,e:=parseAuth("admin:admin,other:pass");if e!=nil{t.Fatal(e)}
 h:=basicMiddleware(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)}),a)
 for _,tc:=range []struct{user,pass,origin,path string;want int}{
  {"","","","/",401},{"admin","bad","","/app/status",401},{"admin","admin","","/",204},{"other","pass","http://localhost:18743","/app/login",204},{"admin","admin","http://evil.example","/app/login",403},{"","","","/health",204},
 }{
  r:=httptest.NewRequest("POST","http://localhost:18743"+tc.path,nil)
  if tc.user!=""{r.SetBasicAuth(tc.user,tc.pass)};if tc.origin!=""{r.Header.Set("Origin",tc.origin)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=tc.want{t.Fatalf("%+v: got %d",tc,w.Code)}
  if tc.want==401&&w.Header().Get("WWW-Authenticate")==""{t.Fatal("missing browser challenge")}
 }
}
