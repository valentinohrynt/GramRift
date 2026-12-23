package instagram

import (
 "bytes"
 "context"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "net/http"
 "net/url"
 "time"

 "github.com/gorilla/websocket"
)

// A bounded presence read for the other participant of an existing direct
// conversation. It never subscribes to arbitrary usernames or keeps a history.
// Contract: Mosaik's observed PresenceUnifiedJSON streamcontroller.
func presencePeer(thread Object,account string)(igid,fbid string,err error){
 if thread["is_group"]==true{return "","",fmt.Errorf("presence is available only in one-to-one chats")}
 users,ok:=thread["users"].([]any);if !ok{return "","",ErrDrift}
 for _,v:=range users{
  u:=Obj(v);id:=messageString(u["pk"],u["id"],u["pk_id"],u["igid"])
  if !ValidThreadID(id){return "","",ErrDrift};if id==account{continue}
  if igid!=""&&igid!=id{return "","",fmt.Errorf("presence requires one-to-one conversation")}
  igid=id;fbid=messageString(u["interop_messaging_user_fbid"],u["eimu_fbid"])
 }
 if !ValidThreadID(igid)||!ValidThreadID(fbid){return "","",fmt.Errorf("%w: confirmed peer identifiers unavailable",ErrDrift)}
 return igid,fbid,nil
}
func presenceData(stream,seq uint16,initial bool,value Object)Frame{
 payload:=[]byte{byte(seq),byte(seq>>8)|0x80}
 if initial{payload=append(payload,0x2c,0x18)}else{payload=append(payload,0x3c,0x16,0,0x18)}
 b:=[]byte(JSON(value));payload=binary.AppendUvarint(payload,uint64(len(b)));payload=append(payload,b...);payload=append(payload,0,0)
 return Frame{Kind:13,Stream:stream,Payload:payload}
}
func presenceJSON(b []byte)Object{
 // Frames carry a compact struct with a JSON binary field. Limit scanning.
 for i:=0;i<64&&len(b)>0;i++{
  j:=bytes.IndexByte(b,'{');if j<0{return nil}
  var v Object;d:=json.NewDecoder(bytes.NewReader(b[j:]));d.UseNumber();if d.Decode(&v)==nil&&v["presenceUpdates"]!=nil{return v};b=b[j+1:]
 };return nil
}
func decodePresence(raw Object,igid,fbid string)(Object,bool){
 rows,_:=raw["presenceUpdates"].([]any)
 for _,v:=range rows{
  p:=Obj(v);id:=Str(p["userId"]);if id!=igid&&id!=fbid{continue}
  out:=Object{"user_id":igid,"observed_at":time.Now().UTC().Format(time.RFC3339Nano),"source":"experimental_web"}
  switch Str(p["presenceStatus"]){case "1":out["online"]=true;case "0","2":out["online"]=false;default:out["online"]=nil}
  last:=Int(p["lastActiveTimeSeconds"]);if last>0&&last<=time.Now().Unix(){out["last_active_at"]=time.Unix(last,0).UTC().Format(time.RFC3339)}
  if out["online"]!=nil||out["last_active_at"]!=nil{return out,true}
 }
 return nil,false
}
func(c *Client) ThreadPresence(ctx context.Context,key string)(Object,error){
 if !ValidThreadID(key){return nil,fmt.Errorf("valid thread lookup key required")}
 account:=c.Session().AccountID;thread,e:=c.Thread(ctx,key,1);if e!=nil{return nil,e}
 igid,fbid,e:=presencePeer(thread,account);if e!=nil{return nil,e}
 c.mu.Lock();sess:=c.sessionLocked();app:=c.p.AppID;rate:=time.Now().Before(c.rateUntil);c.mu.Unlock()
 if rate{return nil,ErrRate};if !sess.Valid()||sess.AccountID!=account{return nil,ErrAuth}
 ctx,cancel:=context.WithTimeout(ctx,12*time.Second);defer cancel()
 q:=url.Values{"x-dgw-appid":{app},"x-dgw-appversion":{"0"},"x-dgw-authtype":{"6:0"},"x-dgw-version":{"5"},"x-dgw-uuid":{account},"x-dgw-tier":{"prod"},"x-dgw-deviceid":{sess.DeviceID},"x-dgw-app-stream-group":{"group1"}}
 h:=http.Header{"Origin":{Origin},"User-Agent":{sess.UserAgent}}
 r:=&http.Request{Header:h};for k,v:=range sess.Cookies{r.AddCookie(&http.Cookie{Name:k,Value:v})}
 ws,res,e:=egressWebsocketDialer(0).DialContext(ctx,"wss://gateway.instagram.com/ws/streamcontroller?"+q.Encode(),h)
 if e!=nil{if res!=nil{if res.Body!=nil{res.Body.Close()};if res.StatusCode==401||res.StatusCode==403{return nil,ErrAuth};if res.StatusCode==429{c.mu.Lock();c.rateUntil=time.Now().Add(5*time.Minute);c.mu.Unlock();return nil,ErrRate}};return nil,fmt.Errorf("presence stream connection failed")}
 defer ws.Close();stop:=context.AfterFunc(ctx,func(){ws.Close()});defer stop();ws.SetReadLimit(1<<20)
 write:=func(f Frame)error{ws.SetWriteDeadline(time.Now().Add(3*time.Second));return ws.WriteMessage(websocket.BinaryMessage,EncodeFrame(f))}
 const stream uint16=2
 header:=Object{"x-dgw-app-XRSS-method":"PresenceUnifiedJSON","x-dgw-app-xrs-body":"true","x-dgw-app-XRS-Accept-Ack":"RSAck","x-dgw-app-XRSS-http_referer":InboxURL}
 if e=write(Frame{Kind:15,Stream:stream,Payload:[]byte(JSON(header))});e!=nil{return nil,e}
 if e=write(presenceData(stream,0,true,Object{"appFamily":3,"pollingMode":1,"appId":app,"publishEncoding":2}));e!=nil{return nil,e}
 if e=write(presenceData(stream,1,false,Object{"payload":Object{"additionalContacts":Object{"additionalContacts":[]string{fbid}}}}));e!=nil{return nil,e}
 unknown:=Object{"user_id":igid,"online":nil,"source":"experimental_web","status":"unavailable"}
 for {
  _,b,e:=ws.ReadMessage();if e!=nil{if ctx.Err()!=nil{return unknown,nil};return nil,fmt.Errorf("presence stream ended without a confirmed response")}
  frames,e:=DecodeFrames(b);if e!=nil{return nil,ErrDrift}
  for _,f:=range frames{
   if f.Kind==9{if e=write(Frame{Kind:10});e!=nil{return nil,e};continue};if f.Stream!=stream{continue}
   if f.Kind==15{raw,e:=Decode(f.Payload);if e!=nil||Int(raw["code"])!=200{return nil,ErrRejected}}
   if f.Kind==14{return nil,ErrRejected}
   if f.Kind!=13||len(f.Payload)<2{continue}
   n:=binary.LittleEndian.Uint16(f.Payload[:2]);if n&0x8000!=0{if e=write(Frame{Kind:12,Stream:stream,Payload:[]byte{byte(n),byte((n&0x7fff)>>8)}});e!=nil{return nil,e}}
   if v,ok:=decodePresence(presenceJSON(f.Payload[2:]),igid,fbid);ok{return v,nil}
  }
 }
}
