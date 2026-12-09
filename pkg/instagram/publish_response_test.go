package instagram

import (
 "strings"
 "testing"
)
func TestWebPublishConfigureResponses(t *testing.T){
 for _,body:=range []string{
 `{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}`,
 `for (;;);{"error":0,"payload":{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}}`,
 `{"medias":[{"status":"COMPLETED","media_dict":{"pk":"123","user":{"pk":"456"}}}]}`,
 }{v,e:=decodeWebPublishResponse([]byte(body),"456");if e!=nil||v["media_id"]!="123"||v["verification_required"]!=true{t.Fatal(v,e)}}
 for _,body:=range []string{
 `{"error":"rejected","payload":{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}}`,
 `{"status":"fail","payload":{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}}`,
 `{"payload":{"statusCode":202}}`,
 `{"medias":[{"status":"PENDING"}]}`,
 `{"status":"ok","media":{"pk":"123","user":{"pk":"999"}}}`,
 }{if _,e:=decodeWebPublishResponse([]byte(body),"456");e==nil{t.Fatal("accepted invalid result")}}
 _,e:=decodeWebPublishResponse([]byte("<html>private-content</html>"),"456")
 _,reason,unknown:=ExplainMediaError(e);if !unknown||!strings.Contains(reason,"HTML")||strings.Contains(reason,"private-content"){t.Fatal(reason,unknown)}
}

func TestCapturedFeedConfigureForm(t *testing.T){
 form:=feedConfigureForm("123","test caption","abc")
 expected:=map[string]string{"archive_only":"false","caption":"test caption","disable_comments":"0","fb_dtsg":"abc","jazoest":"2294","like_and_view_counts_disabled":"0","media_share_flow":"creation_flow","source_type":"library","upload_id":"123","video_subtitles_enabled":"0"}
 if len(form)!=len(expected){t.Fatal("unexpected Feed fields")}
 for k,v:=range expected{if form.Get(k)!=v{t.Fatal("unexpected Feed field",k)}}
 _,story:=photoConfigure("story","123","");if story.Has("fb_dtsg")||story.Has("archive_only"){t.Fatal("Story contract changed")}
 reel:=reelFields("123","caption");if reel["is_unified_video"]!="1"||reel["archive_only"]!="false"{t.Fatal("Reel contract changed")}
}
