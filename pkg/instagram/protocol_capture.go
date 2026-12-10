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
 ResponseType string `json:"response_type,omitempty"`
 ResponseShape any `json:"response_shape,omitempty"`
 ResponseStatus string `json:"response_status,omitempty"`
 ResponseIssue string `json:"response_issue,omitempty"`
 DeletePath string `json:"delete_path_template,omitempty"`
 DeleteHost string `json:"delete_host,omitempty"`
 DeletePathEnding string `json:"delete_path_ending,omitempty"`
 DeletePathShape string `json:"delete_path_shape,omitempty"`
 MediaIDFormat string `json:"media_id_format,omitempty"`
 ReadFlags map[string]bool `json:"read_feature_flags,omitempty"`
}
type protocolCapture struct{
 mu sync.Mutex
 started time.Time
 rows []captureRecord
 requests map[network.RequestID]int
 sockets map[network.RequestID]string
 loadResponse func(network.RequestID)([]byte,error)
 loadPost func(network.RequestID)(string,error)
 coverage captureCoverage
 postReads int
 responseReads int
 mutationResponseReads int
 wsCount int
 closed bool
 draining bool
 sealed bool
 pendingResponses sync.WaitGroup
}
var captureField=regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,79}$`)
var captureOperation=regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,119}(Query(_connection)?|Mutation|Subscription)$`)
var captureDocument=regexp.MustCompile(`^[0-9]{10,30}$`)
// Known protocol field names only: arbitrary map keys may themselves be identifiers.
var captureKeys=func()map[string]bool{out:=map[string]bool{};for _,k:=range strings.Fields("is_shh_mode reaction_emoji sampled share_client_context sensitive_string_value forwarded_from_thread_id is_forwarded_from_own_message input data variables payload message text body message_text message_id client_context client_mutation_id offline_threading_id thread_id thread_fbid thread_key recipient_users recipient_user_ids recipient_id user_id actor_id media_id reel_id story_id story_media_id story_owner_id owner_id item_id replied_to_item_id replied_to_client_context reply_to_message_id reply_to_story_id reply_to_media_id reply_to_story story_reply story_share reel_share share_type media_type item_type action send_data send_type source module_name container_module context status success error errors code result response media share message_type attachments attachment text_content content type id mutation_id client_mutation_id target_id quoted_message replied_to_message story story_context reply_context reply_type reply reply_to broadcast broadcast_type signed_body fb_api_req_friendly_name friendly_name operationName doc_id fb_dtsg lsd jazoest __a __user __req __rev __hs __hsi __s __d __comet_req __spin_r __spin_b __spin_t __dyn __csr __ccg __crn __aaid server_timestamps av __pc __hsdp __hblp __sjsp __jsses __jscall sessionid csrftoken device_id uuid _uuid _uid _csrftoken navigation_chain is_story_reply is_forwarded is_reaction reaction sticker_id recipient_users thread_ids action_type attribution source_type link_context reply_to_item_id reply_to_client_context story_pk message_body messageText messageId threadId threadFbid recipientIds mediaId storyId clientContext offlineThreadingId clientMutationId actorId sendData archive_only caption disable_comments like_and_view_counts_disabled video_subtitles_enabled media_share_flow configure_mode upload_id upload_media_width upload_media_height upload_media_duration_ms is_sidecar is_clips_video is_unified_video for_album video_format video_transform extract_cover_frame children_metadata client_sidecar_id medias media_dict statusCode original_width original_height collection_id collection_ids added_media_ids removed_collection_ids name collection_types note_id audience audience_type note_text shortcode reel_ids_arr media_id reels_media xdt_api__v1__feed__reels_media xdt_api__v1__media__shortcode__web_info xdt_get_inbox_tray_items direct_story_share_reply_with_slide_message_response page_info edges node nodes has_next_page end_cursor next_max_id more_available items users threads conversation_id call_id call_type action_type signal_type session_type participants __typename query_hash viewer collections_unified_with_auto_collections collection_name collection_media_count inbox_tray_items inbox_tray_item_type inbox_tray_item_id note_dict author_id pog_info pog_users xig_igd_stickers_query sections stickers get_slide_mailbox_for_iris_subscription threads_by_folder xdt_api__v1__feed__user_timeline_graphql_connection xdt_api__v1__clips__user__connection_v2 username count first last before after include_multi_captions include_reel_media_seen_timestamp include_relationship_info latest_besties_reel_media latest_reel_media pk user owner product_type media_product_type image_versions2 video_versions carousel_media shortcode incremental path label hasNext extensions"){out[k]=true};return out}()

