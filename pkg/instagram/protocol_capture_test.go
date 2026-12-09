package instagram

import (
 "encoding/json"
 "reflect"
 "strings"
 "testing"
)

func TestProtocolCapturePrivacy(t *testing.T){
 var r captureRecord
 captureForm("fb_api_req_friendly_name=StoryReplyMutation&doc_id=1234567890123456&fb_dtsg=SECRET_TOKEN&variables=%7B%22input%22%3A%7B%22text%22%3A%22SECRET_MESSAGE%22%2C%22recipient_id%22%3A%22987654321%22%2C%22private_username%22%3A%22value%22%7D%7D",&r)
 b,e:=json.Marshal(r);if e!=nil{t.Fatal(e)}
 s:=string(b)
 for _,secret:=range []string{"SECRET_TOKEN","SECRET_MESSAGE","987654321","private_username"}{if strings.Contains(s,secret){t.Fatal("private value or key leaked")}}
 for _,expected:=range []string{"StoryReplyMutation","1234567890123456","recipient_id","_dynamic_key"}{if !strings.Contains(s,expected){t.Fatal("missing metadata",expected)}}
 if got:=captureEndpoint("https://www.instagram.com/api/graphql/?token=secret",false);got!="/api/graphql"{t.Fatal(got)}
 for _,u:=range []string{"https://www.instagram.com/accounts/login/","https://evil.example/api/graphql","https://www.instagram.com/stories/private/123/"}{if captureEndpoint(u,false)!=""{t.Fatal("unexpected endpoint")}}
 if got:=captureEndpoint("wss://gateway.instagram.com/ws/streamcontroller?secret=token",true);got!="gateway.instagram.com/ws/streamcontroller"{t.Fatal(got)}
}

func TestOwnedContentDeletionCaptureFlows(t *testing.T) {
 for _, flow := range []string{"feed-delete", "reel-delete", "story-delete"} {
  if !ValidCaptureFlow(flow) { t.Fatalf("missing deletion capture flow %s", flow) }
 }
 if ValidCaptureFlow("delete-all") { t.Fatal("unexpected bulk deletion flow") }
 got := captureEndpoint("https://www.instagram.com/api/v1/media/123456789/delete/?private=secret", false)
 if got != "/api/v1/media/{resource}/delete" { t.Fatal(got) }
}

func TestCaptureResponseFormatsAndPrivacy(t *testing.T){
 cases:=[]struct{body,format string}{
  {`for (;;);{"data":{"items":[{"pk":"123456","caption":"PRIVATE","owner":{"id":"987"}}]}}`,"json"},
  {"{\"data\":{\"id\":\"PRIVATE\"}}\n{\"incremental\":[{\"data\":{\"caption\":\"PRIVATE\"}}]}","ndjson"},
  {"--sample\r\nContent-Type: application/json\r\n\r\n{\"data\":{\"caption\":\"PRIVATE\"}}\r\n--sample--\r\n","multipart"},
 }
 for _,tc:=range cases{
  f,s,_,issue:=captureResponse([]byte(tc.body));if f!=tc.format||s==nil||issue!=""{t.Fatalf("format %s: %s %v",tc.format,f,issue)}
  b,_:=json.Marshal(s);for _,secret:=range []string{"PRIVATE","123456","987","sample"}{if strings.Contains(string(b),secret){t.Fatal("capture leaked value")}}
 }
 f,s,_,issue:=captureResponse([]byte("<html>PRIVATE</html>"));if f!=""||s!=nil||issue==""{t.Fatal("accepted unsupported body")}
 _,s,_,_=captureResponse([]byte(`{"data":{"items":[{"pk":"123"}]}}`))
 if !reflect.DeepEqual(s,map[string]any{"data":map[string]any{"items":[]any{map[string]any{"pk":"string"}}}}){t.Fatal(s)}
}

func TestTargetedDeletionCaptureNavigation(t *testing.T){
 for _,tc:=range []struct{flow,url string}{
  {"feed-delete",Origin+"/p/B1LbfVPlwIA/"},
  {"reel-delete",Origin+"/reel/B1LbfVPlwIA/"},
  {"story-delete",Origin+"/stories/owner/123456/"},
 }{
  got,e:=captureNavigation(tc.flow,[]string{tc.url});if e!=nil||got!=tc.url{t.Fatal(got,e)}
 }
 for _,bad:=range []string{"https://example.com/p/B1LbfVPlwIA/",Origin+"/p/B1LbfVPlwIA/?secret=1",Origin+"/stories/owner/123/"}{
  if _,e:=captureNavigation("feed-delete",[]string{bad});e==nil{t.Fatal("invalid target accepted")}
 }
 if _,e:=captureNavigation("messages",[]string{Origin+"/p/B1LbfVPlwIA/"});e==nil{t.Fatal("unexpected target")}
 if !supportedWebCaptureSchema("gramrift.web-capture.v1")||!supportedWebCaptureSchema(webCaptureSchema)||supportedWebCaptureSchema("unknown"){t.Fatal("capture migration")}
}

func TestCaptureDeleteTemplateDoesNotExposeIDs(t *testing.T){
 path,kind:=captureDeleteTemplate(Origin+"/api/v1/web/media/123456_789012/delete/?secret=PRIVATE")
 if path!="/api/v1/web/media/{media_id}/delete"||kind!="numeric_with_owner"{t.Fatal(path,kind)}
 for _,bad:=range []string{Origin+"/api/v1/web/private/123/delete/",Origin+"/api/v1/web/media/private/delete/","https://other.test/api/v1/web/media/123/delete/"}{if p,k:=captureDeleteTemplate(bad);p!=""||k!=""{t.Fatal("unexpected capture",p,k)}}
 var r captureRecord
 captureForm("fb_api_req_friendly_name=usePolarisStoriesV3DeleteMediaMutation&doc_id=27648950741394648&variables=%7B%22mediaId%22%3A%22123456_789012%22%7D",&r)
 if r.MediaIDFormat!="numeric_with_owner"{t.Fatal(r.MediaIDFormat)}
 b,_:=json.Marshal(r);if strings.Contains(string(b),"123456_789012"){t.Fatal("raw media ID leaked")}
}

func TestOpaqueDeletePathCapture(t *testing.T){
 token:="Dabcdefghijklmnopqrstuvwxyz0123456789"
 for _,host:=range []string{"https://www.instagram.com","https://instagram.com","https://i.instagram.com"}{
  p,k:=captureDeleteTemplate(host+"/api/v1/web/"+token+"/delete/")
  if p!="/api/v1/web/{media_id}/delete"||k!="opaque"||strings.Contains(p,token){t.Fatal(p,k)}
 }
}

func TestDeletePathShapeUnknownLayoutPrivacy(t *testing.T){
 raw:=Origin+"/api/v1/web/posts/priv_marker/1234567890123456789/delete/?secret=PRIVATE"
 got:=captureDeletePathShape(raw)
 if got!="/api/v1/web/posts/{redacted}/{numeric}/delete"{t.Fatal(got)}
 for _,s:=range []string{"priv_marker","1234567890123456789","PRIVATE"}{if strings.Contains(got,s){t.Fatal("identifier leaked")}}
 if captureDeletePathShape("https://evil.test/api/v1/web/123/delete/")!=""{t.Fatal("unexpected host")}
 if captureDeletePathShape(Origin+"/api/v1/web/delete/")!="/api/v1/web/delete"{t.Fatal("missing diagnostic for no ID")}
}
