package main

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "time"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// One durable reservation per account and top-level media. Neither an HTTP
// response nor a bounded readback absence establishes successful deletion.
type ownedDeleteJournal struct {
 Account string `json:"account_id"`
 Media string `json:"media_pk"`
 Kind string `json:"kind"`
 At time.Time `json:"started_at"`
}
func ownedDeleteJournalPath(dir,account,id,kind string)(string,error){
 if !instagram.ValidThreadID(account)||!instagram.ValidSocialID(id)||(kind!="feed"&&kind!="carousel"&&kind!="reel"){return "",errors.New("invalid deletion target")}
 parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{return "",errors.New("wrong owner")}
 return filepath.Join(dir,"web-delete",account,parts[0]+".json"),nil
}
func beginOwnedDelete(dir,account,id,kind string)(string,error){
 path,e:=ownedDeleteJournalPath(dir,account,id,kind);if e!=nil{return "",e}
 if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return "",e}
 // O_EXCL also blocks independent processes attempting the same media.
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return "",e}
 v:=ownedDeleteJournal{account,strings.Split(id,"_")[0],kind,time.Now().UTC()}
 e=json.NewEncoder(f).Encode(v);if e==nil{e=f.Sync()};closeErr:=f.Close();if e==nil{e=closeErr}
 // Failed reservations remain fail-closed; no submission can follow.
 if e!=nil{return "",e};return path,nil
}
func validateOwnedDeleteJournal(path,account,id,kind string)error{
 f,e:=os.Open(path);if e!=nil{return e};defer f.Close()
 info,e:=f.Stat();if e!=nil||info.Size()>4096{return errors.New("invalid deletion journal")}
 var v ownedDeleteJournal
 if json.NewDecoder(f).Decode(&v)!=nil||v.Account!=account||v.Media!=strings.Split(id,"_")[0]||v.Kind!=kind{return errors.New("journal target mismatch")}
 return nil
}
