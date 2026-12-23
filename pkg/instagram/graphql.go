package instagram

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/http/cookiejar"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "time"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

func decode(b []byte,v any) error {d:=json.NewDecoder(bytes.NewReader(b));d.UseNumber();return d.Decode(v)}
type Client struct {
 mu sync.Mutex
 s Session
 p Profile
 http *http.Client
 tokens map[string]string
 tokenAt time.Time
 req uint64
 rateUntil time.Time
 adaptive *AdaptiveRegistry
 mediaIndex *mediaIdentityIndex
}
func NewClient(s Session,p Profile)(*Client,error){
 if !s.Valid(){return nil,ErrAuth}
 jar,_:=cookiejar.New(nil);u,_:=url.Parse(Origin)
 var cs []*http.Cookie
 for k,v:=range s.Cookies {cs=append(cs,&http.Cookie{Name:k,Value:v,Path:"/",Secure:true})}
 jar.SetCookies(u,cs)
 return &Client{s:s,p:p,http:&http.Client{Jar:jar,Timeout:25*time.Second,Transport:EgressHTTPTransport(),CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}
func (c *Client) sessionLocked() Session {
 u,_:=url.Parse(Origin)
 s:=c.s;s.Cookies=map[string]string{}
 for _,v:=range c.http.Jar.Cookies(u){s.Cookies[v.Name]=v.Value}
 return s
}
func (c *Client) Session() Session {c.mu.Lock();defer c.mu.Unlock();return c.sessionLocked()}
// RateLimitUntil exposes only the local cooldown timestamp, never response data.
func(c *Client) RateLimitUntil()time.Time{c.mu.Lock();defer c.mu.Unlock();return c.rateUntil.UTC()}
// upstreamHTTPError retains only the status code, never private response content.
type upstreamHTTPError struct{status int}
func(e *upstreamHTTPError) Error()string{return fmt.Sprintf("Instagram HTTP %d",e.status)}
func (c *Client) request(ctx context.Context,method,path string,form url.Values,headers map[string]string)([]byte,error){
 var body io.Reader
 if form!=nil {body=strings.NewReader(form.Encode())}
 return c.requestBody(ctx,method,path,body,headers)
}
func (c *Client) requestBody(ctx context.Context,method,path string,body io.Reader,headers map[string]string)(result []byte,err error){
 if c.adaptive!=nil{ep:=captureEndpoint(Origin+path,false);if ep!=""&&ep!="/api/graphql"&&ep!="/graphql/query"&&ep!="/api/v1/web/graphql"{defer func(){c.adaptive.observeHTTP(method,ep,err)}()}}
 if time.Now().Before(c.rateUntil){return nil,ErrRate}
 r,e:=http.NewRequestWithContext(ctx,method,Origin+path,body);if e!=nil{return nil,e}
 r.Header.Set("User-Agent",c.s.UserAgent)
 for k,v:=range headers {if v!=""{r.Header.Set(k,v)}}
 res,e:=c.http.Do(r)
 if e!=nil{return nil,fmt.Errorf("Instagram transport failed: %w",e)}
 defer res.Body.Close()
 for _,cookie:=range res.Cookies(){if cookie.Name=="sessionid"{if cookie.MaxAge>0{c.s.CookieExpiresAt=time.Now().Add(time.Duration(cookie.MaxAge)*time.Second).UTC()}else if cookie.MaxAge<0{c.s.CookieExpiresAt=time.Now().UTC()}else{c.s.CookieExpiresAt=cookie.Expires.UTC()}}}
 switch {case res.StatusCode==429:
  wait:=time.Minute*5
  if n,e:=strconv.Atoi(res.Header.Get("Retry-After"));e==nil&&n>0{wait=time.Duration(n)*time.Second}else if until,e:=http.ParseTime(res.Header.Get("Retry-After"));e==nil&&until.After(time.Now()){wait=time.Until(until)}
  c.rateUntil=time.Now().Add(wait);return nil,ErrRate
 case res.StatusCode==401||res.StatusCode==403:return nil,ErrAuth
 case res.StatusCode>=300&&res.StatusCode<400:return nil,ErrAuth
 case res.StatusCode!=200:return nil,&upstreamHTTPError{res.StatusCode}}
 b,e:=io.ReadAll(io.LimitReader(res.Body,16<<20+1));if e!=nil{return nil,e};if len(b)>16<<20{return nil,fmt.Errorf("%w: oversized response",ErrDrift)};return b,nil
}
var tokenPatterns=map[string]*regexp.Regexp{
 "fb_dtsg":regexp.MustCompile("\"DTSGInitialData\",\\[\\],\\{\"token\":\"([^\"]+)\""),
 "lsd":regexp.MustCompile("\"LSD\",\\[\\],\\{\"token\":\"([^\"]+)\""),
 "__hs":regexp.MustCompile("\"haste_session\":\"([^\"]+)\""),
 "__spin_r":regexp.MustCompile("\"__spin_r\":([0-9]+)"),
 "__spin_b":regexp.MustCompile("\"__spin_b\":\"([^\"]+)\""),
 "__spin_t":regexp.MustCompile("\"__spin_t\":([0-9]+)"),
}
func (c *Client) refreshTokens(ctx context.Context)error{
 if c.tokens!=nil && time.Since(c.tokenAt)<30*time.Minute{return nil}
 b,e:=c.request(ctx,"GET","/direct/inbox/",nil,map[string]string{"Accept":"text/html,application/xhtml+xml","Accept-Language":"en-US,en;q=0.9","Upgrade-Insecure-Requests":"1","Sec-Fetch-Site":"none","Sec-Fetch-Mode":"navigate","Sec-Fetch-User":"?1","Sec-Fetch-Dest":"document"});if e!=nil{return e}
 t:=map[string]string{}
 for k,r:=range tokenPatterns{m:=r.FindSubmatch(b);if len(m)>1{t[k]=string(m[1])}}
 if t["fb_dtsg"]==""||t["lsd"]==""{return fmt.Errorf("%w: authenticated document tokens unavailable",ErrDrift)}
 if t["__spin_b"]==""{t["__spin_b"]="trunk"}
 c.tokens=t;c.tokenAt=time.Now();return nil
}
func viewer(s Session) string {
 v,_:=url.QueryUnescape(s.Cookies["rur"]);v=strings.Trim(v,"\"");p:=strings.Split(v,",")
 if len(p)>1 {if _,e:=strconv.ParseUint(p[1],10,64);e==nil{return p[1]}}
 return s.AccountID
}
func (c *Client) Query(ctx context.Context,id,name string,vars Object)(Object,error){
 return c.queryReferer(ctx,id,name,vars,InboxURL)
}
func(c *Client) queryReferer(ctx context.Context,id,name string,vars Object,referer string)(Object,error){
 return c.queryAtPath(ctx,id,name,vars,referer,"/api/graphql")
}
func(c *Client) queryAtPath(ctx context.Context,id,name string,vars Object,referer,path string)(result Object,err error){
 c.mu.Lock();defer c.mu.Unlock()
 probe,_:=ctx.Value(adaptiveProbeKey{}).(bool)
 layout:="";if probe{layout=probeReadLayout(ctx,name,path,id)}
 if !probe&&c.adaptive!=nil{
  var revision string;id,vars,revision,layout=c.adaptive.resolveReadContract(name,path,id,vars)
  if trace,ok:=ctx.Value(adaptiveReadTraceKey{}).(*adaptiveReadTrace);ok&&trace!=nil{*trace=adaptiveReadTrace{name,path,id,revision}}
  defer func(){c.adaptive.observeRevision(name,path,id,revision,err);c.adaptive.rollbackOnDriftRevision(name,path,id,revision,err)}()
 }else if !probe{vars=mergePostFlags(name,vars,autopilot.BaselineFlags(name,path,id))}
 if e:=c.refreshTokens(ctx);e!=nil{return nil,e}
 s:=c.sessionLocked();t:=c.tokens;c.req++
 sum:=0;for _,r:=range t["fb_dtsg"]{sum+=int(r)}
 form:=url.Values{"av":{viewer(s)},"__d":{"www"},"__user":{"0"},"__a":{"1"},"__req":{strconv.FormatUint(c.req,36)},"dpr":{"1"},"__ccg":{"MODERATE"},"__rev":{t["__spin_r"]},"__comet_req":{"7"},"fb_dtsg":{t["fb_dtsg"]},"jazoest":{"2"+strconv.Itoa(sum)},"lsd":{t["lsd"]},"fb_api_caller_class":{"RelayModern"},"fb_api_req_friendly_name":{name},"variables":{JSON(vars)},"doc_id":{id},"server_timestamps":{"true"}}
 for _,k:=range []string{"__hs","__spin_r","__spin_b","__spin_t"}{form.Set(k,t[k])}
 h:=map[string]string{"Content-Type":"application/x-www-form-urlencoded","Accept":"*/*","Origin":Origin,"Referer":referer,"X-IG-App-ID":c.p.AppID,"X-Requested-With":"XMLHttpRequest","X-CSRFToken":s.Cookies["csrftoken"],"X-IG-D":"www","X-WebDeviceId":s.Cookies["ig_did"],"X-FB-LSD":t["lsd"],"X-FB-Friendly-Name":name,"X-ASBD-ID":"359341","Sec-Fetch-Site":"same-origin","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty"}
 b,e:=c.request(ctx,"POST",path,form,h)
 if e!=nil{return nil,e} // Never automatically repeat an ambiguous mutation.
 b=bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte("for (;;);")))
 var m Object
 if adaptiveAllowed(name,path){m,e=decodeGraphQLRead(b)}else{m,e=Decode(b)}
 if e!=nil{if isSocialQuery(name)||adaptiveAllowed(name,path){return nil,&socialProtocolError{"INVALID_GRAPHQL_RESPONSE"}};return nil,e}
 if Int(m["error"])==1357001||Int(m["error"])==1357004{c.tokens=nil;return nil,fmt.Errorf("%w: expired page token; retry only after inspecting the operation",ErrDrift)}
 if m["error"]!=nil||m["errors"]!=nil{if isSocialQuery(name)||adaptiveAllowed(name,path){return nil,withGraphQLDiagnostic(classifySocialGraphQLError(m),m,name,vars)};return nil,fmt.Errorf("%w: %s returned GraphQL errors",ErrDrift,name)}
 if Obj(m["data"])==nil{return nil,fmt.Errorf("%w: missing data",ErrDrift)}
 if layout!=""{m,e=normalizeReadLayout(m,name,path,layout);if e!=nil{return nil,e}}
 c.s.LastValidatedAt=time.Now().UTC()
 return m,nil
}
func flags() Object{return Object{"__relay_internal__pv__IGDPinnedThreadsRenderEnabledGKrelayprovider":true,"__relay_internal__pv__IGDMaxUnreadMessagesCountrelayprovider":5,"__relay_internal__pv__IGDThreadListActionsEnabledGKrelayprovider":true}}
func inboxReadVariables(device string)Object{
 v:=flags();v["device_id_for_iris_subscription"]=device;v["__relay_internal__pv__IGDIsProfessionalAccountGKrelayprovider"]=false;return v
}
func (c *Client) Inbox(ctx context.Context)(Object,error){
 m,e:=c.Query(ctx,c.p.Inbox,"PolarisDirectInboxQuery",inboxReadVariables(c.Session().DeviceID));if e!=nil{return nil,e}
 out,e:=decodeInboxRead(m);c.observeReadDecode("PolarisDirectInboxQuery","/api/graphql",e);return out,e
}
func decodeInboxRead(m Object)(Object,error){
 out:=Obj(Obj(m["data"])["get_slide_mailbox_for_iris_subscription"])
 if out==nil||out["threads_by_folder"]==nil{return nil,fmt.Errorf("%w: inbox schema changed",ErrDrift)}
 meta:=Obj(Obj(m["extensions"])["server_metadata"]);ms:=Int(meta["request_start_time_ms"]);if ms==0{ms=time.Now().UnixMilli()};out["snapshot_at_ms"]=ms
 return out,nil
}
func (c *Client) Thread(ctx context.Context,key string,limit int)(Object,error){
 m,e:=c.Query(ctx,c.p.Thread,"IGDThreadDetailQuery",Object{"min_uq_seq_id":nil,"thread_fbid":key,"__relay_internal__pv__IGDEnableOffMsysChatThemesQErelayprovider":false,"__relay_internal__pv__IGDInitialMessagePageCountrelayprovider":limit})
 if e!=nil{return nil,e};v:=Obj(Obj(Obj(m["data"])["get_slide_thread_nullable"])["as_ig_direct_thread"]);if v==nil{return nil,fmt.Errorf("%w: missing thread",ErrDrift)};return v,nil
}
func (c *Client) SendText(ctx context.Context,thread,text,reply string)(Object,error){
 return c.sendText(ctx,thread,nil,text,reply,nil,nil)
}
var lastTextContext atomic.Int64

