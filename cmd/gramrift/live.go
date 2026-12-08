package main

import(
 "context"
 "net/http"
 "strconv"
 "time"
 "github.com/gorilla/websocket"
 "github.com/valentinohrynt/GramRift/internal/gateway"
 "github.com/valentinohrynt/GramRift/internal/store"
)
var liveUpgrade=websocket.Upgrader{HandshakeTimeout:5*time.Second}
func liveEvents(root context.Context,g *gateway.Gateway,s *store.Store)http.HandlerFunc{
 return func(w http.ResponseWriter,r *http.Request){
  account:=g.Account();if account==""{fail(w,409,"no active account");return}
  cursor,e:=s.LatestCursor(r.Context(),account);if e!=nil{fail(w,500,"event journal unavailable");return}
  if a:=r.URL.Query().Get("after");a!=""{cursor,e=strconv.ParseInt(a,10,64);if e!=nil||cursor<0{fail(w,400,"invalid event cursor");return}}
  c,e:=liveUpgrade.Upgrade(w,r,nil);if e!=nil{return};defer c.Close()
  c.SetReadLimit(1024);_ = c.SetReadDeadline(time.Now().Add(45*time.Second));c.SetPongHandler(func(string)error{return c.SetReadDeadline(time.Now().Add(45*time.Second))})
  done:=make(chan struct{});go func(){defer close(done);for{if _,_,e:=c.ReadMessage();e!=nil{return}}}()
  tick:=time.NewTicker(time.Second);defer tick.Stop()
  ping:=time.NewTicker(20*time.Second);defer ping.Stop()
  for{select{
  case <-root.Done():return
  case <-r.Context().Done():return
  case <-done:return
  case <-ping.C:
   if e=c.WriteControl(websocket.PingMessage,nil,time.Now().Add(5*time.Second));e!=nil{return}
  case <-tick.C:
   if g.Account()!=account{return}
   ctx,cancel:=context.WithTimeout(root,5*time.Second);events,e:=s.After(ctx,account,cursor);cancel();if e!=nil{return}
   for _,v:=range events{_ = c.SetWriteDeadline(time.Now().Add(5*time.Second));if e=c.WriteJSON(map[string]any{"cursor":strconv.FormatInt(v.Cursor,10),"event":v.Body});e!=nil{return};cursor=v.Cursor}
  }}
 }
}
