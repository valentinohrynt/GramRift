package webhook

import (
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net/http"
 "net/url"
 "os"
 "strconv"
 "strings"
 "time"
 "database/sql"
 "github.com/valentinohrynt/GramRift/internal/store"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func webhookLoopbackHost(host string)bool{
 if host=="localhost"||host=="127.0.0.1"||host=="::1"{return true}
 if !strings.EqualFold(strings.TrimSpace(os.Getenv("GRAMRIFT_CONTAINER_MODE")),"true"){return false}
 return strings.EqualFold(host,"host.docker.internal")||strings.EqualFold(host,"gateway.docker.internal")
}
func Validate(target,secret string)error{
 urls:=store.Targets(target)
 if len(urls)==0{if strings.TrimSpace(target)!=""{return errors.New("invalid webhook URL list")};return nil}
 if len(urls)>8{return errors.New("maximum eight webhook destinations per account")}
 if len(secret)<32{return errors.New("webhook secret must contain at least 32 characters")}
 for _,target:=range urls{
  u,e:=url.Parse(target)
  if e!=nil||u.Hostname()==""||u.User!=nil||u.Fragment!=""||(u.Scheme!="https"&&!(u.Scheme=="http"&&webhookLoopbackHost(u.Hostname()))){return errors.New("webhook requires HTTPS or loopback HTTP")}
 }
 return nil
}
// Signature matches the common X-Hub-Signature-256 format.
func Signature(secret,body string)string{m:=hmac.New(sha256.New,[]byte(secret));m.Write([]byte(body));return "sha256="+hex.EncodeToString(m.Sum(nil))}
type Filter struct{allowed map[string]bool;Outgoing bool}
func NewFilter(raw,outgoing string)(Filter,error){
 b,e:=strconv.ParseBool(outgoing);if e!=nil{return Filter{},errors.New("INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING must be true or false")}
 f:=Filter{map[string]bool{},b}
 if strings.TrimSpace(raw)==""{raw="message,message.deleted,stream.resnapshot,comment.received"}
 for _,v:=range strings.Split(raw,","){v=strings.ToLower(strings.TrimSpace(v));switch v{case "message","message.deleted","stream.resnapshot","message.reaction","message.edited","chat.typing","message.read","message.unread","comment.received":f.allowed[v]=true;default:return Filter{},fmt.Errorf("unsupported webhook event %q",v)}}
 return f,nil
}
func(f Filter) Events()[]string{out:=[]string{};for _,v:=range []string{"message","message.deleted","stream.resnapshot","message.reaction","message.edited","chat.typing","message.read","message.unread","comment.received"}{if f.allowed[v]{out=append(out,v)}};return out}
// Format converts durable internal events into the stable public envelope.
func(f Filter) Format(body string)(string,bool,error){return f.format(body,"default")}
func(f Filter) format(body,profile string)(string,bool,error){
 var raw struct{ID string "json:\"id\"";Event string "json:\"event\"";Account string "json:\"account_id\"";Timestamp string "json:\"timestamp\"";Data map[string]any "json:\"data\""}
 d:=json.NewDecoder(strings.NewReader(body));d.UseNumber()
 if e:=d.Decode(&raw);e!=nil{return "",false,e}
 event:=raw.Event
 switch event{case "message.received","message.sent":event="message"}
 if !f.allowed[event]||(raw.Event=="message.sent"&&!f.Outgoing){return "",false,nil}
 p:=raw.Data;if p==nil{p=map[string]any{}}
 if event=="message"||event=="message.deleted"||event=="message.reaction"||event=="message.edited"||event=="message.read"||event=="chat.typing"||event=="message.unread"{
  p["id"]=p["message_id"];p["chat_id"]=p["thread_fbid"]
  if mid:=instagram.Str(p["message_id"]);mid!=""{public:=instagram.PublicMessageID(mid);p["message_id"]=public;p["id"]=public;if reply,ok:=p["reply_to"].(map[string]any);ok&&reply!=nil{if rid:=instagram.Str(reply["message_id"]);rid!=""{reply["message_id"]=instagram.PublicMessageID(rid)}}}
  if event=="message"{p["from"]=p["sender_id"];p["is_from_me"]=raw.Event=="message.sent";p["body"]=p["text"];p["timestamp"]=raw.Timestamp;if p["schema_version"]!=nil{p["platform"]="instagram";addSharedContextURLs(p)}
   if n,ok:=p["timestamp_ms"].(json.Number);ok{if ms,e:=n.Int64();e==nil&&ms>0{p["timestamp"]=time.UnixMilli(ms).UTC().Format(time.RFC3339Nano)}}
  }
 }
 envelope:=map[string]any{"event":event,"device_id":raw.Account,"session_id":"default","event_id":raw.ID,"payload":p};if p["schema_version"]!=nil{envelope["profile_id"]=profile;envelope["platform"]="instagram"};b,e:=json.Marshal(envelope);return string(b),true,e
}
func httpClient()*http.Client{return &http.Client{Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
func deliver(ctx context.Context,client *http.Client,target,secret,id,body string)error{
 r,e:=http.NewRequestWithContext(ctx,"POST",target,strings.NewReader(body));if e!=nil{return errors.New("invalid webhook request")}
 r.Header.Set("Content-Type","application/json")
 r.Header.Set("X-Hub-Signature-256",Signature(secret,body))
 r.Header.Set("X-GramRift-Event-ID",id)
 r.Header.Set("X-GramRift-Timestamp",strconv.FormatInt(time.Now().Unix(),10))
 res,e:=client.Do(r);if e!=nil{return errors.New("destination unreachable")}
 defer res.Body.Close();_,_=io.Copy(io.Discard,io.LimitReader(res.Body,4096))
 if res.StatusCode<200||res.StatusCode>=300{return fmt.Errorf("destination returned HTTP %d",res.StatusCode)}
 return nil
}
func Test(ctx context.Context,target,secret string)error{
 id:="test-"+strconv.FormatInt(time.Now().UnixNano(),10)
 b,_:=json.Marshal(map[string]any{"event":"webhook.test","device_id":"","session_id":"default","event_id":id,"payload":map[string]string{"message":"GramRift webhook test"}})
 return deliver(ctx,httpClient(),target,secret,id,string(b))
}
func Run(ctx context.Context,s *store.Store,target,secret string,filter Filter){
 RunDynamic(ctx,s,func()(string,string,Filter){return target,secret,filter})
}
func RunDynamic(ctx context.Context,s *store.Store,configuration func()(string,string,Filter),profiles ...string){
 profile := "default"
 if len(profiles)>0&&profiles[0]!=""{profile=profiles[0]}
 client:=httpClient()
 ticker:=time.NewTicker(time.Second)
 defer ticker.Stop()
 const maxDestinations=8
 finished:=make(chan string,maxDestinations)
 inFlight:=make(map[string]bool)
 for{
  select{
  case <-ctx.Done():
   for range inFlight{<-finished}
   return
  case target:=<-finished:
   delete(inFlight,target)
  case <-ticker.C:
   raw,secret,filter:=configuration()
   targets:=store.Targets(raw)
   if len(targets)>0{
    keep:=append([]string(nil),targets...)
    for target:=range inFlight{if !store.ContainsTarget(raw,target){keep=append(keep,target)}}
    if err:=s.SkipRemovedDue(ctx,keep);err!=nil&&ctx.Err()==nil{log.Print("webhook queue update error")}
   }
   for _,target:=range targets{
    if inFlight[target]||len(inFlight)>=maxDestinations{continue}
    inFlight[target]=true
    go func(){
     defer func(){finished<-target}()
     deliverNext(ctx,s,client,target,secret,filter,profile)
    }()
   }
  }
 }
}

func deliverNext(ctx context.Context,s *store.Store,client *http.Client,target,secret string,filter Filter,profile string){
 d,err:=s.DueForTarget(ctx,target)
 if err!=nil{
  if err!=sql.ErrNoRows&&ctx.Err()==nil{log.Print("webhook queue read error")}
  return
 }
 body,allowed,err:=filter.format(d.Body,profile)
 if err==nil&&!allowed{
  if err=s.SkipDelivery(ctx,d);err!=nil&&ctx.Err()==nil{log.Print("webhook queue update error")}
  return
 }
 ok:=err==nil&&deliver(ctx,client,target,secret,d.ID,body)==nil
 if err=s.Complete(ctx,d,ok);err!=nil&&ctx.Err()==nil{log.Print("webhook queue update error")}
}

type TestResult struct{Target string "json:\"target\"";Status string "json:\"status\"";Error string "json:\"error,omitempty\""}
func TestAll(ctx context.Context,targets,secret string)[]TestResult{
 urls:=store.Targets(targets);results:=make([]TestResult,len(urls));done:=make(chan int,len(urls))
 for i,target:=range urls{go func(i int,target string){r:=TestResult{Target:target,Status:"delivered"};if e:=Test(ctx,target,secret);e!=nil{r.Status="failed";r.Error=e.Error()};results[i]=r;done<-i}(i,target)}
 for range urls{<-done};return results
}

// SessionAlert sends metadata only to the explicitly configured operations receiver.
// It uses the same signing headers as normal messaging webhooks.
func SessionAlert(ctx context.Context,target,secret,profile,state string)error{
 if e:=Validate(target,secret);e!=nil{return e}
 if len(store.Targets(target))!=1{return errors.New("one alert destination required")}
 id:="alert-"+strconv.FormatInt(time.Now().UnixNano(),10)
 b,e:=json.Marshal(map[string]any{"event":"session.alert","event_id":id,"session_id":profile,"payload":map[string]string{"state":state,"timestamp":time.Now().UTC().Format(time.RFC3339Nano)}});if e!=nil{return e}
 return deliver(ctx,httpClient(),target,secret,id,string(b))
}

func shareCandidate(p map[string]any)bool{
 if p["type"]=="ephemeral"{return false}
 if share,ok:=p["share"].(map[string]any);ok&&share["metadata_available"]==true{return true}
 links,_:=p["links"].([]any);for _,v:=range links{if _,e:=instagram.SocialMediaID(instagram.Str(v));e==nil{return true}}
 return false
}
func addSharedContextURLs(p map[string]any){
 id:=instagram.Str(p["message_id"]);if id==""||len(id)>512{return}
 base:="/social/shared/"+url.PathEscape(id)
 q:=url.Values{};if key:=instagram.Str(p["thread_key"]);instagram.ValidThreadID(key){q.Set("thread_key",key)}
 if fbid:=instagram.Str(p["thread_fbid"]);instagram.ValidThreadID(fbid){q.Set("thread_fbid",fbid)}
 if shareCandidate(p){if len(q)>0{p["shared_context_url"]=base+"?"+q.Encode()}else{p["shared_context_url"]=base}}
 if reply,ok:=p["reply_to"].(map[string]any);ok&&reply["available"]==true&&shareCandidate(reply){q.Set("quoted","true");reply["shared_context_url"]=base+"?"+q.Encode()}
}
