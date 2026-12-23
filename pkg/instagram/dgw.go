package instagram

import (
 "context"
 "encoding/base64"
 "encoding/binary"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"
 "time"
 "github.com/gorilla/websocket"
)

type Frame struct {Kind byte;Stream uint16;Payload []byte}
func EncodeFrame(f Frame) []byte {
 if f.Kind==2||f.Kind==9||f.Kind==10{return []byte{f.Kind}}
 n:=len(f.Payload);b:=make([]byte,6+n);b[0]=f.Kind;binary.LittleEndian.PutUint16(b[1:3],f.Stream);b[3]=byte(n);b[4]=byte(n>>8);b[5]=byte(n>>16);copy(b[6:],f.Payload);return b
}
func DecodeFrames(b []byte)([]Frame,error){
 var fs []Frame
 for len(b)>0 {
  k:=b[0];if k==2||k==9||k==10{fs=append(fs,Frame{Kind:k});b=b[1:];continue}
  if len(b)<6{return nil,errors.New("truncated DGW header")}
  n:=int(b[3])|int(b[4])<<8|int(b[5])<<16;if n>len(b)-6{return nil,errors.New("truncated DGW payload")}
  fs=append(fs,Frame{k,binary.LittleEndian.Uint16(b[1:3]),b[6:6+n]});b=b[6+n:]
 }
 return fs,nil
}
// Walk only bounded protobuf length-delimited fields. JSON numbers remain exact.
func deltas(b []byte,depth int)([]Object,bool){
 if depth>12{return nil,false}
 if len(b)>0&&(b[0]=='{'||b[0]=='['){
  var parsed any
  if decode(b,&parsed)==nil {
   docs,ok:=parsed.([]any);if !ok{docs=[]any{parsed}}
   var out []Object
   for _,d:=range docs{if arr,ok:=Obj(Obj(d)["data"])["slide_delta_processor"].([]any);ok{for _,v:=range arr{if m:=Obj(v);m!=nil{out=append(out,m)}};return out,true}}
  }
 }
 for len(b)>0 {
  k,n:=binary.Uvarint(b);if n<=0||k>>3==0{return nil,false};b=b[n:]
  switch k&7 {
  case 0:_,n=binary.Uvarint(b);if n<=0{return nil,false};b=b[n:]
  case 1:if len(b)<8{return nil,false};b=b[8:]
  case 5:if len(b)<4{return nil,false};b=b[4:]
  case 2:l,n:=binary.Uvarint(b);if n<=0||l>uint64(len(b)-n){return nil,false};b=b[n:];part:=b[:int(l)];b=b[int(l):];if ds,ok:=deltas(part,depth+1);ok{return ds,true}
  default:return nil,false
  }
 }
 return nil,false
}
func DecodeDeltas(s string)([]Object,error){
 b,e:=base64.StdEncoding.DecodeString(s);if e!=nil{return nil,e}
 if ds,ok:=deltas(b,0);ok{return ds,nil};return nil,nil
}

// Stream runs one connection. The caller owns bounded reconnect/resnapshot.
func Stream(ctx context.Context,s Session,p Profile,seq,snapshot int64,onReady func(),onDelta func(Object)error) error{
 device:=ID()
 q:=url.Values{"x-dgw-appid":{p.AppID},"x-dgw-appversion":{"0"},"x-dgw-authtype":{"6:0"},"x-dgw-version":{"5"},"x-dgw-uuid":{viewer(s)},"x-dgw-tier":{"prod"},"x-dgw-deviceid":{device}}
 h:=http.Header{"Origin":{Origin},"User-Agent":{s.UserAgent}}
 r:=&http.Request{Header:h};for k,v:=range s.Cookies{r.AddCookie(&http.Cookie{Name:k,Value:v})}
 ws,res,e:=egressWebsocketDialer(0).DialContext(ctx,StreamURL+"?"+q.Encode(),h)
 if e!=nil{if res!=nil{if res.Body!=nil{res.Body.Close()};switch res.StatusCode{case 401,403:return ErrAuth;case 429:return ErrRate}};return errors.New("DGW transport connection failed")}
 defer ws.Close();ws.SetReadLimit(16<<20)
 stop:=context.AfterFunc(ctx,func(){ws.Close()});defer stop()
 syncBody:=Object{"database":p.Database,"epoch_id":0,"failure_count":0,"last_applied_cursor":JSON(Object{"seq_id":seq}),"sync_params":JSON(Object{"user_agent":"WMI Web","snapshot_at_ms":snapshot,"prevalidated_graphql_doc_id":p.Delta}),"version":-3}
 body,_:=json.Marshal(Object{"app_id":p.AppID,"device_id":device,"payload":JSON(syncBody),"request_id":1,"type":2})
 init:=append(EncodeFrame(Frame{Kind:15,Payload:[]byte("{}")}),EncodeFrame(Frame{Kind:13,Payload:append([]byte{0,128},body...)})...)
 ws.SetWriteDeadline(time.Now().Add(10*time.Second));if e=ws.WriteMessage(websocket.BinaryMessage,init);e!=nil{return e}
 ping:=time.NewTicker(10*time.Second);defer ping.Stop()
 incoming:=make(chan []byte,1);failure:=make(chan error,1);done:=make(chan struct{});defer close(done)
 go func(){for {ws.SetReadDeadline(time.Now().Add(45*time.Second));_,b,e:=ws.ReadMessage();if e!=nil{failure<-e;return};select{case incoming<-b:case <-done:return;case <-ctx.Done():return}}}()
 write:=func(f Frame)error{ws.SetWriteDeadline(time.Now().Add(10*time.Second));return ws.WriteMessage(websocket.BinaryMessage,EncodeFrame(f))}
 ready:=false
 establish:=time.NewTimer(30*time.Second);defer establish.Stop()
 for {select{
 case <-ctx.Done():return ctx.Err()
 case e:=<-failure:return e
 case <-establish.C:if !ready{return fmt.Errorf("%w: no stream acknowledgement",ErrRejected)}
 case <-ping.C:if e:=write(Frame{Kind:9});e!=nil{return e}
 case b:=<-incoming:
  fs,e:=DecodeFrames(b);if e!=nil{return fmt.Errorf("%w: %v",ErrDrift,e)}
  for _,f:=range fs{switch f.Kind{
  case 9:if e=write(Frame{Kind:10});e!=nil{return e}
  case 15:m,e:=Decode(f.Payload);if e!=nil{return e};if Int(m["code"])!=200{return ErrRejected};if !ready{ready=true;onReady()}
  case 14:return ErrRejected
  case 13:
   if len(f.Payload)<2{return ErrDrift}
   ack:=binary.LittleEndian.Uint16(f.Payload);m,e:=Decode(f.Payload[2:]);if e!=nil{return e}
   if payload:=Str(m["payload"]);payload!=""{ds,e:=DecodeDeltas(payload);if e!=nil{return fmt.Errorf("%w: invalid delta",ErrDrift)};for _,d:=range ds{if e=onDelta(d);e!=nil{return e}}}
   if ack&0x8000!=0{p:=[]byte{byte(ack),byte((ack&0x7fff)>>8)};if e=write(Frame{12,f.Stream,p});e!=nil{return e}}
  }}
 }}
}
