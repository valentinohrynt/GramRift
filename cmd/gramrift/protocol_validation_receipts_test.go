package main

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestValidationPublicationReceipts(t *testing.T){
 root:=t.TempDir();dir:=filepath.Join(root,"web-publish","123");if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 save:=func(req,account,kind,status,id string){
  v:=instagram.Object{"request_id":req,"account_id":account,"kind":kind,"status":status,"media_id":id,"caption":"PRIVATE"}
  b,_:=json.Marshal(v);if e:=os.WriteFile(filepath.Join(dir,"receipt-"+req+".json"),b,0600);e!=nil{t.Fatal(e)}
 }
 save("valid_123","123","feed","acknowledged","456_123")
 save("wrong_123","999","feed","verified","555")
 save("story_123","123","story","verified","888")
 save("owner_123","123","reel","verified","444_999")
 rows:=validationPublicationReceipts(root,"123")
 if len(rows)!=1||rows[0]["media_id"]!="456"{t.Fatal(rows)}
 b,_:=json.Marshal(rows);if strings.Contains(string(b),"PRIVATE"){t.Fatal("private content exposed")}
 if len(validationPublicationReceipts(root,"999"))!=0{t.Fatal("cross-account receipts")}
}
