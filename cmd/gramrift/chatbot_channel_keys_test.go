package main
import("net/http";"net/http/httptest";"testing")
func TestChatbotChannelKeyScope(t *testing.T){
 for _,v:=range []struct{scope,path string;allow bool}{
  {"send","/chat/read",true},{"send","/chat/typing",true},{"send","/chat/iris-action",false},
  {"send","/social/web-commerce/comments/123/dm",false},
  {"comment","/social/web-commerce/comments/123/dm",true},{"comment","/send/message",false},
  {"comment","/social/web/owned-media-delete",false},{"comment","/social/web/publish-photo",false},
  {"read","/chat/typing",false},
 }{r:=httptest.NewRequest(http.MethodPost,v.path,nil);if got:=keyAllowed(appKey{Scope:v.scope},r);got!=v.allow{t.Fatal(v,got)}}
}
