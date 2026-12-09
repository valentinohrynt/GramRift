package main

import (
 "net/http"
 "strconv"
 "encoding/json"
 "github.com/valentinohrynt/GramRift/internal/store"
)

// Cursor feed is local journal I/O only, never a new upstream Instagram call.
// Every request passes normal profile-scoped authentication and revocation.
func eventFeed(w http.ResponseWriter,r *http.Request,s *store.Store,account string){
 if account==""{fail(w,409,"no active account");return}
 latest,e:=s.LatestCursor(r.Context(),account);if e!=nil{fail(w,500,"event journal unavailable");return}
 cursor:=latest
 reset:=false
 events:=[]map[string]any{}
 if after:=r.URL.Query().Get("after");after!=""{
  cursor,e=strconv.ParseInt(after,10,64);if e!=nil||cursor<0{fail(w,400,"invalid event cursor");return}
  if cursor>latest{cursor=latest;reset=true}else{
   rows,e:=s.After(r.Context(),account,cursor);if e!=nil{fail(w,500,"event journal unavailable");return}
   for _,v:=range rows{events=append(events,map[string]any{"cursor":strconv.FormatInt(v.Cursor,10),"event":json.RawMessage(v.Body)});cursor=v.Cursor}
  }
 }
 write(w,200,map[string]any{"account_id":account,"cursor":strconv.FormatInt(cursor,10),"events":events,"reset":reset})
}
