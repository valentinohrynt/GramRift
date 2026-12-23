package instagram

import(
 "context"
 "crypto/rand"
 "encoding/binary"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"
 "strconv"
 "sync"
 "sync/atomic"
 "time"

 "github.com/gorilla/websocket"
)
const irisURL="wss://edge-chat.instagram.com/chat"
const mqttMax=16<<20
type mqttPacket struct{kind,flags byte;body []byte}
func mqttString(s string)[]byte{b:=make([]byte,2,len(s)+2);binary.BigEndian.PutUint16(b,uint16(len(s)));return append(b,[]byte(s)...)}
func mqttFrame(kind byte,b []byte)[]byte{
 out:=[]byte{kind};n:=len(b)
 for {v:=byte(n%128);n/=128;if n>0{v|=128};out=append(out,v);if n==0{break}}
 return append(out,b...)
}
func mqttDecode(data []byte)([]mqttPacket,error){
 out:=[]mqttPacket{}
 for len(data)>0{
  header:=data[0];data=data[1:];n,mul,consumed:=0,1,0;done:=false
  for i:=0;i<4;i++{if i>=len(data){return nil,ErrDrift};v:=data[i];n+=int(v&127)*mul;consumed++;if v&128==0{done=true;break};mul*=128}
  if !done||n>mqttMax||n>len(data)-consumed{return nil,ErrDrift}
  out=append(out,mqttPacket{header>>4,header&15,data[consumed:consumed+n]});data=data[consumed+n:]
 }
 return out,nil
}
func mqttPublish(topic string,b []byte,pid uint16)[]byte{
 body:=mqttString(topic);body=binary.BigEndian.AppendUint16(body,pid);body=append(body,b...);return mqttFrame(0x32,body)
}
func mqttReadPublish(p mqttPacket)(string,[]byte,uint16,error){
 if len(p.body)<2{return "",nil,0,ErrDrift};n:=int(binary.BigEndian.Uint16(p.body));if n==0||n>len(p.body)-2{return "",nil,0,ErrDrift}
 topic:=string(p.body[2:2+n]);rest:=p.body[2+n:];q:=(p.flags>>1)&3;var pid uint16
 if q>1{return "",nil,0,ErrDrift};if q==1{if len(rest)<2{return "",nil,0,ErrDrift};pid=binary.BigEndian.Uint16(rest);rest=rest[2:];if pid==0{return "",nil,0,ErrDrift}}
 return topic,rest,pid,nil
}
func numericSID()uint64{var b [8]byte;_,_=rand.Read(b[:]);return binary.BigEndian.Uint64(b[:])&((1<<53)-1)}
type IrisPatch struct{Seq int64;Operations []Object}
func parseIrisPatches(b []byte)([]IrisPatch,error){
 var raw []Object;if e:=decode(b,&raw);e!=nil{return nil,ErrDrift}
 out:=[]IrisPatch{}
 for _,v:=range raw{if Str(v["event"])!="patch"{continue};seq:=Int(v["seq_id"]);ops,ok:=v["data"].([]any);if !ok||seq<=0{return nil,ErrDrift};p:=IrisPatch{Seq:seq}
  for _,x:=range ops{m:=Obj(x);if m==nil{return nil,ErrDrift};p.Operations=append(p.Operations,m)}
  out=append(out,p)
 }
 return out,nil
}
type irisReply struct{body Object;err error}
// Iris is a single MQTT connection. A new instance is created after disconnect.
// It never retries mutations; an ambiguous response closes the connection.
type Iris struct{
 session Session
 ws *websocket.Conn
 writeMu,actionMu,pendingMu sync.Mutex
 pending chan irisReply
 pendingID string
 ready atomic.Bool
 packet atomic.Uint32
 done chan struct{}
}
func NewIris(s Session)*Iris{return &Iris{session:s,done:make(chan struct{})}}
func(i *Iris) Ready()bool{return i.ready.Load()}
func(i *Iris) nextID()uint16{return uint16((i.packet.Add(1)-1)%65535+1)}
func(i *Iris) write(b []byte)error{i.writeMu.Lock();defer i.writeMu.Unlock();if i.ws==nil{return errors.New("iris transport unavailable")};_ =i.ws.SetWriteDeadline(time.Now().Add(10*time.Second));return i.ws.WriteMessage(websocket.BinaryMessage,b)}
func(i *Iris) publish(topic string,data Object)error{b,e:=json.Marshal(data);if e!=nil{return e};return i.write(mqttPublish(topic,b,i.nextID()))}
func(i *Iris) Run(ctx context.Context,seq,snapshot int64,onReady func(),onPatch func(IrisPatch)error)error{
 defer close(i.done);defer i.ready.Store(false)
 s:=i.session;if !s.Valid(){return ErrAuth};device:=s.DeviceID;if device==""{device=ID()};sid:=numericSID()
 q:=url.Values{"sid":{strconv.FormatUint(sid,10)},"cid":{device}}
 h:=http.Header{"Origin":{Origin},"User-Agent":{s.UserAgent}};r:=&http.Request{Header:h};for k,v:=range s.Cookies{r.AddCookie(&http.Cookie{Name:k,Value:v})}
 d:=websocket.Dialer{HandshakeTimeout:15*time.Second,Proxy:egressProxyFunc()};ws,res,e:=d.DialContext(ctx,irisURL+"?"+q.Encode(),h)
 if e!=nil{if res!=nil{if res.Body!=nil{res.Body.Close()};if res.StatusCode==429{return ErrRate};if res.StatusCode==401||res.StatusCode==403{return ErrAuth}};return errors.New("iris websocket connection failed")}
 i.ws=ws;defer ws.Close();stop:=context.AfterFunc(ctx,func(){ws.Close()});defer stop();ws.SetReadLimit(mqttMax)
 username:=JSON(Object{"a":s.UserAgent,"aid":int64(936619743392459),"asi":Object{"Accept-Language":"en-US"},"chat_on":true,"cp":3,"ct":"cookie_auth","d":device,"dc":"","ecp":10,"fg":true,"mqtt_sid":"","no_auto_fg":true,"pm":[]any{},"s":sid,"st":[]any{},"u":viewer(s)})
 if len(username)>65535{return ErrDrift}
 connect:=append(mqttString("MQIsdp"),3,0x82,0,15);connect=append(connect,mqttString("mqttwsclient")...);connect=append(connect,mqttString(username)...)
 if e=i.write(mqttFrame(0x10,connect));e!=nil{return e}
 _=ws.SetReadDeadline(time.Now().Add(15*time.Second));_,raw,e:=ws.ReadMessage();if e!=nil{return e}
 ps,e:=mqttDecode(raw);if e!=nil||len(ps)!=1||ps[0].kind!=2||len(ps[0].body)!=2{return ErrDrift}
 switch ps[0].body[1]{case 0:case 4,5:return ErrAuth;default:return ErrRejected}
 for _,topic:=range []string{"/ig_message_sync","/ig_send_message_response","/ig_sub_iris_response"}{
  sub:=binary.BigEndian.AppendUint16(nil,i.nextID());sub=append(sub,mqttString(topic)...);sub=append(sub,0);if e=i.write(mqttFrame(0x82,sub));e!=nil{return e}
 }
 if e=i.publish("/ig_sub_iris",Object{"seq_id":seq,"snapshot_app_version":"web","snapshot_at_ms":snapshot,"subscription_type":"message"});e!=nil{return e}
 incoming:=make(chan []byte,1);failure:=make(chan error,1);readerDone:=make(chan struct{});defer close(readerDone)
 go func(){for{_ =ws.SetReadDeadline(time.Now().Add(45*time.Second));typ,b,e:=ws.ReadMessage();if e!=nil{failure<-e;return};if typ!=websocket.BinaryMessage{continue};select{case incoming<-b:case <-readerDone:return;case <-ctx.Done():return}}}()
 tick:=time.NewTicker(15*time.Second);defer tick.Stop();establish:=time.NewTimer(30*time.Second);defer establish.Stop()
 for{select{
 case <-ctx.Done():return ctx.Err()
 case e:=<-failure:return e
 case <-establish.C:if !i.Ready(){return ErrRejected}
 case <-tick.C:if e=i.write([]byte{0xc0,0});e!=nil{return e}
 case b:=<-incoming:
  packets,e:=mqttDecode(b);if e!=nil{return e}
  for _,p:=range packets{switch p.kind{
  case 14:return ErrRejected
  case 9:if len(p.body)<3{return ErrDrift};for _,v:=range p.body[2:]{if v==0x80{return ErrRejected}}
  case 3:
   topic,body,pid,e:=mqttReadPublish(p);if e!=nil{return e}
   switch topic{
   case "/ig_sub_iris_response":
    m,e:=Decode(body);if e!=nil{return e};if m["succeeded"]!=true{return ErrRejected};if !i.ready.Swap(true){onReady()}
   case "/ig_message_sync":
    patches,e:=parseIrisPatches(body);if e!=nil{return e};for _,patch:=range patches{if e=onPatch(patch);e!=nil{return e}}
   case "/ig_send_message_response":
    m,e:=Decode(body);if e!=nil{return e};pl:=Obj(m["payload"]);cc:=Str(pl["client_context"]);i.pendingMu.Lock()
    if i.pending!=nil&&(cc==""||cc==i.pendingID){reply:=irisReply{body:pl};if Str(m["status"])!="ok"{reply.err=errors.New("Instagram rejected action")};select{case i.pending<-reply:default:}}
    i.pendingMu.Unlock()
   }
   // Acknowledge only after durable patch handling.
   if pid!=0{if e=i.write([]byte{0x40,2,byte(pid>>8),byte(pid)});e!=nil{return e}}
  }}
 }}
}
func(i *Iris) Action(ctx context.Context,payload Object)(Object,error){
 i.actionMu.Lock();defer i.actionMu.Unlock()
 if !i.Ready(){return nil,errors.New("Iris actions require a connected MQTT session")}
 cc:=strconv.FormatInt(time.Now().UnixNano()>>1,10);payload["client_context"]=cc;payload["device_id"]=i.session.DeviceID
 ch:=make(chan irisReply,1);i.pendingMu.Lock();i.pending=ch;i.pendingID=cc;i.pendingMu.Unlock()
 defer func(){i.pendingMu.Lock();i.pending=nil;i.pendingID="";i.pendingMu.Unlock()}()
 if e:=i.publish("/ig_send_message",payload);e!=nil{i.ws.Close();return nil,errors.New("Iris action delivery unknown")}
 timer:=time.NewTimer(15*time.Second);defer timer.Stop()
 select{case r:=<-ch:return r.body,r.err;case <-i.done:return nil,errors.New("Iris disconnected; action outcome unknown");case <-ctx.Done():i.ws.Close();return nil,ctx.Err();case <-timer.C:i.ws.Close();return nil,fmt.Errorf("Iris action acknowledgement missing; check conversation before retrying")}
}