// NewTextContext preserves the web client's decimal time-based context format.
func NewTextContext() string {
 for {
  previous:=lastTextContext.Load()
  value:=max(time.Now().UnixNano()>>1,previous+1)
  if lastTextContext.CompareAndSwap(previous,value){return strconv.FormatInt(value,10)}
 }
}

func (c *Client) SendTextWithContextID(ctx context.Context,thread,text,reply,contextID string)(Object,error){
 return c.sendTextWithContextID(ctx,thread,nil,text,reply,nil,nil,contextID)
}
func (c *Client) sendText(ctx context.Context,thread string,recipients []string,text,reply string,forwarded,own any)(Object,error){
 return c.sendTextWithContextID(ctx,thread,recipients,text,reply,forwarded,own,NewTextContext())
}
func (c *Client) sendTextWithContextID(ctx context.Context,thread string,recipients []string,text,reply string,forwarded,own any,contextID string)(Object,error){
 var r,tid any;if reply!=""{r=reply};if thread!=""{tid=thread}
 m,e:=c.Query(ctx,c.p.Text,"IGDirectTextSendMutation",Object{"text":Object{"sensitive_string_value":text},"ig_thread_igid":tid,"recipient_igids":recipients,"offline_threading_id":contextID,"send_attribution":"igd_web_chat_tab:in_thread","mentions":[]string{},"mentioned_user_ids":[]string{},"commands":nil,"forwarded_from_thread_id":forwarded,"is_forwarded_from_own_message":own,"replied_to_client_context":nil,"replied_to_item_id":nil,"reply_to_message_id":r,"sampled":nil})
 if e!=nil{return nil,e};out:=Obj(Obj(m["data"])["xig_direct_text_send_with_slide_messaging_response"]);if out==nil||Str(out["message_id"])==""{return nil,fmt.Errorf("%w: send confirmation missing; do not automatically retry",ErrDrift)};return out,nil
}

