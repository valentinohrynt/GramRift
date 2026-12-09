package main
import("testing";"net/http";"net/http/httptest";"strings")
func TestKeyScope(t *testing.T){
 k,e:=openKeys(t.TempDir());if e!=nil{t.Fatal(e)}
 a,token,e:=k.create("test","default","read");if e!=nil||len(token)!=67||a.Hash!=""{t.Fatal(e)}
 handler:=k.middleware(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Header.Get("X-GramRift-Profile")!="default"{t.Error("profile not enforced")};w.WriteHeader(204)}),nil)
 for _,tc:=range []struct{method,path,profile string;status int}{{"GET","/chats","",204},{"POST","/send/message","",403},{"GET","/app/keys","",403},{"GET","/chats","other",403},{"GET","/app/backup/database","",403}}{
  r:=httptest.NewRequest(tc.method,tc.path,nil);r.Header.Set("Authorization","Bearer "+token);r.Header.Set("X-GramRift-Profile",tc.profile);w:=httptest.NewRecorder();handler.ServeHTTP(w,r);if w.Code!=tc.status{t.Fatal(tc,w.Code)}
 }
 if e=k.revoke(a.ID);e!=nil{t.Fatal(e)};if _,ok:=k.match(token);ok{t.Fatal("revoked token accepted")}
}
func TestOpsValidation(t *testing.T){o,e:=openOperations(t.TempDir());if e!=nil{t.Fatal(e)};if e=o.update(opsConfig{HealthMinutes:1,LogHours:24});e==nil{t.Fatal("too frequent health check accepted")};o.record("default","session_state","CONNECTED");if len(o.recent())!=1||strings.Contains(o.recent()[0].Event,"secret"){t.Fatal("audit")}}

func TestAuditCheckpoint(t *testing.T){dir:=t.TempDir();o,e:=openOperations(dir);if e!=nil{t.Fatal(e)};o.record("default","session_state","CONNECTED");o.flush();reopened,e:=openOperations(dir);if e!=nil||len(reopened.recent())!=1{t.Fatal(e)};size,_:=reopened.storageUsage();if size<=0{t.Fatal("missing data usage")}}
