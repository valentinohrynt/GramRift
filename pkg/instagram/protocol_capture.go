package instagram

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "log"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "sync"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
)

// Opt-in, short-lived diagnostic capture. Raw network data is never written
// to disk or returned by the REST API. No requests are replayed.
type captureRecord struct{
 AtMS int64 `json:"at_ms"`
 Method string `json:"method"`
 Endpoint string `json:"endpoint"`
 Operation string `json:"operation,omitempty"`
 Document string `json:"doc_id,omitempty"`
 Fields []string `json:"form_fields,omitempty"`
 Shape any `json:"payload_shape,omitempty"`
 HTTPStatus int `json:"http_status,omitempty"`
 Bytes int `json:"bytes,omitempty"`
 BodyMissing bool `json:"body_unavailable,omitempty"`
}
type protocolCapture struct{
 mu sync.Mutex
 started time.Time
 rows []captureRecord
 requests map[network.RequestID]int
 sockets map[network.RequestID]string
}
var captureField=regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,79}$`)
var captureOperation=regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,119}(Query|Mutation|Subscription)$`)
var captureDocument=regexp.MustCompile(`^[0-9]{10,30}package instagram

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "log"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "sync"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
)

// Opt-in, short-lived diagnostic capture. Raw network data is never written
// to disk or returned by the REST API. No requests are replayed.
type captureRecord struct{
 AtMS int64 `json:"at_ms"`
 Method string `json:"method"`
 Endpoint string `json:"endpoint"`
 Operation string `json:"operation,omitempty"`
 Document string `json:"doc_id,omitempty"`
 Fields []string `json:"form_fields,omitempty"`
 Shape any `json:"payload_shape,omitempty"`
 HTTPStatus int `json:"http_status,omitempty"`
 Bytes int `json:"bytes,omitempty"`
 BodyMissing bool `json:"body_unavailable,omitempty"`
}
type protocolCapture struct{
 mu sync.Mutex
 started time.Time
 rows []captureRecord
 requests map[network.RequestID]int
 sockets map[network.RequestID]string
}
var captureField=regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,79}$`)
var captureOperation=regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,119}(Query|Mutation|Subscription)$`)
)
// Known protocol field names only: arbitrary map keys may themselves be identifiers.
var captureKeys=func()map[string]bool{out:=map[string]bool{};for _,k:=range strings.Fields("input data variables payload message text body message_text message_id client_context client_mutation_id offline_threading_id thread_id thread_fbid thread_key recipient_users recipient_user_ids recipient_id user_id actor_id media_id reel_id story_id story_media_id story_owner_id owner_id item_id replied_to_item_id replied_to_client_context reply_to_message_id reply_to_story_id reply_to_media_id reply_to_story story_reply story_share reel_share share_type media_type item_type action send_data send_type source module_name container_module context status success error errors code result response media share message_type attachments attachment text_content content type id mutation_id client_mutation_id target_id quoted_message replied_to_message story story_context reply_context reply_type reply reply_to broadcast broadcast_type signed_body fb_api_req_friendly_name friendly_name operationName doc_id fb_dtsg lsd jazoest __a __user __req __rev __hs __hsi __s __d __comet_req __spin_r __spin_b __spin_t __dyn __csr __ccg __crn __aaid server_timestamps av __pc __hsdp __hblp __sjsp __jsses __jscall sessionid csrftoken device_id uuid _uuid _uid _csrftoken navigation_chain is_story_reply is_forwarded is_reaction reaction sticker_id recipient_users thread_ids action_type attribution source_type link_context reply_to_item_id reply_to_client_context story_pk message_body messageText messageId threadId threadFbid recipientIds mediaId storyId clientContext offlineThreadingId clientMutationId actorId sendData"){out[k]=true};return out}()

// Only static endpoint families are retained. No query strings, user IDs,
// usernames, arbitrary paths, authentication endpoints or third-party traffic.
func captureEndpoint(raw string,ws bool)string{
 u,e:=url.Parse(raw);if e!=nil||u.User!=nil{return ""}
 if ws{
  if u.Scheme!="wss"{return ""}
  if u.Host=="gateway.instagram.com"&&u.Path=="/ws/streamcontroller"{return "gateway.instagram.com/ws/streamcontroller"}
  if u.Host=="edge-chat.instagram.com"&&(u.Path=="/chat"||u.Path=="/chat/"){return "edge-chat.instagram.com/chat"}
  return ""
 }
 if u.Scheme!="https"||(u.Host!="www.instagram.com"&&u.Host!="i.instagram.com"&&u.Host!="instagram.com"){return ""}
 p:=strings.TrimSuffix(u.Path,"/")
 switch p{case "/api/graphql","/graphql/query","/api/v1/web/graphql","/api/v1/direct_v2/threads/broadcast/reel_share","/api/v1/direct_v2/threads/broadcast/story_share","/api/v1/direct_v2/threads/broadcast/text":return p}
 if strings.HasPrefix(p,"/api/v1/direct_v2/threads/broadcast/"){return "/api/v1/direct_v2/threads/broadcast/{operation}"}
 return ""
}
// Only structural key names and primitive types, never actual values. Keys
// outside the fixed identifier grammar are collapsed to a generic marker.
func captureShape(v any,depth int)any{
 if depth>6{return "truncated"}
 switch x:=v.(type){
 case map[string]any:
  out:=map[string]any{};keys:=make([]string,0,len(x));for k:=range x{keys=append(keys,k)};sort.Strings(keys)
  for i,k:=range keys{if i>=40{out["_truncated"]="true";break};if !captureField.MatchString(k)||!captureKeys[k]{out["_dynamic_key"]="redacted";continue};out[k]=captureShape(x[k],depth+1)}
  return out
 case []any:if len(x)==0{return []any{}};return []any{captureShape(x[0],depth+1)}
 case string:return "string"
 case bool:return "boolean"
 case float64,json.Number:return "number"
 case nil:return "null"
 default:return "redacted"
 }
}
func captureJSON(s string)any{
 if len(s)>65536{return nil};var v any
 if json.Unmarshal([]byte(s),&v)!=nil{return nil};return captureShape(v,0)
}
func captureForm(body string,r *captureRecord){
 if len(body)==0||len(body)>65536{r.BodyMissing=true;return}
 if strings.HasPrefix(strings.TrimSpace(body),"{"){r.Shape=captureJSON(body);return}
 vals,e:=url.ParseQuery(body);if e!=nil{r.BodyMissing=true;return}
 for k:=range vals{if captureField.MatchString(k)&&captureKeys[k]{r.Fields=append(r.Fields,k)}};sort.Strings(r.Fields);if len(r.Fields)>80{r.Fields=r.Fields[:80]};if len(vals)>len(r.Fields){r.Fields=append(r.Fields,"_other_fields_redacted")}
 for _,k:=range []string{"fb_api_req_friendly_name","friendly_name","operationName"}{if v:=vals.Get(k);captureOperation.MatchString(v){r.Operation=v;break}}
 if v:=vals.Get("doc_id");captureDocument.MatchString(v){r.Document=v}
 if v:=vals.Get("variables");v!=""{r.Shape=captureJSON(v)}
}
func capturePostData(req *network.Request)string{
 var b strings.Builder
 for _,p:=range req.PostDataEntries{
  if p==nil||len(p.Bytes)>90000{return ""}
  raw,e:=base64.StdEncoding.DecodeString(p.Bytes);if e!=nil||b.Len()+len(raw)>65536{return ""}
  b.Write(raw)
 }
 return b.String()
}
func(c *protocolCapture) add(r captureRecord)int{
 if len(c.rows)>=240{return -1}
 r.AtMS=time.Since(c.started).Milliseconds();c.rows=append(c.rows,r);return len(c.rows)-1
}
func(c *protocolCapture) listen(ev any){
 c.mu.Lock();defer c.mu.Unlock()
 switch v:=ev.(type){
 case *network.EventRequestWillBeSent:
  if v.Request==nil||v.Request.Method!="POST"{return}
  p:=captureEndpoint(v.Request.URL,false);if p==""{return}
  row:=captureRecord{Method:"POST",Endpoint:p}
  captureForm(capturePostData(v.Request),&row)
  if i:=c.add(row);i>=0{c.requests[v.RequestID]=i}
 case *network.EventResponseReceived:
  if i,ok:=c.requests[v.RequestID];ok&&v.Response!=nil{c.rows[i].HTTPStatus=int(v.Response.Status);delete(c.requests,v.RequestID)}
 case *network.EventWebSocketCreated:
  if p:=captureEndpoint(v.URL,true);p!=""&&len(c.sockets)<16{c.sockets[v.RequestID]=p}
 case *network.EventWebSocketClosed:delete(c.sockets,v.RequestID)
 case *network.EventWebSocketFrameSent:
  p:=c.sockets[v.RequestID];if p==""||v.Response==nil{return}
  row:=captureRecord{Method:"WS_SEND",Endpoint:p,Bytes:len(v.Response.PayloadData)}
  if v.Response.Opcode==1{row.Shape=captureJSON(v.Response.PayloadData)}else{row.Method="WS_BINARY_SEND"}
  c.add(row)
 }
}
func(c *protocolCapture) save(profile string)(string,int,error){
 c.mu.Lock();rows:=append([]captureRecord{},c.rows...);c.mu.Unlock()
 // The report is private local filesystem data, not a served web resource.
 f,e:=os.CreateTemp(filepath.Dir(profile),"protocol-capture-*.json");if e!=nil{return "",0,e}
 name:=f.Name();enc:=json.NewEncoder(f);enc.SetIndent("","  ")
 e=enc.Encode(map[string]any{"schema":"gramrift.protocol-capture.v1","scope":"manual Story diagnostic","records":rows,"limits":"HTTP metadata and outgoing WS shapes only; no binary payload, raw values, headers or response bodies"})
 closeErr:=f.Close();if e==nil{e=closeErr};if e!=nil{_ =os.Remove(name);return "",0,e}
 return name,len(rows),nil
}

// Called instead of native submission, and never sends/fills any message.
func runStoryProtocolCapture(ctx context.Context,profile string,c *protocolCapture)(Object,error){
 log.Print("Protocol capture active for 30 seconds: perform the Story action manually in the opened Instagram window.")
 select{case <-ctx.Done():case <-time.After(30*time.Second):}
 path,n,e:=c.save(profile);if e!=nil{return nil,mediaFailure("capture","could not save sanitized local capture",false,nil)}
 log.Printf("Protocol capture saved: %s (%d records)",path,n)
 return nil,mediaFailure("capture",fmt.Sprintf("capture complete; no automatic submission; %d records saved in %s",n,filepath.Base(path)),false,nil)
}