func (c *Client) InboxPage(ctx context.Context,mailbox,cursor string,limit int)(Object,error){
 v:=flags();v["count"]=limit;v["cursor"]=cursor;v["folder"]="INBOX";v["id"]=mailbox;v["newer_than_timestamp_ms"]=nil
 m,e:=c.Query(ctx,c.p.InboxPage,"IGDThreadListOffMsysPaginationQuery",v);if e!=nil{return nil,e}
 out:=Obj(Obj(Obj(m["data"])["fetch__SlideMailbox"])["threads_by_folder"]);if out==nil{return nil,fmt.Errorf("%w: inbox page missing",ErrDrift)}
 return Object{"threads_by_folder":out},nil
}
func (c *Client) History(ctx context.Context,fbid,cursor string,limit int)(Object,error){
 m,e:=c.Query(ctx,c.p.History,"IGDMessageListOffMsysQuery",Object{"after":cursor,"before":nil,"first":limit,"last":nil,"id":fbid,"newer_than_message_id":nil,"older_than_message_id":nil,"__relay_internal__pv__IGDInitialMessagePageCountrelayprovider":limit});if e!=nil{return nil,e}
 t:=Obj(Obj(Obj(m["data"])["fetch__SlideThread"])["as_ig_direct_thread"]);if t==nil||t["slide_messages"]==nil{return nil,fmt.Errorf("%w: history page missing",ErrDrift)};return t,nil
}

