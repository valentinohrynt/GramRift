package instagram

import (
 "encoding/json"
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
