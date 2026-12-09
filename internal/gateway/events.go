package gateway

import (
 "crypto/sha256"
 "encoding/hex"
 "strconv"
 "strings"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func first(values ...any)string{for _,v:=range values{if s:=instagram.Str(v);s!=""{return s}};return ""}
func derivedID(account,event,transport string,seq int64,ordinal int,p instagram.Object)string{
 sum:=sha256.Sum256([]byte(instagram.JSON(p)))
 return account+":"+event+":"+transport+":"+strconv.FormatInt(seq,10)+":"+strconv.Itoa(ordinal)+":"+hex.EncodeToString(sum[:12])
}
func extendedDGW(d instagram.Object)(string,instagram.Object){
 kind:=instagram.Str(d["__typename"]);thread:=first(d["thread_fbid"]);if thread==""{return "",nil}
 p:=instagram.Object{"thread_fbid":thread,"source":"dgw"}
 switch kind{
 case "SlideUQPPCreateReaction","SlideUQPPDeleteReaction":
  r:=instagram.Obj(d["reaction"]);id:=first(d["message_id"],r["message_id"]);if id==""{return "",nil}
  p["message_id"]=id;p["sender_id"]=first(r["sender_fbid"]);p["emoji"]=first(r["reaction"],r["emoji"]);p["removed"]=kind=="SlideUQPPDeleteReaction";p["timestamp_ms"]=instagram.Int(r["reaction_timestamp_ms"]);return "message.reaction",p
 case "SlideUQPPIGMarkThreadUnread":
  p["marked_unread"]=true;return "message.unread",p
 case "SlideUQPPMarkRead":
  p["message_id"]=first(d["message_id"]);p["sender_id"]=first(d["user_igid"],d["sender_fbid"]);p["timestamp_ms"]=instagram.Int(d["read_timestamp_ms"]);return "message.read",p
 }
 return "",nil
}
func extendedIris(op instagram.Object)(string,instagram.Object){
 path:=strings.Split(strings.Trim(instagram.Str(op["path"]),"/"),"/")
 if len(path)<4||path[0]!="direct_v2"||path[1]!="threads"||!instagram.ValidThreadID(path[2]){return "",nil}
 v:=instagram.Obj(op["value"]);if v==nil{if s:=instagram.Str(op["value"]);strings.HasPrefix(s,"{"){v,_=instagram.Decode([]byte(s))}}
 p:=instagram.Object{"thread_fbid":path[2],"source":"iris"}
 switch path[3]{
 case "last_seen_at":
  if len(path)!=5||!instagram.ValidThreadID(path[4])||v==nil{return "",nil};id:=first(v["item_id"]);if id==""{return "",nil}
  p["message_id"]=id;p["item_id"]=id;p["sender_id"]=path[4];p["timestamp"]=first(v["timestamp"]);return "message.read",p
 case "activity_indicator":
  if v==nil{return "",nil};state:=first(v["activity_status"]);active:=false
  switch x:=v["activity_status"].(type){case bool:active=x;default:if state!="0"&&state!="1"{return "",nil};active=state=="1"}
  p["active"]=active;p["sender_id"]=first(v["user_id"],v["sender_id"]);return "chat.typing",p
 case "items":
  if len(path)<5{return "",nil};p["message_id"]=path[4];p["item_id"]=path[4]
  if len(path)>=6&&path[5]=="reactions"{
   // Individual actor reaction patches only, not aggregate reaction arrays.
   actor:=first(v["sender_id"],v["user_id"]);if actor==""&&len(path)==7&&instagram.ValidThreadID(path[6]){actor=path[6]};if actor==""{return "",nil}
   emoji:=first(v["emoji"]);removed:=instagram.Str(op["op"])=="remove";if !removed&&emoji==""{return "",nil}
   p["sender_id"]=actor;p["emoji"]=emoji;p["removed"]=removed;return "message.reaction",p
  }
  if len(path)==6&&path[5]=="text"&&instagram.Str(op["op"])=="replace"{if text,ok:=op["value"].(string);ok{p["text"]=text;return "message.edited",p}}
 }
 return "",nil
}
