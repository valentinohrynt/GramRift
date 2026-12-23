package main

import(
 "context"
 "crypto/rand"
 "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "path/filepath"
 "strings"
 "strconv"
 "regexp"
 "time"
 "sync/atomic"
 "github.com/valentinohrynt/GramRift/internal/gateway"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
 "github.com/valentinohrynt/GramRift/internal/store"
 "github.com/valentinohrynt/GramRift/internal/webhook"
)

//go:embed index.html openapi.json icon.webp logo.svg swagger/*
var web embed.FS
func env(k,fallback string)string{if v:=os.Getenv(k);v!=""{return v};return fallback}
func webhookSecret(dir string)(string,error){
 if v:=env("INSTAGRAM_WEBHOOK_SECRET",os.Getenv("GRAMRIFT_WEBHOOK_SECRET"));v!=""{
  if len(v)<32{return "",errors.New("webhook secret must contain at least 32 characters")};return v,nil
 }
 p:=filepath.Join(dir,"webhook-secret")
 if b,e:=os.ReadFile(p);e==nil{v:=strings.TrimSpace(string(b));if len(v)<32{return "",errors.New("invalid webhook secret file")};return v,nil}else if !os.IsNotExist(e){return "",e}
 var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 v:=hex.EncodeToString(b[:]);return v,os.WriteFile(p,[]byte(v+"\n"),0600)
}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,status int,msg string){write(w,status,map[string]string{"error":msg})}
func safeInput(r *http.Request,v any)error{d:=json.NewDecoder(io.LimitReader(r.Body,64<<10));d.DisallowUnknownFields();if e:=d.Decode(v);e!=nil{return e};var extra any;if d.Decode(&extra)!=io.EOF{return errors.New("unexpected trailing JSON")};return nil}
func main(){
 if e:=loadDotEnv(".env");e!=nil{log.Fatal(e)}
 if e:=instagram.ValidateEgressProxy();e!=nil{log.Fatal(e)}
 addr,e:=localAddr();if e!=nil{log.Fatal(e)}
 dir,e:=filepath.Abs(env("GRAMRIFT_DATA","data"));if e!=nil{log.Fatal(e)};if e=os.MkdirAll(dir,0700);e!=nil{log.Fatal(e)}
 dir,e=filepath.EvalSymlinks(dir);if e!=nil{log.Fatal(e)}
 dataLock,e:=lockDataDirectory(dir);if e!=nil{log.Fatal("GramRift data directory already in use or unavailable: ",e)};defer dataLock.Close()
 if reset,e:=applyFactoryReset(dir);e!=nil{log.Fatal("Factory reset incomplete; startup blocked: ",e)}else if reset{log.Print("Factory reset complete; starting from deployment defaults")}
 if e:=instagram.CleanupAutopilotTemps(dir);e!=nil{log.Print("Autopilot temporary cleanup incomplete; inspect local storage")}
 target:=strings.TrimSpace(env("INSTAGRAM_WEBHOOK",os.Getenv("GRAMRIFT_WEBHOOK_URL")))
 secret:="";if target!=""{secret,e=webhookSecret(dir);if e!=nil{log.Fatal(e)}}
 host,portText,_:=net.SplitHostPort(addr);port,e:=strconv.Atoi(portText);if e!=nil{log.Fatal("invalid APP_PORT")}
 uiEnabled,e:=strconv.ParseBool(env("APP_UI_ENABLED","true"));if e!=nil{log.Fatal("invalid APP_UI_ENABLED")}
 outgoing,e:=strconv.ParseBool(env("INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING","false"));if e!=nil{log.Fatal("invalid INSTAGRAM_WEBHOOK_INCLUDE_OUTGOING")}
 auto,e:=strconv.ParseBool(env("INSTAGRAM_AUTO_RECONNECT","true"));if e!=nil{log.Fatal("invalid INSTAGRAM_AUTO_RECONNECT")}
 settings,e:=OpenSettings(dir,Settings{Host:host,Port:port,Auth:env("APP_BASIC_AUTH","admin:admin"),UIEnabled:uiEnabled,Chrome:os.Getenv("GRAMRIFT_CHROME"),AutoReconnect:auto,WebhookURL:target,WebhookSecret:secret,WebhookEvents:os.Getenv("INSTAGRAM_WEBHOOK_EVENTS"),IncludeOutgoing:outgoing});if e!=nil{log.Fatal(e)}
 initial:=settings.Get();addr=initial.Address();uiEnabled=initial.UIEnabled
 s,e:=store.Open(filepath.Join(dir,"gateway.db"));if e!=nil{log.Fatal(e)};defer s.DB.Close()
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer cancel()
 g:=gateway.New(ctx,dir,initial.Chrome,initial.WebhookURL,s)
 go webhook.RunDynamic(ctx,s,func()(string,string,webhook.Filter){
  c:=settings.Get();filter,_:=webhook.NewFilter(c.WebhookEvents,strconv.FormatBool(c.IncludeOutgoing));return c.WebhookURL,c.WebhookSecret,filter
 })
 if g.HasSession()&&initial.AutoReconnect{_ =g.Start(false)}
 profiles,e:=openProfiles(ctx,dir,settings,g,s);if e!=nil{log.Fatal("profile storage: ",e)}
 ops,e:=openOperations(dir);if e!=nil{log.Fatal(e)}
 keys,e:=openKeys(dir);if e!=nil{log.Fatal(e)}
 maint,e:=openMaintenance(dir);if e!=nil{log.Fatal(e)}
 operators,e:=openOperators(dir);if e!=nil{log.Fatal(e)}
 go ops.monitor(ctx,profiles)
 go maint.run(ctx,profiles,ops)
 current:=func(r *http.Request)*runtimeProfile{return r.Context().Value(profileContextKey{}).(*runtimeProfile)}
 mux:=http.NewServeMux()
 var resetPending atomic.Bool
 mux.HandleFunc("POST /app/settings/factory-reset",factoryResetHandler(dir,&resetPending,cancel,func(r *http.Request)bool{accounts,_:=parseAuth(settings.Get().Auth);return authorized(r,accounts)}))
 doc:=openDoctor(dir)
 doc.routes(mux,current,ops)
 protocolCenterRoutes(mux,current,doc)
 gh:=autopilot.NewGitHubClient(os.Getenv("GRAMRIFT_AUTOPILOT_GITHUB_TOKEN"))
 autopilotRoutes(mux,current,gh)
 autopilotDone:=make(chan struct{})
 go func(){defer close(autopilotDone);runAutopilot(ctx,profiles,doc,gh)}()
 incomingMedia:=newIncomingMedia();incomingMedia.routes(mux,current);go incomingMedia.run(ctx,profiles)
 social:=newSocial();social.routes(mux,current);go social.run(ctx,profiles);go social.webWatchRun(ctx,profiles);go social.webScheduleRun(ctx,profiles)
 mux.HandleFunc("GET /{$}",func(w http.ResponseWriter,r *http.Request){if !uiEnabled{http.NotFound(w,r);return};b,_:=web.ReadFile("index.html");w.Header().Set("Content-Type","text/html; charset=utf-8");w.Write(b)})
 mux.HandleFunc("GET /logo.svg",func(w http.ResponseWriter,r *http.Request){b,_:=web.ReadFile("logo.svg");w.Header().Set("Content-Type","image/svg+xml");_,_=w.Write(b)})
 mux.HandleFunc("GET /icon.webp",func(w http.ResponseWriter,r *http.Request){b,_:=web.ReadFile("icon.webp");w.Header().Set("Content-Type","image/webp");_,_=w.Write(b)})
 mux.HandleFunc("GET /user/{username}",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.LookupUser(r.Context(),r.PathValue("username"));if e!=nil{switch{case errors.Is(e,instagram.ErrUsername):fail(w,400,"invalid Instagram username");case errors.Is(e,instagram.ErrRecipient):fail(w,404,"recipient not confirmed; check the exact username and account accessibility");case errors.Is(e,instagram.ErrAuth):fail(w,409,"Instagram session or lookup permission rejected; validate session");case errors.Is(e,instagram.ErrRate):fail(w,429,"Instagram rate limited lookup; wait before trying again");default:fail(w,502,"Instagram web profile lookup unavailable; check protocol")};return};write(w,200,v)
 })
 mux.HandleFunc("POST /send/new",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;
  var in struct{Username string "json:\"username\"";ID string "json:\"recipient_id\"";Message string "json:\"message\""}
  if safeInput(r,&in)!=nil||in.Username==""||in.ID==""||strings.TrimSpace(in.Message)==""||len(in.Message)>10000{fail(w,400,"confirmed recipient and message required");return}
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.SendNew(r.Context(),in.Username,in.ID,in.Message);if e!=nil{if errors.Is(e,instagram.ErrRecipient)||errors.Is(e,instagram.ErrUsername){fail(w,409,"recipient confirmation changed; resolve the username again before sending");return};fail(w,502,"send not confirmed; check Instagram before retrying");return};write(w,200,publicMessageResponse(v))
 })
 mux.HandleFunc("GET /swagger/",func(w http.ResponseWriter,r *http.Request){
  path:=strings.TrimPrefix(r.URL.Path,"/swagger/");if path==""{path="index.html"}
  mime:=map[string]string{"index.html":"text/html; charset=utf-8","swagger-ui-bundle.js":"application/javascript","swagger-ui.css":"text/css","init.js":"application/javascript","LICENSE":"text/plain"}[path];if mime==""{http.NotFound(w,r);return}
  b,e:=web.ReadFile("swagger/"+path);if e!=nil{http.NotFound(w,r);return}
  w.Header().Set("Content-Type",mime);w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'; object-src 'none'");_,_=w.Write(b)
 })
 mux.HandleFunc("GET /openapi.json",func(w http.ResponseWriter,r *http.Request){b,_:=web.ReadFile("openapi.json");w.Header().Set("Content-Type","application/json");_,_=w.Write(b)})
 mux.HandleFunc("GET /app/event-feed",func(w http.ResponseWriter,r *http.Request){p:=current(r);eventFeed(w,r,p.s,p.g.Account())})
 mux.HandleFunc("GET /ws/events",func(w http.ResponseWriter,r *http.Request){p:=current(r);liveEvents(ctx,p.g,p.s)(w,r)})
 mux.HandleFunc("GET /health",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]string{"status":"ok"})})
 api:=http.NewServeMux()
 api.HandleFunc("GET /api/v1/status",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;write(w,200,g.Status())})
 api.HandleFunc("POST /api/v1/session/login",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;if e:=g.Start(true);e!=nil{fail(w,409,e.Error());return};write(w,202,g.Status())})
 api.HandleFunc("POST /api/v1/session/reconnect",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;if e:=g.Start(false);e!=nil{fail(w,409,e.Error());return};write(w,202,g.Status())})
 api.HandleFunc("POST /api/v1/session/disconnect",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;g.Stop();write(w,202,g.Status())})
 api.HandleFunc("GET /api/v1/events",func(w http.ResponseWriter,r *http.Request){p:=current(r);g,s:=p.g,p.s;ev,e:=s.Recent(r.Context(),g.Account());if e!=nil{fail(w,500,"event store unavailable");return};if _,ok:=requestOperator(r);ok{for _,v:=range ev{if delivery,ok:=v["delivery"].(map[string]any);ok{delete(delivery,"destinations")}}};write(w,200,ev)})
 api.HandleFunc("GET /api/v1/inbox",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.Inbox(r.Context());if e!=nil{fail(w,502,"inbox request failed; check session and protocol");return};write(w,200,v)})
 api.HandleFunc("GET /api/v1/threads/{key}",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.Thread(r.Context(),r.PathValue("key"),20);if e!=nil{fail(w,502,"thread request failed");return};write(w,200,v)})
 api.HandleFunc("POST /api/v1/messages/text",func(w http.ResponseWriter,r *http.Request){sendTextHandler(w,r,current(r))})
 // Preserve the initial versioned paths; short paths follow the GOWA convention.
 mux.Handle("/api/",api)
 for _,route:=range []struct{method,external,internal string}{
  {"GET","/app/status","/api/v1/status"},
  {"POST","/app/login","/api/v1/session/login"},
  {"POST","/app/reconnect","/api/v1/session/reconnect"},
  {"POST","/app/disconnect","/api/v1/session/disconnect"},
  {"GET","/chats","/api/v1/inbox"},
  {"GET","/app/events","/api/v1/events"},
  {"POST","/send/message","/api/v1/messages/text"},
 }{
  route:=route
  mux.HandleFunc(route.method+" "+route.external,func(w http.ResponseWriter,r *http.Request){
   copy:=r.Clone(r.Context());copy.URL.Path=route.internal;api.ServeHTTP(w,copy)
  })
 }
 mux.HandleFunc("GET /send/message/status",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);textSendStatus(w,r,p.s,textSendAccount(p))
 })
 mux.HandleFunc("GET /send/media/status",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);mediaSendStatus(w,r,p.s,textSendAccount(p))
 })
 mux.HandleFunc("GET /chat/{key}/messages",func(w http.ResponseWriter,r *http.Request){
  key:=r.PathValue("key");if strings.Contains(key,"/"){fail(w,400,"invalid chat ID");return}
  copy:=r.Clone(r.Context());copy.URL.Path="/api/v1/threads/"+key;api.ServeHTTP(w,copy)
 })
 mux.HandleFunc("POST /send/media",func(w http.ResponseWriter,r *http.Request){p:=current(r);g:=p.g;
  r.Body=http.MaxBytesReader(w,r.Body,instagram.MaxMediaSize+(1<<20))
  if e:=r.ParseMultipartForm(1<<20);e!=nil{fail(w,400,"invalid or oversized media upload");return}
  defer r.MultipartForm.RemoveAll()
  thread:=r.FormValue("thread_fbid");if !instagram.ValidThreadID(thread){fail(w,400,"valid thread_fbid required");return}
  if rejectGroupThread(w,g,thread){return}
  keys:=r.Header.Values("Idempotency-Key")
  if len(keys)>1||(len(keys)==1&&!textKeyPattern.MatchString(keys[0])){fail(w,400,"Idempotency-Key must contain 8-128 letters, digits or . _ ~ -");return}
  key:="";if len(keys)==1{key=keys[0]}
  file,h,e:=r.FormFile("file");if e!=nil{fail(w,400,"file required");return};defer file.Close()
  b,e:=io.ReadAll(io.LimitReader(file,instagram.MaxMediaSize+1));if e!=nil||len(b)>instagram.MaxMediaSize{fail(w,400,"media exceeds 24 MiB");return}
  voice:=r.FormValue("voice")=="true"
  if _,e=instagram.MediaType(h.Filename,b,voice);e!=nil{fail(w,400,e.Error());return}
  account:=textSendAccount(p)
  var submit mediaSendFunc
  c,e:=g.Client()
  if e==nil{client:=c;submit=func(ctx context.Context,thread,name string,data []byte,voice bool,reply string)(instagram.Object,error){return client.SendMedia(ctx,thread,name,data,voice,reply)}}
  if key==""&&submit==nil{fail(w,409,e.Error());return}
  input:=mediaSendInput{Thread:thread,Name:h.Filename,Data:b,Voice:voice,Reply:r.FormValue("reply_to_message_id")}
  sendMediaOnce(w,r,p.s,account,key,input,submit,func(stage,reason string,unknown bool){doc.recordMedia(p.id,stage,reason,unknown);log.Printf("media failure stage=%s reason=%s outcome_unknown=%t",stage,reason,unknown)})
 })
 mux.HandleFunc("POST /chat/read",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;
  var in struct{Chat string "json:\"chat_id\"";Message string "json:\"message_id\""}
  if safeInput(r,&in)!=nil||in.Chat==""||in.Message==""{fail(w,400,"chat_id and message_id required");return}
  in.Message=canonicalReplyID(in.Message)
  if rejectGroupThread(w,g,in.Chat){return}
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.MarkRead(r.Context(),in.Chat,in.Message);if e!=nil{fail(w,502,"mark read failed");return};write(w,200,v)
 })
 mux.HandleFunc("POST /chat/mute",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;
  var in struct{Thread string "json:\"thread_fbid\"";Seconds int "json:\"seconds\""}
  if safeInput(r,&in)!=nil||in.Thread==""||(in.Seconds!=0&&in.Seconds!=-1&&in.Seconds!=28800&&in.Seconds!=86400){fail(w,400,"thread_fbid and supported mute duration required");return}
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.Mute(r.Context(),in.Thread,in.Seconds);if e!=nil{fail(w,502,"mute operation failed");return};write(w,200,v)
 })
 mux.HandleFunc("GET /chats/requests",func(w http.ResponseWriter,r *http.Request){
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.PendingRequests(r.Context(),r.URL.Query().Get("cursor"));if e!=nil{fail(w,502,"message requests unavailable in this web session");return};write(w,200,v)
 })
 mux.HandleFunc("POST /chat/request/decline",func(w http.ResponseWriter,r *http.Request){
  var in struct{Thread string "json:\"thread_id\""};if safeInput(r,&in)!=nil||!instagram.ValidThreadID(in.Thread){fail(w,400,"valid request thread required");return}
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};if e=c.DeclineRequest(r.Context(),in.Thread);e!=nil{fail(w,502,"decline not confirmed; inspect Instagram");return};write(w,200,map[string]string{"status":"declined"})
 })
 mux.HandleFunc("POST /send/native-share",func(w http.ResponseWriter,r *http.Request){
  var in struct{Thread string "json:\"thread_id\"";Kind string "json:\"kind\"";Media string "json:\"media_id\""};if safeInput(r,&in)!=nil{fail(w,400,"invalid native share");return}
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.NativeShare(r.Context(),in.Thread,in.Kind,in.Media);if e!=nil{fail(w,502,"native share unsupported or unconfirmed; check Instagram before retrying");return};write(w,200,v)
 })
 mux.HandleFunc("POST /send/forward-media",func(w http.ResponseWriter,r *http.Request){
  var in struct{Source string "json:\"source_chat_id\"";Destination string "json:\"destination_chat_id\"";Attachment string "json:\"attachment_id\"";Own bool "json:\"is_from_me\""};if safeInput(r,&in)!=nil{fail(w,400,"invalid forward request");return}
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.ForwardMedia(r.Context(),in.Source,in.Destination,in.Attachment,in.Own);if e!=nil{fail(w,502,"media forward unconfirmed; inspect destination before retrying");return};write(w,200,v)
 })
 mux.HandleFunc("POST /chat/request/approve",func(w http.ResponseWriter,r *http.Request){
  var in struct{Thread string "json:\"thread_id\""};if safeInput(r,&in)!=nil||!instagram.ValidThreadID(in.Thread){fail(w,400,"valid request thread required");return}
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};if e=c.ApproveRequest(r.Context(),in.Thread);e!=nil{fail(w,502,"approval not confirmed; inspect Instagram before retrying");return};write(w,200,map[string]string{"status":"approved"})
 })
 mux.HandleFunc("GET /chat/{thread}/receipts",func(w http.ResponseWriter,r *http.Request){
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.ReadReceipts(r.Context(),r.PathValue("thread"));if e!=nil{fail(w,502,"read receipt map unavailable");return};write(w,200,v)
 })
 mux.HandleFunc("POST /chat/message-action",func(w http.ResponseWriter,r *http.Request){
  var in instagram.MessageAction;if safeInput(r,&in)!=nil{fail(w,400,"invalid action");return};in.MessageID=canonicalReplyID(in.MessageID)
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.MessageAction(r.Context(),in);if e!=nil{fail(w,502,"action rejected or outcome unknown; inspect Instagram before retrying");return};write(w,200,v)
 })
 mux.HandleFunc("POST /send/forward-text",func(w http.ResponseWriter,r *http.Request){
  var in struct{Source string "json:\"source_chat_id\"";Destination string "json:\"destination_chat_id\"";Text string "json:\"text\"";Own bool "json:\"is_from_me\""}
  if safeInput(r,&in)!=nil{fail(w,400,"invalid forward request");return};c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.ForwardText(r.Context(),in.Source,in.Destination,in.Text,in.Own);if e!=nil{fail(w,502,"forward unconfirmed; inspect destination before retrying");return};write(w,200,v)
 })
 mux.HandleFunc("POST /chat/group-action",func(w http.ResponseWriter,r *http.Request){
  var in instagram.GroupAction;if safeInput(r,&in)!=nil{fail(w,400,"invalid group request");return}
  c,e:=current(r).g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.GroupAction(r.Context(),in);if e!=nil{fail(w,502,"group action rejected or unconfirmed; check Instagram permissions");return};write(w,200,v)
 })
 mux.HandleFunc("GET /app/auto-read",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]bool{"enabled":current(r).g.AutoReadEnabled()})})
 mux.HandleFunc("PUT /app/auto-read",func(w http.ResponseWriter,r *http.Request){var in struct{Enabled bool "json:\"enabled\""};if safeInput(r,&in)!=nil{fail(w,400,"invalid auto-read setting");return};if e:=current(r).g.SetAutoRead(in.Enabled);e!=nil{fail(w,409,e.Error());return};write(w,200,map[string]bool{"enabled":in.Enabled})})
 mux.HandleFunc("GET /app/recovery",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]bool{"enabled":current(r).g.RecoveryEnabled()})})
 mux.HandleFunc("PUT /app/recovery",func(w http.ResponseWriter,r *http.Request){
  var in struct{Enabled bool "json:\"enabled\""};if safeInput(r,&in)!=nil{fail(w,400,"invalid recovery setting");return}
  if e:=current(r).g.SetRecovery(in.Enabled);e!=nil{fail(w,409,e.Error());return};write(w,200,map[string]bool{"enabled":in.Enabled})
 })
 mux.HandleFunc("GET /app/transport",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]string{"mode":current(r).g.TransportMode()})})
 mux.HandleFunc("PUT /app/transport",func(w http.ResponseWriter,r *http.Request){
  var in struct{Mode string "json:\"mode\""};if safeInput(r,&in)!=nil{fail(w,400,"invalid transport");return};if e:=current(r).g.SetTransport(in.Mode);e!=nil{fail(w,409,e.Error());return};write(w,200,map[string]string{"mode":in.Mode})
 })
 // Dedicated typing route keeps send keys away from general Iris actions.
 mux.HandleFunc("POST /chat/typing",func(w http.ResponseWriter,r *http.Request){
  g:=current(r).g
  var in struct{Chat string `json:"chat_id"`;Active *bool `json:"active"`}
  if safeInput(r,&in)!=nil||!regexp.MustCompile("^[0-9]{1,80}$").MatchString(in.Chat)||in.Active==nil{fail(w,400,"valid chat_id and explicit active boolean required");return}
  if rejectGroupThread(w,g,in.Chat){return}
  if !g.IrisReady(){write(w,503,map[string]any{"error":"typing unavailable: Iris transport is not connected","capability":"typing","available":false});return}
  activity:="0";if *in.Active{activity="1"}
  v,e:=g.IrisAction(r.Context(),instagram.Object{"thread_id":in.Chat,"action":"indicate_activity","activity_status":activity});if e!=nil{fail(w,502,"typing acknowledgement unavailable");return};write(w,200,map[string]any{"status":"acknowledged","payload":v})
 })
 mux.HandleFunc("POST /chat/iris-action",func(w http.ResponseWriter,r *http.Request){
  var in struct{Chat string "json:\"chat_id\"";Action string "json:\"action\"";Item string "json:\"item_id\"";Emoji string "json:\"emoji\"";Media string "json:\"media_id\"";Clip bool "json:\"is_clip\"";Active bool "json:\"active\""}
  if safeInput(r,&in)!=nil||!regexp.MustCompile("^[0-9]{1,80}$").MatchString(in.Chat){fail(w,400,"valid chat_id required");return}
  p:=instagram.Object{"thread_id":in.Chat}
  switch in.Action{
  case "typing":p["action"]="indicate_activity";p["activity_status"]="0";if in.Active{p["activity_status"]="1"}
  case "reaction":
   if in.Item==""||len(in.Item)>512||len(in.Emoji)>64{fail(w,400,"valid Iris item_id and emoji required");return}
   p["action"]="send_item";p["item_type"]="reaction";p["item_id"]=in.Item;p["node_type"]="item";p["reaction_type"]="like";p["reaction_status"]="created";if in.Emoji==""{p["reaction_status"]="deleted"};p["target_item_type"]="text";p["emoji"]=in.Emoji
  case "share":
   if !regexp.MustCompile("^[0-9]{1,30}$").MatchString(in.Media){fail(w,400,"valid Instagram media ID required");return}
   p["action"]="send_item";p["item_type"]="media_share";if in.Clip{p["item_type"]="clip_share"};p["media_id"]=in.Media
  default:fail(w,400,"unsupported Iris action");return
  }
  g:=current(r).g;v,e:=g.IrisAction(r.Context(),p);if e!=nil{fail(w,502,e.Error());return};write(w,200,map[string]any{"status":"acknowledged","payload":v})
 })
 mux.HandleFunc("GET /chat/{key}/reconcile",func(w http.ResponseWriter,r *http.Request){
  minutes:=30;if raw:=r.URL.Query().Get("minutes");raw!=""{n,e:=strconv.Atoi(raw);if e!=nil||n<1||n>1440{fail(w,400,"minutes must be 1–1440");return};minutes=n}
  v,e:=current(r).g.ReconcileThread(r.Context(),r.PathValue("key"),time.Now().Add(-time.Duration(minutes)*time.Minute));if e!=nil{fail(w,502,"history comparison unavailable");return};write(w,200,v)
 })
 mux.HandleFunc("GET /app/deployment",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]any{"remote_browser":os.Getenv("GRAMRIFT_REMOTE_BROWSER")=="true","viewer_port":18745})})
 mux.HandleFunc("GET /app/diagnostics",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);diagnostics:=p.g.Diagnostics()
  if queue,e:=p.s.DeliveryQueue(r.Context(),p.g.Account());e==nil{diagnostics["webhook_queue"]=queue}
  write(w,200,diagnostics)
 })
 mux.HandleFunc("GET /app/session",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;write(w,200,g.SessionInfo())})
 mux.HandleFunc("POST /app/session/validate",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;if e:=g.Validate(r.Context());e!=nil{fail(w,409,"session validation failed; check connection");return};write(w,200,g.SessionInfo())})
 mux.HandleFunc("DELETE /app/session",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;if e:=g.Forget();e!=nil{fail(w,409,"disconnect first or check local storage");return};write(w,200,g.SessionInfo())})
 mux.HandleFunc("GET /chats/page",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;
  mailbox,cursor:=r.URL.Query().Get("mailbox_id"),r.URL.Query().Get("cursor")
  if mailbox==""||cursor==""||len(cursor)>4096{fail(w,400,"mailbox_id and cursor required");return}
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.InboxPage(r.Context(),mailbox,cursor,20);if e!=nil{fail(w,502,"inbox page failed");return};write(w,200,v)
 })
 mux.HandleFunc("GET /chat/{fbid}/history",func(w http.ResponseWriter,r *http.Request){g:=current(r).g;
  cursor:=r.URL.Query().Get("cursor");if cursor==""||len(cursor)>4096{fail(w,400,"cursor required");return}
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.History(r.Context(),r.PathValue("fbid"),cursor,20);if e!=nil{fail(w,502,"history page failed");return};write(w,200,v)
 })
 mux.HandleFunc("POST /app/events/{id}/retry",func(w http.ResponseWriter,r *http.Request){p:=current(r);g,s:=p.g,p.s;
  target:=p.get().URL;if p.id=="default"{target=settings.Get().WebhookURL};if target==""{fail(w,409,"webhook disabled");return}
  if e:=s.RetryDead(r.Context(),g.Account(),r.PathValue("id"),target);e!=nil{fail(w,409,"no failed delivery for this account and current webhook");return}
  write(w,202,map[string]string{"status":"queued"})
 })
 mux.HandleFunc("GET /app/info",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);c:=p.get();if p.id=="default"{v:=settings.Get();c=profileConfig{URL:v.WebhookURL,Secret:v.WebhookSecret,Events:v.WebhookEvents,Outgoing:v.IncludeOutgoing}}
  filter,_:=webhook.NewFilter(c.Events,strconv.FormatBool(c.Outgoing));write(w,200,map[string]any{"name":"GramRift","profile_id":p.id,"webhook_configured":c.URL!="","webhook_events":filter.Events(),"webhook_include_outgoing":filter.Outgoing})
 })
 mux.HandleFunc("POST /app/webhook/test",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);c:=p.get();if p.id=="default"{v:=settings.Get();c=profileConfig{URL:v.WebhookURL,Secret:v.WebhookSecret}};if c.URL==""{fail(w,409,"configure webhook first");return}
  results:=webhook.TestAll(r.Context(),c.URL,c.Secret);status:="delivered";for _,v:=range results{if v.Status!="delivered"{status="partial_or_failed"}};write(w,200,map[string]any{"status":status,"destinations":results})
 })
 mux.HandleFunc("GET /app/protocol",func(w http.ResponseWriter,r *http.Request){
  v,e:=current(r).g.ProtocolRegistry();if e!=nil{fail(w,409,"invalid local registry; reset to defaults");return};write(w,200,v)
 })
 mux.HandleFunc("PUT /app/protocol",func(w http.ResponseWriter,r *http.Request){
  var in instagram.Registry;if safeInput(r,&in)!=nil{fail(w,400,"invalid registry");return};if e:=current(r).g.SetRegistry(&in);e!=nil{fail(w,409,e.Error());return};write(w,200,map[string]string{"status":"saved"})
 })
 mux.HandleFunc("DELETE /app/protocol",func(w http.ResponseWriter,r *http.Request){
  if e:=current(r).g.SetRegistry(nil);e!=nil{fail(w,409,e.Error());return};write(w,200,instagram.DefaultProfile.Registry())
 })
 mux.HandleFunc("DELETE /app/profiles/{id}",func(w http.ResponseWriter,r *http.Request){
  var in struct{Confirm string "json:\"confirmation\""};if safeInput(r,&in)!=nil{fail(w,400,"confirmation required");return}
  if e:=profiles.deleteArchived(r.PathValue("id"),in.Confirm);e!=nil{fail(w,409,e.Error());return};write(w,200,map[string]string{"status":"deleted"})
 })
 mux.HandleFunc("POST /app/profiles/{id}/archive",func(w http.ResponseWriter,r *http.Request){
  var in struct{Archived bool "json:\"archived\""};if safeInput(r,&in)!=nil{fail(w,400,"invalid archive request");return}
  if e:=profiles.archive(r.PathValue("id"),in.Archived);e!=nil{fail(w,409,e.Error());return};write(w,200,map[string]bool{"archived":in.Archived})
 })
 mux.HandleFunc("GET /app/access",func(w http.ResponseWriter,r *http.Request){if a,ok:=requestOperator(r);ok{write(w,200,map[string]string{"role":a.Role,"profile":a.Profile});return};write(w,200,map[string]string{"role":"admin"})})
 mux.HandleFunc("GET /app/operators",func(w http.ResponseWriter,r *http.Request){write(w,200,operators.list())})
 mux.HandleFunc("POST /app/operators",func(w http.ResponseWriter,r *http.Request){var in struct{Label string "json:\"label\"";Role string "json:\"role\"";Profile string "json:\"profile\""};if safeInput(r,&in)!=nil||in.Profile==""||profiles.lookup(in.Profile)==nil{fail(w,400,"valid profile required");return};a,password,e:=operators.create(in.Label,in.Role,in.Profile);if e!=nil{fail(w,400,e.Error());return};write(w,201,map[string]any{"account":a,"password":password})})
 mux.HandleFunc("DELETE /app/operators/{name}",func(w http.ResponseWriter,r *http.Request){if e:=operators.revoke(r.PathValue("name"));e!=nil{fail(w,404,e.Error());return};write(w,200,map[string]string{"status":"revoked"})})
 mux.HandleFunc("GET /app/profiles",func(w http.ResponseWriter,r *http.Request){list:=profiles.list();if a,ok:=requestOperator(r);ok{out:=[]map[string]any{};for _,v:=range list{if v["id"]==a.Profile{out=append(out,v)}};list=out};write(w,200,list)})
 mux.HandleFunc("POST /app/profiles",func(w http.ResponseWriter,r *http.Request){
  var in struct{Label string "json:\"label\""}
  if safeInput(r,&in)!=nil{fail(w,400,"invalid profile");return}
  p,e:=profiles.create(in.Label);if e!=nil{fail(w,400,"could not create profile: "+e.Error());return};write(w,201,map[string]string{"id":p.id})
 })
 mux.HandleFunc("GET /app/profile/settings",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if p.id=="default"{fail(w,409,"use gateway Settings for default profile");return};c:=p.get();filter,_:=webhook.NewFilter(c.Events,strconv.FormatBool(c.Outgoing))
  write(w,200,map[string]any{"label":c.Label,"webhook_url":c.URL,"webhook_secret_set":c.Secret!="","webhook_events":filter.Events(),"include_outgoing":c.Outgoing,"auto_reconnect":c.AutoReconnect})
 })
 mux.HandleFunc("PUT /app/profile/settings",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if p.id=="default"{fail(w,409,"use gateway Settings for default profile");return}
  var in struct{Label string "json:\"label\"";URL string "json:\"webhook_url\"";Secret string "json:\"webhook_secret\"";Events []string "json:\"webhook_events\"";Outgoing bool "json:\"include_outgoing\"";AutoReconnect bool "json:\"auto_reconnect\""}
  if safeInput(r,&in)!=nil||len(in.Events)==0{fail(w,400,"invalid profile settings");return}
  old:=p.get();c:=profileConfig{Label:strings.TrimSpace(in.Label),URL:strings.TrimSpace(in.URL),Secret:in.Secret,Events:strings.Join(in.Events,","),Outgoing:in.Outgoing,AutoReconnect:in.AutoReconnect}
  if c.Secret==""{c.Secret=old.Secret};if c.URL!=""&&c.Secret==""{v,e:=randomSecret();if e!=nil{fail(w,500,"could not generate secret");return};c.Secret=v}
  if e:=p.save(c,settings.Get().Chrome);e!=nil{fail(w,400,e.Error());return};write(w,200,map[string]string{"status":"saved"})
 })
 mux.HandleFunc("POST /app/profile/webhook-secret",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if p.id=="default"{fail(w,409,"use gateway Settings");return};write(w,200,map[string]string{"secret":p.get().Secret})
 })
 mux.HandleFunc("GET /app/hosting",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]any{"public_url":os.Getenv("APP_PUBLIC_URL"),"listen":addr,"remote_browser":os.Getenv("GRAMRIFT_REMOTE_BROWSER")=="true","egress_proxy_configured":instagram.EgressProxyConfigured(),"proxy_mode":"loopback only; optional trusted HTTPS hostname"})})
 mux.HandleFunc("GET /app/maintenance",func(w http.ResponseWriter,r *http.Request){write(w,200,maint.public())})
 mux.HandleFunc("PUT /app/maintenance",func(w http.ResponseWriter,r *http.Request){var in maintenanceConfig;if safeInput(r,&in)!=nil{fail(w,400,"invalid maintenance settings");return};if e:=maint.update(in);e!=nil{fail(w,400,e.Error());return};write(w,200,maint.public())})
 mux.HandleFunc("POST /app/maintenance/alert-secret",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]string{"secret":maint.get().AlertSecret})})
 mux.HandleFunc("POST /app/maintenance/test-alert",func(w http.ResponseWriter,r *http.Request){c:=maint.get();if c.AlertURL==""{fail(w,400,"configure alert URL first");return};if e:=webhook.SessionAlert(r.Context(),c.AlertURL,c.AlertSecret,current(r).id,"TEST");e!=nil{fail(w,502,e.Error());return};write(w,200,map[string]string{"status":"delivered"})})
 mux.HandleFunc("GET /app/maintenance/backups",func(w http.ResponseWriter,r *http.Request){v,e:=maint.list(current(r).id);if e!=nil{fail(w,500,"backup listing failed");return};write(w,200,v)})
 mux.HandleFunc("POST /app/maintenance/backups",func(w http.ResponseWriter,r *http.Request){c,cancel:=context.WithTimeout(r.Context(),45*time.Second);defer cancel();name,e:=maint.snapshot(c,current(r));if e!=nil{fail(w,500,"snapshot failed; check storage capacity");return};write(w,201,map[string]string{"name":name})})
 mux.HandleFunc("GET /app/maintenance/backups/{name}",func(w http.ResponseWriter,r *http.Request){
  name:=r.PathValue("name");if !snapshotName.MatchString(name){fail(w,400,"invalid backup name");return}
  path:=filepath.Join(maint.backupDir(current(r).id),name);info,e:=os.Lstat(path);if e!=nil||!info.Mode().IsRegular(){fail(w,404,"snapshot not found");return}
  w.Header().Set("Content-Disposition","attachment; filename="+name);w.Header().Set("Content-Type","application/octet-stream");http.ServeFile(w,r,path)
 })
 mux.HandleFunc("GET /app/operations",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]any{"system":ops.system(),"settings":ops.get(),"health":ops.checks(),"profiles":profiles.list()})})
 mux.HandleFunc("PUT /app/operations",func(w http.ResponseWriter,r *http.Request){var in opsConfig;if safeInput(r,&in)!=nil{fail(w,400,"invalid settings");return};if e:=ops.update(in);e!=nil{fail(w,400,e.Error());return};write(w,200,ops.get())})
 mux.HandleFunc("GET /app/alerts",func(w http.ResponseWriter,r *http.Request){write(w,200,ops.activeAlerts(profiles))})
 mux.HandleFunc("GET /app/alerts/history",func(w http.ResponseWriter,r *http.Request){ops.activeAlerts(profiles);write(w,200,ops.incidentHistory())})
 mux.HandleFunc("GET /app/audit",func(w http.ResponseWriter,r *http.Request){write(w,200,ops.recent())})
 mux.HandleFunc("GET /app/statistics",func(w http.ResponseWriter,r *http.Request){
  days:=7;if raw:=r.URL.Query().Get("days");raw!=""{n,e:=strconv.Atoi(raw);if e!=nil||n<1||n>90{fail(w,400,"invalid days");return};days=n}
  p:=current(r);v,e:=p.s.Summary(r.Context(),p.g.Account(),days);if e!=nil{fail(w,500,"statistics unavailable");return};write(w,200,v)
 })
 mux.HandleFunc("GET /app/backup/database",func(w http.ResponseWriter,r *http.Request){
  temp,e:=os.MkdirTemp("","gramrift-backup-*");if e!=nil{fail(w,500,"backup unavailable");return};defer os.RemoveAll(temp)
  path,e:=current(r).s.Snapshot(r.Context(),temp);if e!=nil{fail(w,500,"database snapshot failed");return}
  file,e:=os.Open(path);if e!=nil{fail(w,500,"snapshot unavailable");return};defer file.Close()
  w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Disposition","attachment; filename=gramrift-"+current(r).id+"-"+time.Now().UTC().Format("20060102-150405")+".db")
  if info,e:=file.Stat();e==nil{w.Header().Set("Content-Length",strconv.FormatInt(info.Size(),10))}
  _,_=io.Copy(w,file)
 })
 mux.HandleFunc("POST /app/backup/import",func(w http.ResponseWriter,r *http.Request){
  // Restore is isolated into a new archived profile. Existing accounts remain untouched.
  r.Body=http.MaxBytesReader(w,r.Body,65<<20);if e:=r.ParseMultipartForm(1<<20);e!=nil{fail(w,400,"invalid or oversized snapshot");return};defer r.MultipartForm.RemoveAll()
  file,_,e:=r.FormFile("file");if e!=nil{fail(w,400,"snapshot file required");return};defer file.Close()
  temp,e:=os.MkdirTemp("","gramrift-import-*");if e!=nil{fail(w,500,"temporary storage unavailable");return};defer os.RemoveAll(temp)
  path:=filepath.Join(temp,"source.db");out,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{fail(w,500,"temporary storage unavailable");return}
  n,e:=io.Copy(out,io.LimitReader(file,(64<<20)+1));closeErr:=out.Close();if e!=nil||closeErr!=nil||n>64<<20{fail(w,400,"snapshot exceeds 64 MiB or could not be read");return}
  ctx,cancel:=context.WithTimeout(r.Context(),45*time.Second);defer cancel()
  v,count,e:=profiles.importHistory(ctx,r.FormValue("label"),path);if e!=nil{fail(w,400,"snapshot import failed: invalid database, profile limit or storage error");return}
  write(w,201,map[string]any{"profile_id":v.id,"events":count,"archived":true})
 })
 mux.HandleFunc("GET /app/keys",func(w http.ResponseWriter,r *http.Request){write(w,200,keys.list())})
 mux.HandleFunc("POST /app/keys",func(w http.ResponseWriter,r *http.Request){
  var in struct{Label string "json:\"label\"";Profile string "json:\"profile\"";Scope string "json:\"scope\""}
  if safeInput(r,&in)!=nil||in.Profile==""||profiles.lookup(in.Profile)==nil{fail(w,400,"valid profile required");return}
  a,token,e:=keys.create(in.Label,in.Profile,in.Scope);if e!=nil{fail(w,400,e.Error());return};write(w,201,map[string]any{"key":a,"token":token})
 })
 mux.HandleFunc("DELETE /app/keys/{id}",func(w http.ResponseWriter,r *http.Request){if e:=keys.revoke(r.PathValue("id"));e!=nil{fail(w,404,e.Error());return};write(w,200,map[string]string{"status":"revoked"})})
 mux.HandleFunc("POST /app/chatbot/webhook",func(w http.ResponseWriter,r *http.Request){
  // Administrative pairing only. Never permit a scoped integration key here.
  accounts,_:=parseAuth(settings.Get().Auth);if !authorized(r,accounts){fail(w,403,"administrator credentials required");return}
  var in struct{URL string `json:"url"`};if safeInput(r,&in)!=nil{fail(w,400,"invalid pairing request");return}
  p:=current(r);if !instagram.ValidThreadID(p.g.Account()){fail(w,409,"connect Instagram first");return}
  if p.id=="default"{v,e:=settings.pairChatbotWebhook(in.URL);if e!=nil{fail(w,400,"webhook setup rejected");return};g.Configure(v.Chrome,v.WebhookURL);write(w,200,map[string]string{"secret":v.WebhookSecret});return}
  v,e:=p.pairChatbotWebhook(in.URL,settings.Get().Chrome);if e!=nil{fail(w,400,"webhook setup rejected");return};write(w,200,map[string]string{"secret":v.Secret})
 })
 mux.HandleFunc("GET /app/settings",func(w http.ResponseWriter,r *http.Request){write(w,200,settings.Get().Public(addr,uiEnabled))})
 mux.HandleFunc("PUT /app/settings",func(w http.ResponseWriter,r *http.Request){
  var in SettingsInput
  if e:=safeInput(r,&in);e!=nil{fail(w,400,"invalid settings JSON");return}
  updated,e:=settings.Update(in,addr);if e!=nil{fail(w,400,e.Error());return}
  g.Configure(updated.Chrome,updated.WebhookURL);profiles.configureChrome(updated.Chrome)
  write(w,200,updated.Public(addr,uiEnabled))
 })
 mux.HandleFunc("POST /app/settings/webhook-secret",func(w http.ResponseWriter,r *http.Request){
  // Explicit admin action; never include the secret in the normal settings response.
  write(w,200,map[string]string{"secret":settings.Get().WebhookSecret})
 })
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  // Protect local browser endpoints from cross-origin form submissions and DNS rebinding.
  if !permittedHost(r){fail(w,403,"untrusted host");return}
  if resetPending.Load(){w.Header().Set("Connection","close");fail(w,503,"Factory reset scheduled; restart GramRift");return}
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("X-Frame-Options","DENY");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' blob: https://*.cdninstagram.com https://*.fbcdn.net; media-src 'self' blob: https://*.cdninstagram.com https://*.fbcdn.net; frame-ancestors 'none'")
  if strings.HasPrefix(r.URL.Path,"/meta/webhook/"){social.callback(w,r,profiles);return}
  accounts,_:=parseAuth(settings.Get().Auth)
  dispatch:=ops.audit(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   id:=r.Header.Get("X-GramRift-Profile")
   if r.URL.Path=="/ws/events"&&id==""{id=r.URL.Query().Get("profile")}
   if _,restricted:=requestOperator(r);!restricted&&(strings.HasPrefix(r.URL.Path,"/app/profiles/")||r.URL.Path=="/app/profiles"||r.URL.Path=="/app/settings"||r.URL.Path=="/app/settings/webhook-secret"||r.URL.Path=="/app/settings/factory-reset"){id="default"}
   p:=profiles.lookup(id);if p==nil{fail(w,404,"unknown profile");return}
   mux.ServeHTTP(w,r.WithContext(context.WithValue(r.Context(),profileContextKey{},p)))
  }))
  runtimeCaps:=func(profileID string) capabilityRuntime{p:=profiles.lookup(profileID);if p==nil{return capabilityRuntime{}};st:=p.g.Status();state,_:=st["state"].(string);transport,_:=st["transport"].(string);if transport==""{transport=p.g.TransportMode()};return capabilityRuntime{Transport:transport,IrisReady:p.g.IrisReady(),Connected:state=="CONNECTED"}}
  operators.middleware(dispatch,keys.middleware(dispatch,accounts,runtimeCaps),accounts).ServeHTTP(w,r)
 })
 server:=&http.Server{Addr:addr,Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:20*time.Second,WriteTimeout:60*time.Second,IdleTimeout:60*time.Second}
 shutdownDone:=make(chan struct{})
 go func(){defer close(shutdownDone);<-ctx.Done();profiles.stop();select{case <-autopilotDone:case <-time.After(5*time.Second):log.Print("Autopilot shutdown deadline reached; persisted intents will reconcile on restart")};c,stop:=context.WithTimeout(context.Background(),5*time.Second);defer stop();if e:=server.Shutdown(c);e!=nil{_ =server.Close()}}()
 listener,e:=net.Listen("tcp",addr);if e!=nil{log.Fatalf("Cannot bind GramRift to %s: %v. Stop the conflicting service or set GRAMRIFT_ADDR to another loopback port (example: 127.0.0.1:18744).",addr,e)}
 defer listener.Close()
 fmt.Printf("GramRift: http://%s\nAuthentication: HTTP Basic (APP_BASIC_AUTH)\n",listener.Addr())
 if initial.WebhookURL!=""{log.Print("Webhook enabled; manage it in dashboard Settings") }
 if e=server.Serve(listener);e!=nil&&e!=http.ErrServerClosed{log.Fatal(e)}
 if ctx.Err()!=nil{<-shutdownDone}
}
