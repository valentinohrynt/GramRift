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
   var v struct{Version int `json:"schema_version"`;Profile string `json:"profile_id"`;Scope string `json:"scope"`;Capabilities map[string]bool `json:"capabilities"`}
   if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)}
   if v.Version!=1||v.Profile!="default"||v.Scope!=scope||len(v.Capabilities)!=6{t.Fatal(v)}
   for _,name:=range []string{"send_text","send_new","send_media","typing","read_receipts"}{if v.Capabilities[name]!=(scope=="send"||scope=="chatbot"){t.Fatal(scope,name,v)}}
   if v.Capabilities["comment_dm"]!=(scope=="comment"||scope=="social"||scope=="chatbot"){t.Fatal(v)}
  }
 }
 r:=httptest.NewRequest(http.MethodGet,"/app/integration-capabilities",nil);r.Header.Set("Authorization","Bearer invalid")
 w:=httptest.NewRecorder();k.middleware(next,nil).ServeHTTP(w,r);if w.Code!=401{t.Fatal(w.Code)}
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