var usernamePattern=regexp.MustCompile("^[A-Za-z0-9._]{1,30}$")
var ErrUsername = errors.New("invalid Instagram username")
var ErrRecipient = errors.New("recipient not confirmed")
var profileIDPatterns=[]*regexp.Regexp{regexp.MustCompile("\"profile_id\":\"([0-9]+)\""),regexp.MustCompile("\"page_id\":\"profilePage_([0-9]+)\"")}
func(c *Client) LookupUser(ctx context.Context,username string)(Object,error){
 username=strings.TrimPrefix(strings.TrimSpace(username),"@");if !usernamePattern.MatchString(username){return nil,ErrUsername}
 // Resolve directly through the observed web-profile endpoint first. The
 // previous HTML parser depends on a page bootstrap schema that can disappear.
 u,e:=c.lookupWebProfile(ctx,username)
 if e==nil{return u,nil}
 // Never attempt another endpoint after authentication, rate-limit, network
 // or explicit recipient-confirmation failures.
 var status *upstreamHTTPError
 // A missing read-only endpoint is distinct from authentication and throttling.
 // Try the documented HTML/GraphQL lookup once; never retry an explicit
 // mismatched recipient or a denied/rate-limited request.
 if !errors.Is(e,ErrDrift)&&!(errors.As(e,&status)&&status.status==404){return nil,e}
 return c.lookupHTMLProfile(ctx,username)
}
func normalizeRecipient(u Object,username string)(Object,error){
 if u==nil{return nil,ErrRecipient}
 name:=Str(u["username"]);id:=Str(u["id"]);pk:=Str(u["pk"])
 if !strings.EqualFold(name,username){return nil,ErrRecipient}
 if ValidThreadID(id)&&ValidThreadID(pk)&&id!=pk{return nil,ErrRecipient}
 if !ValidThreadID(id){id=pk}
 if !ValidThreadID(id){return nil,fmt.Errorf("%w: profile ID unavailable",ErrDrift)}
 return Object{"id":id,"username":name,"full_name":Str(u["full_name"]),"profile_pic_url":Str(u["profile_pic_url"])},nil
}
func(c *Client) lookupWebProfile(ctx context.Context,username string)(Object,error){
 c.mu.Lock();defer c.mu.Unlock()
 s:=c.sessionLocked()
 path:="/api/v1/users/web_profile_info/?"+url.Values{"username":{username}}.Encode()
 b,e:=c.request(ctx,"GET",path,nil,map[string]string{"Accept":"application/json, */*","Referer":Origin+"/","X-IG-App-ID":c.p.AppID,"X-ASBD-ID":"359341","X-Requested-With":"XMLHttpRequest","X-CSRFToken":s.Cookies["csrftoken"],"X-IG-D":"www","X-WebDeviceId":s.Cookies["ig_did"],"Accept-Language":"en-US,en;q=0.9","Sec-Fetch-Site":"same-origin","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty"})
 if e!=nil{return nil,e}
 raw,e:=Decode(b);if e!=nil{return nil,e}
 data:=Obj(raw["data"]);if data==nil{return nil,fmt.Errorf("%w: web profile schema unavailable",ErrDrift)}
 if data["user"]==nil{return nil,ErrRecipient}
 return normalizeRecipient(Obj(data["user"]),username)
}
func(c *Client) lookupHTMLProfile(ctx context.Context,username string)(Object,error){
 c.mu.Lock()
 b,e:=c.request(ctx,"GET","/"+username+"/",nil,map[string]string{"Accept":"text/html,application/xhtml+xml","Accept-Language":"en-US,en;q=0.9","Upgrade-Insecure-Requests":"1","Sec-Fetch-Site":"none","Sec-Fetch-Mode":"navigate","Sec-Fetch-User":"?1","Sec-Fetch-Dest":"document"})
 c.mu.Unlock()
 if e!=nil{var status *upstreamHTTPError;if errors.As(e,&status)&&status.status==404{return nil,ErrRecipient};return nil,e}
 uid:="";for _,p:=range profileIDPatterns{m:=p.FindSubmatch(b);if len(m)>1{uid=string(m[1]);break}}
 if uid==""{return nil,fmt.Errorf("%w: profile not found or unsupported",ErrDrift)}
 raw,e:=c.queryReferer(ctx,c.p.UserProfile,"PolarisProfilePageContentQuery",profileContentVariables(uid),Origin+"/"+username+"/")
 if e!=nil{return nil,e};u:=Obj(Obj(raw["data"])["user"]);if u==nil{return nil,ErrRecipient}
 // The HTML candidate must agree with the authenticated profile response.
 v,e:=normalizeRecipient(u,username);if e!=nil{return nil,e};if Str(v["id"])!=uid{return nil,ErrRecipient};return v,nil
}
func(c *Client) SendNew(ctx context.Context,username,expectedID,text string)(Object,error){
 u,e:=c.LookupUser(ctx,username);if e!=nil{return nil,e};uid:=Str(u["id"])
 if uid==""||uid!=expectedID{return nil,ErrRecipient}
 return c.sendText(ctx,"",[]string{uid},text,"",nil,nil)
}

func profileContentVariables(uid string)Object{return Object{"enable_integrity_filters":true,"id":uid,"render_surface":"PROFILE","__relay_internal__pv__PolarisCannesGuardianExperienceEnabledrelayprovider":true,"__relay_internal__pv__PolarisCASB976ProfileEnabledrelayprovider":false,"__relay_internal__pv__PolarisWebSchoolsEnabledrelayprovider":false,"__relay_internal__pv__PolarisRepostsConsumptionEnabledrelayprovider":false,"__relay_internal__pv__PolarisShortDramaEnabledrelayprovider":false}}
