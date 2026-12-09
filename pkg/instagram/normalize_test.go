package instagram
import("testing";"strings")
func TestNormalizeIncomingContext(t *testing.T){
 raw:=Object{"content":Object{"__typename":"SlidePhotoMessage","attachment":Object{"attachment_cdn_url":"https://scontent.cdninstagram.com/photo.jpg","mime_type":"image/jpeg"}},"reply_to_message_id":"mid.old","replied_to_message":Object{"message_id":"mid.old","text_body":"Original https://example.com/p"}}
 data:=map[string]any{"message_id":"mid.new"};NormalizeMessage(data,raw,"a")
 at:=data["attachments"].([]map[string]any)
 if data["type"]!="image"||len(at)!=1||!strings.HasPrefix(at[0]["download_url"].(string),"/media/"){t.Fatalf("image normalization: %#v",data)}
 q:=data["reply_to"].(map[string]any);if q["message_id"]!="mid.old"||q["body"]!="Original https://example.com/p"||q["available"]!=true{t.Fatalf("reply: %#v",q)}
 if len(q["links"].([]string))!=1{t.Fatal("link not extracted")}
}
func TestNormalizeIrisAndRestrictedMedia(t *testing.T){
 raw:=Object{"item_type":"media","media":Object{"media_type":"2","video_versions":[]any{Object{"url":"https://video.fbcdn.net/movie.mp4"}}}}
 data:=map[string]any{};NormalizeMessage(data,raw,"a")
 if data["type"]!="video"||len(data["attachments"].([]map[string]any))!=1{t.Fatalf("%#v",data)}
 raw["is_view_once"]=true;NormalizeMessage(data,raw,"a")
 if data["type"]!="ephemeral"||len(data["attachments"].([]map[string]any))!=0{t.Fatal("restricted media exposed")}
 for _,u:=range []string{"http://scontent.cdninstagram.com/a","https://cdninstagram.com.evil.test/a","https://a.fbcdn.net:444/a","https://user@a.fbcdn.net/a","https://127.0.0.1/a"}{if CDNURL(u){t.Fatal("invalid CDN",u)}}
}
