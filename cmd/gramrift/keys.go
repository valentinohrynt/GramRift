package main

import("crypto/sha256";"crypto/subtle";"encoding/hex";"encoding/json";"errors";"net/http";"os";"path/filepath";"path";"strings";"sync";"time")
type appKey struct{
 ID string `json:"id"`
 Label string `json:"label"`
 Profile string `json:"profile"`
 Scope string `json:"scope"`
 Created time.Time `json:"created"`
 Hash string `json:"hash"`
}
type keyStore struct{mu sync.RWMutex;path string;keys []appKey}
func openKeys(dir string)(*keyStore,error){
 k:=&keyStore{path:filepath.Join(dir,"api-keys.json"),keys:[]appKey{}}
 b,e:=os.ReadFile(k.path);if e==nil{if e=json.Unmarshal(b,&k.keys);e!=nil{return nil,e}}else if !os.IsNotExist(e){return nil,e};return k,nil
}
func(k *keyStore) list()[]appKey{k.mu.RLock();defer k.mu.RUnlock();out:=append([]appKey{},k.keys...);for i:=range out{out[i].Hash=""};return out}
func(k *keyStore) create(label,profile,scope string)(appKey,string,error){
 label=strings.TrimSpace(label);if len(label)==0||len(label)>100||(scope!="read"&&scope!="send"&&scope!="social"&&scope!="comment"&&scope!="chatbot"){return appKey{},"",errors.New("invalid key label or scope")}
 k.mu.Lock();defer k.mu.Unlock();if len(k.keys)>=100{return appKey{},"",errors.New("key limit reached")}
 secret,e:=randomSecret();if e!=nil{return appKey{},"",e};id:=secret[:16];token:="gr_"+secret;hash:=sha256.Sum256([]byte(token))
 a:=appKey{ID:id,Label:label,Profile:profile,Scope:scope,Created:time.Now().UTC(),Hash:hex.EncodeToString(hash[:])}
 next:=append(append([]appKey{},k.keys...),a);if e=atomicJSON(k.path,next);e!=nil{return appKey{},"",e};k.keys=next;a.Hash="";return a,token,nil
}
func(k *keyStore) revoke(id string)error{
 k.mu.Lock();defer k.mu.Unlock();next:=[]appKey{};found:=false
 for _,a:=range k.keys{if a.ID==id{found=true}else{next=append(next,a)}};if !found{return errors.New("key not found")};if e:=atomicJSON(k.path,next);e!=nil{return e};k.keys=next;return nil
}
func(k *keyStore) match(token string)(appKey,bool){
 if len(token)!=67||!strings.HasPrefix(token,"gr_"){return appKey{},false};h:=sha256.Sum256([]byte(token));k.mu.RLock();defer k.mu.RUnlock()
 for _,a:=range k.keys{b,e:=hex.DecodeString(a.Hash);if e==nil&&subtle.ConstantTimeCompare(h[:],b)==1{return a,true}};return appKey{},false
}
func keyAllowed(a appKey,r *http.Request)bool{
 p:=r.URL.Path;if path.Clean(p)!=p||strings.Contains(p,"\\"){return false};path:=p
 if r.Method=="GET"&&path=="/send/message/status"{return a.Scope=="send"||a.Scope=="chatbot"}
 if r.Method=="GET"&&path=="/send/media/status"{return a.Scope=="send"||a.Scope=="chatbot"}
 if r.Method=="GET"{if (a.Scope=="send"||a.Scope=="chatbot")&&strings.HasPrefix(path,"/user/"){username:=strings.TrimPrefix(path,"/user/");return len(username)>0&&len(username)<=30&&!strings.ContainsFunc(username,func(c rune)bool{return !(c>='A'&&c<='Z'||c>='a'&&c<='z'||c>='0'&&c<='9'||c=='.'||c=='_')})};if strings.HasPrefix(path,"/social/commerce/comments/")||strings.HasPrefix(path,"/social/web-commerce/comments/"){return true};if strings.HasPrefix(path,"/social/web/")||strings.HasPrefix(path,"/social/shared/")||strings.HasPrefix(path,"/social/meta/")||path=="/social/capabilities"||path=="/social/publisher/jobs"&&a.Scope=="social"{return true};switch path{case "/app/integration-capabilities","/app/status","/app/info","/app/events","/app/event-feed","/chats","/chats/page","/api/v1/status","/api/v1/inbox","/api/v1/events":return true};return strings.HasPrefix(path,"/media/")||strings.HasPrefix(path,"/messages/")||strings.HasPrefix(path,"/chat/")&&(strings.HasSuffix(path,"/messages")||strings.HasSuffix(path,"/history"))||strings.HasPrefix(path,"/api/v1/threads/")}
 if r.Method=="POST"&&a.Scope=="social"{if strings.HasPrefix(path,"/social/web-commerce/comments/")&&strings.HasSuffix(path,"/dm"){return true};if strings.HasPrefix(path,"/social/commerce/comments/")&&strings.HasSuffix(path,"/private-reply"){return true};switch path{case "/social/web/action","/social/web/story-browser-action","/social/web/call-browser","/social/web/call-browser/stop","/social/web/note-action","/social/web/collection-action","/social/web/sticker-send","/social/web/publish-photo","/social/web/publish-resolve","/social/web/publish-cancel","/social/meta/comment","/social/publisher/jobs":return true};return strings.HasPrefix(path,"/social/publisher/jobs/")&&strings.HasSuffix(path,"/action")}
 if r.Method=="POST"&&(a.Scope=="comment"||a.Scope=="chatbot")&&strings.HasPrefix(path,"/social/web-commerce/comments/")&&strings.HasSuffix(path,"/dm"){return true}
 if r.Method=="POST"&&(a.Scope=="send"||a.Scope=="chatbot"){switch path{case "/send/message","/send/new","/send/media","/api/v1/messages/text","/chat/read","/chat/typing":return true}}
 return false
}
type capabilityRuntime struct {
 Transport string
 IrisReady bool
 Connected bool
}
type capabilityRuntimeFunc func(profileID string) capabilityRuntime
func(k *keyStore) middleware(next http.Handler,accounts []credentials,runtime ...capabilityRuntimeFunc)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 auth:=r.Header.Get("Authorization")
 if !strings.HasPrefix(auth,"Bearer "){basicMiddleware(next,accounts).ServeHTTP(w,r);return}
 a,ok:=k.match(strings.TrimPrefix(auth,"Bearer "));if !ok{fail(w,401,"invalid API key");return}
 // Scope and profile are server-enforced, and mutation origin checks remain in effect.
 if !sameOrigin(r)||!keyAllowed(a,r){fail(w,403,"API key scope denied");return}
 if id:=r.Header.Get("X-GramRift-Profile");id!=""&&id!=a.Profile{fail(w,403,"API key profile denied");return}
 if r.Method=="GET"&&r.URL.Path=="/app/integration-capabilities"{
  var rt capabilityRuntime;known:=false
  if len(runtime)>0&&runtime[0]!=nil{rt=runtime[0](a.Profile);known=true}
  caps:=chatbotCapabilities(a,known&&rt.IrisReady)
  w.Header().Set("Cache-Control","no-store")
  write(w,200,map[string]any{
   "schema_version":1,"profile_id":a.Profile,"scope":a.Scope,"capabilities":caps,
   "runtime":map[string]any{"known":known,"connected":rt.Connected,"transport":rt.Transport,"iris_actions":rt.IrisReady},
   "features":map[string]any{"media_idempotency":true,"media_status":true,"thread_metadata":true,"group_guard":true,"comment_watch_pagination":true,"comment_watch_auto_resume":true,"typing_requires_iris":true,"incoming_media_types":[]string{"image","audio","video","gif","sticker"}},
   "limits":map[string]any{"text_bytes":10000,"media_bytes":24<<20,"comment_watch_posts":5,"comment_watch_interval_seconds":[]int{120,3600}},
  });return
 }
 r=r.Clone(r.Context());r.Header.Set("X-GramRift-Profile",a.Profile);next.ServeHTTP(w,r)
})}

// Derive advertised write capabilities from the same policy used at request time.
func chatbotCapabilities(a appKey,typingAvailable bool) map[string]bool {
 out:=map[string]bool{}
 for name,p:=range map[string]string{"send_text":"/send/message","send_new":"/send/new","send_media":"/send/media","typing":"/chat/typing","read_receipts":"/chat/read","comment_dm":"/social/web-commerce/comments/123/dm"}{
  r,e:=http.NewRequest(http.MethodPost,p,nil);out[name]=e==nil&&keyAllowed(a,r)
 }
 out["typing"]=out["typing"]&&typingAvailable
 return out
}
