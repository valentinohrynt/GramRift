package main

import (
 "os"
 "path/filepath"
 "testing"
 "time"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestScheduledPublishJournal(t *testing.T){
 p:=&runtimeProfile{dir:t.TempDir()}
 j:=webScheduledPublish{RequestID:"request-123",AccountID:"123",Kind:"feed",Due:time.Now().Add(time.Hour),State:"queued",Assets:[]instagram.PublishPhotoAsset{{Name:"photo.jpg",Data:[]byte("fixture")}}}
 if e:=queueWebPublish(p,j);e!=nil{t.Fatal(e)}
 if e:=queueWebPublish(p,j);e==nil{t.Fatal("duplicate request accepted")}
 jobs,e:=listWebJobs(p,"123");if e!=nil||len(jobs)!=1||jobs[0].State!="queued"||len(jobs[0].Assets)!=0{t.Fatal(jobs,e)}
 if other,e:=listWebJobs(p,"456");e!=nil||len(other)!=0{t.Fatal(other,e)}
 path:=webSchedulePath(p,"123",j.RequestID)
 stored,e:=readWebJob(path);if e!=nil||string(stored.Assets[0].Data)!="fixture"{t.Fatal(e)}
 if e=finishWebJob(path,stored,"cancelled",nil);e!=nil{t.Fatal(e)}
 stored,e=readWebJob(path);if e!=nil||stored.State!="cancelled"||len(stored.Assets)!=0{t.Fatal(stored,e)}
 if e=queueWebPublish(p,j);e==nil{t.Fatal("cancelled request ID reused")}
 j.RequestID="request-456"
 if e=atomicJSON(filepath.Join(webScheduleDir(p,"123"),"receipt-"+j.RequestID+".json"),instagram.Object{"status":"acknowledged"});e!=nil{t.Fatal(e)}
 if e=queueWebPublish(p,j);e==nil{t.Fatal("acknowledged request ID reused")}
 if e=os.WriteFile(filepath.Join(webScheduleDir(p,"123"),"schedule-broken.json"),[]byte("invalid"),0600);e!=nil{t.Fatal(e)}
 if _,e=listWebJobs(p,"123");e==nil{t.Fatal("invalid journal silently ignored")}
}
