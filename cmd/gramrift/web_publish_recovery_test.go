package main

import (
 "os"
 "path/filepath"
 "testing"
 "time"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func TestRecoverAcknowledgedPublishJournal(t *testing.T){
 dir:=t.TempDir();pending:=webPublishPending{"request_123","456","carousel",time.Now().UTC()}
 file:=filepath.Join(dir,"pending.json")
 if e:=atomicJSON(file,pending);e!=nil{t.Fatal(e)}
 receipt:=filepath.Join(dir,"receipt-request_123.json")
 r:=instagram.Object{"request_id":"request_123","account_id":"456","kind":"carousel","status":"acknowledged","media_id":"123_999"}
 if e:=atomicJSON(receipt,r);e!=nil{t.Fatal(e)}
 if ok,e:=recoverAcknowledgedPublish(dir,"456",pending);e!=nil||ok{t.Fatal(ok,e)}
 if _,e:=os.Stat(file);e!=nil{t.Fatal("unknown journal removed")}
 r["media_id"]="123_456";if e:=atomicJSON(receipt,r);e!=nil{t.Fatal(e)}
 if ok,e:=recoverAcknowledgedPublish(dir,"456",pending);e!=nil||!ok{t.Fatal(ok,e)}
 if _,e:=os.Stat(file);!os.IsNotExist(e){t.Fatal("acknowledged journal not removed",e)}
 if _,e:=os.Stat(receipt);e!=nil{t.Fatal("receipt removed",e)}
}
