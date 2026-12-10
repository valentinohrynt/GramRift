package main

import (
 "errors"
 "os"
 "testing"
)
func TestOwnedDeleteJournalPreventsDuplicateAfterRestart(t *testing.T){
 dir:=t.TempDir();p,e:=beginOwnedDelete(dir,"456","123_456","carousel");if e!=nil{t.Fatal(e)}
 if _,e=beginOwnedDelete(dir,"456","123","feed");!errors.Is(e,os.ErrExist){t.Fatal("duplicate reservation allowed",e)}
 if e=validateOwnedDeleteJournal(p,"456","123","carousel");e!=nil{t.Fatal(e)}
 if e=validateOwnedDeleteJournal(p,"456","123","reel");e==nil{t.Fatal("kind mismatch")}
 if _,e=beginOwnedDelete(dir,"999","123_456","carousel");e==nil{t.Fatal("owner mismatch")}
 if _,e=beginOwnedDelete(dir,"999","123","carousel");e!=nil{t.Fatal("account isolation",e)}
 if e=os.Remove(p);e!=nil{t.Fatal(e)}
 if _,e=beginOwnedDelete(dir,"456","123_456","carousel");e!=nil{t.Fatal(e)}
}