// Only static endpoint families are retained. No query strings, user IDs,
// usernames, arbitrary paths, authentication endpoints or third-party traffic.
func captureEndpoint(raw string,ws bool)string{
 u,e:=url.Parse(raw);if e!=nil||u.User!=nil{return ""}
 if ws{
  if u.Scheme!="wss"{return ""}
  if u.Host=="gateway.instagram.com"&&(u.Path=="/ws/streamcontroller"||u.Path=="/ws/lightspeed"){return u.Host+u.Path}
  if u.Host=="edge-chat.instagram.com"&&(u.Path=="/chat"||u.Path=="/chat/"){return "edge-chat.instagram.com/chat"}
  return ""
 }
 if u.Scheme!="https"||(u.Host!="www.instagram.com"&&u.Host!="i.instagram.com"&&u.Host!="instagram.com"){return ""}
 p:=strings.TrimSuffix(u.Path,"/")
 switch p{case "/api/graphql","/graphql/query","/api/v1/web/graphql","/api/v1/direct_v2/threads/broadcast/reel_share","/api/v1/direct_v2/threads/broadcast/story_share","/api/v1/direct_v2/threads/broadcast/text":return p}
 if strings.HasPrefix(p,"/api/v1/direct_v2/threads/broadcast/"){return "/api/v1/direct_v2/threads/broadcast/{operation}"}
 // Static, first-party endpoint families; never retain dynamic path segments.
 switch p{
 case "/api/v1/media/configure","/api/v1/media/configure_to_story","/api/v1/media/configure_to_clips","/api/v1/media/configure_sidecar","/api/v1/media/upload_finish","/api/v1/collections/list","/api/v1/collections/create","/api/v1/feed/timeline","/api/v1/feed/reels_tray","/api/v1/direct_v2/inbox","/api/v1/direct_v2/pending_inbox":return p
 }
 for _,f:=range []string{"rupload_igphoto","rupload_igvideo"}{if strings.HasPrefix(p,"/"+f+"/"){return u.Host+"/"+f+"/{upload}"}}
 for _,f:=range []string{"media","feed","friendships","collections","direct_v2","story_interactions","users","clips","highlights","discover","web","notifications","notes","call","video_call","live","igtv","reels","tags","search","fbsearch"}{
  prefix:="/api/v1/"+f+"/";if strings.HasPrefix(p,prefix){
   last:=p[strings.LastIndex(p,"/")+1:]
   for _,op:=range []string{"like","unlike","save","unsave","comment","comments","delete","edit","create","list","info","seen","viewers","follow","unfollow","approve","decline","search","reels_media","user","suggested","broadcast","presence","activity","start","end","join","leave","mute","unmute","add","remove"}{if last==op{return prefix+"{resource}/"+op}}
   return prefix+"{operation}"
  }
 }
 return ""
}
// Only structural key names and primitive types, never actual values. Keys
// outside the fixed identifier grammar are collapsed to a generic marker.
func captureShape(v any,depth int)any{
 budget:=256;return captureShapeBounded(v,depth,&budget)
}
func captureShapeBounded(v any,depth int,budget *int)any{
 if depth>10||*budget<=0{return "truncated"}
 *budget--
 switch x:=v.(type){
 case map[string]any:
  out:=map[string]any{};keys:=make([]string,0,len(x))
  for k:=range x{if captureField.MatchString(k)&&captureKeys[k]{keys=append(keys,k)}else{out["_dynamic_key"]="redacted"}}
  sort.Slice(keys,func(i,j int)bool{a,b:=captureShapePriority(keys[i]),captureShapePriority(keys[j]);if a!=b{return a<b};return keys[i]<keys[j]})
  for i,k:=range keys{if i>=40||*budget<=0{out["_truncated"]="true";break};out[k]=captureShapeBounded(x[k],depth+1,budget)}
  return out
 case []any:
  out:=[]any{};seen:=map[string]bool{}
  for i,item:=range x{
   if i>=12||len(out)>=4||*budget<=0{break}
   shape:=captureShapeBounded(item,depth+1,budget);b,_:=json.Marshal(shape);key:=string(b)
   if !seen[key]{seen[key]=true;out=append(out,shape)}
  }
  return out
 case string:return "string"
 case bool:return "boolean"
 case float64,json.Number:return "number"
 case nil:return "null"
 default:return "redacted"
 }
}
func captureShapePriority(k string)int{
 switch k{case "data","payload","items","edges","node","media","carousel_media","page_info","xdt_api__v1__feed__user_timeline_graphql_connection","xdt_api__v1__clips__user__connection_v2","xdt_api__v1__media__shortcode__web_info","incremental","status","error","errors","success":return 0}
 switch k{case "pk","id","media_id","code","shortcode","owner","user","product_type","media_type","video_versions","image_versions2","children_metadata","upload_id":return 1}
 return 2
}
// Compact oversized schemas rather than discarding all structural evidence.
func compactCaptureShape(v any,depth int)any{
 for _,n:=range []int{256,96,32}{budget:=n;s:=captureShapeBounded(v,depth,&budget);if b,_:=json.Marshal(s);len(b)<=8192{return s}}
 return "truncated"
}
func captureJSON(s string)any{
 if len(s)>65536{return nil};var v any
 if json.Unmarshal([]byte(s),&v)!=nil{return nil};return compactCaptureShape(v,0)
}
func captureForm(body string,r *captureRecord){
 if len(body)==0||len(body)>65536{r.BodyMissing=true;return}
 if strings.HasPrefix(strings.TrimSpace(body),"{"){r.Shape=captureJSON(body);r.BodyMissing=r.Shape==nil;return}
 vals,e:=url.ParseQuery(body);if e!=nil{r.BodyMissing=true;return}
 for k:=range vals{if captureField.MatchString(k)&&captureKeys[k]{r.Fields=append(r.Fields,k)}};sort.Strings(r.Fields);if len(r.Fields)>80{r.Fields=r.Fields[:80]};if len(vals)>len(r.Fields){r.Fields=append(r.Fields,"_other_fields_redacted")}
 for _,k:=range []string{"fb_api_req_friendly_name","friendly_name","operationName"}{if v:=vals.Get(k);captureOperation.MatchString(v){r.Operation=v;break}}
 if v:=vals.Get("doc_id");captureDocument.MatchString(v){r.Document=v}
 if v:=vals.Get("variables");v!=""{r.Shape=captureJSON(v);if postFlagOperation(r.Operation){var vars Object;if json.Unmarshal([]byte(v),&vars)==nil{r.ReadFlags=postFlags(vars)}};if r.Operation==storyDeleteProfile.Name{var obj Object;if json.Unmarshal([]byte(v),&obj)==nil{r.MediaIDFormat=deletionIDFormat(Str(obj["mediaId"]))}}}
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
 if strings.HasPrefix(r.Method,"WS_"){if c.wsCount>=120{c.coverage.DroppedWebSocket++;return -1};c.wsCount++}
 if len(c.rows)>=maxCaptureRows||len(c.rows)>=maxCaptureRows-80&&!capturePriority(r){c.coverage.DroppedRecords++;return -1}
 if r.Shape!=nil{if b,_:=json.Marshal(r.Shape);len(b)>8192{r.Shape=nil;r.BodyMissing=true}}
 r.AtMS=time.Since(c.started).Milliseconds();c.rows=append(c.rows,r);return len(c.rows)-1
}
func(c *protocolCapture) listen(ev any){c.listenFrom("",ev,c.loadResponse,c.loadPost)}
func(c *protocolCapture) listenFrom(scope string,ev any,response func(network.RequestID)([]byte,error),post func(network.RequestID)(string,error)){
 c.mu.Lock();defer c.mu.Unlock()
 if c.closed{return}
 if c.draining{switch ev.(type){case *network.EventResponseReceived,*network.EventLoadingFinished,*network.EventLoadingFailed:default:return}}
 switch v:=ev.(type){
 case *network.EventRequestWillBeSent:
  if v.Request==nil||(v.Request.Method!="POST"&&v.Request.Method!="GET"&&v.Request.Method!="DELETE"&&v.Request.Method!="PUT"&&v.Request.Method!="PATCH"){return}
  p:=captureEndpoint(v.Request.URL,false);if p==""{if firstPartyAPI(v.Request.URL){c.coverage.UnclassifiedAPI++};return}
  c.coverage.ObservedHTTP++
  row:=captureRecord{Method:v.Request.Method,Endpoint:p}
  if v.Request.Method=="POST"||v.Request.Method=="DELETE"{row.DeletePath,row.MediaIDFormat=captureDeleteTemplate(v.Request.URL);if row.DeletePath!=""{if u,e:=url.Parse(v.Request.URL);e==nil{row.DeleteHost=u.Host;row.DeletePathEnding="none";if strings.HasSuffix(u.Path,"/"){row.DeletePathEnding="slash"}}};if strings.HasSuffix(p,"/delete"){row.DeletePathShape=captureDeletePathShape(v.Request.URL)}}
  if strings.Contains(p,"/rupload_"){
   for k,val:=range v.Request.Headers{if strings.EqualFold(k,"X-Instagram-Rupload-Params"){if raw,ok:=val.(string);ok{row.Shape=captureJSON(raw)}}}
  }else if v.Request.Method=="GET"{
   if u,e:=url.Parse(v.Request.URL);e==nil{captureForm(u.RawQuery,&row)}
  }else{captureForm(capturePostData(v.Request),&row)}
  if i:=c.add(row);i>=0{
   c.requests[captureScopedID(scope,v.RequestID)]=i
   if row.BodyMissing&&v.Request.Method=="POST"&&!strings.Contains(p,"/rupload_")&&post!=nil&&c.postReads<64{
    c.postReads++;c.coverage.PostBodyAttempts++;load,id:=post,v.RequestID
    c.pendingResponses.Add(1)
    go func(){
     defer c.pendingResponses.Done()
     body,e:=load(id);if e!=nil{return}
     recovered:=captureRecord{};captureForm(body,&recovered)
     if recovered.BodyMissing{return}
     if b,_:=json.Marshal(recovered.Shape);len(b)>8192{return}
     c.mu.Lock();defer c.mu.Unlock()
     if c.sealed{return}
     r:=&c.rows[i];r.Fields=recovered.Fields;r.Shape=recovered.Shape;r.BodyMissing=false
     r.Operation=recovered.Operation;r.Document=recovered.Document;r.ReadFlags=recovered.ReadFlags
     if recovered.MediaIDFormat!=""{r.MediaIDFormat=recovered.MediaIDFormat}
     c.coverage.PostBodyRecovered++
    }()
   }
  }
 case *network.EventResponseReceived:
  if i,ok:=c.requests[captureScopedID(scope,v.RequestID)];ok&&v.Response!=nil{
   row:=&c.rows[i];row.HTTPStatus=int(v.Response.Status)
   mime:=strings.ToLower(v.Response.MimeType)
   switch{case strings.Contains(mime,"multipart/"):row.ResponseType="multipart";case strings.Contains(mime,"ndjson")||strings.Contains(mime,"json-seq"):row.ResponseType="ndjson";case strings.Contains(mime,"json"):row.ResponseType="json";case strings.Contains(mime,"html"):row.ResponseType="html";case strings.Contains(mime,"text/")||strings.Contains(mime,"graphql"):row.ResponseType="text";default:row.ResponseType="other"}
   if response==nil||row.ResponseType=="html"||(row.ResponseType=="other"&&!capturePriority(*row)&&row.Operation==""){row.ResponseIssue="response_not_selected";delete(c.requests,captureScopedID(scope,v.RequestID))}
  }
 case *network.EventLoadingFinished:
  i,ok:=c.requests[captureScopedID(scope,v.RequestID)];if !ok{return};delete(c.requests,captureScopedID(scope,v.RequestID))
  if response==nil{return}
  priority:=capturePriority(c.rows[i])
  if v.EncodedDataLength>1<<20||(!priority&&c.responseReads>=128)||(priority&&c.mutationResponseReads>=64){c.rows[i].ResponseIssue="capture_limit";return}
  if priority{c.mutationResponseReads++}else{c.responseReads++};load,id:=response,v.RequestID
  c.rows[i].ResponseIssue="body_pending";c.pendingResponses.Add(1)
  go func(){
   defer c.pendingResponses.Done()
   b,e:=load(id)
   format,status,issue:="","","body_unavailable";var shape any
   if e==nil{format,shape,status,issue=captureResponse(b);if encoded,_:=json.Marshal(shape);len(encoded)>8192{shape=nil;issue="shape_limit"}}
   c.mu.Lock();defer c.mu.Unlock()
   if c.sealed{return}
   if format!=""{c.rows[i].ResponseType=format};c.rows[i].ResponseShape=shape;c.rows[i].ResponseStatus=status;c.rows[i].ResponseIssue=issue
  }()
 case *network.EventLoadingFailed:if i,ok:=c.requests[captureScopedID(scope,v.RequestID)];ok{c.rows[i].ResponseIssue="network_failed";delete(c.requests,captureScopedID(scope,v.RequestID))}
 case *network.EventWebSocketCreated:
  if p:=captureEndpoint(v.URL,true);p!=""&&len(c.sockets)<16{c.sockets[captureScopedID(scope,v.RequestID)]=p}
 case *network.EventWebSocketClosed:delete(c.sockets,captureScopedID(scope,v.RequestID))
 case *network.EventWebSocketFrameSent:
  p:=c.sockets[captureScopedID(scope,v.RequestID)];if p==""||v.Response==nil{return}
  row:=captureRecord{Method:"WS_SEND",Endpoint:p,Bytes:len(v.Response.PayloadData)}
  if v.Response.Opcode==1{row.Shape=captureJSON(v.Response.PayloadData)}else{row.Method="WS_BINARY_SEND"}
  c.add(row)
 case *network.EventWebSocketFrameReceived:
  p:=c.sockets[captureScopedID(scope,v.RequestID)];if p==""||v.Response==nil{return}
  // Incoming messages are never parsed: only frame size and type.
  method:="WS_RECEIVE";if v.Response.Opcode!=1{method="WS_BINARY_RECEIVE"}
  c.add(captureRecord{Method:method,Endpoint:p,Bytes:len(v.Response.PayloadData)})
 }
}
func(c *protocolCapture) save(profile string)(string,int,error){
 c.finishResponses()
 c.mu.Lock();rows:=append([]captureRecord{},c.rows...);c.mu.Unlock()
 // The report is private local filesystem data, not a served web resource.
 f,e:=os.CreateTemp(filepath.Dir(profile),"protocol-capture-*.json");if e!=nil{return "",0,e}
 name:=f.Name();enc:=json.NewEncoder(f);enc.SetIndent("","  ")
 e=enc.Encode(map[string]any{"schema":"gramrift.protocol-capture","scope":"manual Story diagnostic","records":rows,"limits":"HTTP metadata and outgoing WS shapes only; no binary payload, raw values, headers or response bodies"})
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

// captureResponse inspects a bounded response in memory. Only allowlisted field
// names, primitive types and fixed status values are retained. Never persist
// the body, MIME boundary, arbitrary keys or user content.
func captureResponse(body []byte)(format string,shape any,status,issue string){
 format,chunks,issue:=decodeResponseChunks(body,1<<20,32)
 if issue!=""{return "",nil,"",issue}
 for _,chunk:=range chunks{
  m,ok:=chunk.(map[string]any);if !ok{continue}
  s,_:=m["status"].(string);switch s{case "ok","fail","error","pending","processing","completed":status=s}
 }
 if len(chunks)==1{return format,compactCaptureShape(chunks[0],0),status,""}
 return format,compactCaptureShape(chunks,0),status,""
}

func(c *protocolCapture) finishResponses(){
 // Stop accepting new requests, but keep the CDP listener alive for
 // terminal events belonging to already observed requests.
 c.mu.Lock();if c.sealed{c.mu.Unlock();return};c.draining=true;c.mu.Unlock()
 until:=time.Now().Add(1500*time.Millisecond)
 for {
  c.mu.Lock();remaining:=len(c.requests);c.mu.Unlock()
  if remaining==0||!time.Now().Before(until){break}
  time.Sleep(25*time.Millisecond)
 }
 // Prevent any further WaitGroup.Add before waiting for body readers.
 c.mu.Lock();c.closed=true;c.mu.Unlock()
 done:=make(chan struct{})
 go func(){c.pendingResponses.Wait();close(done)}()
 select{case <-done:case <-time.After(3500*time.Millisecond):}
 c.mu.Lock();defer c.mu.Unlock();c.sealed=true
 for i:=range c.rows{if c.rows[i].ResponseIssue=="body_pending"{c.rows[i].ResponseIssue="body_unavailable"}else if !strings.HasPrefix(c.rows[i].Method,"WS_")&&c.rows[i].HTTPStatus==0&&c.rows[i].ResponseIssue==""{c.rows[i].ResponseIssue="response_not_observed"}else if !strings.HasPrefix(c.rows[i].Method,"WS_")&&c.rows[i].ResponseShape==nil&&c.rows[i].ResponseIssue==""{c.rows[i].ResponseIssue="body_unavailable"}}
}

// The extra diagnostic field retains only a small set of fixed path
// templates. Resource identifiers and arbitrary segments are never retained.
func deletionIDFormat(id string)string{
 if !ValidSocialID(id){return ""}
 if strings.Contains(id,"_"){return "numeric_with_owner"}
 return "numeric"
}
func captureDeleteTemplate(raw string)(string,string){
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||(u.Host!="www.instagram.com"&&u.Host!="instagram.com"&&u.Host!="i.instagram.com")||u.User!=nil{return "",""}
 parts:=strings.Split(strings.Trim(u.Path,"/"),"/")
 if len(parts)<5||parts[0]!="api"||parts[1]!="v1"||parts[len(parts)-1]!="delete"{return "",""}
 prefix:=strings.Join(parts[:len(parts)-2],"/")
 switch prefix{case "api/v1/web/create","api/v1/web/media","api/v1/web","api/v1/media":default:return "",""}
 token:=parts[len(parts)-2]
 idFormat:=deletionIDFormat(token)
 // Long opaque identifiers are diagnostic only; never decode or replay them.
 if idFormat==""&&len(token)>12&&validationPostToken.MatchString(token){idFormat="opaque"}
 if idFormat==""{return "",""}
 return "/"+prefix+"/{media_id}/delete",idFormat
}

// Structural diagnostics for layouts outside the fixed delete templates.
// Only constant segment labels or categorical placeholders are emitted.
// This shape is not an executable URL and must never be replayed.
func captureDeletePathShape(raw string)string{
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||(u.Host!="www.instagram.com"&&u.Host!="instagram.com"&&u.Host!="i.instagram.com"){return ""}
 p:=strings.Split(strings.Trim(u.Path,"/"),"/")
 if len(p)<4||len(p)>16||p[0]!="api"||p[1]!="v1"||(p[2]!="web"&&p[2]!="media")||p[len(p)-1]!="delete"{return ""}
 out:=append([]string{},p[:3]...)
 for _,s:=range p[3:len(p)-1]{
  switch s{case "create","media","posts","post","reels","clips","story","stories":out=append(out,s);continue}
  if kind:=deletionIDFormat(s);kind!=""{out=append(out,"{"+kind+"}");continue}
  if len(s)>12&&validationPostToken.MatchString(s){out=append(out,"{opaque}");continue}
  if s==""{out=append(out,"{empty}");continue}
  out=append(out,"{redacted}")
 }
 return "/"+strings.Join(append(out,"delete"),"/")
}

// Request IDs are only unique within a CDP target. Never persist the scope.
func captureScopedID(scope string,id network.RequestID)network.RequestID{if scope==""{return id};return network.RequestID(scope+"\x00"+string(id))}
