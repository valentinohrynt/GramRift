package main
import("encoding/json";"net/http";"net/http/httptest";"testing")
func TestChatbotChannelKeyScope(t *testing.T){
 for _,v:=range []struct{scope,path string;allow bool}{
  {"send","/chat/read",true},{"send","/chat/typing",true},{"send","/chat/iris-action",false},
  {"send","/social/web-commerce/comments/123/dm",false},
  {"comment","/social/web-commerce/comments/123/dm",true},{"comment","/send/message",false},
  {"comment","/social/web/owned-media-delete",false},{"comment","/social/web/publish-photo",false},
  {"read","/chat/typing",false},{"send","/send/new",true},{"read","/send/new",false},{"comment","/send/new",false},{"social","/send/new",false},
 }{r:=httptest.NewRequest(http.MethodPost,v.path,nil);if got:=keyAllowed(appKey{Scope:v.scope},r);got!=v.allow{t.Fatal(v,got)}}
}

func TestChatbotCapabilitiesAuthenticated(t *testing.T) {
 k,e:=openKeys(t.TempDir());if e!=nil{t.Fatal(e)}
 next:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){t.Error("unexpected dispatch");w.WriteHeader(500)})
 for _,scope:=range []string{"send","read","comment","social","chatbot"}{
  _,token,e:=k.create("fixture "+scope,"default",scope);if e!=nil{t.Fatal(e)}
  for _,profile:=range []string{"default","other"}{
   r:=httptest.NewRequest(http.MethodGet,"/app/integration-capabilities",nil)
   r.Header.Set("Authorization","Bearer "+token);r.Header.Set("X-GramRift-Profile",profile)
   w:=httptest.NewRecorder();k.middleware(next,nil).ServeHTTP(w,r)
   if profile!="default"{if w.Code!=403{t.Fatal(w.Code)};continue}
   if w.Code!=200||w.Header().Get("Cache-Control")!="no-store"{t.Fatal(w.Code,w.Body.String())}
   var v struct{Version int `json:"schema_version"`;Profile string `json:"profile_id"`;Scope string `json:"scope"`;Capabilities map[string]bool `json:"capabilities"`;Runtime struct{Known bool `json:"known"`} `json:"runtime"`;Features map[string]any `json:"features"`}
   if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)}
   if v.Version!=1||v.Profile!="default"||v.Scope!=scope||len(v.Capabilities)!=6||v.Runtime.Known{t.Fatal(v)}
   for _,name:=range []string{"send_text","send_new","send_media","read_receipts"}{if v.Capabilities[name]!=(scope=="send"||scope=="chatbot"){t.Fatal(scope,name,v)}}
   if v.Capabilities["typing"]{t.Fatal("typing must be false when no runtime is supplied",scope,v)}
   if v.Capabilities["comment_dm"]!=(scope=="comment"||scope=="social"||scope=="chatbot"){t.Fatal(v)}
   if v.Features["media_idempotency"]!=true||v.Features["group_guard"]!=true{t.Fatal(v.Features)}
  }
 }
 r:=httptest.NewRequest(http.MethodGet,"/app/integration-capabilities",nil);r.Header.Set("Authorization","Bearer invalid")
 w:=httptest.NewRecorder();k.middleware(next,nil).ServeHTTP(w,r);if w.Code!=401{t.Fatal(w.Code)}
}

func TestChatbotCapabilitiesRuntimeAwareTyping(t *testing.T) {
 k,e:=openKeys(t.TempDir());if e!=nil{t.Fatal(e)}
 _,token,e:=k.create("fixture chatbot","default","chatbot");if e!=nil{t.Fatal(e)}
 next:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){t.Error("unexpected dispatch");w.WriteHeader(500)})
 ready:=false
 runtime:=func(profile string) capabilityRuntime{t.Helper();if profile!="default"{t.Fatal(profile)};return capabilityRuntime{Transport:"DGW",IrisReady:ready,Connected:true}}
 call:=func()(map[string]any,map[string]bool){
  r:=httptest.NewRequest(http.MethodGet,"/app/integration-capabilities",nil);r.Header.Set("Authorization","Bearer "+token)
  w:=httptest.NewRecorder();k.middleware(next,nil,runtime).ServeHTTP(w,r)
  if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
  var v struct{Capabilities map[string]bool `json:"capabilities"`;Runtime map[string]any `json:"runtime"`}
  if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)}
  return v.Runtime,v.Capabilities
 }
 rt,caps:=call();if caps["typing"]||rt["known"]!=true||rt["iris_actions"]!=false||rt["connected"]!=true{t.Fatal(rt,caps)}
 ready=true
 rt,caps=call();if !caps["typing"]||rt["iris_actions"]!=true{t.Fatal(rt,caps)}
}

func TestMediaStatusScopeAndKeyScope(t *testing.T) {
 for _,scope:=range []string{"send","chatbot","read","comment","social"}{
  r:=httptest.NewRequest(http.MethodGet,"/send/media/status?account_id=123",nil)
  if got,want:=keyAllowed(appKey{Scope:scope},r),(scope=="send"||scope=="chatbot");got!=want{t.Fatal(scope,got,want)}
 }
}

func TestScopedRecipientLookup(t *testing.T){
 for _,scope:=range []string{"send","read","comment","social","chatbot"}{
  for _,p:=range []string{"/user/example.name","/user/example/extra","/user/invalid-name","/app/settings"}{
   r:=httptest.NewRequest(http.MethodGet,p,nil)
   if got,want:=keyAllowed(appKey{Scope:scope},r),(scope=="send"||scope=="chatbot")&&p=="/user/example.name";got!=want{t.Fatal(scope,p,got,want)}
  }
 }
}

func TestUnifiedChatbotWriteScope(t *testing.T){
 for _,p:=range []string{"/send/message","/send/new","/send/media","/chat/read","/chat/typing","/social/web-commerce/comments/123/dm","/app/keys","/app/chatbot/watch","/social/web/publish-photo","/social/web/owned-media-delete","/app/disconnect"}{
  r:=httptest.NewRequest(http.MethodPost,p,nil)
  want:=p=="/send/message"||p=="/send/new"||p=="/send/media"||p=="/chat/read"||p=="/chat/typing"||p=="/social/web-commerce/comments/123/dm"
  if got:=keyAllowed(appKey{Scope:"chatbot"},r);got!=want{t.Fatal(p,got,want)}
 }
}
