package main

import (
 "encoding/json"
 "io"
 "os"
 "path/filepath"
 "sort"
 "strings"

 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

// Local publication acknowledgements only. Do not expose caption, session
// data or arbitrary file contents. Live semantic validation is still required.
func validationPublicationReceipts(dir,account string)[]instagram.Object{return publicationReceiptList(dir,account,false)}
func publicationReceiptList(dir,account string,includeStories bool)[]instagram.Object{
 out:=[]instagram.Object{}
 if !instagram.ValidThreadID(account){return out}
 dir=filepath.Join(dir,"web-publish",account)
 entries,e:=os.ReadDir(dir);if e!=nil{return out}
 type entry struct{ name string; at int64 }
 candidates:=[]entry{}
 for _,f:=range entries{
  name:=f.Name()
  if !strings.HasPrefix(name,"receipt-")||!strings.HasSuffix(name,".json")||!f.Type().IsRegular(){continue}
  id:=strings.TrimSuffix(strings.TrimPrefix(name,"receipt-"),".json")
  if !webPublishRequestID.MatchString(id){continue}
  info,e:=f.Info();if e!=nil||!info.Mode().IsRegular()||info.Size()>65536{continue}
  candidates=append(candidates,entry{name,info.ModTime().UnixNano()})
 }
 sort.Slice(candidates,func(i,j int)bool{return candidates[i].at>candidates[j].at})
 seen:=map[string]bool{}
 for _,f:=range candidates[:min(100,len(candidates))]{
  path:=filepath.Join(dir,f.name)
  file,e:=os.Open(path);if e!=nil{continue}
  info,e:=file.Stat();if e!=nil||!info.Mode().IsRegular()||info.Size()>65536{file.Close();continue}
  var r instagram.Object
  e=json.NewDecoder(io.LimitReader(file,65537)).Decode(&r);file.Close()
  if e!=nil||instagram.Str(r["account_id"])!=account||instagram.Str(r["request_id"])!=strings.TrimSuffix(strings.TrimPrefix(f.name,"receipt-"),".json"){continue}
  kind,status,id:=instagram.Str(r["kind"]),instagram.Str(r["status"]),instagram.Str(r["media_id"])
  if kind!="feed"&&kind!="carousel"&&kind!="reel"&&!(includeStories&&(kind=="story"||kind=="story-video")){continue}
  if status!="acknowledged"&&status!="verified"{continue}
  if !instagram.ValidSocialID(id){continue}
  parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{continue}
  if !instagram.ValidThreadID(parts[0])||seen[parts[0]]{continue}
  seen[parts[0]]=true
  out=append(out,instagram.Object{"media_id":parts[0],"kind":kind,"at":info.ModTime().UTC(),"request_id":instagram.Str(r["request_id"]),"status":status})
  if len(out)>=20{break}
 }
 return out
}
