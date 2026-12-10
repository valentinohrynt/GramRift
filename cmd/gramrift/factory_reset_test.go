package main

import (
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
)
func TestFactoryResetScopeAndRestart(t *testing.T){
 dir:=t.TempDir()
 for _,name:=range []string{"gateway.db","settings.json","session.enc","adaptive-123.json","capture-history-123-1796831260723.json","media-identity-123.json",".env","unrelated.txt"}{
  if e:=os.WriteFile(filepath.Join(dir,name),[]byte("fixture"),0600);e!=nil{t.Fatal(e)}
 }
 for _,name:=range []string{"profiles","browser-profile","backups","web-publish","web-delete"}{
  path:=filepath.Join(dir,name);if e:=os.Mkdir(path,0700);e!=nil{t.Fatal(e)};if e:=os.WriteFile(filepath.Join(path,"fixture"),[]byte("fixture"),0600);e!=nil{t.Fatal(e)}
 }
 if ok,e:=applyFactoryReset(dir);ok||e!=nil{t.Fatal(ok,e)}
 var pending atomic.Bool;stopped:=false
 handler:=factoryResetHandler(dir,&pending,func(){stopped=true},func(r *http.Request)bool{return r.Header.Get("Authorization")=="admin"})
 for _,tc:=range []struct{auth,body string;code int}{{"","{\"confirmation\":\"RESET ALL\"}",403},{"admin","{\"confirmation\":\"wrong\"}",400},{"admin","{\"confirmation\":\"RESET ALL\"}",202}}{
  req:=httptest.NewRequest(http.MethodPost,"http://127.0.0.1/app/settings/factory-reset",strings.NewReader(tc.body));req.Header.Set("Authorization",tc.auth);w:=httptest.NewRecorder();handler(w,req);if w.Code!=tc.code{t.Fatal(w.Code,w.Body.String())}
 }
 if !stopped||!pending.Load(){t.Fatal("shutdown not requested")}
 if _,e:=os.Stat(filepath.Join(dir,"gateway.db"));e!=nil{t.Fatal("data removed while running")}
 if ok,e:=applyFactoryReset(dir);!ok||e!=nil{t.Fatal(ok,e)}
 entries,e:=os.ReadDir(dir);if e!=nil{t.Fatal(e)}
 if len(entries)!=2||entries[0].Name()!=".env"||entries[1].Name()!="unrelated.txt"{t.Fatal(entries)}
 if ok,e:=applyFactoryReset(dir);ok||e!=nil{t.Fatal(ok,e)}
}
func TestDataDirectoryLockExclusive(t *testing.T){
 dir:=t.TempDir();a,e:=lockDataDirectory(dir);if e!=nil{t.Fatal(e)}
 if b,e:=lockDataDirectory(dir);e==nil{b.Close();a.Close();t.Fatal("second instance acquired lock")}
 a.Close();b,e:=lockDataDirectory(dir);if e!=nil{t.Fatal(e)};b.Close()
}
func TestFactoryResetInvalidMarkerFailsClosed(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,"gateway.db");if e:=os.WriteFile(p,[]byte("fixture"),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(dir,resetMarker),[]byte("{}"),0600);e!=nil{t.Fatal(e)}
 if ok,e:=applyFactoryReset(dir);ok||e==nil{t.Fatal(ok,e)}
 if _,e:=os.Stat(p);e!=nil{t.Fatal("unexpected deletion")}
}
